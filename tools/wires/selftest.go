package main

// The self-test: prove this instrument can FAIL before anyone quotes a number
// from it.
//
// THE STANDING RULE IS "VALIDATE THE INSTRUMENT": a measurement that cannot
// fail measures nothing. A completeness check is especially prone to it: if
// declarations were counted as uses, every member would look wired, the tool
// would print "0 NOT" on any tree, and that zero is exactly what a reader
// would take for good news.
//
// So each scenario below is a tree with a KNOWN answer, and the check is that
// the tool reports that answer and no other. Two of them exist purely to fail
// if the walk stops discriminating: `neither` must be reported (the
// declarations-count-as-uses bug) and `wired` must NOT be (the everything-is-
// broken bug).

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// scenario is one synthetic tree and the members that must come back unwired.
type scenario struct {
	name string
	src  string
	want []string // "Set.Member", sorted
}

// selfTestScenarios is the whole table, assembled from the groups
// below — split because a 182-line literal is past P10-04's bound, and because
// the groups are genuinely different questions.
func selfTestScenarios() []scenario {
	out := enumScenarios()
	out = append(out, markerScenarios()...)
	out = append(out, edgeScenarios()...)
	out = append(out, zeroScenarios()...)
	return append(out, zeroUnreadScenarios()...)
}

// enumScenarios cover a sentinel-bounded const block.
func enumScenarios() []scenario {
	return []scenario{
		{
			name: "a sentinel enum, one member of each kind",
			src: `package probe

type Colour int

const (
	Red Colour = iota
	Green
	Blue
	Grey

	numColours
)

// Red is WIRED: made here, discriminated on below.
func makeRed() Colour { return Red }

func describe(c Colour) string {
	switch c {
	case Red:
		return "red"
	case Green: // Green is READ and never made
		return "green"
	}
	if c == Grey {
		return "grey" // Grey is READ and never made
	}
	return "other"
}

// Blue is MADE and nothing ever looks at it.
func makeBlue() Colour { return Blue }
`,
			// Green and Grey have no writer; Blue has no reader. Red is whole.
			want: []string{"Colour.Blue", "Colour.Green", "Colour.Grey"},
		},
		{
			name: "the sentinel is not a member",
			src: `package probe

type Lane int

const (
	Fast Lane = iota

	numLanes
)

func pick() Lane { return Fast }

func fast(l Lane) bool { return l == Fast }
`,
			// numLanes is the bound, not a member, so nothing is reported.
			want: nil,
		},
	}
}

// markerScenarios cover a set kept closed by an embedded marker.
func markerScenarios() []scenario {
	return []scenario{
		{
			name: "a marker set with a member nothing constructs",
			src: `package probe

type Effect interface{ effect() }

type isEffect struct{}

func (isEffect) effect() {}

type Speak struct{ isEffect }

type Duck struct{ isEffect }

func emit() Effect { return Speak{} }

func perform(e Effect) string {
	switch e.(type) {
	case Speak:
		return "speak"
	case Duck:
		return "duck" // handled, and nothing in production makes one
	}
	return ""
}
`,
			// An executor and no producer.
			want: []string{"Effect.Duck"},
		},
	}
}

// edgeScenarios are the cases that decide what counts as a use at all, and
// as a closed set.
func edgeScenarios() []scenario {
	return []scenario{
		{
			name: "an exported sentinel is still a closed set (0.19.6 TG-6)",
			src: `package probe

type Mode int

const (
	Calm Mode = iota
	Storm

	NumModes
)

func current() Mode { return Calm }

func describe(m Mode) string {
	if m == Calm {
		return "calm"
	}
	return "other"
}
`,
			want: []string{"Mode.Storm"},
		},
		{
			name: "a mention inside another declaration is not a use",
			src: `package probe

type Flag int

const (
	Alpha Flag = 1 << iota
	Beta

	numFlags
)

// Beta is MADE in production below, and the only thing that ever mentions it
// again is this constant's expression. Nothing in production logic reads it.
const Both = Alpha | Beta

func makeAlpha() Flag { return Alpha }

func makeBeta() Flag { return Beta }

func isAlpha(f Flag) bool { return f == Alpha }
`,
			// THE SCENARIO THAT MAKES THE DECLARATION SKIP LOAD-BEARING. Beta has a
			// WRITER, and its only other mention is inside a declaration: count that
			// as a read and Beta looks wired, which is exactly the false pass the
			// guard exists to refuse (D-2 wants the input that makes it fail). Given
			// no writer, Beta would be reported whether or not the mention counted —
			// an assertion that holds for the wrong reason.
			want: []string{"Flag.Beta"},
		},
	}
}

