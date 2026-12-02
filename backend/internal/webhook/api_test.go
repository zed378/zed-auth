package webhook

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/zed378/zed-auth/backend/internal/api"
	"github.com/zed378/zed-auth/backend/internal/audit"
	"github.com/zed378/zed-auth/backend/internal/management"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testOrg = "11111111-1111-1111-1111-111111111111"
const otherOrg = "22222222-2222-2222-2222-222222222222"
const testEndpoint = "33333333-3333-3333-3333-333333333333"
const destination = "https://receiver.example.test/private?credential=hidden"

type endpointMemory struct {
	record    EndpointRecord
	writes    int
	listRows  []EndpointRecord
	listSize  int
	listCalls int
}

func (s *endpointMemory) CreateEndpoint(_ context.Context, org, url string, types []string) (EndpointRecord, []byte, error) {
	s.writes++
	s.record = EndpointRecord{ID: testEndpoint, OrgID: org, URL: url, EventTypes: types, Status: "active", CreatedAt: time.Unix(1, 0).UTC()}
	return s.record, bytes.Repeat([]byte{42}, 32), nil
}
func (s *endpointMemory) GetEndpoint(_ context.Context, org, id string) (EndpointRecord, error) {
	if s.record.ID != id || s.record.OrgID != org {
		return EndpointRecord{}, pgx.ErrNoRows
	}
	return s.record, nil
}
func (s *endpointMemory) ListEndpoints(_ context.Context, org string) ([]EndpointRecord, error) {
	if s.record.OrgID != org {
		return []EndpointRecord{}, nil
	}
	return []EndpointRecord{s.record}, nil
}
func (s *endpointMemory) ListEndpointsPage(ctx context.Context, org string, cursor management.Cursor, size int) ([]EndpointRecord, error) {
	s.listCalls++
	s.listSize = size
	if s.listRows != nil {
		return s.listRows, nil
	}
	return s.ListEndpoints(ctx, org)
}

func (s *endpointMemory) UpdateEndpoint(_ context.Context, org, id, url string, types []string, status string) error {
	s.writes++
	s.record.URL = url
	s.record.EventTypes = types
	s.record.Status = status
	return nil
}
func (s *endpointMemory) DeleteEndpoint(_ context.Context, org, id string) error {
	s.writes++
	s.record = EndpointRecord{}
	return nil
}
func (s *endpointMemory) ListDeliveries(_ context.Context, org, id string, limit int) ([]DeliveryRecord, error) {
	return []DeliveryRecord{{ID: 7, EndpointID: id, EventID: 9, Status: "delivered", AttemptCount: 1, CreatedAt: time.Unix(1, 0).UTC()}}, nil
}
func (s *endpointMemory) WithEndpointTransaction(ctx context.Context, org string, fn func(EndpointStore, *postgres.Tx) error) error {
	before := *s
	if err := fn(s, nil); err != nil {
		*s = before
		return err
	}
	return nil
}

type endpointAudit struct {
	events []audit.Event
	fail   bool
}

func (a *endpointAudit) Write(_ context.Context, _ *postgres.Tx, e audit.Event) error {
	if a.fail {
		return errors.New("audit unavailable")
	}
	a.events = append(a.events, e)
	return nil
}

type endpointVerifier struct{}

