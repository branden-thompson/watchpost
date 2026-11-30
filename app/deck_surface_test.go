package app

import (
	"go/ast"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/branden-thompson/watchpost/app/internal/apptest"
	"github.com/branden-thompson/watchpost/domains/radio/cast"
	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/platform/declset"
)

// deckEntry is tier 1 of design AP-1.5: the deck's package-level names and
// the methods of its exported types, what the root may reach.
var deckEntry = []string{
	"CastBlock", "CastReport", "CastReport.ToneSummary", "CastRow", "Config", "Deck",
	"Deck.Attach", "Deck.Dress", "Deck.FillConfig", "Deck.SetLocations", "Deck.StartDirector",
	"Deck.StartVoice", "Deck.StationMoved", "Deck.StopDirector", "Deck.StopProducer", "Deck.SynthSource",
	"New", "SourceHealth", "VoiceDir",
}

// deckSurface is the deck's exported surface on its unexported types, tiers
// 2 and 3 of design AP-1.5, by receiver: what the deck hands out through an
// interface or a method value (tier 2), and what is exported but used only
// inside the deck (tier 3).
var deckSurface = map[string][]string{
	// tier 2: tty.Radio, the six method values Dress hands tty.Dashboard's
	// With… setters, cast.Host; tier 3: the three with test users only
	"radioDeck": {"Default", "Discovered", "Installed", "InstallsRemaining", "Platform", "PreviewVoice", "Problems", "Resolutions", "SetMode", "SetRepeat", "SetVoice", "SetVolume", "Spectrum", "Stop", "Tune", "VoiceName", "Voices"},
	// tier 2: tty.Station; tier 3: the six the pool calls, which move into the deck
	"mastercontrol": {"CutBed", "DropCard", "GoOnAir", "GoToStandby", "HandAir", "MoveCard", "Refence", "RequestCard", "StopMonitor"},
	"hostFacts":     {"Default", "Discovered", "Installed", "Platform"}, // tier 2: cast.Host
	// tier 3
	"severeDeck":     {"AlertKeysWithin", "LaneRows", "Row", "SetFeed", "SetLocations"},
	"eventReader":    {"Cancel", "End", "Read", "Toggle"},
	"tickerDeck":     {"Inject"},
	"arbiter":        {"Run"},
	"bedReach":       {"Line"},
	"mainTrackStage": {"String"},
}

// outsideTheDeck are the other exported methods on unexported app types:
// interfaces met by types that stay at the root or go to the map data, which
// AP-1.5 does not count. Listed so a new one is seen.
var outsideTheDeck = map[string][]string{
	"answeredFor":       {"Fetch"},
	"byteCounter":       {"Write"},
	"countingTransport": {"RoundTrip"},
	"dumper":            {"Dump"},
	"publisher":         {"Trigger"},
	"releaseWatch":      {"Enabled", "Status"},
}

// TestTheDecksExportedSurfaceIsHeld is 0.19.6 B0.12 and B6 (design AP-1.5):
// the deck's files export its tier 1 and nothing else (deckEntry); every
// exported method on an unexported type in app's non-test files is the deck's
// 43 or one of the seven outside it, exactly; and radioDeck's and
// mastercontrol's exported methods are no more than the interfaces they are
// handed out as and the names AP-1.5 lists beside them. Seen failing on a
// planted name and a planted method.
func TestTheDecksExportedSurfaceIsHeld(t *testing.T) {
	entry := deckExports(t)
	if got := entryProblems(append(slices.Clone(entry), "Planted")); len(got) != 1 || !strings.Contains(got[0], "Planted") {
		t.Fatalf("COULD NOT RUN: a planted exported name was reported as %q", got)
	}
	for _, p := range entryProblems(entry) { // bounded by the findings (P10-02)
		t.Error(p)
	}
	decls, err := declset.Set(".")
	if err != nil {
		t.Fatal(err)
	}
	if got := surfaceProblems(append(slices.Clone(decls), "func (*radioDeck).Planted")); len(got) != 1 || !strings.Contains(got[0], "radioDeck.Planted") {
		t.Fatalf("COULD NOT RUN: a planted exported method was reported as %q", got)
	}
	for _, p := range surfaceProblems(decls) { // bounded by the findings (P10-02)
		t.Error(p)
	}
	beyond := func(recv string, allowed []string, ifaces ...reflect.Type) {
		for _, it := range ifaces { // bounded by the interfaces (P10-02)
			for i := range it.NumMethod() { // bounded by the interface (P10-02)
				allowed = append(allowed, it.Method(i).Name)
			}
		}
		for _, m := range deckSurface[recv] { // bounded by the receiver's methods (P10-02)
			if !slices.Contains(allowed, m) {
				t.Errorf("%s.%s is exported and is neither in the interfaces %s is handed out as nor among AP-1.5's names beside them", recv, m, recv)
			}
		}
	}
	beyond("radioDeck", []string{"Spectrum", "Voices", "VoiceName", "SetVoice", "PreviewVoice", "Installed", "InstallsRemaining", "Resolutions", "Problems"},
		reflect.TypeFor[tty.Radio](), reflect.TypeFor[cast.Host]())
	beyond("mastercontrol", []string{"HandAir", "MoveCard", "DropCard", "RequestCard", "Refence", "StopMonitor"}, reflect.TypeFor[tty.Station]())
}