// zeroScenarios cover the type's zero value, which every zero construction
// writes and none of them names.
func zeroScenarios() []scenario {
	return []scenario{
		{
			name: "the zero value is written by every zero construction",
			src: `package probe

type State int

const (
	Proposed State = iota
	Admitted

	numStates
)

type Card struct {
	State State
	Name  string
}

// NOTHING NAMES Proposed. A Card built without a State field is one, and no
// walk of the syntax can see that — which is why the zero value is exempt from
// the writer half and only from that half.
func propose(name string) Card { return Card{Name: name} }

func check(c Card) bool {
	switch c.State {
	case Proposed:
		return true
	case Admitted:
		return false
	}
	return false
}

func admit(c Card) Card { c.State = Admitted; return c }
`,
			// Proposed: no writer, but it is the zero value — NOT reported.
			// Admitted: written by admit, read by check — NOT reported.
			want: nil,
		},
	}
}

// zeroUnreadScenarios are the other half of the zero-value rule: the exemption
// covers the WRITER only, so a default nothing discriminates on is a finding.
func zeroUnreadScenarios() []scenario {
	return []scenario{
		{
			name: "the zero value is still reported when nothing READS it",
			src: `package probe

type Mode int

const (
	Quiet Mode = iota
	Loud

	numModes
)

// Quiet is the zero value AND nothing discriminates on it. The exemption
// covers the writer half only, so this is still a finding.
func loud(m Mode) bool { return m == Loud }

func set() Mode { return Loud }
`,
			want: []string{"Mode.Quiet"},
		},
		{
			name: "a const block with no sentinel is not a closed set",
			src: `package probe

type Loose int

const (
	One Loose = iota
	Two
)

func only() Loose { return One }
`,
			// Two is never made and never read, but the set is not declared
			// closed, so this tool says nothing about it.
			want: nil,
		},
	}
}

// ledgerCase is one triage of a known member set against a known ledger.
//
// THE EXPIRY IS THE PART THAT MUST NOT ROT. A ledger row is a promise to remove
// it later, and a promise nobody checks is the failure the expiry exists to
// catch. These cases are what make the check itself checkable.
type ledgerCase struct {
	name      string
	members   []member
	ratified  []string
	wantUnexp []string
	wantStale []string
}

func ledgerCases() []ledgerCase {
	unwired := member{Set: "Effect", Name: "Duck", Writers: 0, Readers: 1}
	whole := member{Set: "Effect", Name: "Speak", Writers: 1, Readers: 1}
	return []ledgerCase{
		{
			name:      "a row for a still-unwired member is EXEMPT, not stale",
			members:   []member{unwired, whole},
			ratified:  []string{"Effect.Duck"},
			wantUnexp: nil, wantStale: nil,
		},
		{
			name:      "a row for a member that is now WIRED is STALE",
			members:   []member{whole},
			ratified:  []string{"Effect.Speak"},
			wantUnexp: nil, wantStale: []string{"Effect.Speak"},
		},
		{
			name:      "a row for a member that no longer EXISTS is STALE",
			members:   []member{whole},
			ratified:  []string{"narrationClass.narrateRotation"},
			wantUnexp: nil, wantStale: []string{"narrationClass.narrateRotation"},
		},
		{
			name:      "an unwired member with no row is UNEXPLAINED",
			members:   []member{unwired},
			ratified:  nil,
			wantUnexp: []string{"Effect.Duck"}, wantStale: nil,
		},
	}
}

