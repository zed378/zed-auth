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

	"github.com/zed378/zed-auth/backend/internal/api"
	"github.com/zed378/zed-auth/backend/internal/audit"
	"github.com/zed378/zed-auth/backend/internal/management"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
	"github.com/zed378/zed-auth/backend/internal/testsupport"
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

type chainTokenVerifier struct{}

func (chainTokenVerifier) Verify(compact, _ string) ([]byte, error) {
	parts := strings.Split(compact, ":")
	if len(parts) != 2 {
		return nil, http.ErrNoCookie
	}
	return json.Marshal(map[string]any{
		"iss":       "issuer",
		"aud":       "issuer",
		"org_id":    parts[0],
		"sub":       parts[1],
		"exp":       time.Now().Add(time.Hour).Unix(),
		"iat":       time.Now().Unix(),
		"client_id": "client",
	})
}

func newDeliveryLogRouter(f *schemaFixture, store *Store, writer *audit.Writer) http.Handler {
	h := &Handler{
		Store:  store,
		Audit:  writer,
		Policy: URLPolicy{AllowedHosts: []string{receiverHost}},
	}
	chain := &management.Chain{
		Auth: &management.Middleware{
			Issuer:   "issuer",
			Verifier: chainTokenVerifier{},
			Grants:   management.NewRoleStore(),
			DB:       f.db,
		},
		BufferBody: true,
		Audit:      &management.AuditGuard{},
	}
	strict := api.NewStrictHandlerWithOptions(endpointServer{Handler: h}, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			management.WriteError(w, management.Fault{Class: management.Invalid, Message: "Invalid body."})
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			management.WriteError(w, err)
		},
	})
	return api.HandlerWithOptions(strict, api.ChiServerOptions{Middlewares: []api.MiddlewareFunc{chain.Guarded}})
}

func authedGet(router http.Handler, org, user, path string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, path, nil)
	r.Header.Set("Authorization", "Bearer "+org+":"+user)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	return w
}

