package app

// The root's exported methods on its unexported types, and the map data's,
// held (0.19.6 B0.12, design AP-1.5, A-79); the deck's are its own test's
// (TestTheDecksExportedSurfaceIsHeld).

import (
	"go/ast"
	"slices"
	"strings"
	"testing"

	"github.com/branden-thompson/watchpost/platform/declset"
)

// outsideTheDeck are the exported methods on the unexported types of the
// packages outside the deck, by the package's directory under app: interfaces
// met by the root's types and the map data's, which design AP-1.5 does not
// count. Listed so a new one is seen.
var outsideTheDeck = map[string]map[string][]string{
	".": {
		"dumper":       {"Dump"},
		"publisher":    {"Trigger"},
		"releaseWatch": {"Enabled", "Status"},
	},
	"internal/mapdata": {
		"answeredFor":       {"Fetch"},
		"byteCounter":       {"Write"},
		"countingTransport": {"RoundTrip"},
	},
}

// TestTheRootsUnexportedTypesExportOnlyWhatIsListed: every exported method on
// an unexported type in app's non-test files is one of outsideTheDeck's,
// exactly. Seen failing on a planted method.
func TestTheRootsUnexportedTypesExportOnlyWhatIsListed(t *testing.T) {
	unexportedSurfaceHeld(t, ".", "dumper")
}

// TestTheMapDatasUnexportedTypesExportOnlyWhatIsListed: the same, in the map
// data's non-test files, whose three moved there with it at B7 (0.19.6 A-79).
func TestTheMapDatasUnexportedTypesExportOnlyWhatIsListed(t *testing.T) {
	unexportedSurfaceHeld(t, "internal/mapdata", "answeredFor")
}

// unexportedSurfaceHeld holds the package in dir to its outsideTheDeck row,
// first seeing a method planted on one of its types, planted, reported.
func unexportedSurfaceHeld(t *testing.T, dir, planted string) {
	t.Helper()
	decls, err := declset.Set(dir)
	if err != nil {
		t.Fatal(err)
	}
	listed := outsideTheDeck[dir]
	if got := surfaceProblems(append(slices.Clone(decls), "func (*"+planted+").Planted"), listed); len(got) != 1 || !strings.Contains(got[0], planted+".Planted") {
		t.Fatalf("COULD NOT RUN: a planted exported method was reported as %q", got)
	}
	for _, p := range surfaceProblems(decls, listed) { // bounded by the findings (P10-02)
		t.Error(p)
	}
}

// surfaceProblems is every way declset's lines differ from a package's
// outsideTheDeck row: an exported method on an unexported type that is not
// listed, and a listed one that is gone.
func surfaceProblems(decls []string, listed map[string][]string) []string {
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
	for recv, names := range listed { // bounded by the list (P10-02)
		for _, n := range names { // bounded by the receiver (P10-02)
			if !got[recv+"."+n] {
				out = append(out, recv+"."+n+" is listed and no longer declared: take it off outsideTheDeck")
			}
			delete(got, recv+"."+n)
		}
	}
	for k := range got { // bounded by the methods (P10-02)
		out = append(out, k+" is an exported method on an unexported type and is not in outsideTheDeck")
	}
	slices.Sort(out)
	return out
}
