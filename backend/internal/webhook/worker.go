package webhook

import (
	"context"
	"errors"
	"sync"
	"time"
)

// DeliveryStore must atomically increment attempts and make rows terminal at
// maxAttempts. ListDueDeliveries claims the rows it returns for deliveryLease,
// so unattempted rows become eligible again when the lease expires.
type DeliveryStore interface {
	ListDueDeliveries(context.Context, string, time.Time, int) ([]DueDelivery, error)
	MarkDelivered(context.Context, string, int64, int) error
	MarkAttemptFailed(context.Context, string, int64, *int, time.Time, int) error
	DeferDelivery(context.Context, string, int64, time.Time) error
	DisableEndpoint(context.Context, string, string) error
}

var _ DeliveryStore = (*Store)(nil)

// DeliverFunc must honor ctx; delivery is synchronous to avoid orphan goroutines.
type DeliverFunc func(context.Context, URLPolicy, Endpoint, Event, time.Time) (int, error)
type DisableNotifier interface {
	NotifyEndpointDisabled(context.Context, string, string) error
}

type endpointWindow struct {
	start time.Time
	count int
}
type endpointKey struct{ org, endpoint string }

// Configure Worker before use; it must not be copied after use.
type Worker struct {
	Store           DeliveryStore
	Policy          URLPolicy
	Deliver         DeliverFunc
	Notifier        DisableNotifier
	BatchLimit      int
	MaxAttempts     int
	EndpointLimit   int
	RateWindow      time.Duration
	DeliveryTimeout time.Duration
	PollInterval    time.Duration
	Concurrency     int
	// OnError receives failures that Run survives. orgID is empty when the
	// organization list itself could not be read.
	OnError func(orgID string, err error)
	mu      sync.Mutex
	windows map[endpointKey]endpointWindow
	active  map[string]bool
}

func positive(n, fallback int) int {
	if n > 0 {
		return n
	}
	return fallback
}
func durationOr(d, fallback time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return fallback
}

// Backoff uses a one-second base and saturates without shifting or overflowing.
func (w *Worker) Backoff(attempt int) time.Duration {
	delay := time.Second
	for i := 1; i < attempt && delay < time.Hour; i++ {
		delay *= 2
	}
	if delay > time.Hour {
		return time.Hour
	}
	return delay
}

func (w *Worker) allow(org, endpoint string, now time.Time) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	window := durationOr(w.RateWindow, time.Minute)
	if w.windows == nil {
		w.windows = make(map[endpointKey]endpointWindow)
	}
	for key, v := range w.windows {
		if !now.Before(v.start.Add(window)) {
			delete(w.windows, key)
		}
	}
	key := endpointKey{org, endpoint}
	v, ok := w.windows[key]
	if !ok {
		v.start = now
	}
	if v.count >= positive(w.EndpointLimit, 60) {
		return false
	}
	v.count++
	w.windows[key] = v
	return true
}

