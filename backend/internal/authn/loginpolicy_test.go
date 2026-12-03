package authn

import (
	"reflect"
	"testing"
)

func TestParseLoginPolicy(t *testing.T) {
	cases := []struct {
		name        string
		settings    string
		hours       int
		methods     []string
		adjustments []string
	}{
		{"absent settings", "", 12, []string{"password"}, nil},
		{"empty object", "{}", 12, []string{"password"}, nil},
		{"null settings", "null", 12, []string{"password"}, nil},
		{"null methods use default", `{"allowed_login_methods":null}`, 12, []string{"password"}, nil},
		{"empty methods deny all", `{"allowed_login_methods":[]}`, 12, []string{}, nil},
		{"all supported methods", `{"allowed_login_methods":["password","google","microsoft","github"]}`, 12, []string{"password", "google", "microsoft", "github"}, nil},
		{"password disabled", `{"allowed_login_methods":["google"]}`, 12, []string{"google"}, nil},
		{"unknown method denies all", `{"allowed_login_methods":["unknown"]}`, 12, []string{}, []string{"allowed_login_methods=unknown->ignored"}},
		{"unknown methods filtered independently", `{"allowed_login_methods":["unknown","github","PASSWORD"]}`, 12, []string{"github"}, []string{"allowed_login_methods=unknown->ignored", "allowed_login_methods=PASSWORD->ignored"}},
		{"malformed JSON", "{", 12, []string{"password"}, []string{"settings=unreadable->defaults"}},
		{"wrong document shape", "[]", 12, []string{"password"}, []string{"settings=unreadable->defaults"}},
		{"wrong methods type", `{"allowed_login_methods":"google"}`, 12, []string{"password"}, []string{"settings=unreadable->defaults"}},
		{"wrong method element type", `{"allowed_login_methods":[1]}`, 12, []string{"password"}, []string{"settings=unreadable->defaults"}},
		{"wrong lifetime discards partial settings", `{"allowed_login_methods":[],"session_lifetime_hours":"24"}`, 12, []string{"password"}, []string{"settings=unreadable->defaults"}},
		{"fractional lifetime", `{"session_lifetime_hours":1.5}`, 12, []string{"password"}, []string{"settings=unreadable->defaults"}},
		{"null lifetime uses default", `{"session_lifetime_hours":null}`, 12, []string{"password"}, nil},
		{"negative lifetime", `{"session_lifetime_hours":-1}`, 1, []string{"password"}, []string{"session_lifetime_hours=-1->1"}},
		{"below minimum", `{"session_lifetime_hours":0}`, 1, []string{"password"}, []string{"session_lifetime_hours=0->1"}},
		{"at minimum", `{"session_lifetime_hours":1}`, 1, []string{"password"}, nil},
		{"above minimum", `{"session_lifetime_hours":2}`, 2, []string{"password"}, nil},
		{"custom lifetime", `{"session_lifetime_hours":24}`, 24, []string{"password"}, nil},
		{"below maximum", `{"session_lifetime_hours":719}`, 719, []string{"password"}, nil},
		{"at maximum", `{"session_lifetime_hours":720}`, 720, []string{"password"}, nil},
		{"above maximum", `{"session_lifetime_hours":721}`, 720, []string{"password"}, []string{"session_lifetime_hours=721->720"}},
		{"adjustments accumulate", `{"session_lifetime_hours":0,"allowed_login_methods":["unknown","google"]}`, 1, []string{"google"}, []string{"session_lifetime_hours=0->1", "allowed_login_methods=unknown->ignored"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, adjustments := ParseLoginPolicy([]byte(tc.settings))
			if got.SessionLifetimeHours != tc.hours {
				t.Errorf("SessionLifetimeHours = %d, want %d", got.SessionLifetimeHours, tc.hours)
			}
			if !reflect.DeepEqual(got.AllowedMethods, tc.methods) {
				t.Errorf("AllowedMethods = %#v, want %#v", got.AllowedMethods, tc.methods)
			}
			var summaries []string
			for _, adjustment := range adjustments {
				summaries = append(summaries, adjustment.Field+"="+adjustment.Configured+"->"+adjustment.Applied)
				if adjustment.Reason == "" {
					t.Error("adjustment has no reason")
				}
			}
			if !reflect.DeepEqual(summaries, tc.adjustments) {
				t.Errorf("adjustments = %v, want %v", summaries, tc.adjustments)
			}
		})
	}
}

func TestLoginPolicyAllows(t *testing.T) {
	cases := []struct {
		name    string
		methods []string
		method  string
		want    bool
	}{
		{"nil denies password", nil, "password", false},
		{"empty denies password", []string{}, "password", false},
		{"password enabled", []string{"password"}, "password", true},
		{"unlisted social provider denied", []string{"password"}, "google", false},
		{"password disabled", []string{"google"}, "password", false},
		{"google enabled", []string{"google"}, "google", true},
		{"microsoft enabled", []string{"google", "microsoft", "github"}, "microsoft", true},
		{"github enabled", []string{"google", "microsoft", "github"}, "github", true},
		{"unknown method denied", []string{"password", "google", "microsoft", "github"}, "unknown", false},
		{"case must match", []string{"password"}, "PASSWORD", false},
		{"empty method denied", []string{"password"}, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			policy := LoginPolicy{AllowedMethods: tc.methods}
			if got := policy.Allows(tc.method); got != tc.want {
				t.Errorf("Allows(%q) = %t, want %t", tc.method, got, tc.want)
			}
		})
	}
}
