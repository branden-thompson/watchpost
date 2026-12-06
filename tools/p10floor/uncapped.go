package main

// uncapped.go — the linter leg without its caps (0.19.6 D-158). The harness
// runs golangci-lint with its default caps, 50 issues per linter and 3 per
// identical text, before it keeps the findings in the release's diff, so a
// new finding can be dropped unseen (0.19.6 F-251). This runs the same
// linters with both caps off, golangci-p10.yml, in every Go root, keeps each
// finding whose declaration the diff touches, and refuses any that no ledger
// row covers by file, enclosing symbol and rule, as the harness keys a row.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// issue is one golangci-lint finding, its file relative to the repository.
type issue struct {
	linter, file, text string
	line               int
}

// key is how a ledger row names what it exempts.
type key struct{ file, symbol, rule string }

// linterRule is the rule each P10 linter's findings belong to, as the
// harness routes them.
func linterRule(linter string) string {
	switch linter {
	case "funlen", "gocyclo":
		return smallFunctions
	case "forbidigo":
		return "P10-01-CONTROL-FLOW"
	case "errcheck", "unparam":
		return "P10-07-CHECKED-RETURNS"
	case "gochecknoglobals", "ineffassign", "wastedassign":
		return "P10-06-MINIMAL-SCOPE"
	case "depguard":
		return "P10-09-POINTER-DISCIPLINE"
	}
	return ""
}

// lintRoot runs the uncapped linters in one Go root and is their findings.
func lintRoot(repo, root, config string) ([]issue, error) {
	cmd := exec.Command("golangci-lint", "run", "--config", config, "--output.json.path", "stdout", "--show-stats=false", "./...")
	cmd.Dir = filepath.Join(repo, root)
	out, err := cmd.Output()
	if len(out) == 0 {
		return nil, fmt.Errorf("golangci-lint in %s printed nothing: %v", root, err)
	}
	var payload struct {
		Issues []struct {
			FromLinter, Text string
			Pos              struct {
				Filename string
				Line     int
			}
		}
	}
	if err := json.NewDecoder(bytes.NewReader(out)).Decode(&payload); err != nil {
		return nil, fmt.Errorf("golangci-lint in %s: %v", root, err)
	}
	var issues []issue
	for _, is := range payload.Issues { // bounded by the run's findings (P10-02)
		if is.FromLinter == "typecheck" {
			return nil, fmt.Errorf("golangci-lint in %s could not load a package, so it read nothing there: %s", root, is.Text)
		}
		issues = append(issues, issue{is.FromLinter, filepath.ToSlash(filepath.Join(root, is.Pos.Filename)), is.Text, is.Pos.Line})
	}
	return issues, nil
}

// changedLines is the lines of each Go file the diff from base adds or
// changes in the working tree; a file new since base is wholly changed.
func changedLines(repo, base string) (map[string][][2]int, error) {
	if base == "" {
		return nil, fmt.Errorf("the P10 report names no base, so the diff it judged is unknown")
	}
	out, err := exec.Command("git", "-C", repo, "diff", "-U0", "-M", "--no-color", base, "--", "*.go").Output()
	if err != nil {
		return nil, fmt.Errorf("git diff %s: %v", base, err)
	}
	hunk := regexp.MustCompile(`^@@ -[0-9,]+ \+([0-9]+)(?:,([0-9]+))? @@`)
	lines := map[string][][2]int{}
	file := ""
	for _, l := range strings.Split(string(out), "\n") { // bounded by the diff (P10-02)
		if strings.HasPrefix(l, "+++ ") {
			file, _ = strings.CutPrefix(l, "+++ b/") // "" for a deleted file, whose hunks add nothing
			continue
		}
		m := hunk.FindStringSubmatch(l)
		if m == nil || file == "" {
			continue
		}
		start, _ := strconv.Atoi(m[1])
		n := 1
		if m[2] != "" {
			n, _ = strconv.Atoi(m[2])
		}
		if n > 0 {
			lines[file] = append(lines[file], [2]int{start, start + n - 1})
		}
	}
	return lines, nil
}

// enclosing is the declaration a line sits in: its span and its symbol as the
// harness names it, a function's name, a method's "Recv.Name", or "package".
func enclosing(path string, line int) (from, to int, symbol string, err error) {
	if line <= 0 {
		return 0, 0, "", fmt.Errorf("%s: a finding at line %d, which no declaration holds", path, line)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	if err != nil {
		return 0, 0, "", err
	}
	for _, d := range f.Decls { // bounded by the file (P10-02)
		from, to = fset.Position(d.Pos()).Line, fset.Position(d.End()).Line
		if line < from || line > to {
			continue
		}
		if fd, ok := d.(*ast.FuncDecl); ok {
			symbol, named := funcSymbol(fd)
			if !named {
				return 0, 0, "", fmt.Errorf("%s:%d: a method whose receiver this cannot name as the harness does", path, line)
			}
			return from, to, symbol, nil
		}
		return from, to, "package", nil
	}
	return line, line, "package", nil
}

// funcSymbol is a function's name, or a method's receiver base type and name,
// and false for a receiver it cannot name.
func funcSymbol(fd *ast.FuncDecl) (string, bool) {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return fd.Name.Name, true
	}
	expr := fd.Recv.List[0].Type
	for range 4 { // bounded: *T, T[P] and *T[P] unwrap in at most two steps (P10-02)
		switch t := expr.(type) {
		case *ast.StarExpr:
			expr = t.X
		case *ast.IndexExpr:
			expr = t.X
		case *ast.IndexListExpr:
			expr = t.X
		case *ast.Ident:
			return t.Name + "." + fd.Name.Name, true
		}
	}
	return "", false
}

