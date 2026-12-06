package main

// ceiling.go — a function ratified at its size is held at it: a P10-04 row
// whose reason states the figure it was ratified at ("42 statements (funlen",
// "complexity 23 (gocyclo") fails when its function measures over that figure
// (0.19.6 A-124, red team CQ-9).

import (
	"fmt"
	"regexp"
	"strconv"
)

// smallFunctions is the P10 rule whose rows carry a size.
const smallFunctions = "P10-04-SMALL-FUNCTIONS"

// figureKind is one measure a P10-04 finding states: what its message says
// and how a row's reason states the ratified figure.
type figureKind struct {
	name            string
	message, reason *regexp.Regexp
}

// figureKinds is the three measures funlen and gocyclo report.
func figureKinds() []figureKind {
	return []figureKind{
		{"statements", regexp.MustCompile(`too many statements \(([0-9]+) >`), regexp.MustCompile(`([0-9]+) statements \(funlen`)},
		{"lines", regexp.MustCompile(`too many lines \(([0-9]+) >`), regexp.MustCompile(`([0-9]+) lines \(funlen`)},
		{"complexity", regexp.MustCompile(`cyclomatic complexity ([0-9]+) of`), regexp.MustCompile(`complexity ([0-9]+) \(gocyclo`)},
	}
}

// ceilingFaults names each exempted P10-04 finding that measures over the
// figure its row was ratified at, and counts the findings held. A row that
// states no figure of the finding's kind holds none.
func ceilingFaults(findings []finding) (held int, over []string) {
	kinds := figureKinds()
	for _, f := range findings { // bounded by the report (P10-02)
		if f.RuleID != smallFunctions || !f.Exempted {
			continue
		}
		stated, read := false, false
		for _, k := range kinds { // bounded by the kinds (P10-02)
			got := k.message.FindStringSubmatch(f.Message)
			want := k.reason.FindStringSubmatch(f.ExemptReason)
			stated = stated || want != nil
			read = read || got != nil
			if got == nil || want == nil {
				continue
			}
			g, gerr := strconv.Atoi(got[1])
			w, werr := strconv.Atoi(want[1])
			if gerr != nil || werr != nil {
				return held, append(over, fmt.Sprintf("%s: a %s figure that is no number: measured %q, ratified %q", f.File, k.name, got[1], want[1]))
			}
			held++
			if g > w {
				over = append(over, fmt.Sprintf("%s: %d %s, over the %d its row was ratified at: split it, or put the row to the HUM LEAD again", f.File, g, k.name, w))
			}
		}
		if stated && !read {
			return held, append(over, fmt.Sprintf("%s: its row states a size, and the finding %q states none this reads: the linter's wording changed", f.File, f.Message))
		}
	}
	return held, over
}

// ceilingSelfTest proves the size check can fail: a function at its figure
// passes, one over it is refused, and a row stating no figure holds nothing.
func ceilingSelfTest() error {
	row := func(message, reason string) finding {
		return finding{File: "planted/p.go", RuleID: smallFunctions, Message: message, Exempted: true, ExemptReason: reason}
	}
	at := "INHERITED AT ITS SIZE: 42 statements (funlen, over 40)"
	cyclo := "INHERITED AT ITS SIZE: cyclomatic complexity 23 (gocyclo, over 15)"
	held, over := ceilingFaults([]finding{
		row("Function 'f' has too many statements (42 > 40)", at),
		row("Function 'f' has too many statements (43 > 40)", at),
		row("cyclomatic complexity 24 of func `g` is high (> 15)", cyclo),
		row("Function 'h' has too many statements (80 > 40)", "frozen: an upstream copy"),
	})
	if held != 3 || len(over) != 2 {
		return fmt.Errorf("four planted sizes: %d held, %d over (%v); want 3 and 2", held, len(over), over)
	}
	if _, over := ceilingFaults([]finding{row("Function 'f' is long: 43 > 40", at)}); len(over) != 1 {
		return fmt.Errorf("a sized row on a finding whose wording no longer reads passed: %v", over)
	}
	return nil
}
