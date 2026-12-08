package bootstrap

import (
	"strings"
	"testing"
)

func validOptions() Options {
	return Options{Email: " Admin@example.com ", Organization: " default ", DisplayName: " Administrator ", ConsoleURL: "https://console.example/", Issuer: "https://auth.example/", RequireMFA: true, MFASealKeyRef: "file:/key"}
}

func TestValidation(t *testing.T) {
	o, err := Validate(validOptions())
	if err != nil {
		t.Fatal(err)
	}
	if o.ConsoleURL != "https://console.example" || o.Organization != "default" || o.DisplayName != "Administrator" {
		t.Fatalf("normalization failed: %#v", o)
	}
	for _, address := range []string{"https://example.com", "http://localhost:3000", "http://127.0.0.1:3000", "http://[::1]:3000"} {
		o := validOptions()
		o.ConsoleURL = address
		if _, err := Validate(o); err != nil {
			t.Errorf("valid origin rejected: %s", address)
		}
	}
	cases := []struct {
		name   string
		change func(*Options)
	}{
		{"email", func(o *Options) { o.Email = "bad" }},
		{"email controls", func(o *Options) { o.Email = "a@example.com\n" }},
		{"org controls", func(o *Options) { o.Organization = "bad\tname" }},
		{"org blank", func(o *Options) { o.Organization = " " }},
		{"org length", func(o *Options) { o.Organization = strings.Repeat("a", 201) }},
		{"display blank", func(o *Options) { o.DisplayName = " " }},
		{"display controls", func(o *Options) { o.DisplayName = "\nName" }},
		{"display length", func(o *Options) { o.DisplayName = strings.Repeat("a", 201) }},
		{"mfa key", func(o *Options) { o.MFASealKeyRef = "" }},
		{"issuer", func(o *Options) { o.Issuer = "http://evil.example" }},
	}
	for _, v := range cases {
		t.Run(v.name, func(t *testing.T) {
			o := validOptions()
			v.change(&o)
			if _, err := Validate(o); err == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
	for _, s := range []string{"http://evil.example", "https://user@example.com", "https://example.com/path", "https://example.com?x=1", "https://example.com#x", "https://*.example.com", "https://example.com?", "https://example.com#", "https://example.com/%2f"} {
		o := validOptions()
		o.ConsoleURL = s
		if _, err := Validate(o); err == nil {
			t.Errorf("accepted hostile URL %s", s)
		}
	}
	o = validOptions()
	o.RequireMFA = false
	o.MFASealKeyRef = ""
	if _, err := Validate(o); err != nil {
		t.Fatal(err)
	}
	o = Options{ReissueLink: true, Email: "a@example.com", Issuer: "https://auth.example"}
	if _, err := Validate(o); err != nil {
		t.Fatal(err)
	}
}