func (w *Worker) ProcessOrg(ctx context.Context, orgID string, now time.Time) (processed int, err error) {
	if err = ctx.Err(); err != nil {
		return
	}
	if w.Store == nil {
		return 0, errors.New("webhook delivery store is required")
	}
	w.mu.Lock()
	if w.active == nil {
		w.active = make(map[string]bool)
	}
	if w.active[orgID] {
		w.mu.Unlock()
		return 0, nil
	}
	w.active[orgID] = true
	w.mu.Unlock()
	defer func() { w.mu.Lock(); delete(w.active, orgID); w.mu.Unlock() }()
	// Deliveries run one after another, so the batch has to finish inside the
	// claim or another worker would pick up its tail.
	timeout := durationOr(w.DeliveryTimeout, 15*time.Second)
	limit := min(positive(w.BatchLimit, 10), max(int(deliveryLease/timeout)-1, 1))
	rows, err := w.Store.ListDueDeliveries(ctx, orgID, now, limit)
	if err != nil {
		return 0, err
	}
	maxAttempts := min(positive(w.MaxAttempts, MaxAttempts), MaxAttempts)
	deliver := w.Deliver
	if deliver == nil {
		deliver = Deliver
	}
	disabled := make(map[string]bool)
	for i, row := range rows {
		if i >= limit {
			break
		}
		if err = ctx.Err(); err != nil {
			return
		}
		if disabled[row.EndpointID] || row.AttemptCount < 0 {
			continue
		}
		if row.AttemptCount >= maxAttempts {
			if err = w.disable(ctx, orgID, row.EndpointID); err != nil {
				return
			}
			disabled[row.EndpointID] = true
			continue
		}
		if !w.allow(orgID, row.EndpointID, now) {
			// Moved behind rows that are still waiting, or a busy endpoint would
			// fill every batch and starve the others.
			if err = w.Store.DeferDelivery(ctx, orgID, row.ID, now.Add(durationOr(w.RateWindow, time.Minute))); err != nil {
				return
			}
			continue
		}
		child, cancel := context.WithTimeout(ctx, timeout)
		status, deliveryErr := deliver(child, w.Policy, row.Endpoint, row.Event, now)
		if child.Err() != nil {
			deliveryErr = child.Err()
		}
		cancel()
		if err = ctx.Err(); err != nil {
			return
		}
		processed++
		if deliveryErr == nil && status >= 200 && status < 300 {
			err = w.Store.MarkDelivered(ctx, orgID, row.ID, status)
		} else {
			var response *int
			if status > 0 {
				response = &status
			}
			err = w.Store.MarkAttemptFailed(ctx, orgID, row.ID, response, now.Add(w.Backoff(row.AttemptCount+1)), maxAttempts)
			if err == nil && row.AttemptCount+1 >= maxAttempts {
				err = w.disable(ctx, orgID, row.EndpointID)
				disabled[row.EndpointID] = true
			}
		}
		if err != nil {
			return
		}
	}
	return
}

func (w *Worker) disable(ctx context.Context, org, endpoint string) error {
	if err := w.Store.DisableEndpoint(ctx, org, endpoint); err != nil {
		if errors.Is(err, errAlreadyDisabled) {
			return nil
		}
		return err
	}
	if w.Notifier != nil {
		return w.Notifier.NotifyEndpointDisabled(ctx, org, endpoint)
	}
	return nil
}

// Run polls immediately, then on a ticker, until ctx ends. A failing pass is
// reported and retried on a later tick: one organization's error must not stop
// delivery for the rest. Busy slots are skipped rather than queued so slow
// receivers cannot create unbounded goroutines.
func (w *Worker) Run(ctx context.Context, orgIDs func(context.Context) ([]string, error)) error {
	if orgIDs == nil {
		return errors.New("webhook organization source is required")
	}
	ctx, cancel := context.WithCancel(ctx)
	var tasks sync.WaitGroup
	defer func() { cancel(); tasks.Wait() }()
	ticker := time.NewTicker(durationOr(w.PollInterval, time.Second))
	defer ticker.Stop()
	slots := make(chan struct{}, positive(w.Concurrency, 4))
	report := func(org string, err error) {
		if w.OnError != nil && ctx.Err() == nil {
			w.OnError(org, err)
		}
	}
	next := 0
	poll := func() {
		ids, err := orgIDs(ctx)
		if err != nil {
			report("", err)
			return
		}
		// Start where the previous poll ran out of slots, so organizations late
		// in the list are not always the ones skipped.
		for i := 0; i < len(ids) && ctx.Err() == nil; i++ {
			at := (next + i) % len(ids)
			select {
			case slots <- struct{}{}:
				tasks.Add(1)
				go func(org string) {
					defer tasks.Done()
					defer func() { <-slots }()
					if _, err := w.ProcessOrg(ctx, org, time.Now()); err != nil {
						report(org, err)
					}
				}(ids[at])
			default:
				next = at
				return
			}
		}
	}
	for {
		if ctx.Err() == nil {
			poll()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