// runFenceCases checks that an exemption is ONLY what sits inside the fence.
//
// WITHOUT THE FENCE, a prose table listing closed rows re-creates them, because
// any row whose first cell is a backticked dotted name counts. A ledger where
// writing about a member exempts it fails toward silence.
func runFenceCases() int {
	body := "# ledger\n\n| `Set.Outside` | before the fence |\n\n" +
		ledgerOpen + "\n\n| `Set.Inside` | a real exemption |\n\n" + ledgerClose +
		"\n\n## closed already\n\n| `Set.After` | this is prose about a member |\n"
	dir, err := os.MkdirTemp("", "wires-fence")
	if err != nil {
		fmt.Printf("  FAIL  the fence: %v\n", err)
		return 1
	}
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, "ledger.md")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		fmt.Printf("  FAIL  the fence: %v\n", err)
		return 1
	}
	got, err := readLedger(path)
	if err != nil {
		fmt.Printf("  FAIL  the fence: %v\n", err)
		return 1
	}
	if len(got) != 1 || !got["Set.Inside"] {
		fmt.Printf("  FAIL  an exemption is only what sits inside the fence\n        want [Set.Inside], got %v\n", got)
		return 1
	}
	fmt.Println("  ok    an exemption is only what sits inside the fence")
	return 0
}

// runLedgerCases checks the triage, which is the half the scenarios above
// cannot reach.
func runLedgerCases() int {
	fail := runFenceCases()
	for _, lc := range ledgerCases() {
		rat := map[string]bool{}
		for _, k := range lc.ratified {
			rat[k] = true
		}
		unexp, _, stale := triage(lc.members, rat)
		var names []string
		for _, m := range unexp {
			names = append(names, m.Set+"."+m.Name)
		}
		sort.Strings(names)
		if !sameSet(names, lc.wantUnexp) || !sameSet(stale, lc.wantStale) {
			fmt.Printf("  FAIL  %s\n        want unexplained %v stale %v\n         got unexplained %v stale %v\n",
				lc.name, lc.wantUnexp, lc.wantStale, names, stale)
			fail++
			continue
		}
		// AND THE EXIT DECISION, per case. The cases above all check the triage
		// and none checks what the process DOES with it, so dropping `stale` from
		// the exit condition passes every one of them. A gate that prints and
		// exits zero is a reminder, not a gate.
		wantFail := len(lc.wantUnexp) > 0 || len(lc.wantStale) > 0
		if got := failing(unexp, stale); got != wantFail {
			fmt.Printf("  FAIL  %s: exit-decision %t, want %t\n", lc.name, got, wantFail)
			fail++
			continue
		}
		fmt.Printf("  ok    %s\n", lc.name)
	}
	return fail
}

// runSelfTest builds each scenario, runs the real scan over it, and compares.
// Returns a process exit code.
func runSelfTest() int {
	fail := 0
	for _, sc := range selfTestScenarios() {
		got, err := scanScenario(sc.src)
		if err != nil {
			fmt.Printf("  FAIL  %s: %v\n", sc.name, err)
			fail++
			continue
		}
		if !sameSet(got, sc.want) {
			fmt.Printf("  FAIL  %s\n        want %v\n         got %v\n", sc.name, sc.want, got)
			fail++
			continue
		}
		fmt.Printf("  ok    %s (%d unwired)\n", sc.name, len(got))
	}
	fail += runLedgerCases()
	// THE CONTROL ON THE CONTROLS. A scenario list that ran zero scenarios
	// would print nothing and exit 0, which is the same false pass this whole
	// file exists to refuse.
	if len(selfTestScenarios()) == 0 {
		fmt.Println("wires self-test: no scenarios — the control did not run")
		return 2
	}
	if fail > 0 {
		fmt.Printf("wires self-test: %d scenario(s) FAILED\n", fail)
		return 1
	}
	fmt.Printf("wires self-test: %d scan scenario(s) and %d ledger case(s) passed; the instrument discriminates\n",
		len(selfTestScenarios()), len(ledgerCases()))
	return 0
}

// scanScenario writes one source file to a temp tree and returns the unwired
// members the real scanner finds in it.
func scanScenario(src string) ([]string, error) {
	dir, err := os.MkdirTemp("", "wires-selftest")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if err := os.WriteFile(filepath.Join(dir, "probe.go"), []byte(src), 0o644); err != nil {
		return nil, err
	}
	members, err := scan(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, m := range members {
		if m.unwired() {
			out = append(out, m.Set+"."+m.Name)
		}
	}
	sort.Strings(out)
	return out, nil
}

func sameSet(a, b []string) bool {
	return strings.Join(a, ",") == strings.Join(b, ",")
}
