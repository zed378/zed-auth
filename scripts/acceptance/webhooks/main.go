// Command webhooks checks the webhook surface against a running deployment and
// prints the evidence (P4-12).
//
// It answers what the integration tests cannot, because they replace the
// network: an organization registers an endpoint at a real public HTTPS
// receiver, an ordinary action fires an event, and the delivery log says the
// receiver accepted it — through the DNS-pinning transport the service ships.
//
// Around that positive it checks the refusals:
//
//	A destination that is not allow-listed, not HTTPS on 443, or a private,
//	loopback or link-local address is refused at registration.
//	The signing secret is returned once and never read back.
//	Another organization's administrator cannot read, change, delete or see
//	the delivery log of the endpoint.
//	(Optional) A receiver that keeps failing is retried a bounded number of
//	times and the endpoint is disabled.
//
// Like the other acceptance programs it runs ON the staging VM against the
// service's own port while looking like the tunnel. `scripts/acceptance-webhooks.sh`
// seeds the organizations and removes them afterwards. The receiver is not
// started here: the VM has no public address, and a private one is exactly
// what the service must refuse.
//
// Standard library only, for the reason `demo/` and the load test give.
package main

import (
	crand "crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

// --- transport ---------------------------------------------------------------

type client struct {
	base, host string
	http       *http.Client
	cookie     map[string]string
}

func newClient(base, host string) *client {
	return &client{
		base: base, host: host,
		http: &http.Client{
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			Timeout:       20 * time.Second,
		},
		cookie: map[string]string{},
	}
}

type result struct {
	status   int
	body     string
	location string
}

func (c *client) send(method, path, contentType string, body io.Reader, bearer string) result {
	req, err := http.NewRequest(method, c.base+path, body)
	if err != nil {
		die("building a request: %v", err)
	}
	req.Host = c.host
	req.Header.Set("X-Forwarded-Proto", "https")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	parts := make([]string, 0, len(c.cookie))
	for k, v := range c.cookie {
		parts = append(parts, k+"="+v)
	}
	sort.Strings(parts)
	if len(parts) > 0 {
		req.Header.Set("Cookie", strings.Join(parts, "; "))
	}
	resp, err := c.http.Do(req)
	if err != nil {
		die("%s %s: %v", method, path, err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	for _, sc := range resp.Header.Values("Set-Cookie") {
		head := strings.SplitN(sc, ";", 2)[0]
		if k, v, ok := strings.Cut(head, "="); ok {
			if v == "" || strings.Contains(strings.ToLower(sc), "max-age=0") {
				delete(c.cookie, k)
			} else {
				c.cookie[k] = v
			}
		}
	}
	return result{status: resp.StatusCode, body: string(raw), location: resp.Header.Get("Location")}
}

func (c *client) form(path string, v url.Values) result {
	return c.send("POST", path, "application/x-www-form-urlencoded", strings.NewReader(v.Encode()), "")
}

func (c *client) get(path, bearer string) result { return c.send("GET", path, "", nil, bearer) }

func (c *client) json(method, path, body, bearer string) result {
	return c.send(method, path, "application/json", strings.NewReader(body), bearer)
}

// --- output ------------------------------------------------------------------

var passed, failed int

func section(s string) { fmt.Printf("\n\033[1;36m%s\033[0m\n", s) }
func pass(format string, a ...any) {
	passed++
	fmt.Printf("  \033[32m✓\033[0m %s\n", fmt.Sprintf(format, a...))
}
func fail(format string, a ...any) {
	failed++
	fmt.Printf("  \033[31m✗\033[0m %s\n", fmt.Sprintf(format, a...))
}
func note(format string, a ...any) { fmt.Printf("      \033[2m%s\033[0m\n", fmt.Sprintf(format, a...)) }
func die(format string, a ...any) {
	fmt.Printf("\n\033[31m✗ %s\033[0m\n", fmt.Sprintf(format, a...))
	os.Exit(2)
}

// --- sign-in -----------------------------------------------------------------

var (
	reCSRF    = regexp.MustCompile(`name="csrf_token" value="([^"]*)"`)
	reRequest = regexp.MustCompile(`name="request" value="([^"]*)"`)
)

type account struct {
	clientID, email, password string
}

type tokens struct {
	Access string `json:"access_token"`
	Error  string `json:"error"`
}

func pkce() (string, string) {
	b := make([]byte, 32)
	_, _ = crand.Read(b)
	verifier := base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(verifier))
	return verifier, base64.RawURLEncoding.EncodeToString(sum[:])
}

// signIn runs the hosted flow end to end and returns an access token. The
// console does exactly this; using the same path means a token that works here
// is a token the console would have.
func signIn(base, host string, a account) string {
	c := newClient(base, host)
	verifier, challenge := pkce()
	redirect := "http://localhost:9998/callback"

	q := url.Values{
		"response_type": {"code"}, "client_id": {a.clientID}, "redirect_uri": {redirect},
		"scope": {"openid"}, "state": {"s"}, "nonce": {"n"},
		"code_challenge": {challenge}, "code_challenge_method": {"S256"},
	}
	r := c.get("/oauth/authorize?"+q.Encode(), "")
	if r.status != http.StatusFound || !strings.Contains(r.location, "/login?request=") {
		die("authorize did not offer the login page for %s: %d %s", a.email, r.status, r.location)
	}
	page := c.get(strings.TrimPrefix(r.location, "https://"+host), "")
	csrf, req := reCSRF.FindStringSubmatch(page.body), reRequest.FindStringSubmatch(page.body)
	if csrf == nil || req == nil {
		die("the login page has no csrf_token or request field")
	}
	posted := c.form("/login", url.Values{
		"csrf_token": {csrf[1]}, "request": {req[1]}, "email": {a.email}, "password": {a.password},
	})
	u, err := url.Parse(posted.location)
	if err != nil || u.Query().Get("code") == "" {
		die("%s could not sign in: %d %s", a.email, posted.status, posted.body)
	}
	exchanged := c.form("/oauth/token", url.Values{
		"grant_type": {"authorization_code"}, "code": {u.Query().Get("code")},
		"client_id": {a.clientID}, "redirect_uri": {redirect}, "code_verifier": {verifier},
	})
	var t tokens
	_ = json.Unmarshal([]byte(exchanged.body), &t)
	if t.Access == "" {
		die("the code exchange failed for %s: %s", a.email, t.Error)
	}
	return t.Access
}

// --- the shapes this reads ----------------------------------------------------

type endpoint struct {
	ID     string  `json:"id"`
	URL    string  `json:"url"`
	Status string  `json:"status"`
	Secret *string `json:"secret"`
}

type delivery struct {
	Status             string `json:"status"`
	AttemptCount       int    `json:"attempt_count"`
	LastResponseStatus *int   `json:"last_response_status"`
}

func decode[T any](r result, what string) T {
	var out T
	if err := json.Unmarshal([]byte(r.body), &out); err != nil {
		die("decoding %s: %v — %s", what, err, r.body)
	}
	return out
}

func createEndpoint(c *client, token, org, target string) result {
	body, _ := json.Marshal(map[string]any{"url": target, "event_types": []string{"user.created"}})
	return c.json("POST", "/v1/organizations/"+org+"/webhooks", string(body), token)
}

func invite(c *client, token, org, email string) (result, time.Duration) {
	body, _ := json.Marshal(map[string]any{"email": email, "send_invite_email": false})
	start := time.Now()
	r := c.json("POST", "/v1/organizations/"+org+"/users", string(body), token)
	return r, time.Since(start)
}

// waitFor polls an endpoint's delivery log until done reports true or the
// deadline passes, and returns the last delivery seen.
func waitFor(c *client, token, org, id string, deadline time.Duration, done func(delivery) bool) (delivery, bool) {
	var last delivery
	stop := time.Now().Add(deadline)
	for time.Now().Before(stop) {
		r := c.get("/v1/organizations/"+org+"/webhooks/"+id+"/deliveries", token)
		if r.status != http.StatusOK {
			die("reading the delivery log: %d %s", r.status, r.body)
		}
		list := decode[struct {
			Deliveries []delivery `json:"deliveries"`
		}](r, "the delivery log")
		if len(list.Deliveries) > 0 {
			last = list.Deliveries[0]
			if done(last) {
				return last, true
			}
		}
		time.Sleep(3 * time.Second)
	}
	return last, false
}

func statusOf(d delivery) string {
	if d.LastResponseStatus == nil {
		return "no response"
	}
	return fmt.Sprintf("HTTP %d", *d.LastResponseStatus)
}

// --- the checks ---------------------------------------------------------------

func main() {
	base := getenv("ACCEPT_BASE", "http://127.0.0.1:10800")
	host := getenv("ACCEPT_HOST", "auth.zedth.my.id")
	prefix := must("HOOK_PREFIX")
	org := must("HOOK_ORG")
	bystanderOrg := must("HOOK_BYSTANDER_ORG")
	receiverURL := must("HOOK_RECEIVER_URL")
	failingURL := os.Getenv("HOOK_FAILING_URL")

	owner := account{clientID: must("HOOK_CLIENT"), email: must("HOOK_EMAIL"), password: must("HOOK_PASSWORD")}
	bystander := account{clientID: must("HOOK_BYSTANDER_CLIENT"), email: must("HOOK_BYSTANDER_EMAIL"), password: must("HOOK_PASSWORD")}

	receiver, err := url.Parse(receiverURL)
	if err != nil || receiver.Scheme != "https" || receiver.Hostname() == "" {
		die("HOOK_RECEIVER_URL must be an https URL: %q", receiverURL)
	}

	fmt.Printf("\033[1mWebhook acceptance\033[0m — %s (via %s), receiver %s\n", host, base, receiver.Hostname())

	c := newClient(base, host)
	token := signIn(base, host, owner)
	bystanderToken := signIn(base, host, bystander)

	// --- 1. registration -----------------------------------------------------
	section("1. Registration accepts the allow-listed receiver and refuses unsafe destinations")

	created := createEndpoint(c, token, org, receiverURL)
	if created.status != http.StatusCreated {
		die("registering the allow-listed receiver answered %d: %s", created.status, created.body)
	}
	ep := decode[endpoint](created, "the created endpoint")
	if ep.Secret == nil {
		fail("the created endpoint carries no signing secret")
	} else if key, err := base64.StdEncoding.DecodeString(*ep.Secret); err != nil || len(key) < 32 {
		fail("the signing secret is not at least 32 base64 bytes")
	} else {
		pass("the receiver is registered and its secret is returned once (%d bytes)", len(key))
	}
	readBack := c.get("/v1/organizations/"+org+"/webhooks/"+ep.ID, token)
	if readBack.status == http.StatusOK && !strings.Contains(readBack.body, `"secret"`) {
		pass("reading the endpoint back does not return the secret")
	} else {
		fail("reading the endpoint back answered %d: %s", readBack.status, readBack.body)
	}

	sameHost := receiver.Hostname()
	refused := []struct{ why, target string }{
		{"a host that is not allow-listed", "https://not-allow-listed.example.com/hooks"},
		{"plain HTTP to the allow-listed host", "http://" + sameHost + "/hooks"},
		{"the allow-listed host on another port", "https://" + sameHost + ":8443/hooks"},
		{"user information in the URL", "https://user:pass@" + sameHost + "/hooks"},
		{"loopback", "https://127.0.0.1/hooks"},
		{"IPv6 loopback", "https://[::1]/hooks"},
		{"a private address", "https://10.0.0.1/hooks"},
		{"the cloud metadata address", "https://169.254.169.254/latest/meta-data"},
	}
	for _, r := range refused {
		got := createEndpoint(c, token, org, r.target)
		if got.status >= 400 && got.status < 500 && got.status != http.StatusNotFound {
			pass("%s is refused (%d)", r.why, got.status)
		} else {
			fail("%s answered %d: %s", r.why, got.status, got.body)
		}
	}

	// --- 2. tenant isolation -------------------------------------------------
	section("2. Another organization's administrator cannot reach the endpoint")

	path := "/v1/organizations/" + org + "/webhooks/" + ep.ID
	for _, probe := range []struct {
		what string
		r    result
	}{
		{"read it", c.get(path, bystanderToken)},
		{"read its delivery log", c.get(path+"/deliveries", bystanderToken)},
		{"change it", c.json("PATCH", path, `{"url":"https://`+sameHost+`/stolen"}`, bystanderToken)},
		{"delete it", c.send("DELETE", path, "", nil, bystanderToken)},
		{"list the organization's endpoints", c.get("/v1/organizations/"+org+"/webhooks", bystanderToken)},
	} {
		if probe.r.status == http.StatusNotFound {
			pass("trying to %s answers 404", probe.what)
		} else {
			fail("trying to %s answered %d: %s", probe.what, probe.r.status, probe.r.body)
		}
	}
	after := decode[endpoint](c.get(path, token), "the endpoint")
	if after.URL == receiverURL && after.Status == "active" {
		pass("the endpoint is unchanged and active afterwards")
	} else {
		fail("the endpoint changed: %+v", after)
	}
	bystanderOwn := c.get("/v1/organizations/"+bystanderOrg+"/webhooks", bystanderToken)
	if bystanderOwn.status == http.StatusOK && !strings.Contains(bystanderOwn.body, ep.ID) {
		pass("the bystander's own list answers 200 without it")
	} else {
		fail("the bystander's own list answered %d: %s", bystanderOwn.status, bystanderOwn.body)
	}

	// --- 3. delivery ---------------------------------------------------------
	section("3. An ordinary action is delivered to the receiver")

	r, took := invite(c, token, org, prefix+"-invitee@example.test")
	if r.status != http.StatusCreated {
		die("inviting a user answered %d: %s", r.status, r.body)
	}
	note("the invitation answered in %s; delivery happens afterwards, from the queue", took.Round(time.Millisecond))
	d, ok := waitFor(c, token, org, ep.ID, 90*time.Second, func(d delivery) bool { return d.Status != "pending" })
	switch {
	case !ok:
		fail("no delivery left pending within 90s (last: %+v)", d)
	case d.Status == "delivered" && d.LastResponseStatus != nil && *d.LastResponseStatus/100 == 2:
		pass("user.created was delivered: %s after %d attempt(s)", statusOf(d), d.AttemptCount)
		note("check the receiver: the X-Zed-Webhook-Signature must verify with the secret above")
	default:
		fail("the delivery ended %s with %s after %d attempt(s)", d.Status, statusOf(d), d.AttemptCount)
	}

	// --- 4. bounded retries (optional) ---------------------------------------
	if failingURL == "" {
		section("4. Bounded retries — skipped, HOOK_FAILING_URL is not set")
	} else {
		section("4. A failing receiver is retried a bounded number of times, then disabled")
		f := createEndpoint(c, token, org, failingURL)
		if f.status != http.StatusCreated {
			die("registering the failing receiver answered %d: %s", f.status, f.body)
		}
		failing := decode[endpoint](f, "the failing endpoint")
		if r, _ := invite(c, token, org, prefix+"-invitee2@example.test"); r.status != http.StatusCreated {
			die("inviting a second user answered %d: %s", r.status, r.body)
		}
		// Eight attempts with 1s…64s between them, plus polling: about three minutes.
		d, ok := waitFor(c, token, org, failing.ID, 8*time.Minute, func(d delivery) bool { return d.Status != "pending" })
		switch {
		case !ok:
			fail("the failing delivery was still pending after 8 minutes: %+v", d)
		case d.Status == "failed" && d.AttemptCount == 8:
			pass("the delivery stopped after %d attempts (%s)", d.AttemptCount, statusOf(d))
		default:
			fail("the failing delivery ended %s after %d attempts (%s)", d.Status, d.AttemptCount, statusOf(d))
		}
		disabled := decode[endpoint](c.get("/v1/organizations/"+org+"/webhooks/"+failing.ID, token), "the failing endpoint")
		if disabled.Status == "disabled" {
			pass("the failing endpoint is disabled")
			note("its administrators are mailed once (ADR-031); check the staging mailbox")
		} else {
			fail("the failing endpoint reads %q, want disabled", disabled.Status)
		}
	}

	// --- 5. removal ----------------------------------------------------------
	section("5. The owner can delete the endpoint")
	if del := c.send("DELETE", path, "", nil, token); del.status == http.StatusNoContent {
		pass("deleting it answers 204")
	} else {
		fail("deleting it answered %d: %s", del.status, del.body)
	}
	if gone := c.get(path, token); gone.status == http.StatusNotFound {
		pass("it is gone afterwards")
	} else {
		fail("reading it after deletion answered %d", gone.status)
	}

	// --- verdict -------------------------------------------------------------
	fmt.Printf("\n\033[1m%d passed, %d failed\033[0m\n", passed, failed)
	if failed > 0 {
		os.Exit(1)
	}
}

func must(k string) string {
	v := os.Getenv(k)
	if v == "" {
		die("%s is required", k)
	}
	return v
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
