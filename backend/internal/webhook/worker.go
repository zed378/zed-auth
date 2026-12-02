package webhook

import (
	"context"
	"errors"
	"sync"
	"time"
)

// DueDelivery contains decrypted endpoint material and a tenant-scoped event.
type DueDelivery struct {
	ID           string
	EndpointID   string
	Endpoint     Endpoint
	Event        Event
	AttemptCount int
}

// DeliveryStore must atomically increment attempts and make rows terminal at
// maxAttempts. Unattempted rows must remain eligible (or have an expiring lease).
// Multi-process deployments must claim rows atomically in ListDueDeliveries.
type DeliveryStore interface {
	ListDueDeliveries(context.Context, string, time.Time, int) ([]DueDelivery, error)
	MarkDelivered(context.Context, string, string, int) error
	MarkAttemptFailed(context.Context, string, string, *int, time.Time, int) error
	DisableEndpoint(context.Context, string, string) error
}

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
	mu              sync.Mutex
	windows         map[endpointKey]endpointWindow
	active          map[string]bool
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
	limit := positive(w.BatchLimit, 100)
	rows, err := w.Store.ListDueDeliveries(ctx, orgID, now, limit)
	if err != nil {
		return 0, err
	}
	max := positive(w.MaxAttempts, MaxAttempts)
	if max > MaxAttempts {
		max = MaxAttempts
	}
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
		if row.AttemptCount >= max {
			if err = w.disable(ctx, orgID, row.EndpointID); err != nil {
				return
			}
			disabled[row.EndpointID] = true
			continue
		}
		if !w.allow(orgID, row.EndpointID, now) {
			continue
		}
		child, cancel := context.WithTimeout(ctx, durationOr(w.DeliveryTimeout, 15*time.Second))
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
			err = w.Store.MarkAttemptFailed(ctx, orgID, row.ID, response, now.Add(w.Backoff(row.AttemptCount+1)), max)
			if err == nil && row.AttemptCount+1 >= max {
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
		return err
	}
	if w.Notifier != nil {
		return w.Notifier.NotifyEndpointDisabled(ctx, org, endpoint)
	}
	return nil
}

// Run polls immediately, then on a ticker. Busy slots are skipped rather than
// queued so slow receivers cannot create unbounded goroutines.
func (w *Worker) Run(ctx context.Context, orgIDs func(context.Context) ([]string, error)) error {
	ctx, cancel := context.WithCancel(ctx)
	var tasks sync.WaitGroup
	defer func() { cancel(); tasks.Wait() }()
	if orgIDs == nil {
		return errors.New("webhook organization source is required")
	}
	ticker := time.NewTicker(durationOr(w.PollInterval, time.Second))
	defer ticker.Stop()
	slots := make(chan struct{}, positive(w.Concurrency, 4))
	failures := make(chan error, 1)
	poll := func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		ids, err := orgIDs(ctx)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			select {
			case slots <- struct{}{}:
				tasks.Add(1)
				go func(org string) {
					defer tasks.Done()
					defer func() { <-slots }()
					if _, err := w.ProcessOrg(ctx, org, time.Now()); err != nil {
						select {
						case failures <- err:
						default:
						}
					}
				}(id)
			default:
			}
		}
		return nil
	}
	if err := poll(); err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-failures:
			return err
		case <-ticker.C:
			if err := poll(); err != nil {
				return err
			}
		}
	}
}
