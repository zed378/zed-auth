package webhook

import (
	"context"
	"errors"
	"testing"
	"time"
)

type workerTestStore struct {
	rows      []DueDelivery
	delivered int
	status    int
	failures  int
	next      time.Time
	max       int
	disabled  int
}

func (s *workerTestStore) ListDueDeliveries(context.Context, string, time.Time, int) ([]DueDelivery, error) {
	return s.rows, nil
}
func (s *workerTestStore) MarkDelivered(_ context.Context, _ string, _ int64, status int) error {
	s.delivered++
	s.status = status
	return nil
}
func (s *workerTestStore) MarkAttemptFailed(_ context.Context, _ string, _ int64, status *int, next time.Time, max int) error {
	s.failures++
	s.next = next
	s.max = max
	if status != nil {
		s.status = *status
	}
	return nil
}
func (s *workerTestStore) DisableEndpoint(context.Context, string, string) error {
	s.disabled++
	return nil
}

type workerTestNotifier struct{ calls int }

func (n *workerTestNotifier) NotifyEndpointDisabled(context.Context, string, string) error {
	n.calls++
	return nil
}
func workerOK(context.Context, URLPolicy, Endpoint, Event, time.Time) (int, error) { return 204, nil }

// Exact values reject constant, linear, overflowing, or uncapped delays.
func TestWorkerBackoff(t *testing.T) {
	w := &Worker{}
	for _, tc := range []struct {
		a    int
		want time.Duration
	}{{0, time.Second}, {1, time.Second}, {2, 2 * time.Second}, {4, 8 * time.Second}, {13, time.Hour}, {1000000, time.Hour}} {
		if got := w.Backoff(tc.a); got != tc.want {
			t.Fatalf("attempt %d: %v want %v", tc.a, got, tc.want)
		}
	}
}

// Missing success persistence or accidental disable changes these counts.
func TestWorkerSuccess(t *testing.T) {
	s := &workerTestStore{rows: []DueDelivery{{DeliveryRecord: DeliveryRecord{ID: 1, EndpointID: "e"}}}}
	w := &Worker{Store: s, Deliver: workerOK}
	n, err := w.ProcessOrg(context.Background(), "org", time.Now())
	if err != nil || n != 1 || s.delivered != 1 || s.status != 204 || s.failures != 0 || s.disabled != 0 {
		t.Fatalf("n=%d err=%v store=%+v", n, err, s)
	}
}

// Wrong attempt numbering, ignored non-2xx, missing disable or notification fails.
func TestWorkerFailure(t *testing.T) {
	for _, attempt := range []int{2, MaxAttempts - 1} {
		s := &workerTestStore{rows: []DueDelivery{{DeliveryRecord: DeliveryRecord{ID: 1, EndpointID: "e", AttemptCount: attempt}}}}
		notify := &workerTestNotifier{}
		w := &Worker{Store: s, Notifier: notify, MaxAttempts: 999, Deliver: func(context.Context, URLPolicy, Endpoint, Event, time.Time) (int, error) { return 503, nil }}
		now := time.Unix(1700000000, 0)
		n, err := w.ProcessOrg(context.Background(), "org", now)
		if err != nil || n != 1 || s.failures != 1 || s.status != 503 || s.max != MaxAttempts || !s.next.Equal(now.Add(w.Backoff(attempt+1))) {
			t.Fatalf("n=%d err=%v store=%+v", n, err, s)
		}
		want := 0
		if attempt == MaxAttempts-1 {
			want = 1
		}
		if s.disabled != want || notify.calls != want {
			t.Fatalf("disabled=%d notifications=%d want=%d", s.disabled, notify.calls, want)
		}
	}
}

// No limiter, a global limiter, or a missing window reset changes these counts.
func TestWorkerRateLimit(t *testing.T) {
	s := &workerTestStore{rows: []DueDelivery{
		{DeliveryRecord: DeliveryRecord{ID: 1, EndpointID: "a"}},
		{DeliveryRecord: DeliveryRecord{ID: 2, EndpointID: "a"}},
		{DeliveryRecord: DeliveryRecord{ID: 3, EndpointID: "b"}},
	}}
	w := &Worker{Store: s, Deliver: workerOK, EndpointLimit: 1, RateWindow: time.Minute}
	now := time.Unix(1700000000, 0)
	for i, want := range []int{2, 0, 2} {
		at := now
		if i == 2 {
			at = now.Add(time.Minute)
		}
		n, err := w.ProcessOrg(context.Background(), "org", at)
		if err != nil || n != want {
			t.Fatalf("pass %d: n=%d err=%v want=%d", i, n, err, want)
		}
	}
	if s.failures != 0 {
		t.Fatal("throttle consumed attempts")
	}
}

// Without a per-delivery deadline the parent watchdog fires instead.
func TestWorkerTimeout(t *testing.T) {
	s := &workerTestStore{rows: []DueDelivery{{DeliveryRecord: DeliveryRecord{ID: 1, EndpointID: "e"}}}}
	w := &Worker{Store: s, DeliveryTimeout: 10 * time.Millisecond, Deliver: func(ctx context.Context, _ URLPolicy, _ Endpoint, _ Event, _ time.Time) (int, error) {
		<-ctx.Done()
		return 0, ctx.Err()
	}}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	n, err := w.ProcessOrg(ctx, "org", time.Now())
	if err != nil || n != 1 || ctx.Err() != nil || s.failures != 1 {
		t.Fatalf("n=%d err=%v parent=%v failures=%d", n, err, ctx.Err(), s.failures)
	}
}

// Ignoring parent cancellation or swallowing enumeration failures fails.
func TestWorkerRunCancellationAndError(t *testing.T) {
	w := &Worker{Store: &workerTestStore{}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := w.Run(ctx, func(context.Context) ([]string, error) { return nil, nil }); !errors.Is(err, context.Canceled) {
		t.Fatalf("err=%v", err)
	}
	want := errors.New("enumeration failed")
	if err := w.Run(context.Background(), func(context.Context) ([]string, error) { return nil, want }); !errors.Is(err, want) {
		t.Fatalf("err=%v", err)
	}
}

// A third concurrent store call or failure to drain canceled calls fails.
func TestWorkerRunConcurrency(t *testing.T) {
	entered := make(chan string, 8)
	exited := make(chan struct{}, 8)
	s := &workerBlockingStore{entered: entered, exited: exited}
	w := &Worker{Store: s, Concurrency: 2, PollInterval: time.Millisecond}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- w.Run(ctx, func(context.Context) ([]string, error) { return []string{"a", "b", "c", "d"}, nil })
	}()
	for i := 0; i < 2; i++ {
		select {
		case <-entered:
		case <-time.After(time.Second):
			t.Fatal("worker did not start")
		}
	}
	select {
	case <-entered:
		t.Fatal("exceeded concurrency limit")
	case <-time.After(20 * time.Millisecond):
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("Run did not stop")
	}
	if len(exited) != 2 {
		t.Fatal("Run returned before tasks stopped", len(exited))
	}
}

type workerBlockingStore struct {
	workerTestStore
	entered chan string
	exited  chan struct{}
}

func (s *workerBlockingStore) ListDueDeliveries(ctx context.Context, org string, _ time.Time, _ int) ([]DueDelivery, error) {
	s.entered <- org
	<-ctx.Done()
	s.exited <- struct{}{}
	return nil, ctx.Err()
}
