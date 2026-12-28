package projectgrant

import (
	"errors"
	"reflect"
	"sort"
	"testing"
)

// The subset rule on its own, with no database and no HTTP (P4-15). The
// integration test of the same name runs the 225 combinations through the API;
// this one pins the Go decision that names the missing keys, for every grant and
// every request over the same four roles, and for both statuses.
func TestRequireAssignableExhaustiveSubsets(t *testing.T) {
	roles := []string{"cashier", "clerk", "manager", "supervisor"}
	keys := func(mask int) []string {
		set := []string{}
		for i, key := range roles {
			if mask&(1<<i) != 0 {
				set = append(set, key)
			}
		}
		return set
	}

	cases := 0
	for grant := 0; grant < 1<<len(roles); grant++ {
		for request := 0; request < 1<<len(roles); request++ {
			cases++
			g := Grant{Status: StatusActive, GrantedRoleKeys: keys(grant)}
			err := requireAssignable(g, keys(request))

			missing := keys(request &^ grant)
			if len(missing) == 0 {
				if err != nil {
					t.Fatalf("grant %v, request %v: a subset was refused: %v", keys(grant), keys(request), err)
				}
				continue
			}

			var refused NotDelegated
			if !errors.As(err, &refused) {
				t.Fatalf("grant %v, request %v: want NotDelegated naming %v, got %v", keys(grant), keys(request), missing, err)
			}
			if !reflect.DeepEqual(refused.Keys, missing) {
				t.Errorf("grant %v, request %v: named %v, want exactly the missing %v", keys(grant), keys(request), refused.Keys, missing)
			}
			// The message tells the caller what IS available, so it must be the grant's own list.
			if !sameSet(refused.Delegated, keys(grant)) {
				t.Errorf("grant %v, request %v: reported delegated %v", keys(grant), keys(request), refused.Delegated)
			}
		}
	}
	if cases != 256 {
		t.Fatalf("ran %d combinations, want 256", cases)
	}
}

// Status is checked before the keys: a revoked grant refuses even a request
// that is a subset, and a request outside the subset gets the revocation, not a
// list of roles it could never have been given.
func TestRequireAssignableRefusesARevokedGrantWhateverIsAsked(t *testing.T) {
	g := Grant{Status: StatusRevoked, GrantedRoleKeys: []string{"cashier", "clerk"}}
	for _, request := range [][]string{{"cashier"}, {"cashier", "clerk"}, {"manager"}, {"cashier", "manager"}, {}} {
		if err := requireAssignable(g, request); !errors.Is(err, ErrRevoked) {
			t.Errorf("request %v through a revoked grant: got %v, want ErrRevoked", request, err)
		}
	}
}

// The grant's own slice must come back as a copy: the handler renders it into
// the error message after the transaction, and a caller mutating it must not
// reach the grant.
func TestRequireAssignableDoesNotShareTheGrantsSlice(t *testing.T) {
	g := Grant{Status: StatusActive, GrantedRoleKeys: []string{"cashier", "clerk"}}
	err := requireAssignable(g, []string{"manager"})
	var refused NotDelegated
	if !errors.As(err, &refused) {
		t.Fatalf("want NotDelegated, got %v", err)
	}
	refused.Delegated[0] = "tampered"
	if g.GrantedRoleKeys[0] != "cashier" {
		t.Errorf("the refusal aliased the grant's role keys: %v", g.GrantedRoleKeys)
	}
}

func sameSet(a, b []string) bool {
	a, b = append([]string{}, a...), append([]string{}, b...)
	sort.Strings(a)
	sort.Strings(b)
	return reflect.DeepEqual(a, b)
}
