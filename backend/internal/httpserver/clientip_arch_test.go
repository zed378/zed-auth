package httpserver

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// Every HTTP handler and middleware must obtain client IP addresses through
// httpserver.ClientIP rather than reading r.RemoteAddr on its own. Direct
// r.RemoteAddr reads bypass trusted-proxy extraction and silently break rate
// limiting and audit logs behind cloudflared or any reverse proxy.
//
// How this test can fail:
//   - If any non-test Go file under backend/ outside internal/httpserver/clientip.go
//     accesses .RemoteAddr (e.g. r.RemoteAddr), the file and line are reported
//     and the test fails.
//   - If the resolver file itself is moved or no longer detected, sawResolver fails
//     so the check cannot pass silently against the wrong directory.
func TestNoDirectRemoteAddrReadsOutsideResolver(t *testing.T) {
	backendRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("resolving backend root: %v", err)
	}

	const resolverRel = "internal/httpserver/clientip.go"

	// Explicitly justified non-test exceptions outside the resolver. Currently
	// empty: every production handler uses httpserver.ClientIP.
	allowed := map[string]string{}

	fset := token.NewFileSet()
	walked := 0
	sawResolver := false
	matchedAllowed := map[string]int{}
	var violations []string

	err = filepath.WalkDir(backendRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "node_modules" || name == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}

		walked++
		rel, err := filepath.Rel(backendRoot, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("parsing %s: %w", rel, err)
		}

		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok || sel.Sel == nil || sel.Sel.Name != "RemoteAddr" {
				return true
			}
			if rel == resolverRel {
				sawResolver = true
				return true
			}
			if _, ok := allowed[rel]; ok {
				matchedAllowed[rel]++
				return true
			}
			pos := fset.Position(sel.Pos())
			violations = append(violations, fmt.Sprintf("%s:%d", rel, pos.Line))
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", backendRoot, err)
	}

	if walked < 50 {
		t.Fatalf("scanned only %d non-test Go files under %s — path check may be pointing at the wrong tree", walked, backendRoot)
	}
	if !sawResolver {
		t.Fatalf("did not encounter .RemoteAddr in %s while scanning %s", resolverRel, backendRoot)
	}
	for rel := range allowed {
		if matchedAllowed[rel] == 0 {
			t.Errorf("allowlist entry %s no longer reads RemoteAddr — remove it", rel)
		}
	}
	if len(violations) > 0 {
		t.Errorf("non-test files outside %s read RemoteAddr directly (wire to httpserver.ClientIP instead):\n  %s",
			resolverRel, strings.Join(violations, "\n  "))
	}
}
