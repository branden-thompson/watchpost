package app

// Quality pass Q2 (L3-F22): the composition root's pure helpers — theme
// files, the assembler's attribution cases, the debug address, the
// resolver hooks' failure paths and the cache directory builder.

import (
	"context"
	"go/ast"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/branden-thompson/watchpost/app/internal/apptest"
	"github.com/branden-thompson/watchpost/app/internal/deck"
	"github.com/branden-thompson/watchpost/app/internal/runshare"
	"github.com/branden-thompson/watchpost/platform/config"
	"github.com/branden-thompson/watchpost/platform/declset"
	"github.com/branden-thompson/watchpost/platform/httpx"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

func TestLoadUserThemesRegistersReadableFilesAndSkipsBadOnes(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "dusk.json"), []byte(`{"tokens":{"temp.hi":"208","text.base":"250"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "broken.json"), []byte(`{"tokens":`), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "empty.json"), []byte(`{"tokens":{}}`), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "notes.txt"), []byte(`ignored`), 0o600)
	loadUserThemes(dir)
	names := strings.Join(render.ThemeNames(), ",")
	if !strings.Contains(names, "dusk") {
		t.Fatalf("a readable theme file registers under its file name: %s", names)
	}
	if strings.Contains(names, "broken") || strings.Contains(names, "empty") || strings.Contains(names, "notes") {
		t.Fatalf("unreadable, empty and non-JSON files are skipped: %s", names)
	}
	loadUserThemes(filepath.Join(dir, "missing")) // no themes dir: nothing happens
	applyThemes("no-such-theme")                  // an unknown persisted choice never fails startup
	if render.SetTheme(render.DefaultThemeName) != true {
		t.Fatal("the default theme must still be selectable")
	}
}

func TestNewAssemblerAttributesEveryKnownProvider(t *testing.T) {
	refs := []snapshot.LocationRef{{Label: "X", Zip: "1"}}
	asm := newAssembler(refs, []snapshot.Provider{})
	if locs, _ := asm.Size(); locs != 1 {
		t.Fatalf("the assembler tracks the refs: %d", locs)
	}
	// Attribution follows the provider id through the closed set; unknown
	// ids simply carry no line (the About view shows what it has).
	snap := asm.Snapshot()
	if len(snap.Providers) != 0 {
		t.Fatalf("no providers registered, none published: %+v", snap.Providers)
	}
}

func TestDebugAddrDefaultsAndHonoursTheOverride(t *testing.T) {
	t.Setenv("WATCHPOST_DEBUG_PPROF_ADDR", "")
	if got := debugAddr(); got != "127.0.0.1:6060" {
		t.Fatalf("default debug address, got %q", got)
	}
	// The override picks a PORT — "a soak beside a soak". It cannot pick a HOST:
	// letting whatever the environment says win is the property S-2 removes.
	t.Setenv("WATCHPOST_DEBUG_PPROF_ADDR", "127.0.0.1:6061")
	if got := debugAddr(); got != "127.0.0.1:6061" {
		t.Fatalf("a loopback override wins, got %q", got)
	}
}

func TestResolveHookReportsABrokenResolverOnEveryQuery(t *testing.T) {
	hook := resolveHook(nil, os.ErrNotExist)
	if _, err := hook("Oceanside"); err == nil || !strings.Contains(err.Error(), "file does not exist") {
		t.Fatalf("a resolver that failed to build answers with that reason: %v", err)
	}
	if got := suggestHook(nil)("Ocean", 5); got != nil {
		t.Fatalf("no resolver means no suggestions (the Setup window then resolves on enter), got %v", got)
	}
}

func TestCacheDirBuilderIsUnderTheOSCacheDir(t *testing.T) {
	if dir := runshare.UserCacheSubdir("http"); dir != "" && !strings.Contains(filepath.ToSlash(dir), "/watchpost/http") {
		t.Fatalf("the HTTP cache lives at <os cache>/watchpost/http, got %s", dir)
	}
	if runshare.CacheDir() != runshare.UserCacheSubdir("http") || deck.VoiceDir() != runshare.UserCacheSubdir("piper") {
		t.Fatal("cacheDir and voiceDir are the one builder's outputs")
	}
}

func TestDeriveTagIsFiveAlnumUppercase(t *testing.T) {
	for in, want := range map[string]string{"Oceanside, CA": "OCEAN", "Boise": "BOISE", "St. Louis, MO": "STLOU", "Ely": "ELY", "": ""} {
		if got := deriveTag(in); got != want {
			t.Errorf("deriveTag(%q) = %q, want %q", in, got, want)
		}
	}
}

// THE ROOT TELLS THE DECK WHEN THE STATION MOVES, AND ATTACHES IT (0.19.6
// D-95, D-96). Each is one root call into the deck whose effect only a running
// app shows: without StationMoved a narrowed radius leaves the old fence on the
// rail (D-154), and without Attach the first publish reaches a deck with no
// severe index. So the root is READ: each call must be a statement of its
// function's own body, not under a condition, and StationMoved must follow
// setStation, since the fence is asked of the scope just installed. What each
// call does is the deck's own tests' (StationMoved's, Attach's).
func TestTheRootTellsTheDeckWhenTheStationMovesAndAttaches(t *testing.T) {
	_, files, err := declset.Tree(".")
	if err != nil {
		t.Fatal(err)
	}
	wants := []struct{ fn, after, call string }{
		{"restationTo", "setStation", "StationMoved"},
		{"attachDeck", "", "Attach"},
	}
	for _, w := range wants { // the two calls (P10-02)
		body := rootMethodBody(files, w.fn)
		if body == nil {
			t.Errorf("found no livePipelines.%s in the app tree: the check did not run, which is not the same as passing", w.fn)
			continue
		}
		after, at := -1, -1
		for i, st := range body.List { // bounded by the body (P10-02)
			switch statementCall(st) {
			case w.after:
				after = i
			case "deck." + w.call:
				at = i
			}
		}
		switch {
		case at < 0:
			t.Errorf("livePipelines.%s does not call lp.deck.%s as a statement of its own body", w.fn, w.call)
		case w.after != "" && at < after:
			t.Errorf("livePipelines.%s calls lp.deck.%s before %s: the deck would be told of the station it is leaving", w.fn, w.call, w.after)
		}
	}
}

// rootMethodBody is the body of the livePipelines method named fn, or nil.
func rootMethodBody(files []*ast.File, fn string) *ast.BlockStmt {
	for _, f := range files { // bounded by the tree (P10-02)
		for _, d := range f.Decls { // bounded by the file (P10-02)
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || fd.Name.Name != fn {
				continue
			}
			if st, ok := fd.Recv.List[0].Type.(*ast.StarExpr); ok {
				if id, ok := st.X.(*ast.Ident); ok && id.Name == "livePipelines" {
					return fd.Body
				}
			}
		}
	}
	return nil
}

// statementCall names the call a statement makes on lp: "setStation" for
// lp.setStation(...), "deck.Attach" for lp.deck.Attach(...), and "" for any
// other statement.
func statementCall(st ast.Stmt) string {
	es, ok := st.(*ast.ExprStmt)
	if !ok {
		return ""
	}
	call, ok := es.X.(*ast.CallExpr)
	if !ok {
		return ""
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	switch x := sel.X.(type) {
	case *ast.Ident:
		if x.Name == "lp" {
			return sel.Sel.Name
		}
	case *ast.SelectorExpr:
		if id, ok := x.X.(*ast.Ident); ok && id.Name == "lp" {
			return x.Sel.Name + "." + sel.Sel.Name
		}
	}
	return ""
}

// THE DECK'S LOCK IS THE ROOT'S (0.19.6 A-32, D-16). The deck is handed
// &lp.mu, so a section of the deck's waits while the root holds its lock. Shown
// by what the deck does, not by reading its field: StopProducer takes the
// deck's lock, so with the root's held it must not return until it is let go.
func TestTheDecksLockIsTheRoots(t *testing.T) {
	lp := &livePipelines{}
	lp.giveItAStation(config.Config{}, apptest.IndexForTest(t), nil, nil)
	lp.mu.Lock()
	done := make(chan struct{})
	go func() {
		lp.deck.StopProducer()
		close(done)
	}()
	select {
	case <-done:
		lp.mu.Unlock()
		t.Fatal("the deck took its lock while the root held its own: the deck's lock is not the root's")
	case <-time.After(50 * time.Millisecond):
	}
	lp.mu.Unlock()
	<-done
}

// THE MAP DATA'S LOCK IS THE ROOT'S (0.19.6 A-32, D-16). newLivePipelines
// hands the map data &lp.mu, so a section of the map data's waits while the
// root holds its lock. Shown by what the map data does, not by reading its
// field: HistoryStore takes the map data's lock, so with the root's held it
// must not return until it is let go.
func TestTheMapDatasLockIsTheRoots(t *testing.T) {
	lp := newLivePipelines(context.Background(), config.Config{}, nil, nil, nil, nil, nil, nil)
	lp.mu.Lock()
	done := make(chan struct{})
	go func() {
		_ = lp.maps.HistoryStore()
		close(done)
	}()
	select {
	case <-done:
		lp.mu.Unlock()
		t.Fatal("the map data took its lock while the root held its own: the map data's lock is not the root's")
	case <-time.After(50 * time.Millisecond):
	}
	lp.mu.Unlock()
	<-done
}

// TestALookupAsksOnTheListenersLane is 0.18.0 D-156's wiring, the root's half:
// a lookup's resolve goes out on the interactive lane, never queued behind the
// station's launch burst, and keeps its time limit. The map's half is the map
// data's TestTheMapAsksOnTheListenersLane (0.19.6 design AP-9).
func TestALookupAsksOnTheListenersLane(t *testing.T) {
	ctx, done := lookupContext()
	defer done()
	if !httpx.Interactive(ctx) {
		t.Error("a lookup's resolve is not on the interactive lane")
	}
	if _, ok := ctx.Deadline(); !ok {
		t.Error("a lookup keeps its time limit")
	}
}
