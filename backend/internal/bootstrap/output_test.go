package bootstrap

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestOutput(t *testing.T) {
	r := Result{InstanceID: "instance", OrganizationID: "org", UserID: "user", ProjectID: "project", ClientID: "client", ExpiresAt: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC), link: "https://auth.example/password/set?token=TEST-CREDENTIAL"}
	var out bytes.Buffer
	if err := r.WriteOutput(&out); err != nil {
		t.Fatal(err)
	}
	want := "instance_id: instance\norganization_id: org\nuser_id: user\nproject_id: project\nconsole_client_id: client\nexpires_at: 2026-12-04T12:00:00Z\nset_password_url: https://auth.example/password/set?token=TEST-CREDENTIAL\n"
	if out.String() != want || strings.Count(out.String(), "TEST-CREDENTIAL") != 1 {
		t.Fatal("incorrect operator output")
	}
	encoded, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{fmt.Sprintf("%v", r), fmt.Sprintf("%+v", r), fmt.Sprintf("%#v", r), string(encoded)} {
		if strings.Contains(s, "TEST-CREDENTIAL") {
			t.Fatal("credential leaked through incidental formatting")
		}
	}
}
