//go:build !windows

package main

// runselector_test.go — every `go test -run` in a recipe selects a test that
// builds where the recipe runs it (FR-8). Moved from gates_test.go whole, so
// no file newly passes 1,000 lines (0.19.6 D-130).

import (
	"fmt"
	"go/build/constraint"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/branden-thompson/watchpost/tools/gateoracle"
)

// runSelector is one `go test -run` in a recipe: the target it belongs to, the
// pattern as the shell hands it to go, and the package directories it names,
// relative to the repository root ("..." suffixed for a subtree).
type runSelector struct {
	target, pattern string
	pkgs            []string
	bench           bool
	tags            []string // the recipe's -tags
	race            bool     // the recipe's -race, which sets the race tag
}

// tagsFlag is `-tags` with its list, comma-separated.
var tagsFlag = regexp.MustCompile(`-tags[= ]+(\S+)`)

// declaredTest is a test function and its file's build constraint; nil for
// a file with none.
type declaredTest struct {
	name  string
	build constraint.Expr
}

// platformTag says whether a build tag is one a recipe meets wherever it
// runs: a test constrained to the platforms the gates run on is built by them.
func platformTag(tag string) bool {
	switch tag {
	case "darwin", "linux", "unix", "amd64", "arm64":
		return true
	}
	return false
}

// builds says whether a test's file is built by the selector's command: its
// constraint met by the recipe's -tags, -race, and the platform (RC-9).
func (sel runSelector) builds(test declaredTest) bool {
	if test.build == nil {
		return true // no constraint: always built
	}
	return test.build.Eval(func(tag string) bool {
		return slices.Contains(sel.tags, tag) || (tag == "race" && sel.race) || platformTag(tag)
	})
}

// runFlag is `-run` with its pattern quoted either way or bare.
var runFlag = regexp.MustCompile(`-run[= ]+(?:'([^']*)'|"([^"]*)"|(\S+))`)

// selectorOf is the -run pattern of target's recipe.
func selectorOf(t *testing.T, m *buildModel, target string) string {
	t.Helper()
	for _, sel := range m.runSelectors() { // bounded by the selectors (P10-02)
		if sel.target == target {
			return sel.pattern
		}
	}
	t.Fatalf("COULD NOT RUN — %s names no -run pattern", target)
	return ""
}

// runSelectors is every `go test -run` in the Makefile, in target order.
func (m *buildModel) runSelectors() []runSelector {
	var out []runSelector
	for _, name := range sorted(slices.Collect(maps.Keys(m.targets))) { // bounded by the Makefile (P10-02)
		for _, c := range m.targets[name].cmds { // bounded by the recipe (P10-02)
			if !c.isGoTest() {
				continue
			}
			mm := runFlag.FindStringSubmatch(c.text)
			if mm == nil {
				continue
			}
			sel := runSelector{
				target:  name,
				pattern: strings.ReplaceAll(mm[1]+mm[2]+mm[3], "$$", "$"), // make's $$ is the shell's $
				bench:   strings.Contains(c.text, "-bench"),
				race:    strings.Contains(c.text, " -race"),
			}
			if tm := tagsFlag.FindStringSubmatch(c.text); tm != nil {
				sel.tags = strings.Split(strings.Trim(tm[1], `'"`), ",")
			}
			// The command ends at a pipe with a space on each side; a bar inside
			// a -run pattern, alloc-budget's alternation, has none.
			for _, f := range strings.Fields(strings.SplitN(c.text, " | ", 2)[0]) { // bounded by the command (P10-02)
				if strings.HasPrefix(f, "./") {
					sel.pkgs = append(sel.pkgs, strings.TrimSuffix(strings.TrimPrefix(f, "./"), "/"))
				}
			}
			out = append(out, sel)
		}
	}
	return out
}

// inPackages says whether dir is one of pkgs, a subtree ("x/...") counting
// every directory under x and "..." every directory.
func inPackages(dir string, pkgs []string) bool {
	for _, p := range pkgs { // bounded by the recipe's packages (P10-02)
		switch {
		case p == "...":
			return true
		case strings.HasSuffix(p, "/..."):
			root := strings.TrimSuffix(p, "/...")
			if dir == root || strings.HasPrefix(dir, root+"/") {
				return true
			}
		case dir == p:
			return true
		}
	}
	return false
}

// assertEveryRunSelectsATest: every `-run` in a recipe selects at least one
// test in the packages that recipe names and builds. tests maps a package
// directory to the test functions declared in it, each with its file's build
// constraint: a test the recipe's tags do not build is not selected (RC-9).
//
// A -run THAT SELECTS NOTHING EXITS 0. Rename the test, or move it to another
// package, and the gate runs zero tests and reports green (FR-11.3). Only the
// top level of the pattern is matched, as go matches it against a test name;
// `^$` beside -bench selects no test by design and is not a gate's selector.
func assertEveryRunSelectsATest(t reporter, m *buildModel, tests map[string][]declaredTest) {
	t.Helper()
	sels := m.runSelectors()
	if len(sels) == 0 {
		t.Fatalf("COULD NOT RUN — no recipe runs `go test -run`; the Makefile shape has changed and " +
			"this check has lost its subject")
	}
	for _, sel := range sels { // bounded by the selectors (P10-02)
		top := strings.SplitN(sel.pattern, "/", 2)[0]
		if sel.bench && top == "^$" {
			continue
		}
		re, err := regexp.Compile(top)
		if err != nil {
			t.Errorf("%s: -run %q does not compile: %v", sel.target, sel.pattern, err)
			continue
		}
		if len(sel.pkgs) == 0 {
			t.Errorf("%s: -run %q names no package this check can read", sel.target, sel.pattern)
			continue
		}
		var matched int
		for dir, names := range tests { // bounded by the tree (P10-02)
			if !inPackages(dir, sel.pkgs) {
				continue
			}
			for _, n := range names { // bounded by the package (P10-02)
				if re.MatchString(n.name) && sel.builds(n) {
					matched++
				}
			}
		}
		if matched == 0 {
			t.Errorf("%s: -run %q selects no test its build tags %v build in %v. A selector that reaches nothing runs zero "+
				"tests and exits 0, so the gate passes by asking nothing.", sel.target, sel.pattern, sel.tags, sel.pkgs)
		}
	}
}

