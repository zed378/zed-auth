//go:build integration

package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/audit"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
)

// receiverHost is in the httptest certificate's names, so the delivery below
// verifies the receiver's TLS certificate instead of skipping verification.
const receiverHost = "example.com"

type receivedDelivery struct {
	header http.Header
	body   []byte
}

// receiver is a real HTTPS server answering with status. It records each request.
type receiver struct {
	server *httptest.Server
	mu     sync.Mutex
	got    []receivedDelivery
}

func newReceiver(t *testing.T, status int, responseBody string) *receiver {
	t.Helper()
	r := &receiver{}
	r.server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, _ := io.ReadAll(req.Body)
		r.mu.Lock()
		r.got = append(r.got, receivedDelivery{header: req.Header.Clone(), body: body})
		r.mu.Unlock()
		w.WriteHeader(status)
		_, _ = io.WriteString(w, responseBody)
	}))
	t.Cleanup(r.server.Close)
	return r
}

func (r *receiver) deliveries() []receivedDelivery {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]receivedDelivery(nil), r.got...)
}

// deliver sends through the production request builder and response handling.
// Only the dial differs: the pinned transport refuses loopback, which is what
// a local receiver is, and webhook_test.go covers that transport on its own.
func (r *receiver) deliver(ctx context.Context, _ URLPolicy, endpoint Endpoint, event Event, now time.Time) (int, error) {
	transport := r.server.Client().Transport.(*http.Transport).Clone()
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, r.server.Listener.Addr().String())
	}
	transport.TLSClientConfig.ServerName = receiverHost
	client := &http.Client{
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return deliverWithClient(ctx, client, endpoint, event, now)
}

func writeAudit(t *testing.T, f *schemaFixture, writer *audit.Writer, event audit.Event) {
	t.Helper()
	err := f.db.WithTenant(context.Background(), event.OrgID, func(tx *postgres.Tx) error {
		return writer.Write(context.Background(), tx, event)
	})
	if err != nil {
		t.Fatalf("write audit event: %v", err)
	}
}

func TestRealReceiverGetsOneSignedRedactedEventPerAuditWrite(t *testing.T) {
	f := schemaSetup(t)
	ctx := context.Background()
	box, err := NewSecretBox(bytes.Repeat([]byte{21}, 32))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(f.db, box)
	if err != nil {
		t.Fatal(err)
	}
	endpoint, secret, err := store.CreateEndpoint(ctx, f.orgA,
		"https://"+receiverHost+"/hooks", []string{"user.created"})
	if err != nil {
		t.Fatal(err)
	}
	recv := newReceiver(t, http.StatusNoContent, "")
	writer := audit.NewWriter(f.db, nil, nil)
	writer.WebhookHook = store.EnqueueAuditEvent

	writeAudit(t, f, writer, audit.Event{
		OrgID: f.orgA,
		Type:  audit.EventUserCreated,
		Payload: map[string]any{
			"email":    "new.user@example.test",
			"password": "plaintext-password-value",
			"nested":   map[string]any{"access_token": "plaintext-token-value"},
		},
	})
	// The audit write only queued the delivery: the originating request never
	// waits on, or fails with, the receiver.
	if n := len(recv.deliveries()); n != 0 {
		t.Fatalf("receiver was called %d times during the audit write", n)
	}

	worker := &Worker{Store: store, Deliver: recv.deliver}
	sentAt := time.Now()
	processed, err := worker.ProcessOrg(ctx, f.orgA, sentAt)
	if err != nil || processed != 1 {
		t.Fatalf("ProcessOrg = %d, %v; want 1 delivery", processed, err)
	}
	got := recv.deliveries()
	if len(got) != 1 {
		t.Fatalf("receiver got %d requests; want 1", len(got))
	}
	d := got[0]

	timestamp := d.header.Get("X-Zed-Webhook-Timestamp")
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(timestamp + "."))
	mac.Write(d.body)
	want := "v1=" + hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(d.header.Get("X-Zed-Webhook-Signature")), []byte(want)) {
		t.Fatal("signature does not verify with the secret revealed at creation")
	}
	if ts, err := strconv.ParseInt(timestamp, 10, 64); err != nil || ts != sentAt.Unix() {
		t.Fatalf("timestamp header %q; want %d", timestamp, sentAt.Unix())
	}
	if d.header.Get("X-Zed-Event-Type") != "user.created" || d.header.Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected headers: %v", d.header)
	}

	var body Event
	if err := json.Unmarshal(d.body, &body); err != nil {
		t.Fatal(err)
	}
	if body.OrgID != f.orgA || body.Type != "user.created" || body.ID != d.header.Get("X-Zed-Event-ID") {
		t.Fatalf("unexpected envelope: %+v", body)
	}
	for _, leaked := range []string{"plaintext-password-value", "plaintext-token-value"} {
		if strings.Contains(string(d.body), leaked) {
			t.Fatalf("payload carries a sensitive value: %s", d.body)
		}
	}

	log, err := store.ListDeliveries(ctx, f.orgA, endpoint.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(log) != 1 || log[0].Status != "delivered" || log[0].AttemptCount != 1 ||
		log[0].LastResponseStatus == nil || *log[0].LastResponseStatus != http.StatusNoContent {
		t.Fatalf("delivery log = %+v; want one delivered attempt answered 204", log)
	}

	// Delivered means done: later passes, and the other tenant's worker, send nothing.
	if processed, err := worker.ProcessOrg(ctx, f.orgA, sentAt.Add(time.Hour)); err != nil || processed != 0 {
		t.Fatalf("second pass = %d, %v; want nothing to send", processed, err)
	}
	if processed, err := worker.ProcessOrg(ctx, f.orgB, sentAt.Add(time.Hour)); err != nil || processed != 0 {
		t.Fatalf("organization B's pass = %d, %v; want nothing to send", processed, err)
	}
	if n := len(recv.deliveries()); n != 1 {
		t.Fatalf("receiver got %d requests; want still 1", n)
	}
}

