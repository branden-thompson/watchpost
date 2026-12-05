// Command p10floor holds each P10-05 density row to the figure it was
// ratified at (D-264): a row whose reason states "FLOOR x.xx" fails when the
// package it covers measures under that figure, so a row ratified over one
// package cannot quietly cover a thinner one. It reads the JSON `a2dh p10
// check --json` writes, where each exempted finding carries its row's reason.
// A firing row that states no floor fails too, named with the figure it
// measures, so its floor is written at that figure (D-277). A row's reason
// may also hold one file to a floor of its own, "app/x.go FLOOR 0.33", for a
// file the harness can only match to its package's row (0.19.6 D-61): that
// file is held to its own figure, and every other file to the row's. And it
// refuses a report whose golangci-lint leg read nothing: a build of the linter
// that cannot load the module's Go analyses nothing, and a2dh reported it RAN
// with no finding, so every 0/0/0 on that leg was blind (0.19.6 D-150).
//
//	go run ./tools/p10floor P10_JSON
//	go run ./tools/p10floor --self-test
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// densityRule is the P10 rule whose rows carry a floor.
const densityRule = "P10-05-INVARIANT-DENSITY"

// measured is a density finding's figure; floor is a row's ratified one, and
// ownFloor that floor as D-277 states it, "FLOOR x.xx over n", which a row
// can hold beside a floor it only mentions (0.19.6 D-108); fileFloor is one
// file's within a row, written after the file's path.
var (
	measured  = regexp.MustCompile(`invariant density ([0-9]+\.[0-9]+)`)
	floor     = regexp.MustCompile(`FLOOR ([0-9]+\.[0-9]+)`)
	ownFloor  = regexp.MustCompile(`FLOOR ([0-9]+\.[0-9]+) over [0-9]+`)
	fileFloor = regexp.MustCompile(`(\S+\.go) FLOOR ([0-9]+\.[0-9]+)`)
)

// floorFor is the floor a row's reason holds file to: the file's own when the
// reason names one for it, else the row's, read with every file's own taken
// out so one cannot stand for the row. The row's is the last it states as
// "FLOOR x.xx over n", so a floor the reason only mentions, its parent's say,
// cannot stand for it (0.19.6 D-108); a row with none in that form is held to
// its first "FLOOR x.xx".
func floorFor(reason, file string) []string {
	for _, m := range fileFloor.FindAllStringSubmatch(reason, -1) { // bounded by the reason (P10-02)
		if m[1] == file {
			return []string{m[0], m[2]}
		}
	}
	rest := fileFloor.ReplaceAllString(reason, "")
	if own := ownFloor.FindAllStringSubmatch(rest, -1); len(own) > 0 {
		return own[len(own)-1]
	}
	return floor.FindStringSubmatch(rest)
}

// linter is the leg whose run must read something: the tree holds findings its
// ledger exempts, so a run that reads none did not look (0.19.6 D-150).
const linter = "golangci-lint"

// rawCount is a leg's count of what it read, from its detail.
var rawCount = regexp.MustCompile(`^([0-9]+) raw finding`)

// toolRun is the part of a2dh's account of one leg this reads.
type toolRun struct {
	Tool   string `json:"tool"`
	Status string `json:"status"`
	Detail string `json:"detail"`
}

// blind is why the linter's leg cannot be trusted, "" when it ran and read
// something.
func blind(tools []toolRun) string {
	for _, r := range tools { // bounded by the report (P10-02)
		if r.Tool != linter {
			continue
		}
		m := rawCount.FindStringSubmatch(r.Detail)
		if r.Status != "RAN" || m == nil || m[1] == "0" {
			return fmt.Sprintf("p10floor: the %s leg is %s, %q: a leg that reads nothing in a tree whose ledger exempts its findings did not look - check the linter on the path loads this module's Go (0.19.6 D-150)", linter, r.Status, r.Detail)
		}
		return ""
	}
	return "p10floor: the P10 report has no " + linter + " leg (0.19.6 D-150)"
}

// finding is the part of a2dh's finding this reads.
type finding struct {
	File         string `json:"file"`
	RuleID       string `json:"rule_id"`
	Message      string `json:"message"`
	Exempted     bool   `json:"exempted"`
	ExemptReason string `json:"exempt_reason"`
}

var errUsage = errors.New("usage: p10floor P10_JSON | --self-test")

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out, errOut io.Writer) int {
	fail := func(code int, words ...any) int {
		_, _ = fmt.Fprintln(errOut, words...)
		return code
	}
	if len(args) != 1 {
		return fail(2, errUsage)
	}
	if args[0] == "--self-test" {
		if err := selfTest(); err != nil {
			return fail(1, "p10floor SELF-TEST FAILED:", err)
		}
		_, _ = fmt.Fprintln(out, "p10floor self-test: a row under its floor refused, one at it passed, a file held to its own floor, a row held to its own floor beside one it mentions, an unread figure refused, a blind linter leg refused (OK)")
		return 0
	}
	b, err := os.ReadFile(args[0])
	if err != nil {
		return fail(2, "p10floor:", err)
	}
	var report struct {
		Findings []finding `json:"findings"`
		Tools    []toolRun `json:"tools"`
	}
	err = json.Unmarshal(b, &report)
	if err != nil {
		return fail(2, "p10floor: the P10 report is not JSON:", err)
	}
	if why := blind(report.Tools); why != "" {
		return fail(1, why)
	}
	held, under, floorless, err := judge(report.Findings)
	if err != nil {
		return fail(2, "p10floor:", err)
	}
	if len(under) > 0 {
		return fail(1, fmt.Sprintf("p10floor: %d row(s) under the floor they were ratified at (D-264) - add real checks, or put the row to the HUM LEAD again:\n  %s", len(under), strings.Join(under, "\n  ")))
	}
	if len(floorless) > 0 {
		return fail(1, fmt.Sprintf("p10floor: %d firing density row(s) state no floor (D-277) - write each row's floor at the figure below, \"FLOOR x.xx over n changed functions\", as an A-row for the HUM LEAD's veto:\n  %s", len(floorless), strings.Join(floorless, "\n  ")))
	}
	_, _ = fmt.Fprintf(out, "p10floor: %d density row(s) at or over their floors\n", held)
	return 0
}

