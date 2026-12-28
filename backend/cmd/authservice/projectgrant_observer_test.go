package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/zed378/zed-auth/backend/internal/observability"
	"github.com/zed378/zed-auth/backend/internal/projectgrant"
)

var _ projectgrant.Observer = projectGrantObserver{}

// The adapter is the only thing between a grant change and the series
// docs/PLAN/13 names (P4-04). The handler test uses a fake observer; this one
// reads the real counter, by its exposed name and label, through the scrape.
func TestProjectGrantObserverCountsCreationAndRevocationSeparately(t *testing.T) {
	m := observability.NewMetrics("authservice", "test")
	o := projectGrantObserver{m}

	o.ProjectGrantChanged("created")
	o.ProjectGrantChanged("created")
	o.ProjectGrantChanged("revoked")

	if got := testutil.ToFloat64(m.ProjectGrantChanges.WithLabelValues("created")); got != 2 {
		t.Errorf("created = %v, want 2", got)
	}
	if got := testutil.ToFloat64(m.ProjectGrantChanges.WithLabelValues("revoked")); got != 1 {
		t.Errorf("revoked = %v, want 1", got)
	}

	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := rec.Body.String()
	for _, want := range []string{
		`authz_project_grant_changes_total{action="created",service="authservice",version="test"} 2`,
		`authz_project_grant_changes_total{action="revoked",service="authservice",version="test"} 1`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the scrape does not carry %q", want)
		}
	}
}

// A deployment without metrics still runs: the adapter must not panic.
func TestProjectGrantObserverWithoutMetricsDoesNothing(t *testing.T) {
	projectGrantObserver{}.ProjectGrantChanged("created")
}
