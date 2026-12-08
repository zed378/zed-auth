package main

import (
	"bytes"
	"strings"
	"testing"
)

func environment(k string) string {
	switch k {
	case "AUTH_ISSUER":
		return "https://auth.example"
	case "AUTH_MFA_SEAL_KEY_REF":
		return "file:/key"
	}
	return ""
}

func TestFlags(t *testing.T) {
	o, err := parse([]string{"-email", "a@example.com", "-console-url", "https://console.example"}, environment)
	if err != nil || !o.RequireMFA || o.Organization != "default" || o.DisplayName != "Administrator" {
		t.Fatal("incorrect creation defaults", err)
	}
	o, err = parse([]string{"-reissue-link", "-email", "a@example.com"}, environment)
	if err != nil || !o.ReissueLink {
		t.Fatal("reissue requires no console or MFA configuration", err)
	}
	for _, args := range [][]string{
		{"-password", "DO-NOT-PRINT"}, {"-require-mfa=DO-NOT-PRINT"}, {"DO-NOT-PRINT"},
		{"-reissue-link", "-email", "a@example.com", "-console-url", "https://console.example"},
	} {
		_, err := parse(args, environment)
		if err == nil || strings.Contains(err.Error(), "DO-NOT-PRINT") {
			t.Fatal("unsafe argument error")
		}
	}
}

func TestNoPasswordEnvironmentInput(t *testing.T) {
	getenv := func(k string) string {
		if strings.Contains(k, "PASSWORD") {
			t.Fatal("password environment read")
		}
		return environment(k)
	}
	var out bytes.Buffer
	err := run([]string{"-email", "a@example.com", "-console-url", "https://console.example"}, getenv, &out)
	if err == nil || !strings.Contains(err.Error(), "AUTH_MIGRATE_DSN") || out.Len() != 0 {
		t.Fatal("missing owner configuration must fail without stdout")
	}
}
