package bootstrap

import (
	"os/exec"
	"strings"
	"testing"
)

// A11: inspect the complete dependency closure, including indirect imports.
func TestHTTPServiceCannotReachBootstrap(t *testing.T) {
	cmd := exec.Command("go", "list", "-deps", "../../cmd/authservice")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("inspect service dependencies: %v: %s", err, out)
	}
	for _, p := range strings.Fields(string(out)) {
		if strings.HasSuffix(p, "/internal/bootstrap") {
			t.Fatal("HTTP service depends on operator bootstrap")
		}
	}
}
