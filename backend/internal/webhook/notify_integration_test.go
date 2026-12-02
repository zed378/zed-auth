//go:build integration

package webhook

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/zed378/zed-auth/backend/internal/mail"
	"github.com/zed378/zed-auth/backend/internal/testsupport"
	"github.com/zed378/zed-auth/backend/migrations"
)

type sentMail struct {
	messages []mail.Message
	fail     string
}

func (s *sentMail) Send(_ context.Context, m mail.Message) error {
	if m.To == s.fail {
		return errors.New("refused")
	}
	s.messages = append(s.messages, m)
	return nil
}

type recordedNotice struct{ calls int }

func (r *recordedNotice) NotifyEndpointDisabled(context.Context, string, string) error {
	r.calls++
	return nil
}

func TestDisableNoticeReachesOnlyTheOrganizationsActiveAdministrators(t *testing.T) {
	f, _, endpoint := queuedDelivery(t)
	factory := testsupport.NewFactory(t, testsupport.Start(t))
	grant := func(org, email, role string) string {
		id := factory.User(org, email)
		factory.Exec("INSERT INTO manager_roles (user_id, role, scope_id) VALUES ($1, $2, $3)", id, role, org)
		return id
	}
	grant(f.orgA, "owner@a.example.test", "ORG_OWNER")
	grant(f.orgA, "admin@a.example.test", "ORG_ADMIN")
	suspended := grant(f.orgA, "gone@a.example.test", "ORG_ADMIN")
	factory.Exec("UPDATE users SET status = 'deactivated' WHERE id = $1", suspended)
	factory.User(f.orgA, "member@a.example.test")
	grant(f.orgB, "owner@b.example.test", "ORG_OWNER")

	record := &recordedNotice{}
	sender := &sentMail{fail: "admin@a.example.test"}
	notifier := AdminNotifier{Record: record, DB: f.db, Mailer: sender}
	err := notifier.NotifyEndpointDisabled(context.Background(), f.orgA, endpoint.ID)
	if err == nil {
		t.Fatal("a refused message was not reported")
	}
	var to []string
	for _, m := range sender.messages {
		to = append(to, m.To)
		if !strings.Contains(m.Body, endpoint.ID) || !strings.Contains(m.Body, "receiver.example.test") ||
			strings.Contains(m.Body, "https://") {
			t.Fatalf("unexpected body: %q", m.Body)
		}
	}
	if !slices.Equal(to, []string{"owner@a.example.test"}) || record.calls != 1 {
		t.Fatalf("recipients=%v audit calls=%d", to, record.calls)
	}
}

func TestEndpointIsAnnouncedOnlyByTheCallThatDisabledIt(t *testing.T) {
	f, store, endpoint := queuedDelivery(t)
	record := &recordedNotice{}
	worker := &Worker{Store: store, Notifier: record}
	for i := 0; i < 2; i++ {
		if err := worker.disable(context.Background(), f.orgA, endpoint.ID); err != nil {
			t.Fatal(err)
		}
	}
	if record.calls != 1 {
		t.Fatalf("announced %d times", record.calls)
	}
}

func TestDeactivationEventNameIsAcceptedByTheSchema(t *testing.T) {
	f := schemaSetup(t)
	if _, err := f.insertEndpoint(f.orgA, f.orgA, []string{"user.deactivated"}); err != nil {
		t.Fatal(err)
	}
}

func TestEventRenameMigrationRewritesSubscriptionsBothWays(t *testing.T) {
	f := schemaSetup(t)
	id, err := f.insertEndpoint(f.orgA, f.orgA, []string{"user.deactivated"})
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct{ direction, want string }{{"down", "{user.deleted}"}, {"up", "{user.deactivated}"}} {
		sql, err := migrations.FS.ReadFile("20261202000049_webhook_user_deactivated." + step.direction + ".sql")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.owner.Exec(string(sql)); err != nil {
			t.Fatalf("%s: %v", step.direction, err)
		}
		var got string
		if err := f.owner.QueryRow("SELECT event_types::text FROM webhook_endpoints WHERE id = $1", id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != step.want {
			t.Fatalf("after %s: %s", step.direction, got)
		}
	}
}
