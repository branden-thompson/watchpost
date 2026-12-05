//go:build !windows

// A check of the repository, not of the binary: the four Unix legs run it,
// and Windows runs the product's tests (0.19.6 D-119).

package main

// Quality pass Q2 (JD-4, JD-5): docs/where-things-happen.md names symbols
// as `path/file.go:Func`; this test opens every one and checks the function
// (or method) is declared there, so the flow map cannot drift from the code.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/branden-thompson/watchpost/platform/declset"
)

// symbolRef matches both forms the pages use: `path/file.go:Func` and the
// package-scoped `path/pkg:Func`.
//
// THE `.go` IS OPTIONAL, and it has to be: made mandatory, 12 of the flow map's
// 163 refs go invisible to this test (R-13). The page's own header promises it
// "cannot drift silently", so a ref this pattern cannot see makes the reader's
// stated reason to trust the page false.
var symbolRef = regexp.MustCompile("`([a-z0-9_/]+(?:\\.go)?):([A-Za-z_][A-Za-z0-9_]*)`")

// declares reports whether src declares sym as a function or a method.
func declares(src, sym string) bool {
	return strings.Contains(src, "func "+sym+"(") ||
		regexp.MustCompile(`func \([^)]*\) `+sym+`\(`).MatchString(src)
}

// sourcesFor is the Go source a ref points at: one file, or every file in the
// package when the ref names a package rather than a file.
func sourcesFor(root, ref string) ([]string, error) {
	if strings.HasSuffix(ref, ".go") {
		b, err := os.ReadFile(filepath.Join(root, ref))
		if err != nil {
			return nil, err
		}
		return []string{string(b)}, nil
	}
	entries, err := os.ReadDir(filepath.Join(root, ref))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, ref, e.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, string(b))
	}
	return out, nil
}

func TestWhereThingsHappenNamesRealSymbols(t *testing.T) {
	root := filepath.Join("..", "..")
	raw, err := os.ReadFile(filepath.Join(root, "docs", "where-things-happen.md"))
	if err != nil {
		t.Fatal(err)
	}
	refs := symbolRef.FindAllStringSubmatch(string(raw), -1)
	if len(refs) < 30 {
		t.Fatalf("the flow map should name at least 30 symbols, found %d", len(refs))
	}
	sources := map[string][]string{}
	pkgRefs := 0
	for _, m := range refs {
		where, sym := m[1], m[2]
		if !strings.HasSuffix(where, ".go") {
			pkgRefs++
		}
		srcs, ok := sources[where]
		if !ok {
			var err error
			if srcs, err = sourcesFor(root, where); err != nil {
				t.Errorf("%s: %v", where, err)
				continue
			}
			sources[where] = srcs
		}
		found := false
		for _, src := range srcs {
			if declares(src, sym) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s does not declare %s", where, sym)
		}
	}
	// THE WIDENING IS ITSELF PINNED. If the package-scoped form stops being
	// matched, this test quietly checks only the file-scoped refs, and
	// nothing says so.
	if pkgRefs == 0 {
		t.Error("no package-scoped `pkg:Symbol` ref was matched; the regex has narrowed back " +
			"and part of the flow map is unchecked again")
	}
}

// declaredIn is every top-level name a Go file declares: its functions, its
// methods, and its types, constants and variables. A cost may sit on any of
// them (`RecentCap` is a constant).
func declaredIn(path string) (map[string]bool, error) {
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, d := range f.Decls {
		switch x := d.(type) {
		case *ast.FuncDecl:
			names[x.Name.Name] = true
		case *ast.GenDecl:
			for _, sp := range x.Specs {
				switch s := sp.(type) {
				case *ast.TypeSpec:
					names[s.Name.Name] = true
				case *ast.ValueSpec:
					for _, n := range s.Names {
						names[n.Name] = true
					}
				}
			}
		}
	}
	return names, nil
}

