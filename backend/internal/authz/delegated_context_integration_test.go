//go:build integration

// The permission check sequence of docs/PLAN/08 Part C, for a delegated role
// (P4-04). Existing tests assert the result of the whole sequence; these break
// one step at a time and assert WHERE the request stopped.
package authz

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lib/pq"

	"github.com/zed378/zed-auth/backend/internal/oauth/token"
	"github.com/zed378/zed-auth/backend/internal/signing"
)

// decisions records what reached the decision layer. A request refused before
// it (step 1) leaves no trace here; one that was decided leaves exactly one.
type decisions struct {
	mu      sync.Mutex
	allowed int
	denied  int
	failed  int
}

func (d *decisions) AuthorizationDecided(allowed bool, _ time.Duration) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if allowed {
		d.allowed++
	} else {
		d.denied++
	}
}

func (d *decisions) AuthorizationFailed(time.Duration) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.failed++
}

func (d *decisions) counts() (allowed, denied, failed int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.allowed, d.denied, d.failed
}

// mint signs an access token for a client and organization, issued at issuedAt.
func (f *fixture) mint(t *testing.T, clientID, orgID, userID string, issuedAt time.Time, extra map[string]any) string {
	t.Helper()
	claims, err := token.AccessTokenClaims(token.Subject{
		Issuer: issuer, Audience: issuer, ClientID: clientID,
		OrgID: orgID, UserID: userID, Scope: []string{"openid"},
	}, issuedAt)
	if err != nil {
		t.Fatalf("claims: %v", err)
	}
	for key, value := range extra {
		claims[key] = value
	}
	payload, err := claims.Encode()
	if err != nil {
		t.Fatalf("encoding: %v", err)
	}
	signed, err := f.signer.SignWithType(payload, signing.TypeAccessToken)
	if err != nil {
		t.Fatalf("signing: %v", err)
	}
	return signed
}

// partnerOrg is organization B as a second tenant: an application of its own in
// a project of its own, whose role of the SAME KEY also carries the permission,
// so that a check matching on the key alone would allow.
func (f *fixture) partnerContext(t *testing.T, roleKey string) (clientID, callerUser string) {
	t.Helper()
	f.factory.Exec(`INSERT INTO roles (org_id, project_id, key, display_name, permission_keys)
		VALUES ($1, $2, $3, $3, $4)`,
		f.orgB, f.projectB, roleKey, pq.Array([]string{"purchase_request:approve"}))
	f.factory.QueryRow(&clientID,
		`INSERT INTO applications (project_id, org_id, name, type)
		 VALUES ($1, $2, 'partner-checker', 'web') RETURNING id`, f.projectB, f.orgB)
	return clientID, f.factory.User(f.orgB)
}

func (f *fixture) checkWith(t *testing.T, tok, subject, action, resourceType string) (int, bool) {
	t.Helper()
	rec := f.request(t, "POST", "/v1/authz/check",
		`{"subject":{"user_id":"`+subject+`"},"action":"`+action+`","resource":{"type":"`+resourceType+`"}}`, tok)
	return rec.Code, strings.Contains(rec.Body.String(), `"allowed":true`)
}

