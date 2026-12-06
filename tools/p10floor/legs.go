package main

// legs.go — whether the report's tool legs looked: every golangci-lint leg read
// something, one per Go root; the repository root's staticcheck leg read at
// least what it reads today; and every nested module the harness skipped is a
// root of its own (0.19.6 D-150, D-154).

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// staticcheckFloor is what the repository root's staticcheck leg reads at
// 0.19.6's BUILD close: SA1019 in platform/lineup/effectset_test.go and two
// in third_party/go-studs (S1000 in animated_spinner.go, U1000 in
// data_table_row.go), none in the release's diff and so none a ledger row
// can hold. A leg that reads fewer did not look. A commit that fixes one of
// the three lowers this with it (0.19.6 A-124).
const staticcheckFloor = 3

// versionFault is the first P10 linter on the path at a version other than
// the one the ledger's findings were ratified against, "" when both match.
// The harness runs the ones it finds on the path, shared with every project
// on the machine, and a reinstall there changed what P10 saw mid-release
// (0.19.6 D-150): a run on any other version refuses until the HUM LEAD has
// seen what the new one reads (A-124).
func versionFault() string {
	pinned := map[string][]string{
		"has version 2.15.0 ":   {"golangci-lint", "version"},
		"staticcheck 2026.2.2 ": {"staticcheck", "-version"},
	}
	for want, argv := range pinned { // bounded by the two linters (P10-02)
		got, err := exec.Command(argv[0], argv[1:]...).CombinedOutput()
		matches := strings.Contains(string(got), want)
		if err != nil || !matches {
			return fmt.Sprintf("p10floor: %s on the path is not the version the ledger was ratified against (%q): %s (0.19.6 A-124)", argv[0], strings.TrimSpace(want), strings.TrimSpace(string(got)))
		}
	}
	return ""
}

// legFaults is each reason the report's legs cannot be trusted: a
// golangci-lint leg missing, skipped or reading nothing, one leg short of a
// leg per Go root, the root's staticcheck leg reading under its floor, and a
// skipped nested module that is not a declared root.
func legFaults(tools []toolRun, roots []string) []string {
	rawCount := regexp.MustCompile(`^([0-9]+) raw finding`)
	var out []string
	linters, checks := 0, 0
	for _, r := range tools { // bounded by the report (P10-02)
		raw := -1
		if m := rawCount.FindStringSubmatch(r.Detail); m != nil {
			raw, _ = strconv.Atoi(m[1])
		}
		switch r.Tool {
		case linter:
			linters++
			if r.Status != "RAN" || raw <= 0 {
				out = append(out, fmt.Sprintf("p10floor: the %s leg is %s, %q: a leg that reads nothing in a tree whose ledger exempts its findings did not look - check the linter on the path loads this module's Go (0.19.6 D-150)", linter, r.Status, r.Detail))
			}
		case "staticcheck":
			checks++
			if r.Status != "RAN" || raw < 0 || checks == 1 && raw < staticcheckFloor {
				out = append(out, fmt.Sprintf("p10floor: the repository's staticcheck leg is %s, %q, under the %d it reads at 0.19.6's BUILD close: it did not look, or a finding was fixed and staticcheckFloor not lowered with it (0.19.6 A-124)", r.Status, r.Detail, staticcheckFloor))
			}
		case "nested-modules":
			out = append(out, undeclared(r, roots)...)
		}
	}
	if checks == 0 {
		out = append(out, "p10floor: the P10 report has no staticcheck leg (0.19.6 A-124)")
	}
	if want := 1 + len(roots); linters != want {
		out = append(out, fmt.Sprintf("p10floor: the P10 report has %d %s leg(s), and the tree declares %d Go root(s): a root went unread (0.19.6 D-150, D-154)", linters, linter, want))
	}
	return out
}

// undeclared is each nested module a skipped nested-modules leg names that
// the configuration does not declare a root: the harness's ./... legs never
// read it (0.19.6 D-154).
func undeclared(r toolRun, roots []string) []string {
	if r.Status != "SKIPPED" {
		return nil
	}
	i := strings.LastIndex(r.Detail, ": ")
	if i < 0 {
		return []string{fmt.Sprintf("p10floor: the nested-modules leg names no module: %q", r.Detail)}
	}
	var out []string
	for _, m := range strings.Split(r.Detail[i+2:], ",") { // bounded by the leg's list (P10-02)
		if m = strings.TrimSpace(m); !slices.Contains(roots, m) {
			out = append(out, fmt.Sprintf("p10floor: %s is a nested Go module the P10 check does not read: declare it a root in .a2dh.yml, as tools/graph is (0.19.6 D-154)", m))
		}
	}
	return out
}

// declaredRoots is the Go roots a harness configuration declares beside the
// repository's own, read from its `root:` lines.
func declaredRoots(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	root := regexp.MustCompile(`^\s*root:\s*([^\s#]+)`)
	var out []string
	for _, line := range strings.Split(string(b), "\n") { // bounded by the file (P10-02)
		m := root.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		outside := filepath.IsAbs(m[1]) || m[1] == ".." || strings.HasPrefix(m[1], "../")
		if outside {
			return nil, fmt.Errorf("%s: the root %s is outside the repository", path, m[1])
		}
		out = append(out, filepath.ToSlash(m[1]))
	}
	return out, nil
}

// legsSelfTest proves the leg checks can fail: two legs that read something
// and a declared nested module pass; a leg reading nothing, a skipped one, a
// root with no leg, staticcheck under its floor and an undeclared nested
// module are each refused.
func legsSelfTest() error {
	seen := func(raw string) toolRun {
		return toolRun{Tool: linter, Status: "RAN", Detail: raw + " raw finding(s), 9 linters"}
	}
	checked := toolRun{Tool: "staticcheck", Status: "RAN", Detail: "3 raw finding(s)"}
	nested := toolRun{Tool: "nested-modules", Status: "SKIPPED", Detail: "1 nested go.mod NOT analyzed by ./... legs (declare each as its own languages: root to enforce): tools/graph"}
	good := []toolRun{nested, seen("115"), checked, seen("6"), {Tool: "staticcheck", Status: "RAN", Detail: "0 raw finding(s)"}}
	if f := legFaults(good, []string{"tools/graph"}); len(f) != 0 {
		return fmt.Errorf("a report whose legs all looked was refused: %v", f)
	}
	for name, planted := range map[string][]toolRun{
		"a leg reading nothing":     {nested, seen("115"), checked, seen("0")},
		"a skipped leg":             {nested, seen("115"), checked, {Tool: linter, Status: "SKIPPED", Detail: "absent"}},
		"a root with no leg":        {nested, seen("115"), checked},
		"staticcheck under 3":       {nested, seen("115"), {Tool: "staticcheck", Status: "RAN", Detail: "0 raw finding(s)"}, seen("6")},
		"no legs at all":            nil,
		"no staticcheck leg":        {nested, seen("115"), seen("6")},
		"an undeclared nested root": {{Tool: "nested-modules", Status: "SKIPPED", Detail: nested.Detail + ", tools/other"}, seen("115"), checked, seen("6")},
	} { // bounded by the plants (P10-02)
		if len(legFaults(planted, []string{"tools/graph"})) == 0 {
			return fmt.Errorf("%s passed", name)
		}
	}
	return nil
}