// touches says whether a span holds any of the changed lines.
func touches(changed [][2]int, from, to int) bool {
	for _, c := range changed { // bounded by the file's hunks (P10-02)
		if c[0] <= to && c[1] >= from {
			return true
		}
	}
	return false
}

// ledgerKeys is the file, symbol and rule of every row of the ledger.
func ledgerKeys(path string) (map[key]bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	keys := map[key]bool{}
	var k key
	for _, line := range strings.Split(string(b), "\n") { // bounded by the ledger (P10-02)
		switch {
		case strings.HasPrefix(line, "- file: "):
			k = key{file: strings.TrimPrefix(line, "- file: ")}
		case strings.HasPrefix(line, "  symbol: "):
			k.symbol = strings.TrimPrefix(line, "  symbol: ")
		case strings.HasPrefix(line, "  rule_id: "):
			k.rule = strings.TrimPrefix(line, "  rule_id: ")
			if k.file == "" || k.symbol == "" || k.rule == "" {
				return nil, fmt.Errorf("%s: a row with no file, symbol or rule before %q, which would key nothing the harness keys", path, line)
			}
			keys[k] = true
		}
	}
	if len(keys) < 100 {
		return nil, fmt.Errorf("%s holds %d rows: not the ledger", path, len(keys))
	}
	return keys, nil
}

// uncovered is each finding in a declaration the diff touches that no row
// covers, with the number judged; a finding the harness does not route to a
// rule is one too.
func uncovered(repo string, issues []issue, changed map[string][][2]int, rows map[key]bool) (judged int, out []string, err error) {
	for _, is := range issues { // bounded by the findings (P10-02)
		outside := filepath.IsAbs(is.file) || strings.HasPrefix(is.file, "../")
		if outside {
			return 0, nil, fmt.Errorf("%s: a finding outside the repository, which no diff path can match: the linter's paths are not relative to its root", is.file)
		}
		hunks, ok := changed[is.file]
		if !ok {
			continue
		}
		from, to, symbol, perr := enclosing(filepath.Join(repo, is.file), is.line)
		if perr != nil {
			return 0, nil, perr
		}
		if !touches(hunks, from, to) {
			continue
		}
		judged++
		rule := linterRule(is.linter)
		if rule == "" || !rows[key{is.file, symbol, rule}] {
			out = append(out, fmt.Sprintf("%s:%d %s (%s, %s): %s - no ledger row covers it; the harness's capped run may not have shown it (0.19.6 D-158)", is.file, is.line, symbol, is.linter, rule, is.text))
		}
	}
	return judged, out, nil
}

// uncappedFaults runs the uncapped leg over the repository and every declared
// root, against the diff from base.
func uncappedFaults(repo, base, ledger string, roots []string) (judged int, out []string, err error) {
	config, err := filepath.Abs(filepath.Join(repo, "tools", "p10floor", "golangci-p10.yml"))
	if err != nil {
		return 0, nil, err
	}
	changed, err := changedLines(repo, base)
	if err != nil {
		return 0, nil, err
	}
	rows, err := ledgerKeys(ledger)
	if err != nil {
		return 0, nil, err
	}
	var issues []issue
	for _, root := range append([]string{"."}, roots...) { // bounded by the roots (P10-02)
		found, err := lintRoot(repo, root, config)
		if err != nil {
			return 0, nil, err
		}
		issues = append(issues, found...)
	}
	if len(issues) <= 50 {
		return 0, nil, fmt.Errorf("the uncapped leg read %d findings, no more than one capped linter shows: it did not run uncapped", len(issues))
	}
	return uncovered(repo, issues, changed, rows)
}

// uncappedSelfTest proves the matching can fail on a planted file: a covered
// finding passes; one with no row, one under another symbol and one from an
// unrouted linter are refused; one outside the diff is not judged.
func uncappedSelfTest() error {
	dir, err := os.MkdirTemp("", "p10floor")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	src := "package p\n\nvar table = []int{1}\n\nfunc f() {}\n\ntype T struct{}\n\nfunc (t *T) m() {}\n"
	if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte(src), 0o600); err != nil {
		return err
	}
	changed := map[string][][2]int{"p.go": {{3, 3}, {9, 9}}}
	rows := map[key]bool{{"p.go", "package", "P10-06-MINIMAL-SCOPE"}: true, {"p.go", "f", smallFunctions}: true}
	issues := []issue{
		{"gochecknoglobals", "p.go", "table is a global variable", 3},
		{"funlen", "p.go", "Function 'f' has too many statements", 5},
		{"funlen", "p.go", "Function 'm' has too many statements", 9},
		{"gocyclo", "p.go", "cyclomatic complexity 16 of func `(*T).m`", 9},
		{"nilerr", "p.go", "an unrouted linter", 3},
	}
	judged, out, err := uncovered(dir, issues, changed, rows)
	if err != nil {
		return err
	}
	if judged != 4 || len(out) != 3 || !strings.Contains(out[0], "T.m") {
		return fmt.Errorf("five planted findings: %d judged, uncovered %v; want 4 judged and T.m's two and the unrouted one uncovered", judged, out)
	}
	return nil
}