func (endpointVerifier) Verify(string, string) ([]byte, error) {
	return json.Marshal(map[string]any{"iss": "issuer", "aud": "issuer", "sub": "user", "org_id": testOrg, "exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(), "client_id": "client"})
}

type endpointGrants struct{ role management.Role }

func (g endpointGrants) GrantsFor(context.Context, *postgres.DB, string) ([]management.Grant, error) {
	return []management.Grant{{Role: g.role, ScopeID: testOrg}}, nil
}

type endpointResolver struct{}

func (endpointResolver) LookupIPAddr(_ context.Context, host string) ([]net.IPAddr, error) {
	ip := "8.8.8.8"
	if host == "loop.example.test" {
		ip = "127.0.0.1"
	}
	if host == "private.example.test" {
		ip = "10.0.0.1"
	}
	return []net.IPAddr{{IP: net.ParseIP(ip)}}, nil
}

type endpointServer struct {
	api.StrictServerInterface
	*Handler
}

func endpointFixture(role management.Role) (*Handler, *endpointMemory, *endpointAudit, http.Handler) {
	s := &endpointMemory{record: EndpointRecord{ID: testEndpoint, OrgID: testOrg, URL: destination, EventTypes: []string{"user.created"}, Status: "active", CreatedAt: time.Unix(1, 0).UTC()}}
	a := &endpointAudit{}
	h := &Handler{Store: s, Audit: a, Policy: URLPolicy{AllowedHosts: []string{"receiver.example.test", "loop.example.test", "private.example.test", "127.0.0.1", "10.0.0.1"}, Resolver: endpointResolver{}}}
	auth := &management.Middleware{Issuer: "issuer", Verifier: endpointVerifier{}, Grants: endpointGrants{role}}
	strict := api.NewStrictHandlerWithOptions(endpointServer{Handler: h}, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			management.WriteError(w, management.Fault{Class: management.Invalid, Message: "Invalid body."})
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) { management.WriteError(w, err) },
	})
	router := api.HandlerWithOptions(strict, api.ChiServerOptions{Middlewares: []api.MiddlewareFunc{auth.Guard}})
	return h, s, a, router
}
func endpointRequest(router http.Handler, method, org, suffix, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "/v1/organizations/"+org+"/webhooks"+suffix, strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer test")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	return w
}

// Removing either configuration gate allows a request to mutate storage.
func TestEndpointAPIFailsClosed(t *testing.T) {
	for _, mode := range []string{"nil-store", "typed-nil-store", "empty-hosts", "nil-audit"} {
		for _, method := range []string{"POST", "PATCH"} {
			t.Run(mode+method, func(t *testing.T) {
				h, s, _, router := endpointFixture(management.OrgAdmin)
				switch mode {
				case "nil-store":
					h.Store = nil
				case "typed-nil-store":
					h.Store = (*Store)(nil)
				case "empty-hosts":
					h.Policy.AllowedHosts = nil
				case "nil-audit":
					h.Audit = nil
				}
				suffix := ""
				if method == "PATCH" {
					suffix = "/" + testEndpoint
				}
				w := endpointRequest(router, method, testOrg, suffix, `{"url":"https://receiver.example.test/hook","event_types":["user.created"]}`)
				if w.Code != 503 || s.writes != 0 {
					t.Fatalf("status=%d writes=%d body=%s", w.Code, s.writes, w.Body)
				}
			})
		}
	}
}

// Skipping URL validation on either write permits these unsafe destinations.
func TestEndpointAPISSRF(t *testing.T) {
	for _, url := range []string{"http://receiver.example.test/hook", "https://127.0.0.1/hook", "https://10.0.0.1/hook", "https://loop.example.test/hook", "https://private.example.test/hook", "https://unlisted.example.test/hook"} {
		for _, method := range []string{"POST", "PATCH"} {
			t.Run(method+url, func(t *testing.T) {
				_, s, a, router := endpointFixture(management.OrgAdmin)
				suffix := ""
				if method == "PATCH" {
					suffix = "/" + testEndpoint
				}
				body, _ := json.Marshal(map[string]any{"url": url, "event_types": []string{"user.created"}})
				w := endpointRequest(router, method, testOrg, suffix, string(body))
				if w.Code != 400 || s.writes != 0 || len(a.events) != 0 {
					t.Fatalf("status=%d writes=%d audits=%d", w.Code, s.writes, len(a.events))
				}
			})
		}
	}
}