// Covers P4-12 "Organization admin can read delivery log" through the full
// management chain backed by PostgreSQL manager_roles and RLS.
func TestAdminReadsDeliveryLogThroughManagementChain(t *testing.T) {
	f := schemaSetup(t)
	factory := testsupport.NewFactory(t, testsupport.Start(t))
	ctx := context.Background()
	box, err := NewSecretBox(bytes.Repeat([]byte{31}, 32))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(f.db, box)
	if err != nil {
		t.Fatal(err)
	}
	writer := audit.NewWriter(f.db, nil, nil)
	writer.WebhookHook = store.EnqueueAuditEvent

	adminA := factory.User(f.orgA, "admin@a.example.test")
	factory.Exec("INSERT INTO manager_roles (user_id, role, scope_id) VALUES ($1, 'ORG_ADMIN', $2)", adminA, f.orgA)
	memberA := factory.User(f.orgA, "member@a.example.test")
	adminB := factory.User(f.orgB, "admin@b.example.test")
	factory.Exec("INSERT INTO manager_roles (user_id, role, scope_id) VALUES ($1, 'ORG_ADMIN', $2)", adminB, f.orgB)

	endpointA, secretA, err := store.CreateEndpoint(ctx, f.orgA,
		"https://"+receiverHost+"/a", []string{"user.created"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.CreateEndpoint(ctx, f.orgB,
		"https://"+receiverHost+"/b", []string{"user.created"}); err != nil {
		t.Fatal(err)
	}

	okRecv := newReceiver(t, http.StatusNoContent, "")
	const leakBody = "receiver-error-body-must-not-appear"
	failRecv := newReceiver(t, http.StatusBadGateway, leakBody)
	now := time.Now().UTC().Add(5 * time.Second)

	// Queue and deliver one event (204), then queue and fail a second event (502).
	writeAudit(t, f, writer, audit.Event{OrgID: f.orgA, Type: audit.EventUserCreated})
	okWorker := &Worker{Store: store, Deliver: okRecv.deliver}
	if n, err := okWorker.ProcessOrg(ctx, f.orgA, now); err != nil || n != 1 {
		t.Fatalf("deliver first event: n=%d err=%v", n, err)
	}
	writeAudit(t, f, writer, audit.Event{OrgID: f.orgA, Type: audit.EventUserCreated})
	failWorker := &Worker{Store: store, Deliver: failRecv.deliver}
	if n, err := failWorker.ProcessOrg(ctx, f.orgA, now.Add(time.Second)); err != nil || n != 1 {
		t.Fatalf("deliver second event: n=%d err=%v", n, err)
	}
	// Queue an unrelated event in org B.
	writeAudit(t, f, writer, audit.Event{OrgID: f.orgB, Type: audit.EventUserCreated})

	router := newDeliveryLogRouter(f, store, writer)
	pathA := "/v1/organizations/" + f.orgA + "/webhooks/" + endpointA.ID + "/deliveries"

	w := authedGet(router, f.orgA, adminA, pathA)
	if w.Code != http.StatusOK {
		t.Fatalf("admin read = %d body=%s", w.Code, w.Body)
	}
	rawBody := w.Body.String()
	for _, forbidden := range []string{leakBody, `"secret"`, string(secretA)} {
		if strings.Contains(rawBody, forbidden) {
			t.Fatalf("delivery log leaked %q: %s", forbidden, rawBody)
		}
	}
	var got api.WebhookDeliveryList
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Deliveries) != 2 {
		t.Fatalf("got %d deliveries, want 2: %+v", len(got.Deliveries), got.Deliveries)
	}
	newest, oldest := got.Deliveries[0], got.Deliveries[1]
	if newest.EndpointId.String() != endpointA.ID || oldest.EndpointId.String() != endpointA.ID {
		t.Fatalf("unexpected endpoint IDs: %+v", got.Deliveries)
	}
	if newest.Id <= oldest.Id || newest.CreatedAt.Before(oldest.CreatedAt) {
		t.Fatalf("deliveries not ordered newest-first: %+v", got.Deliveries)
	}
	if newest.Status != "pending" || newest.AttemptCount != 1 || newest.LastResponseStatus == nil || *newest.LastResponseStatus != http.StatusBadGateway {
		t.Fatalf("newest delivery = %+v; want pending, 1 attempt, status 502", newest)
	}
	if oldest.Status != "delivered" || oldest.AttemptCount != 1 || oldest.LastResponseStatus == nil || *oldest.LastResponseStatus != http.StatusNoContent {
		t.Fatalf("oldest delivery = %+v; want delivered, 1 attempt, status 204", oldest)
	}
	if newest.EventId == 0 || newest.EventCreatedAt.IsZero() || newest.NextAttemptAt.IsZero() {
		t.Fatalf("newest delivery missing required metadata: %+v", newest)
	}

	// Limit parameter applies and rejects out-of-range values.
	w = authedGet(router, f.orgA, adminA, pathA+"?limit=1")
	if w.Code != http.StatusOK {
		t.Fatalf("limit=1 status=%d body=%s", w.Code, w.Body)
	}
	var limited api.WebhookDeliveryList
	if err := json.Unmarshal(w.Body.Bytes(), &limited); err != nil {
		t.Fatal(err)
	}
	if len(limited.Deliveries) != 1 || limited.Deliveries[0].Id != newest.Id {
		t.Fatalf("limit=1 returned %+v, want only newest id=%d", limited.Deliveries, newest.Id)
	}
	for _, bad := range []string{"0", "101"} {
		w = authedGet(router, f.orgA, adminA, pathA+"?limit="+bad)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("limit=%s status=%d, want 400", bad, w.Code)
		}
	}

	// Org member and cross-tenant admin cannot read org A's delivery log.
	if w = authedGet(router, f.orgA, memberA, pathA); w.Code != http.StatusForbidden {
		t.Fatalf("member read = %d, want 403", w.Code)
	}
	if w = authedGet(router, f.orgB, adminB, pathA); w.Code != http.StatusNotFound {
		t.Fatalf("foreign org path read = %d, want 404", w.Code)
	}
	crossPath := "/v1/organizations/" + f.orgB + "/webhooks/" + endpointA.ID + "/deliveries"
	if w = authedGet(router, f.orgB, adminB, crossPath); w.Code != http.StatusNotFound {
		t.Fatalf("foreign endpoint under org B path = %d, want 404", w.Code)
	}
}

func verifySignature(secret []byte, d receivedDelivery) bool {
	ts := d.header.Get("X-Zed-Webhook-Timestamp")
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(ts + "."))
	mac.Write(d.body)
	want := "v1=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(d.header.Get("X-Zed-Webhook-Signature")), []byte(want))
}