func TestTheDelegatedCheckStopsAtTheStepThatFails(t *testing.T) {
	f := setupCached(t)
	seen := &decisions{}
	f.authz.Observer = seen
	grantID, partner := f.delegate(t, "approver", []string{"approver"}, []string{"approver"})
	caller := f.factory.User(f.orgA)
	now := time.Now()
	valid := f.mint(t, f.clientID, f.orgA, caller, now, nil)

	// The positive control: every step holds.
	if code, allowed := f.checkWith(t, valid, partner, "approve", "purchase_request"); code != 200 || !allowed {
		t.Fatalf("control: %d allowed=%v — nothing below proves anything", code, allowed)
	}
	if a, d, e := seen.counts(); a != 1 || d != 0 || e != 0 {
		t.Fatalf("control reached the decision layer %d/%d/%d times (allowed/denied/failed), want 1/0/0", a, d, e)
	}

	// Step 1: signature and expiry. Refused before any decision is made, even
	// though the grant would allow it.
	parts := strings.Split(valid, ".")
	flipped := []byte(parts[2])
	if flipped[0] == 'A' {
		flipped[0] = 'B'
	} else {
		flipped[0] = 'A'
	}
	badSignature := strings.Join([]string{parts[0], parts[1], string(flipped)}, ".")
	expired := f.mint(t, f.clientID, f.orgA, caller, now.Add(-48*time.Hour), nil)
	for name, tok := range map[string]string{"edited signature": badSignature, "expired": expired} {
		if code, allowed := f.checkWith(t, tok, partner, "approve", "purchase_request"); code != 401 || allowed {
			t.Errorf("step 1, %s: got %d allowed=%v, want 401", name, code, allowed)
		}
	}
	if a, d, e := seen.counts(); a != 1 || d != 0 || e != 0 {
		t.Errorf("a step-1 failure reached the decision layer: %d/%d/%d, want 1/0/0 still", a, d, e)
	}

	// Step 4: the role is active and in context, but does not carry the permission.
	if code, allowed := f.checkWith(t, valid, partner, "delete", "purchase_request"); code != 200 || allowed {
		t.Errorf("step 4: got %d allowed=%v, want a decided deny", code, allowed)
	}

	// Step 3b: the grant is no longer active. An expired token and a revoked
	// grant together are still a step-1 failure, not a decision.
	f.revokeProjectGrant(t, grantID)
	if code, allowed := f.checkWith(t, valid, partner, "approve", "purchase_request"); code != 200 || allowed {
		t.Errorf("step 3b: got %d allowed=%v, want a decided deny", code, allowed)
	}
	if code, allowed := f.checkWith(t, expired, partner, "approve", "purchase_request"); code != 401 || allowed {
		t.Errorf("an expired token with a revoked grant: got %d allowed=%v, want 401 (step 1 first)", code, allowed)
	}
	if a, d, e := seen.counts(); a != 1 || d != 2 || e != 0 {
		t.Errorf("decision layer saw %d/%d/%d (allowed/denied/failed), want 1/2/0", a, d, e)
	}
}

// A role delegated from organization A is honoured in A's project and in no
// other tenant's context (docs/PLAN/08 Part C step 3a). The edited-claim test
// changes the caller's top-level org_id; this one presents a nested role claim
// naming organization A inside a token acting in organization B.
func TestAnOrgARoleIsNotHonouredInOrgBsContext(t *testing.T) {
	f := setupCached(t)
	_, partner := f.delegate(t, "approver", []string{"approver"}, []string{"approver"})
	clientB, callerB := f.partnerContext(t, "approver")
	now := time.Now()

	inA := f.mint(t, f.clientID, f.orgA, f.factory.User(f.orgA), now, nil)
	if code, allowed := f.checkWith(t, inA, partner, "approve", "purchase_request"); code != 200 || !allowed {
		t.Fatalf("control: the delegated role was not honoured in organization A: %d allowed=%v", code, allowed)
	}

	roleClaim := map[string]any{"approver": map[string]any{"org_id": f.orgA}}
	inB := f.mint(t, clientB, f.orgB, callerB, now, map[string]any{
		token.RoleClaimNamespace(f.projectA): roleClaim,
		token.RoleClaimNamespace(f.projectB): roleClaim,
	})
	if code, allowed := f.checkWith(t, inB, partner, "approve", "purchase_request"); code != 200 || allowed {
		t.Errorf("organization A's delegated role decided a check in organization B's context: %d allowed=%v", code, allowed)
	}

	// The same token, without the nested claim, decides the same way: the claim
	// is not what the answer depended on.
	plainB := f.mint(t, clientB, f.orgB, callerB, now, nil)
	if code, allowed := f.checkWith(t, plainB, partner, "approve", "purchase_request"); code != 200 || allowed {
		t.Errorf("without the claim: %d allowed=%v, want a decided deny", code, allowed)
	}

	// And A's own context still allows after all of the above.
	if code, allowed := f.checkWith(t, inA, partner, "approve", "purchase_request"); code != 200 || !allowed {
		t.Errorf("organization A's context stopped honouring its own delegation: %d allowed=%v", code, allowed)
	}
}
