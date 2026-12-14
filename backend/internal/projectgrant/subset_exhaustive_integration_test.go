//go:build integration

package projectgrant

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestDelegatedAssignmentExhaustiveSubsets(t *testing.T) {
	f := setup(t)
	roles := []string{"cashier", "clerk", "manager", "supervisor"}
	for _, key := range []string{"clerk", "supervisor"} {
		f.factory.Exec(`INSERT INTO roles (org_id, project_id, key, display_name) VALUES ($1, $2, $3, $3)`, f.orgA, f.projectA, key)
	}
	keys := func(mask int) []string {
		var set []string
		for i, key := range roles {
			if mask&(1<<i) != 0 {
				set = append(set, key)
			}
		}
		return set
	}
	users := make([]string, 1<<len(roles))
	for request := 1; request < len(users); request++ {
		users[request] = f.factory.User(f.orgB, fmt.Sprintf("staff%d@bravo.test", request))
	}
	for grant := 1; grant < len(users); grant++ {
		id := f.activeGrant(t, keys(grant)...)
		for request := 1; request < len(users); request++ {
			w := f.assign(t, "admin-b", f.orgB, id, users[request], keys(request)...)
			missing := keys(request &^ grant)
			if len(missing) == 0 {
				if w.Code != http.StatusCreated {
					t.Fatalf("grant %v, request %v: want 201, got %d: %s", keys(grant), keys(request), w.Code, w.Body.String())
				}
				continue
			}
			// The trigger also returns 400, but only the Go check names the missing keys.
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "Not delegated by this Project Grant: "+strings.Join(missing, ", ")+".") {
				t.Fatalf("grant %v, request %v: want 400 naming %v, got %d: %s", keys(grant), keys(request), missing, w.Code, w.Body.String())
			}
		}
		f.revoke(t, id)
	}
}