// Covers P4-12 "Cross-tenant payload disclosure" with concurrent pending
// deliveries in two tenants processed at the same time.
func TestConcurrentPendingDeliveriesNeverCrossTenants(t *testing.T) {
	f := schemaSetup(t)
	ctx := context.Background()
	box, err := NewSecretBox(bytes.Repeat([]byte{33}, 32))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(f.db, box)
	if err != nil {
		t.Fatal(err)
	}
	writer := audit.NewWriter(f.db, nil, nil)
	writer.WebhookHook = store.EnqueueAuditEvent

	urlA := "https://" + receiverHost + "/tenant-a"
	urlB := "https://" + receiverHost + "/tenant-b"
	endpointA, secretA, err := store.CreateEndpoint(ctx, f.orgA, urlA, []string{"user.created"})
	if err != nil {
		t.Fatal(err)
	}
	endpointB, secretB, err := store.CreateEndpoint(ctx, f.orgB, urlB, []string{"user.created"})
	if err != nil {
		t.Fatal(err)
	}

	const perTenant = 5
	for i := 0; i < perTenant; i++ {
		writeAudit(t, f, writer, audit.Event{
			OrgID:   f.orgA,
			Type:    audit.EventUserCreated,
			Payload: map[string]any{"marker": "tenant-a-only-" + strconv.Itoa(i)},
		})
		writeAudit(t, f, writer, audit.Event{
			OrgID:   f.orgB,
			Type:    audit.EventUserCreated,
			Payload: map[string]any{"marker": "tenant-b-only-" + strconv.Itoa(i)},
		})
	}

	recvA := newReceiver(t, http.StatusNoContent, "")
	recvB := newReceiver(t, http.StatusNoContent, "")
	dispatch := func(ctx context.Context, policy URLPolicy, endpoint Endpoint, event Event, now time.Time) (int, error) {
		switch endpoint.URL {
		case urlA:
			return recvA.deliver(ctx, policy, endpoint, event, now)
		case urlB:
			return recvB.deliver(ctx, policy, endpoint, event, now)
		default:
			t.Errorf("unexpected endpoint URL %q", endpoint.URL)
			return http.StatusBadRequest, nil
		}
	}

	worker := &Worker{Store: store, Deliver: dispatch, BatchLimit: perTenant * 2}
	now := time.Now()
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	counts := make(chan struct {
		org string
		n   int
	}, 2)
	for _, org := range []string{f.orgA, f.orgB} {
		wg.Add(1)
		go func(org string) {
			defer wg.Done()
			<-start
			n, err := worker.ProcessOrg(ctx, org, now)
			if err != nil {
				errs <- err
				return
			}
			counts <- struct {
				org string
				n   int
			}{org, n}
		}(org)
	}
	close(start)
	wg.Wait()
	close(errs)
	close(counts)
	for err := range errs {
		t.Fatalf("concurrent ProcessOrg failed: %v", err)
	}
	for c := range counts {
		if c.n != perTenant {
			t.Fatalf("org %s processed %d deliveries, want %d", c.org, c.n, perTenant)
		}
	}

	checkTenant := func(name, orgID, ownMarker, otherMarker, otherOrg string, ownSecret, otherSecret []byte, got []receivedDelivery) {
		t.Helper()
		if len(got) != perTenant {
			t.Fatalf("%s receiver got %d deliveries, want %d", name, len(got), perTenant)
		}
		seen := map[string]bool{}
		for _, d := range got {
			if !verifySignature(ownSecret, d) {
				t.Fatalf("%s delivery failed signature check with own secret", name)
			}
			if verifySignature(otherSecret, d) {
				t.Fatalf("%s delivery verified with the other tenant's secret", name)
			}
			raw := string(d.body)
			if strings.Contains(raw, otherMarker) || strings.Contains(raw, otherOrg) {
				t.Fatalf("%s receiver disclosed other tenant data: %s", name, raw)
			}
			var body Event
			if err := json.Unmarshal(d.body, &body); err != nil {
				t.Fatal(err)
			}
			if body.OrgID != orgID {
				t.Fatalf("%s delivery org_id=%q, want %q", name, body.OrgID, orgID)
			}
			marker, _ := body.Data["marker"].(string)
			if !strings.HasPrefix(marker, ownMarker) || seen[marker] {
				t.Fatalf("%s unexpected or duplicate marker %q", name, marker)
			}
			seen[marker] = true
		}
	}
	checkTenant("orgA", f.orgA, "tenant-a-only-", "tenant-b-only-", f.orgB, secretA, secretB, recvA.deliveries())
	checkTenant("orgB", f.orgB, "tenant-b-only-", "tenant-a-only-", f.orgA, secretB, secretA, recvB.deliveries())

	logA, err := store.ListDeliveries(ctx, f.orgA, endpointA.ID, 20)
	if err != nil {
		t.Fatal(err)
	}
	logB, err := store.ListDeliveries(ctx, f.orgB, endpointB.ID, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(logA) != perTenant || len(logB) != perTenant {
		t.Fatalf("delivery logs lenA=%d lenB=%d, want %d each", len(logA), len(logB), perTenant)
	}
	eventsA := map[int64]bool{}
	for _, r := range logA {
		eventsA[r.EventID] = true
	}
	for _, r := range logB {
		if eventsA[r.EventID] {
			t.Fatalf("event_id %d appeared in both tenant delivery logs", r.EventID)
		}
	}
}

// Covers P4-12 "Amplification through webhook-generated events":
//  1. Webhook lifecycle audit events (including disablement) never enqueue deliveries.
//  2. When a receiver generates a new subscribed business event on delivery,
//     per-endpoint rate limiting bounds deliveries per window and defers excess
//     rows without starving another endpoint or consuming retry attempts.
func TestWebhookAmplificationIsExcludedAndBounded(t *testing.T) {
	f := schemaSetup(t)
	ctx := context.Background()
	box, err := NewSecretBox(bytes.Repeat([]byte{35}, 32))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(f.db, box)
	if err != nil {
		t.Fatal(err)
	}
	writer := audit.NewWriter(f.db, nil, nil)
	writer.WebhookHook = store.EnqueueAuditEvent

	allEvents := []string{"user.created", "user.deactivated", "role.assigned", "role.revoked", "login.success", "login.failed"}
	ampURL := "https://" + receiverHost + "/amp"
	calmURL := "https://" + receiverHost + "/calm"
	ampEndpoint, _, err := store.CreateEndpoint(ctx, f.orgA, ampURL, allEvents)
	if err != nil {
		t.Fatal(err)
	}
	calmEndpoint, _, err := store.CreateEndpoint(ctx, f.orgA, calmURL, allEvents)
	if err != nil {
		t.Fatal(err)
	}

	// Emitting every webhook lifecycle audit event through the real hook must queue nothing.
	for _, lifecycle := range []audit.EventType{
		"webhook.endpoint.created",
		"webhook.endpoint.updated",
		"webhook.endpoint.deleted",
		"webhook.endpoint.disabled",
	} {
		writeAudit(t, f, writer, audit.Event{OrgID: f.orgA, Type: lifecycle})
	}
	if err := (AuditDisableNotifier{Writer: writer}).NotifyEndpointDisabled(ctx, f.orgA, ampEndpoint.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{ampEndpoint.ID, calmEndpoint.ID} {
		rows, err := store.ListDeliveries(ctx, f.orgA, id, 10)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 0 {
			t.Fatalf("lifecycle events queued %d deliveries for endpoint %s", len(rows), id)
		}
	}

	// Trigger one business event. The amplifying receiver reacts to every
	// delivery by writing another subscribed user.created event.
	writeAudit(t, f, writer, audit.Event{OrgID: f.orgA, Type: audit.EventUserCreated})

	var ampHits, calmHits int
	var mu sync.Mutex
	ampServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		ampHits++
		mu.Unlock()
		writeAudit(t, f, writer, audit.Event{OrgID: f.orgA, Type: audit.EventUserCreated})
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(ampServer.Close)
	calmServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		calmHits++
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(calmServer.Close)

	deliverTo := func(srv *httptest.Server, ctx context.Context, endpoint Endpoint, event Event, now time.Time) (int, error) {
		transport := srv.Client().Transport.(*http.Transport).Clone()
		transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
		}
		transport.TLSClientConfig.ServerName = receiverHost
		client := &http.Client{
			Transport:     transport,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}
		return deliverWithClient(ctx, client, endpoint, event, now)
	}
	dispatch := func(ctx context.Context, _ URLPolicy, endpoint Endpoint, event Event, now time.Time) (int, error) {
		if endpoint.URL == ampURL {
			return deliverTo(ampServer, ctx, endpoint, event, now)
		}
		return deliverTo(calmServer, ctx, endpoint, event, now)
	}

	const limit = 2
	const window = time.Minute
	worker := &Worker{Store: store, Deliver: dispatch, EndpointLimit: limit, RateWindow: window}
	now := time.Now().UTC().Truncate(time.Microsecond).Add(5 * time.Second)
	for pass := 0; pass < 5; pass++ {
		if _, err := worker.ProcessOrg(ctx, f.orgA, now); err != nil {
			t.Fatalf("pass %d: %v", pass, err)
		}
	}

	if ampHits != limit {
		t.Fatalf("amplifying receiver got %d deliveries in one window, want %d", ampHits, limit)
	}
	if calmHits != limit {
		t.Fatalf("calm receiver got %d deliveries in one window, want %d", calmHits, limit)
	}
	ampRows, err := store.ListDeliveries(ctx, f.orgA, ampEndpoint.ID, 20)
	if err != nil {
		t.Fatal(err)
	}
	var pendingDeferred int
	for _, row := range ampRows {
		if row.Status == "pending" {
			pendingDeferred++
			if row.AttemptCount != 0 {
				t.Fatalf("deferred row consumed attempt: %+v", row)
			}
			if row.NextAttemptAt.Before(now.Add(window)) {
				t.Fatalf("deferred row not pushed past rate window: next=%v want>=%v", row.NextAttemptAt, now.Add(window))
			}
		}
	}
	if pendingDeferred != 1 {
		t.Fatalf("expected 1 deferred pending delivery for amplifying endpoint, got %d (%+v)", pendingDeferred, ampRows)
	}
}
