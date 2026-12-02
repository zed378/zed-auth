package social

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func testLinkStart() LinkStart {
	return LinkStart{
		UserID:    "11111111-1111-4111-8111-111111111111",
		OrgID:     "22222222-2222-4222-8222-222222222222",
		SessionID: "33333333-3333-4333-8333-333333333333",
		Provider:  Google,
	}
}

func TestLinkStartStoreSingleUseAndBinding(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	store := &LinkStartStore{
		client: &memoryStateRedis{values: map[string]string{}},
		now:    func() time.Time { return now },
	}
	base := testLinkStart()

	token, err := store.Issue(context.Background(), base)
	if err != nil {
		t.Fatalf("issuing start handle: %v", err)
	}
	if !validStateToken(token) {
		t.Fatalf("unexpected handle format: %q", token)
	}

	got, err := store.Consume(context.Background(), token, base.Provider, base.UserID, base.OrgID, base.SessionID)
	if err != nil {
		t.Fatalf("consuming valid handle: %v", err)
	}
	if got.UserID != base.UserID || got.OrgID != base.OrgID || got.SessionID != base.SessionID || got.Provider != base.Provider {
		t.Fatalf("unexpected start payload: %+v", got)
	}

	// Single-use: second consume fails even with matching binding.
	if _, err := store.Consume(context.Background(), token, base.Provider, base.UserID, base.OrgID, base.SessionID); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("replayed handle succeeded or returned wrong error: %v", err)
	}

	// Mismatched provider, user, org, or session fails AND burns the handle.
	for _, tc := range []struct {
		name      string
		provider  Provider
		userID    string
		orgID     string
		sessionID string
	}{
		{"wrong provider", GitHub, base.UserID, base.OrgID, base.SessionID},
		{"wrong user", base.Provider, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", base.OrgID, base.SessionID},
		{"wrong org", base.Provider, base.UserID, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", base.SessionID},
		{"wrong session", base.Provider, base.UserID, base.OrgID, "cccccccc-cccc-4ccc-8ccc-cccccccccccc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tok, err := store.Issue(context.Background(), base)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := store.Consume(context.Background(), tok, tc.provider, tc.userID, tc.orgID, tc.sessionID); !errors.Is(err, ErrInvalidState) {
				t.Fatalf("accepted %s: %v", tc.name, err)
			}
			if _, err := store.Consume(context.Background(), tok, base.Provider, base.UserID, base.OrgID, base.SessionID); !errors.Is(err, ErrInvalidState) {
				t.Fatalf("mismatch did not consume handle on %s", tc.name)
			}
		})
	}

	// Expired handle fails.
	tok, err := store.Issue(context.Background(), base)
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(LinkStartLifetime + time.Second)
	if _, err := store.Consume(context.Background(), tok, base.Provider, base.UserID, base.OrgID, base.SessionID); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("accepted expired handle: %v", err)
	}
}

func TestLinkStartStoreValidationAndStorageErrors(t *testing.T) {
	store := &LinkStartStore{
		client: &memoryStateRedis{values: map[string]string{}},
		now:    time.Now,
	}
	for _, bad := range []LinkStart{
		{},
		{UserID: "not-uuid", OrgID: testLinkStart().OrgID, SessionID: testLinkStart().SessionID, Provider: Google},
		{UserID: testLinkStart().UserID, OrgID: testLinkStart().OrgID, SessionID: testLinkStart().SessionID, Provider: "evil"},
	} {
		if _, err := store.Issue(context.Background(), bad); !errors.Is(err, ErrInvalidStateBinding) {
			t.Fatalf("accepted invalid start %+v: %v", bad, err)
		}
	}

	outage := &LinkStartStore{
		client: &memoryStateRedis{values: map[string]string{}, err: errors.New("redis down")},
		now:    time.Now,
	}
	if _, err := outage.Issue(context.Background(), testLinkStart()); !errors.Is(err, ErrStateUnavailable) {
		t.Fatalf("expected ErrStateUnavailable, got %v", err)
	}
}

func TestLinkIntentStateBindingRejectsAnyFieldSwap(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	store := &StateStore{
		client: &memoryStateRedis{values: map[string]string{}},
		now:    func() time.Time { return now },
	}
	base := StateBinding{
		OrgID:        "c0aa2914-c4c7-4401-bab4-145c513b6613",
		Provider:     Google,
		Intent:       LinkIntent,
		PendingID:    strings.Repeat("p", 43),
		RedirectURI:  "https://auth.example.test/login/social/google/callback",
		UserID:       "11111111-1111-4111-8111-111111111111",
		SessionID:    "33333333-3333-4333-8333-333333333333",
		BrowserToken: strings.Repeat("b", 43),
	}

	mutate := func(fn func(*StateBinding)) StateBinding {
		b := base
		fn(&b)
		return b
	}
	for name, swapped := range map[string]StateBinding{
		"user":    mutate(func(b *StateBinding) { b.UserID = "99999999-9999-4999-8999-999999999999" }),
		"session": mutate(func(b *StateBinding) { b.SessionID = "88888888-8888-4888-8888-888888888888" }),
		"org":     mutate(func(b *StateBinding) { b.OrgID = "77777777-7777-4777-8777-777777777777" }),
		"intent":  mutate(func(b *StateBinding) { b.Intent, b.UserID, b.SessionID = SignInIntent, "", "" }),
		"pending": mutate(func(b *StateBinding) { b.PendingID = strings.Repeat("q", 43) }),
		"browser": mutate(func(b *StateBinding) { b.BrowserToken = strings.Repeat("x", 43) }),
		"provider": mutate(func(b *StateBinding) {
			b.Provider = GitHub
			b.RedirectURI = "https://auth.example.test/login/social/github/callback"
		}),
	} {
		t.Run(name, func(t *testing.T) {
			tx, err := store.Issue(context.Background(), base)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := store.Consume(context.Background(), tx.State, swapped); !errors.Is(err, ErrInvalidState) {
				t.Fatalf("swapped %s accepted: %v", name, err)
			}
			if _, err := store.Consume(context.Background(), tx.State, base); !errors.Is(err, ErrInvalidState) {
				t.Fatalf("state survived failed %s consume", name)
			}
		})
	}
}
