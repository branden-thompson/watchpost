package app

// The root's exported methods on its unexported types, held (0.19.6 B0.12,
// design AP-1.5); the deck's are its own test's
// (TestTheDecksExportedSurfaceIsHeld).

import (
	"go/ast"
	"slices"
	"strings"
	"testing"

	"github.com/branden-thompson/watchpost/platform/declset"
)

// outsideTheDeck are the exported methods on the root's unexported types:
// interfaces met by types that stay at the root or go to the map data, which
// design AP-1.5 does not count. Listed so a new one is seen.
var outsideTheDeck = map[string][]string{
	"answeredFor":       {"Fetch"},
	"byteCounter":       {"Write"},
	"countingTransport": {"RoundTrip"},
	"dumper":            {"Dump"},
	"publisher":         {"Trigger"},
	"releaseWatch":      {"Enabled", "Status"},
}

// TestTheRootsUnexportedTypesExportOnlyWhatIsListed: every exported method on
// an unexported type in app's non-test files is one of outsideTheDeck's,
// exactly. Seen failing on a planted method.
func TestTheRootsUnexportedTypesExportOnlyWhatIsListed(t *testing.T) {
	decls, err := declset.Set(".")
	if err != nil {
		t.Fatal(err)
	}
	if got := rootSurfaceProblems(append(slices.Clone(decls), "func (*dumper).Planted")); len(got) != 1 || !strings.Contains(got[0], "dumper.Planted") {
		t.Fatalf("COULD NOT RUN: a planted exported method was reported as %q", got)
	}
	for _, p := range rootSurfaceProblems(decls) { // bounded by the findings (P10-02)
		t.Error(p)
	}
}

// rootSurfaceProblems is every way declset's lines differ from
// outsideTheDeck: an exported method on an unexported type that is not
// listed, and a listed one that is gone.
func rootSurfaceProblems(decls []string) []string {
	got := map[string]bool{}
	for _, d := range decls { // bounded by the declarations (P10-02)
		rest, ok := strings.CutPrefix(d, "func (")
		if !ok {
			continue
		}
		recv, name, ok := strings.Cut(rest, ").")
		if recv = strings.TrimPrefix(recv, "*"); ok && !ast.IsExported(recv) && ast.IsExported(name) {
			got[recv+"."+name] = true
		}
	}
	var out []string
	for recv, names := range outsideTheDeck { // bounded by the list (P10-02)
		for _, n := range names { // bounded by the receiver (P10-02)
			if !got[recv+"."+n] {
				out = append(out, recv+"."+n+" is listed and no longer declared: take it off outsideTheDeck")
			}
			delete(got, recv+"."+n)
		}
	}
	for k := range got { // bounded by the methods (P10-02)
		out = append(out, k+" is an exported method on an unexported app type and is not in outsideTheDeck")
	}
	slices.Sort(out)
	return out
}