// Reintroducing a secret into read/update schemas or audit payloads fails here.
func TestEndpointAPISecretAndLifecycle(t *testing.T) {
	_, s, a, router := endpointFixture(management.OrgAdmin)
	w := endpointRequest(router, "POST", testOrg, "", `{"url":"`+destination+`","event_types":["user.created"]}`)
	if w.Code != 201 {
		t.Fatalf("create=%d %s", w.Code, w.Body)
	}
	var created map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	encoded, ok := created["secret"].(string)
	if !ok {
		t.Fatal("creation secret missing")
	}
	secret, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || !bytes.Equal(secret, bytes.Repeat([]byte{42}, 32)) {
		t.Fatal("incorrect signing key")
	}
	for _, suffix := range []string{"", "/" + testEndpoint, "/" + testEndpoint + "/deliveries"} {
		w = endpointRequest(router, "GET", testOrg, suffix, "")
		if w.Code != 200 || strings.Contains(w.Body.String(), `"secret"`) || strings.Contains(w.Body.String(), encoded) {
			t.Fatalf("read=%d %s", w.Code, w.Body)
		}
		if strings.HasSuffix(suffix, "deliveries") && !strings.Contains(w.Body.String(), `"event_id":9`) {
			t.Fatalf("delivery not rendered: %s", w.Body)
		}
	}
	w = endpointRequest(router, "PATCH", testOrg, "/"+testEndpoint, `{"status":"disabled","event_types":["login.failed"]}`)
	if w.Code != 200 || s.record.Status != "disabled" || s.record.EventTypes[0] != "login.failed" || strings.Contains(w.Body.String(), `"secret"`) {
		t.Fatalf("update=%d %s", w.Code, w.Body)
	}
	w = endpointRequest(router, "DELETE", testOrg, "/"+testEndpoint, "")
	if w.Code != 204 || s.record.ID != "" {
		t.Fatalf("delete=%d", w.Code)
	}
	if len(a.events) != 3 {
		t.Fatalf("audits=%d", len(a.events))
	}
	for i, kind := range []audit.EventType{"webhook.endpoint.created", "webhook.endpoint.updated", "webhook.endpoint.deleted"} {
		e := a.events[i]
		raw, _ := json.Marshal(e)
		if e.Type != kind || e.OrgID != testOrg || e.ActorUserID != "user" || strings.Contains(string(raw), "https://") || strings.Contains(string(raw), "hidden") || strings.Contains(string(raw), encoded) {
			t.Fatalf("incorrect/unsafe audit: %s", raw)
		}
	}
}

// Missing authorization or scoping storage to the caller instead of the path fails.
func TestEndpointAPIAuthorizationAndTenantIsolation(t *testing.T) {
	for _, role := range []management.Role{management.Member, management.ProjectOwner, management.OrgAdmin, management.OrgOwner, management.InstanceOwner} {
		for _, org := range []string{testOrg, otherOrg} {
			for _, op := range []struct{ method, suffix, body string }{
				{"GET", "", ""}, {"POST", "", `{"url":"https://receiver.example.test/hook","event_types":["user.created"]}`}, {"GET", "/" + testEndpoint, ""}, {"PATCH", "/" + testEndpoint, `{"status":"disabled"}`}, {"DELETE", "/" + testEndpoint, ""}, {"GET", "/" + testEndpoint + "/deliveries", ""},
			} {
				_, s, _, router := endpointFixture(role)
				w := endpointRequest(router, op.method, org, op.suffix, op.body)
				denied := role == management.Member || role == management.ProjectOwner || (org != testOrg && role != management.InstanceOwner)
				if denied && w.Code != 403 && w.Code != 404 {
					t.Fatalf("role=%s org=%s %s=%d", role, org, op.method, w.Code)
				}
				if denied && s.writes != 0 {
					t.Fatal("unauthorized write")
				}
				if !denied && org == testOrg && w.Code >= 400 {
					t.Fatalf("administrator refused: %s %s=%d %s", role, op.method, w.Code, w.Body)
				}
				if !denied && org != testOrg && op.suffix != "" && w.Code != 404 {
					t.Fatalf("foreign endpoint exposed: %s=%d", op.method, w.Code)
				}
			}
		}
	}
}

// Missing input checks or ignoring audit failure permits an unwanted mutation.
func TestEndpointAPIValidationAndAuditRollback(t *testing.T) {
	for _, body := range []string{`{"event_types":[]}`, `{"event_types":["unknown"]}`, `{"event_types":["user.created","user.created"]}`, `{"status":"broken"}`} {
		_, s, _, router := endpointFixture(management.OrgAdmin)
		w := endpointRequest(router, "PATCH", testOrg, "/"+testEndpoint, body)
		if w.Code != 400 || s.writes != 0 {
			t.Fatalf("%s: status=%d writes=%d", body, w.Code, s.writes)
		}
	}
	for _, method := range []string{"POST", "PATCH", "DELETE"} {
		_, s, a, router := endpointFixture(management.OrgAdmin)
		a.fail = true
		suffix := "/" + testEndpoint
		body := `{"status":"disabled"}`
		if method == "POST" {
			suffix = ""
			body = `{"url":"https://receiver.example.test/hook","event_types":["user.created"]}`
		}
		w := endpointRequest(router, method, testOrg, suffix, body)
		if w.Code < 500 || s.writes != 0 || s.record.Status != "active" {
			t.Fatalf("audit rollback %s: status=%d writes=%d", method, w.Code, s.writes)
		}
	}
}

