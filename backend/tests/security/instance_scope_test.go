package security

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// This conservative source guard follows same-package calls and globally unique
// method names recursively, including named callbacks and literal/constant aliases.
// It cannot see ambiguous cross-package methods, interface dispatch, reflection,
// callbacks forwarded through parameters (management.WithScope's fn), function
// fields, runtime-built/embedded SQL, external/generated code, or stored-function
// bodies. All branches are scanned, without proving reachability. SQL identifiers
// that are CTE names may conservatively require an exception. Comma-separated
// FROM lists beyond the first relation are not recognized. RLS ENABLE statements
// are collected conservatively from up migrations, without replaying later drops.
func TestInstanceScopeTenantTables(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	tables, err := instanceTenantTables(filepath.Join(root, "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	if len(tables) == 0 {
		t.Fatal("no RLS tables found")
	}
	g, err := loadInstanceGraph(root)
	if err != nil {
		t.Fatal(err)
	}
	found, sites := g.violations(tables)
	if sites == 0 {
		t.Fatal("no WithInstanceScope call sites found")
	}
	allowed := map[string]string{
		"internal/audit/audit.go:Writer.WriteInstanceLevel -> internal/audit/audit.go:Writer.Write:events": "Migration 000008 permits NULL-org instance events; Writer.Write refuses tenant orgs under instance scope.",
		"internal/bootstrap/bootstrap.go:Run -> internal/bootstrap/bootstrap.go:Run:organizations":         "Owner-only operator bootstrap (exact table ownership checked in Run; HTTP dependency closure tested) must refuse if any organization exists across tenants. Organization insertion and mandate update use nested tx.WithTenant in the same locked transaction; those are conservative scanner hits.",
		"internal/bootstrap/bootstrap.go:Run -> internal/bootstrap/bootstrap.go:Run:projects":              "Conservative scanner hit: the console project INSERT already runs inside nested tx.WithTenant with the new organization ID; the outer owner-only bootstrap transaction retains the refusal locks and atomic commit.",
		"internal/bootstrap/bootstrap.go:Run -> internal/bootstrap/bootstrap.go:Run:users":                 "Owner-only operator bootstrap must refuse if any user exists across tenants, including users outside the prospective organization. User creation uses nested tx.WithTenant; any attribution of that write to the outer scope is conservative. Run verifies exact table ownership; the HTTP dependency closure test excludes bootstrap.",
		"internal/bootstrap/bootstrap.go:Run -> internal/bootstrap/bootstrap.go:reissue:organizations":     "Conservative scanner hit: reissue joins the resolved user's organization only inside nested tx.WithTenant for eligibility validation, retaining the outer owner-only transaction and refusal locks.",
		"internal/bootstrap/bootstrap.go:Run -> internal/bootstrap/bootstrap.go:reissue:users":             "Owner-only operator reissue must count email matches across tenants and resolve the sole user's tenant before scoping, refusing ambiguous addresses. Eligibility validation then uses nested tx.WithTenant under the same table locks; that nested read is a conservative scanner hit. Run checks exact ownership and the HTTP dependency closure test excludes bootstrap.",
		"internal/bootstrap/bootstrap.go:Run -> internal/user/tokens.go:Store.IssueToken:user_tokens":      "Conservative scanner hit: both bootstrap and reissue call issue/Store.IssueToken only inside nested tx.WithTenant for the resolved organization. Token retirement, insertion and audit remain atomic in the outer owner-only transaction; no instance-scoped token write is needed.",
	}
	for _, issue := range instanceExceptions(found, allowed) {
		t.Error(issue)
	}
	t.Logf("checked %d RLS tables and %d instance-scope call sites", len(tables), sites)
}

var instanceComments = regexp.MustCompile(`(?s)/\*.*?\*/|--[^\n]*`)
var instanceRLS = regexp.MustCompile(`(?i)\bALTER\s+TABLE\s+(?:IF\s+EXISTS\s+)?(?:ONLY\s+)?((?:"?[a-z_][a-z_0-9]*"?\s*\.\s*)?"?[a-z_][a-z_0-9]*"?)\s+ENABLE\s+ROW\s+LEVEL\s+SECURITY\b`)
var instanceRelations = regexp.MustCompile(`(?i)\b(?:FROM|JOIN|INTO|UPDATE|USING|TRUNCATE(?:\s+TABLE)?)\s+(?:ONLY\s+)?((?:"?[a-z_][a-z_0-9]*"?\s*\.\s*)?"?[a-z_][a-z_0-9]*"?)`)
var instanceSQL = regexp.MustCompile(`(?i)\b(SELECT|INSERT|UPDATE|DELETE|TRUNCATE|MERGE)\b`)
var instanceValues = regexp.MustCompile(`'(?:''|[^'])*'`)

func instanceTenantTables(dir string) (map[string]bool, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.up.sql"))
	if err != nil {
		return nil, err
	}
	tables := map[string]bool{}
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		for _, m := range instanceRLS.FindAllStringSubmatch(instanceComments.ReplaceAllString(string(b), ""), -1) {
			parts := strings.Split(m[1], ".")
			tables[strings.ToLower(strings.Trim(strings.TrimSpace(parts[len(parts)-1]), "\""))] = true
		}
	}
	return tables, nil
}