// judge counts the exempted density findings whose rows state a floor,
// names each measuring under it, and names each whose row states none with
// what it measures; a row's floor or a finding's figure that cannot be read
// is an error, never a pass.
func judge(findings []finding) (held int, under, floorless []string, err error) {
	for _, f := range findings {
		if f.RuleID != densityRule || !f.Exempted {
			continue // a live finding fails the P10 check itself
		}
		mm := measured.FindStringSubmatch(f.Message)
		if mm == nil {
			return 0, nil, nil, fmt.Errorf("%s: the finding states no density: %q", f.File, f.Message)
		}
		fm := floorFor(f.ExemptReason, f.File)
		if fm == nil {
			floorless = append(floorless, fmt.Sprintf("%s: measures %s%s, its row states no floor", f.File, mm[1], over(f.Message)))
			continue
		}
		want, werr := strconv.ParseFloat(fm[1], 64)
		got, gerr := strconv.ParseFloat(mm[1], 64)
		if werr != nil || gerr != nil {
			return 0, nil, nil, fmt.Errorf("%s: a figure that is no number: floor %q, measured %q", f.File, fm[1], mm[1])
		}
		held++
		if got < want {
			under = append(under, fmt.Sprintf("%s: %s, under its floor %s", f.File, mm[1], fm[1]))
		}
	}
	return held, under, floorless, nil
}

// functions is a density finding's count of changed functions.
var functions = regexp.MustCompile(`across ([0-9]+) changed function`)

// over is " over n changed functions" from a finding's message, or nothing
// when it does not say.
func over(message string) string {
	m := functions.FindStringSubmatch(message)
	if m == nil {
		return ""
	}
	return " over " + m[1] + " changed functions"
}

// selfTest proves the instrument can fail in this tree: a planted row under
// its floor is refused, one at its floor passes, one with no floor is named,
// a finding whose figure does not read is an error, and a linter leg that
// read nothing, or is missing, is refused.
func selfTest() error {
	if err := blindSelfTest(); err != nil {
		return err
	}
	row := func(density, reason string) finding {
		return finding{File: "planted/p.go", RuleID: densityRule, Message: "P10-05: invariant density " + density + " < 2.0", Exempted: true, ExemptReason: reason}
	}
	held, under, floorless, err := judge([]finding{row("0.42", "FLOOR 0.43 over 9"), row("0.43", "FLOOR 0.43 over 9"), row("0.10", "ratified by precedent")})
	if err != nil {
		return err
	}
	if held != 2 || len(under) != 1 || len(floorless) != 1 {
		return fmt.Errorf("three planted rows: %d held, %d under, %d with no floor; want 2, 1 and 1", held, len(under), len(floorless))
	}
	two := "FLOOR 0.43 over 9. planted/q.go FLOOR 0.10 over 2"
	held, under, _, err = judge([]finding{{File: "planted/q.go", RuleID: densityRule, Message: "P10-05: invariant density 0.20 < 2.0", Exempted: true, ExemptReason: two},
		{File: "planted/p.go", RuleID: densityRule, Message: "P10-05: invariant density 0.20 < 2.0", Exempted: true, ExemptReason: two}})
	if err != nil {
		return err
	}
	if held != 2 || len(under) != 1 || !strings.HasPrefix(under[0], "planted/p.go") {
		return fmt.Errorf("a file's own floor: %d held, under %v; want 2 held and planted/p.go alone under the row's", held, under)
	}
	another := "moved from where it rode its parent's row (FLOOR 0.42). FLOOR 0.64 over 33 changed functions"
	held, under, _, err = judge([]finding{row("0.60", another)})
	if err != nil {
		return err
	}
	if held != 1 || len(under) != 1 {
		return fmt.Errorf("a row naming another's floor before its own: %d held, under %v; want it held to its own, 0.64, and under it", held, under)
	}
	_, _, _, err = judge([]finding{{File: "planted/p.go", RuleID: densityRule, Message: "no figure", Exempted: true, ExemptReason: "FLOOR 0.43"}})
	if err == nil {
		return errors.New("a finding with no figure passed")
	}
	return nil
}

// blindSelfTest proves the linter leg's check can fail: a leg that read
// something passes, and one that read nothing, one skipped and none at all
// are refused (0.19.6 D-150).
func blindSelfTest() error {
	seen := toolRun{Tool: linter, Status: "RAN", Detail: "125 raw finding(s), 9 linters"}
	if why := blind([]toolRun{seen}); why != "" {
		return fmt.Errorf("a linter leg that read 125 was refused: %s", why)
	}
	for _, planted := range [][]toolRun{{{Tool: linter, Status: "RAN", Detail: "0 raw finding(s), 9 linters"}}, {{Tool: linter, Status: "SKIPPED", Detail: "absent"}}, nil} { // the three planted legs (P10-02)
		if blind(planted) == "" {
			return fmt.Errorf("a blind linter leg passed: %v", planted)
		}
	}
	return nil
}