// docs/accepted-costs.md names its sites the same way the flow map does, and
// is checked the same way — a decision that points at a function nobody can
// find is a decision nobody can honour.
//
// The page exists so a measured, chosen cost is not re-derived as a bug and
// "fixed" in a later release. The test only pins the symbols; the reason each
// entry stands, and the trigger that would re-open it, are prose and stay prose.
func TestAcceptedCostsNamesRealSymbols(t *testing.T) {
	root := filepath.Join("..", "..")
	raw, err := os.ReadFile(filepath.Join(root, "docs", "accepted-costs.md"))
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	refs := symbolRef.FindAllStringSubmatch(body, -1)
	if len(refs) < 8 {
		t.Fatalf("the register should name at least 8 sites, found %d", len(refs))
	}
	for _, m := range refs {
		file, sym := m[1], m[2]
		names, err := declaredIn(filepath.Join(root, file))
		if err != nil {
			t.Errorf("%s: %v", file, err)
			continue
		}
		if !names[sym] {
			t.Errorf("%s does not declare %s", file, sym)
		}
	}
	// EVERY ENTRY MUST SAY WHAT WOULD RE-OPEN IT. An accepted cost with no
	// stated trigger is not a decision, it is a shrug — and the next reader has
	// no route back other than re-arguing it from scratch.
	entries := strings.Count(body, "\n## ") - strings.Count(body, "\n## Older accepted non-decisions")
	if triggers := strings.Count(body, "**What would re-open it.**"); triggers != entries {
		t.Errorf("%d entries but %d re-open triggers — every accepted cost states its own way back", entries, triggers)
	}
}

// testRef matches a test named in prose: a backticked identifier beginning
// `Test`, which is the only form follow-ups.md uses to cite its evidence.
var testRef = regexp.MustCompile("`(Test[A-Za-z0-9_]+)`")

// A FOLLOW-UP'S CITED TEST EXISTS (FR-8).
//
// THE ROW IS THE CLAIM AND THE TEST IS THE EVIDENCE. A row reading CLOSED and
// citing a test that no longer exists is worse than an open row: it says the
// property is pinned, so nobody looks, and the pin is gone.
//
// IT CHECKS EXISTENCE, NOT RELEVANCE. Whether the test still asserts what the
// row claims is a reader's judgement and stays one; a name that resolves to
// nothing at all is a fact, and facts are what a gate can hold.
func TestFollowUpsCiteTestsThatExist(t *testing.T) {
	root := filepath.Join("..", "..")
	raw, err := os.ReadFile(filepath.Join(root, "06_docs", "follow-ups.md"))
	if err != nil {
		t.Fatal(err)
	}
	cited := testRef.FindAllStringSubmatch(string(raw), -1)
	if len(cited) < 10 {
		t.Fatalf("follow-ups.md should cite at least 10 tests, found %d: the page has stopped "+
			"naming its evidence, or this pattern no longer matches how it does", len(cited))
	}
	have := testNames(t, root)
	for _, m := range cited {
		if !have[m[1]] {
			t.Errorf("follow-ups.md cites %s and no such test exists.\n"+
				"A row citing a test that is gone reads as pinned and is not — re-point the row "+
				"at the test that carries the property now, or reopen it.", m[1])
		}
	}
}