type instanceFunction struct {
	id, pkg string
	node    ast.Node
}
type instanceGraph struct {
	functions map[string][]*instanceFunction
	values    map[string][]ast.Expr
	owners    []*instanceFunction
}

func loadInstanceGraph(root string) (*instanceGraph, error) {
	g := &instanceGraph{functions: map[string][]*instanceFunction{}, values: map[string][]ast.Expr{}}
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "vendor", "node_modules", "testdata":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		if ast.IsGenerated(file) {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		pkg := filepath.ToSlash(filepath.Dir(rel)) + "/" + file.Name.Name
		for _, decl := range file.Decls {
			switch n := decl.(type) {
			case *ast.GenDecl:
				for _, spec := range n.Specs {
					if v, ok := spec.(*ast.ValueSpec); ok {
						for i, name := range v.Names {
							if i < len(v.Values) {
								g.values[pkg+"."+name.Name] = append(g.values[pkg+"."+name.Name], v.Values[i])
							}
						}
					}
				}
			case *ast.FuncDecl:
				if n.Body == nil {
					continue
				}
				name := n.Name.Name
				if n.Recv != nil {
					typ := n.Recv.List[0].Type
					if star, ok := typ.(*ast.StarExpr); ok {
						typ = star.X
					}
					if id, ok := typ.(*ast.Ident); ok {
						name = id.Name + "." + name
					}
				}
				fn := &instanceFunction{id: filepath.ToSlash(rel) + ":" + name, pkg: pkg, node: n.Body}
				g.owners = append(g.owners, fn)
				g.functions[n.Name.Name] = append(g.functions[n.Name.Name], fn)
			}
		}
		return nil
	})
	return g, err
}

func (g *instanceGraph) targets(expr ast.Expr, owner *instanceFunction) []*instanceFunction {
	name := ""
	switch n := expr.(type) {
	case *ast.Ident:
		name = n.Name
	case *ast.SelectorExpr:
		if id, ok := n.X.(*ast.Ident); ok && (id.Name == "tx" || id.Name == "db") {
			switch n.Sel.Name {
			case "Query", "QueryRow", "Exec", "QueryContext", "QueryRowContext", "ExecContext":
				return nil
			}
		}
		name = n.Sel.Name
	default:
		return nil
	}
	candidates := g.functions[name]
	var local []*instanceFunction
	for _, fn := range candidates {
		if fn.pkg == owner.pkg {
			local = append(local, fn)
		}
	}
	if len(local) != 0 {
		return local
	}
	if len(candidates) == 1 {
		return candidates
	}
	return nil
}