func TestRealReceiverFailuresStopAtTheBoundAndDisableTheEndpointOnce(t *testing.T) {
	f := schemaSetup(t)
	ctx := context.Background()
	box, err := NewSecretBox(bytes.Repeat([]byte{22}, 32))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(f.db, box)
	if err != nil {
		t.Fatal(err)
	}
	endpoint, _, err := store.CreateEndpoint(ctx, f.orgA,
		"https://"+receiverHost+"/hooks", []string{"user.created"})
	if err != nil {
		t.Fatal(err)
	}
	const receiverSecret = "receiver-error-page-secret"
	recv := newReceiver(t, http.StatusInternalServerError, receiverSecret)
	writer := audit.NewWriter(f.db, nil, nil)
	writer.WebhookHook = store.EnqueueAuditEvent
	writeAudit(t, f, writer, audit.Event{OrgID: f.orgA, Type: audit.EventUserCreated})

	const attempts = 3
	notices := &recordedNotice{}
	worker := &Worker{Store: store, Deliver: recv.deliver, Notifier: notices, MaxAttempts: attempts}
	now := time.Now()
	// More passes than attempts, each after the longest backoff, so only the
	// bound can stop delivery.
	for pass := 0; pass < attempts+3; pass++ {
		if _, err := worker.ProcessOrg(ctx, f.orgA, now); err != nil {
			t.Fatalf("pass %d: %v", pass, err)
		}
		now = now.Add(2 * time.Hour)
	}
	if n := len(recv.deliveries()); n != attempts {
		t.Fatalf("receiver got %d requests; want exactly %d", n, attempts)
	}
	log, err := store.ListDeliveries(ctx, f.orgA, endpoint.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(log) != 1 || log[0].Status != "failed" || log[0].AttemptCount != attempts ||
		log[0].LastResponseStatus == nil || *log[0].LastResponseStatus != http.StatusInternalServerError {
		t.Fatalf("delivery log = %+v; want one failed delivery after %d attempts", log, attempts)
	}
	if strings.Contains(jsonString(t, log), receiverSecret) {
		t.Fatal("delivery log kept the receiver's response body")
	}
	got, err := store.GetEndpoint(ctx, f.orgA, endpoint.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "disabled" {
		t.Fatalf("endpoint status = %q; want disabled", got.Status)
	}
	if notices.calls != 1 {
		t.Fatalf("disable notice sent %d times; want once", notices.calls)
	}

	// A disabled endpoint receives nothing new.
	writeAudit(t, f, writer, audit.Event{OrgID: f.orgA, Type: audit.EventUserCreated})
	if _, err := worker.ProcessOrg(ctx, f.orgA, now); err != nil {
		t.Fatal(err)
	}
	if n := len(recv.deliveries()); n != attempts {
		t.Fatalf("disabled endpoint received %d requests; want still %d", n, attempts)
	}
}

func jsonString(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