// testNames is every `func TestX` in the tree, less the vendored kit.
func testNames(t *testing.T, root string) map[string]bool {
	t.Helper()
	re := regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9_]+)\(`)
	out := map[string]bool{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// third_party is somebody else's tests; .git is not source.
			if n := d.Name(); n == "third_party" || n == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range re.FindAllStringSubmatch(string(src), -1) {
			out[m[1]] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatal("no tests found in the tree; this check measures nothing")
	}
	return out
}

// THE ROSTER NAMES TESTS THAT EXIST (F-142). BUILD exit is judged on gates.md,
// and a row naming a test that has been renamed or deleted reads as pinned and
// is not. A
// gone test may be named in exactly two places: struck through (`~~Test…~~`),
// or in the "Roster reconciliation" section, which is the ledger of what
// replaced what. Everywhere else, a name must resolve to a `func Test…(`.
func TestTheRosterCitesTestsThatExist(t *testing.T) {
	root := filepath.Join("..", "..")
	raw, err := os.ReadFile(filepath.Join(root, "06_docs", "02_features", "0.16.0-broadcaster-ui", "07-readiness", "gates.md"))
	if err != nil {
		t.Fatal(err)
	}
	have := testNames(t, root)
	struck := regexp.MustCompile("~~[^~\n]*~~")
	var cited, missing int
	inReconciliation := false
	for _, line := range strings.Split(string(raw), "\n") { // bounded by the roster (P10-02)
		if strings.HasPrefix(line, "## ") {
			inReconciliation = strings.Contains(line, "Roster reconciliation")
		}
		if inReconciliation {
			continue
		}
		for _, m := range testRef.FindAllStringSubmatch(struck.ReplaceAllString(line, ""), -1) { // bounded by the line (P10-02)
			cited++
			if !have[m[1]] {
				missing++
				t.Errorf("gates.md names %s and no such test exists. Strike it through with its successor beside it, "+
					"or move it to the reconciliation ledger — a live row naming a gone test reads as pinned and is not.", m[1])
			}
		}
	}
	if cited < 50 {
		t.Fatalf("the roster cites %d tests; the pattern has stopped matching how it names them", cited)
	}
}

// EVERY RATIFIED P10 ROW NAMES CODE THAT EXISTS (F-140). A ratified exemption
// whose file or symbol is gone addresses nothing — it is an UNGUARDED rule
// wearing a ratification — and the narrowing script cannot see it because the
// finding it matched is gone too. This reads the public mirror, the one record
// of what was ratified, and asks the tree.
func TestEveryRatifiedP10RowNamesCodeThatExists(t *testing.T) {
	root := filepath.Join("..", "..")
	raw, err := os.ReadFile(filepath.Join(root, "06_docs", "p10-ledger.md"))
	if err != nil {
		t.Fatal(err)
	}
	row := regexp.MustCompile("(?m)^\\| `([^`]+)` \\| `([^`]+)` \\| ")
	rows := row.FindAllStringSubmatch(string(raw), -1)
	if len(rows) < 50 {
		t.Fatalf("the ledger mirror has %d rows; the pattern has stopped matching how it writes them", len(rows))
	}
	for _, m := range rows { // bounded by the ledger (P10-02)
		file, symbol := m[1], m[2]
		info, err := os.Stat(filepath.Join(root, file))
		if err != nil {
			t.Errorf("a ratified row names `%s` · `%s`, and no such file exists. Delete the row from the local "+
				"ledger and regenerate the mirror — a ratification of nothing guards nothing.", file, symbol)
			continue
		}
		if symbol == "package" || info.IsDir() {
			continue
		}
		body, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}
		if !holdsSymbol(body, symbol) {
			t.Errorf("a ratified row names `%s` · `%s`, and %s no longer holds that identifier. Delete the row "+
				"from the local ledger and regenerate the mirror; if the code moved, re-present it.", file, symbol, file)
		}
	}
}

// holdsSymbol reports whether a file holds a ledger row's symbol as the P10
// checker names it (D-222): `Receiver.Name` is a method of that name on that
// receiver, pointer or value, generic or not; a bare name is the identifier.
func holdsSymbol(body []byte, symbol string) bool {
	recv, name, method := strings.Cut(symbol, ".")
	if !method {
		return regexp.MustCompile(`\b` + regexp.QuoteMeta(symbol) + `\b`).Match(body)
	}
	decl := `(?m)^func \(\w*\s*\*?` + regexp.QuoteMeta(recv) + `(\[[^\]]*\])?\) ` + regexp.QuoteMeta(name) + `\b`
	return regexp.MustCompile(decl).Match(body)
}

// A METHOD ROW NAMES ITS RECEIVER (D-222): `Router.Init` is held by Router's
// Init, never by another type's Init or by the words in a comment.
func TestAMethodRowNamesItsReceiver(t *testing.T) {
	src := []byte("package x\n\nfunc (r Router) Init() {}\nfunc (d *Dashboard) View() string { return \"\" }\nfunc (m *Memo[K, V]) Get(k K) {}\n// Engine.watchClip, in a comment\nfunc helper() {}\n")
	for symbol, want := range map[string]bool{
		"Router.Init": true, "Dashboard.View": true, "Memo.Get": true, "helper": true,
		"Engine.watchClip": false, "Router.View": false, "Dashboard.Init": false, "missing": false,
	} {
		if got := holdsSymbol(src, symbol); got != want {
			t.Errorf("holdsSymbol(%q) = %v, want %v", symbol, got, want)
		}
	}
}

// TestEveryFileIsInItsPackagesMap is 0.19.5 Q9.1 (JM-10): modes/tty's and
// app's doc.go each map their files by what they own, and a map that is not
// held goes stale. Every non-test file matches a row's name or prefix, and
// every row names at least one file that exists.
//
// THE PACKAGES ARE DERIVED (0.19.6 TG-2, RX-9): every package under the two
// trees 0.19.6 splits carries a doc.go with its file map, so a package a batch
// creates is held the moment it exists, not when someone remembers to add it
// here. The two packages that exist at 0.19.6 B0 are the floor.
func TestEveryFileIsInItsPackagesMap(t *testing.T) {
	root := filepath.Join("..", "..")
	pkgs := splitTreePackages(t, root)
	for _, must := range []string{"app", "modes/tty"} {
		if !slices.Contains(pkgs, must) {
			t.Fatalf("the derived packages %v lack %s; the walk is broken", pkgs, must)
		}
	}
	for _, pkg := range pkgs {
		doc, err := os.ReadFile(filepath.Join(root, pkg, "doc.go"))
		if err != nil {
			t.Errorf("%s has no doc.go: every package under app and modes/tty maps its files by what they own", pkg)
			continue
		}
		var patterns []string
		for _, line := range strings.Split(string(doc), "\n") {
			if strings.HasPrefix(line, "//\t") {
				for _, m := range mapEntry.FindAllStringSubmatch(line, -1) {
					patterns = append(patterns, m[1])
				}
			}
		}
		if len(patterns) < 10 && (pkg == "app" || pkg == "modes/tty") || len(patterns) == 0 {
			t.Fatalf("%s/doc.go maps %d names; its table has narrowed or moved", pkg, len(patterns))
		}
		entries, err := os.ReadDir(filepath.Join(root, pkg))
		if err != nil {
			t.Fatal(err)
		}
		used := map[string]bool{}
		for _, e := range entries {
			name := e.Name()
			if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == "doc.go" {
				continue
			}
			matched := false
			for _, p := range patterns {
				if p == name || strings.HasSuffix(p, "*") && strings.HasPrefix(name, strings.TrimSuffix(p, "*")) {
					matched, used[p] = true, true
				}
			}
			if !matched {
				t.Errorf("%s/%s is in no row of %s/doc.go: add it to the row that owns what it does", pkg, name, pkg)
			}
		}
		for _, p := range patterns {
			if !used[p] {
				t.Errorf("%s/doc.go names `%s`, which matches no file: the map has gone stale", pkg, p)
			}
		}
	}
}

// splitTreePackages lists, relative to root, every directory under app and
// modes/tty that holds a non-test Go file, sorted.
func splitTreePackages(t *testing.T, root string) []string {
	t.Helper()
	seen := map[string]bool{}
	for _, tree := range []string{"app", "modes/tty"} {
		paths, err := declset.SourcePaths(filepath.Join(root, tree))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range paths {
			rel, err := filepath.Rel(root, filepath.Dir(p))
			if err != nil {
				t.Fatal(err)
			}
			seen[filepath.ToSlash(rel)] = true
		}
	}
	var out []string
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// mapEntry is a backticked file name or prefix in a doc.go's map.
var mapEntry = regexp.MustCompile("`([a-z0-9_]+(?:\\.go|\\*))`")

// TestEveryPackageOfTheTwoTreesHasARow (red team BQ 1.4): docs/architecture.md,
// which README's "Start here" sends a newcomer to first, has a row for every
// package under modes/tty and app, test support included, so a package the
// split adds is on the map the day it lands.
func TestEveryPackageOfTheTwoTreesHasARow(t *testing.T) {
	page, err := os.ReadFile("../../docs/architecture.md")
	if err != nil {
		t.Fatal(err)
	}
	packages := 0
	for _, root := range []string{"modes/tty", "app"} { // the two trees (P10-02)
		err := filepath.WalkDir(filepath.Join("../..", root), func(path string, d fs.DirEntry, err error) error {
			if err != nil || !d.IsDir() {
				return err
			}
			if d.Name() == "testdata" {
				return filepath.SkipDir
			}
			gos, _ := filepath.Glob(filepath.Join(path, "*.go"))
			if len(gos) == 0 {
				return nil
			}
			packages++
			rel, _ := filepath.Rel("../..", path)
			rel = filepath.ToSlash(rel)
			if !strings.Contains(string(page), "| `"+rel+"`") && !strings.Contains(string(page), "| `"+rel+"/`") {
				t.Errorf("docs/architecture.md has no row for %s", rel)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if packages < 10 { // eleven today
		t.Fatalf("COULD NOT RUN: %d packages found under the two trees", packages)
	}
}