func (g *instanceGraph) strings(expr ast.Expr, pkg string, seen map[string]bool) []string {
	switch n := expr.(type) {
	case *ast.BasicLit:
		if n.Kind == token.STRING {
			if s, err := strconv.Unquote(n.Value); err == nil {
				return []string{s}
			}
		}
	case *ast.ParenExpr:
		return g.strings(n.X, pkg, seen)
	case *ast.BinaryExpr:
		if n.Op == token.ADD {
			var out []string
			for _, a := range g.strings(n.X, pkg, seen) {
				for _, b := range g.strings(n.Y, pkg, seen) {
					out = append(out, a+b)
				}
			}
			return out
		}
	case *ast.Ident:
		key := pkg + "." + n.Name
		if seen[key] {
			return nil
		}
		seen[key] = true
		defer delete(seen, key)
		if n.Obj != nil {
			switch d := n.Obj.Decl.(type) {
			case *ast.ValueSpec:
				for i, name := range d.Names {
					if name.Name == n.Name && i < len(d.Values) {
						return g.strings(d.Values[i], pkg, seen)
					}
				}
			case *ast.AssignStmt:
				for i, lhs := range d.Lhs {
					if id, ok := lhs.(*ast.Ident); ok && id.Name == n.Name && i < len(d.Rhs) {
						return g.strings(d.Rhs[i], pkg, seen)
					}
				}
			}
		}
		var out []string
		for _, value := range g.values[key] {
			out = append(out, g.strings(value, pkg, seen)...)
		}
		return out
	}
	return nil
}

func (g *instanceGraph) violations(tables map[string]bool) ([]string, int) {
	found := map[string]bool{}
	sites := 0
	for _, scopeOwner := range g.owners {
		ast.Inspect(scopeOwner.node, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "WithInstanceScope" {
				return true
			}
			sites++
			if len(call.Args) == 0 {
				return true
			}
			seen := map[*instanceFunction]bool{}
			var visit func(ast.Node, *instanceFunction)
			visit = func(body ast.Node, owner *instanceFunction) {
				ast.Inspect(body, func(n ast.Node) bool {
					if expr, ok := n.(ast.Expr); ok {
						for _, sql := range g.strings(expr, owner.pkg, map[string]bool{}) {
							sql = instanceComments.ReplaceAllString(sql, "")
							if !instanceSQL.MatchString(sql) {
								continue
							}
							sql = instanceValues.ReplaceAllString(sql, "")
							for _, relation := range instanceRelations.FindAllStringSubmatch(sql, -1) {
								parts := strings.Split(relation[1], ".")
								word := strings.ToLower(strings.Trim(strings.TrimSpace(parts[len(parts)-1]), string(rune(34))))
								if tables[word] {
									found[scopeOwner.id+" -> "+owner.id+":"+word] = true
								}
							}
						}
					}
					if c, ok := n.(*ast.CallExpr); ok {
						for _, target := range g.targets(c.Fun, owner) {
							if !seen[target] {
								seen[target] = true
								visit(target.node, target)
							}
						}
					}
					return true
				})
			}
			callback := call.Args[len(call.Args)-1]
			if cb, ok := callback.(*ast.FuncLit); ok {
				visit(cb.Body, scopeOwner)
			} else {
				if cb, ok := callback.(*ast.Ident); ok && cb.Obj != nil {
					var values []ast.Expr
					switch d := cb.Obj.Decl.(type) {
					case *ast.AssignStmt:
						values = d.Rhs
					case *ast.ValueSpec:
						values = d.Values
					}
					for _, rhs := range values {
						if lit, ok := rhs.(*ast.FuncLit); ok {
							visit(lit.Body, scopeOwner)
						}
					}
				}
				for _, target := range g.targets(callback, scopeOwner) {
					seen[target] = true
					visit(target.node, target)
				}
			}
			return true
		})
	}
	var out []string
	for issue := range found {
		out = append(out, issue)
	}
	sort.Strings(out)
	return out, sites
}