// EVERY -run IN THE MAKEFILE SELECTS A TEST, in the packages its recipe names.
func TestEveryRunSelectorSelectsATest(t *testing.T) {
	m := loadBuildModel(t)
	m.mustRun(t)
	assertEveryRunSelectsATest(t, m, testsByDir(t, "../.."))
}

// testsByDir maps each package directory under root, relative and
// slash-separated, to the test functions its _test.go files declare, each
// with its file's build constraint (RC-9).
func testsByDir(t *testing.T, root string) map[string][]declaredTest {
	t.Helper()
	re := regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9_]+)\(`)
	buildLine := regexp.MustCompile(`(?m)^//go:build .*$`)
	out := map[string][]declaredTest{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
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
		rel, err := filepath.Rel(root, filepath.Dir(p))
		if err != nil {
			return err
		}
		dir := filepath.ToSlash(rel)
		var build constraint.Expr
		if line := buildLine.FindString(string(src)); line != "" {
			if build, err = constraint.Parse(line); err != nil {
				return fmt.Errorf("%s: its build constraint does not read: %w", p, err)
			}
		}
		for _, mm := range re.FindAllStringSubmatch(string(src), -1) { // bounded by the file (P10-02)
			out[dir] = append(out[dir], declaredTest{name: mm[1], build: build})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) < 10 {
		t.Fatalf("COULD NOT RUN — found tests in %d package(s) under %s", len(out), root)
	}
	return out
}

// THE PROPERTY CATCHES A SELECTOR THAT REACHES NOTHING, and passes one that
// reaches its tests. The base fixture's alloc-budget selects `AllocBudget`
// across ./...; quality-bench's `^$` beside -bench is a benchmark run that
// selects no test by design.
func TestTheRunSelectorGuardCatchesAnEmptySelection(t *testing.T) {
	property, err := constraint.Parse("//go:build property")
	if err != nil {
		t.Fatal(err)
	}
	race, err := constraint.Parse("//go:build race")
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string][]declaredTest{"x": {{name: "TestAllocBudgetOne"}}, "y": {{name: "TestOther"}}, "z": {{name: "TestTaggedOne", build: property}}, "r": {{name: "TestRaceOnly", build: race}}}
	cases := []struct {
		name   string
		mk     func(string) string
		caught bool
	}{
		{"the base fixture", gateoracle.Same, false},
		{"a pattern that matches no test",
			gateoracle.Sub("-run 'AllocBudget' ./...", "-run 'AllocBugdet' ./..."), true},
		{"a pattern matching a test only in a package the recipe does not name",
			gateoracle.Sub("-run 'AllocBudget' ./...", "-run 'AllocBudget' ./y"), true},
		{"an anchored pattern with make's doubled dollar",
			gateoracle.Sub("-run 'AllocBudget' ./...", "-run '^TestAllocBudgetOne$$' ./x"), false},
		{"a tagged test the recipe builds without its tag (RC-9)",
			gateoracle.Sub("-run 'AllocBudget' ./...", "-run 'TaggedOne' ./z"), true},
		{"a tagged test the recipe builds with its tag",
			gateoracle.Sub("-run 'AllocBudget' ./...", "-tags property -run 'TaggedOne' ./z"), false},
		{"a race-only test the recipe runs without -race (R3C-12)",
			gateoracle.Sub("-run 'AllocBudget' ./...", "-run 'RaceOnly' ./r"), true},
		{"a race-only test the recipe runs with -race",
			gateoracle.Sub("-run 'AllocBudget' ./...", "-race -run 'RaceOnly' ./r"), false},
	}
	for _, c := range cases { // bounded by the case table (P10-02)
		t.Run(c.name, func(t *testing.T) {
			mk := c.mk(gateoracle.BaseMakefile)
			if anchor := gateoracle.MissingAnchor(mk); anchor != "" {
				t.Fatalf("the case's anchor is not in the base fixture: %q", anchor)
			}
			m := newBuildModel(mk, baseWorkflow, gateoracle.BaseRequired)
			fired, said := gateoracle.VerdictOf(func(r reporter) { assertEveryRunSelectsATest(r, m, tests) })
			switch {
			case c.caught && !fired:
				t.Errorf("SURVIVED — a -run that selects nothing passed the guard")
			case !c.caught && fired:
				t.Errorf("FALSE POSITIVE:\n  %s", strings.Join(said, "\n  "))
			}
		})
	}
}