func (s endpointServer) ListWebhookEndpoints(ctx context.Context, r api.ListWebhookEndpointsRequestObject) (api.ListWebhookEndpointsResponseObject, error) {
	return s.Handler.ListWebhookEndpoints(ctx, r)
}

func (s endpointServer) CreateWebhookEndpoint(ctx context.Context, r api.CreateWebhookEndpointRequestObject) (api.CreateWebhookEndpointResponseObject, error) {
	return s.Handler.CreateWebhookEndpoint(ctx, r)
}

func (s endpointServer) GetWebhookEndpoint(ctx context.Context, r api.GetWebhookEndpointRequestObject) (api.GetWebhookEndpointResponseObject, error) {
	return s.Handler.GetWebhookEndpoint(ctx, r)
}

func (s endpointServer) UpdateWebhookEndpoint(ctx context.Context, r api.UpdateWebhookEndpointRequestObject) (api.UpdateWebhookEndpointResponseObject, error) {
	return s.Handler.UpdateWebhookEndpoint(ctx, r)
}

func (s endpointServer) DeleteWebhookEndpoint(ctx context.Context, r api.DeleteWebhookEndpointRequestObject) (api.DeleteWebhookEndpointResponseObject, error) {
	return s.Handler.DeleteWebhookEndpoint(ctx, r)
}

func (s endpointServer) ListWebhookDeliveries(ctx context.Context, r api.ListWebhookDeliveriesRequestObject) (api.ListWebhookDeliveriesResponseObject, error) {
	return s.Handler.ListWebhookDeliveries(ctx, r)
}

// Ignoring malformed cursors would restart the collection instead of rejecting the request.
func TestEndpointListRejectsInvalidPageToken(t *testing.T) {
	for _, token := range []string{"not-base64!", "eyJrIjoibmFtZSJ9", "eyJhIjoiMjAyNi0wMS0wMVQwMDowMDowMFoiLCJpIjoibm90LXV1aWQifQ"} {
		_, store, _, router := endpointFixture(management.OrgAdmin)
		w := endpointRequest(router, "GET", testOrg, "?page_token="+token, "")
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "VALIDATION_ERROR") {
			t.Fatalf("token %q: status=%d body=%s", token, w.Code, w.Body)
		}
		if store.listCalls != 0 {
			t.Fatal("invalid cursor reached storage")
		}
	}
}

// Removing clamping or the lookahead trim returns too many endpoints or loses the next token.
func TestEndpointListClampsPageSize(t *testing.T) {
	for _, tc := range []struct {
		query string
		want  int
	}{
		{"", management.DefaultPageSize},
		{"?page_size=1000", management.MaxPageSize},
		{"?page_size=0", management.DefaultPageSize},
		{"?page_size=-1", management.DefaultPageSize},
		{"?page_size=2", 2},
	} {
		t.Run(tc.query, func(t *testing.T) {
			_, store, _, router := endpointFixture(management.OrgAdmin)
			for i := 0; i <= tc.want; i++ {
				row := store.record
				row.CreatedAt = row.CreatedAt.Add(time.Duration(i) * time.Second)
				store.listRows = append(store.listRows, row)
			}
			w := endpointRequest(router, "GET", testOrg, tc.query, "")
			var got struct {
				Endpoints []api.WebhookEndpoint
				PageInfo  *struct {
					NextPageToken *string `json:"next_page_token"`
				} `json:"page_info"`
			}
			if w.Code != http.StatusOK {
				t.Fatalf("status=%d body=%s", w.Code, w.Body)
			}
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if store.listSize != tc.want || len(got.Endpoints) != tc.want {
				t.Fatalf("store size=%d endpoints=%d want=%d", store.listSize, len(got.Endpoints), tc.want)
			}
			if got.PageInfo == nil || got.PageInfo.NextPageToken == nil {
				t.Fatal("missing continuation token")
			}
			cursor, err := management.DecodeCursor(*got.PageInfo.NextPageToken)
			last := store.listRows[tc.want-1]
			if err != nil || cursor.ID != last.ID || !cursor.After.Equal(last.CreatedAt) {
				t.Fatalf("cursor=%+v err=%v want last returned row=%+v", cursor, err, last)
			}
		})
	}
}