func instanceExceptions(found []string, allowed map[string]string) []string {
	seen := map[string]bool{}
	var issues []string
	for _, key := range found {
		seen[key] = true
		if strings.TrimSpace(allowed[key]) == "" {
			issues = append(issues, "tenant table under WithInstanceScope: "+key+"; use tenant scope or add a narrow exception with a written reason")
		}
	}
	for key, reason := range allowed {
		if strings.TrimSpace(reason) == "" {
			issues = append(issues, "empty exception reason: "+key)
		}
		if !seen[key] {
			issues = append(issues, "stale instance-scope exception: "+key)
		}
	}
	sort.Strings(issues)
	return issues
}

func TestInstanceScopeGuardFixtures(t *testing.T) {
	// Removing RLS extraction, recursive traversal, constant resolution or
	// exception checks breaks these assertions; a no-op scanner cannot pass.
	root := t.TempDir()
	write := func(path, s string) {
		t.Helper()
		path = filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("migrations/001.up.sql", `-- ALTER TABLE decoy ENABLE ROW LEVEL SECURITY;
/* ALTER TABLE fake ENABLE ROW LEVEL SECURITY; */
ALTER TABLE public."users" ENABLE ROW LEVEL SECURITY;
ALTER TABLE sessions ENABLE ROW LEVEL SECURITY;`)
	write("migrations/001.down.sql", "ALTER TABLE rollback_only ENABLE ROW LEVEL SECURITY;")
	tables, err := instanceTenantTables(filepath.Join(root, "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	if len(tables) != 2 || !tables["users"] || !tables["sessions"] {
		t.Fatalf("RLS tables: %v", tables)
	}
	write("other/helper.go", `package other
const query = "SELECT id FROM public.\"users\""
type Store struct{}
func (s *Store) Peek(){ s.read() }
func(s *Store) read(){ db.Query(query); s.Peek() }`)
	write("fixture.go", `package fixture
const deleteQuery = "DELETE FROM sessions"
func direct(){ db.WithInstanceScope(ctx,"fixture",func(){db.Exec(deleteQuery)}) }
func indirect(){ db.WithInstanceScope(ctx,"fixture",func(){store.Peek()}) }
func named(){ callback := func(){db.Query("SELECT * FROM users")}; db.WithInstanceScope(ctx,"fixture",callback) }
func safe(){ db.WithInstanceScope(ctx,"fixture",func(){db.Query("SELECT * FROM users_by_hash($1)"); db.Query("SELECT 'users'"); db.Query("SELECT * FROM manager_roles")}) }
func tenant(){ db.WithTenant(ctx,org,func(){db.Query("SELECT * FROM users")}) }
// db.WithInstanceScope(ctx,"comment",func(){db.Query("SELECT * FROM users")})
`)
	g, err := loadInstanceGraph(root)
	if err != nil {
		t.Fatal(err)
	}
	found, sites := g.violations(tables)
	want := []string{"fixture.go:direct -> fixture.go:direct:sessions", "fixture.go:indirect -> other/helper.go:Store.read:users", "fixture.go:named -> fixture.go:named:users"}
	sort.Strings(want)
	if sites != 4 || fmt.Sprint(found) != fmt.Sprint(want) {
		t.Fatalf("sites=%d violations=%v; want %v", sites, found, want)
	}
	if got := instanceExceptions(found, nil); len(got) != 3 {
		t.Fatalf("unsafe fixture did not fail: %v", got)
	} else {
		t.Logf("unsafe fixture rejected: %v", got)
	}
	allowed := map[string]string{}
	for _, key := range found {
		allowed[key] = "fixture exception only"
	}
	if got := instanceExceptions(found, allowed); len(got) != 0 {
		t.Fatal(got)
	}
	allowed[found[0]] = " "
	if got := instanceExceptions(found, allowed); len(got) == 0 {
		t.Fatal("empty reason accepted")
	}
	allowed[found[0]] = "fixture exception only"
	allowed["removed.go:stale"] = "obsolete"
	if got := instanceExceptions(found, allowed); len(got) != 1 || !strings.Contains(got[0], "stale") {
		t.Fatalf("stale exception accepted: %v", got)
	}
}