// surfaceProblems is every way declset's lines differ from the held lists:
// an exported method on an unexported type that is not listed, and a listed
// one that is gone.
func surfaceProblems(decls []string) []string {
	got := map[string]bool{}
	for _, d := range decls { // bounded by the declarations (P10-02)
		recv, name, ok := method(d)
		if ok && !isExported(recv) && isExported(name) {
			got[recv+"."+name] = true
		}
	}
	want := map[string]bool{}
	for _, list := range []map[string][]string{deckSurface, outsideTheDeck} { // the two lists (P10-02)
		for recv, names := range list { // bounded by the list (P10-02)
			for _, n := range names { // bounded by the receiver (P10-02)
				want[recv+"."+n] = true
			}
		}
	}
	var out []string
	for _, k := range sortedKeys(got) { // bounded by the methods (P10-02)
		if !want[k] {
			out = append(out, k+" is an exported method on an unexported app type and is on no list: the deck's (AP-1.5) or outsideTheDeck")
		}
	}
	for _, k := range sortedKeys(want) { // bounded by the lists (P10-02)
		if !got[k] {
			out = append(out, k+" is listed and no longer declared: take it off its list")
		}
	}
	return out
}

// method reads declset's "func (Recv).Name" line, a pointer receiver's star
// dropped.
func method(d string) (recv, name string, ok bool) {
	rest, ok := strings.CutPrefix(d, "func (")
	if !ok {
		return "", "", false
	}
	recv, name, ok = strings.Cut(rest, ").")
	return strings.TrimPrefix(recv, "*"), name, ok
}

// isExported says whether a name starts with an upper-case letter.
func isExported(s string) bool { return s != "" && s[0] >= 'A' && s[0] <= 'Z' }

// sortedKeys is a set's members in order.
func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m { // bounded by the set (P10-02)
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// deckExports is every exported package-level name, and every exported method
// of an exported type, in the deck's files. The deck's files are the planned
// map's (app/testdata/sharedlock/planned.tsv, read from the module's root), so
// the names are the same wherever the files sit, in app or in their own
// package.
func deckExports(t *testing.T) []string {
	t.Helper()
	root := apptest.ModuleDir(t)
	deckFiles := map[string]bool{}
	plan, err := os.ReadFile(filepath.Join(root, "app", "testdata", "sharedlock", "planned.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(plan), "\n") { // bounded by the file (P10-02)
		if f := strings.Split(line, "\t"); len(f) == 3 && f[0] == "file" && f[2] == "deck" {
			deckFiles[f[1]] = true
		}
	}
	fset, files, err := declset.Tree(".")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, file := range files { // bounded by the tree (P10-02)
		abs, err := filepath.Abs(fset.Position(file.Pos()).Filename)
		if err != nil {
			t.Fatal(err)
		}
		rel, err := filepath.Rel(root, abs)
		if err != nil || !deckFiles[filepath.ToSlash(rel)] {
			continue
		}
		out = append(out, exportedNames(file)...)
	}
	if len(out) == 0 {
		t.Fatal("found none of the deck's files in the tree: the check did not run, which is not the same as passing")
	}
	return out
}

// exportedNames is a file's exported package-level names, and the exported
// methods of its exported types as "Type.Method".
func exportedNames(file *ast.File) []string {
	var out []string
	for _, d := range file.Decls { // bounded by the file (P10-02)
		switch x := d.(type) {
		case *ast.FuncDecl:
			if x.Recv == nil {
				if ast.IsExported(x.Name.Name) {
					out = append(out, x.Name.Name)
				}
				continue
			}
			typ := x.Recv.List[0].Type
			if st, ok := typ.(*ast.StarExpr); ok {
				typ = st.X
			}
			if id, ok := typ.(*ast.Ident); ok && ast.IsExported(id.Name) && ast.IsExported(x.Name.Name) {
				out = append(out, id.Name+"."+x.Name.Name)
			}
		case *ast.GenDecl:
			for _, sp := range x.Specs { // bounded by the declaration (P10-02)
				switch v := sp.(type) {
				case *ast.TypeSpec:
					if ast.IsExported(v.Name.Name) {
						out = append(out, v.Name.Name)
					}
				case *ast.ValueSpec:
					for _, id := range v.Names { // bounded by the spec (P10-02)
						if ast.IsExported(id.Name) {
							out = append(out, id.Name)
						}
					}
				}
			}
		}
	}
	return out
}

// entryProblems is every way the deck's exported names differ from tier 1: a
// name it exports that deckEntry does not list, and a listed name it no
// longer declares.
func entryProblems(names []string) []string {
	var out []string
	for _, n := range names { // bounded by the names (P10-02)
		if !slices.Contains(deckEntry, n) {
			out = append(out, n+" is exported by the deck and is not in its tier 1 (deckEntry, design AP-1.5): the root's reach grows only by a listed entry point")
		}
	}
	for _, n := range deckEntry { // bounded by the list (P10-02)
		if !slices.Contains(names, n) {
			out = append(out, n+" is in the deck's tier 1 and the deck no longer declares it: take it off deckEntry")
		}
	}
	return out
}
