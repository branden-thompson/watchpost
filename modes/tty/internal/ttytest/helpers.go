package ttytest

// helpers.go — the pure helpers more than one package's tests need:
// stripping ANSI, the first line two frames differ at, a token's presence, a
// card, the masthead's snapshot, the loaded pool's size, the masthead guard's
// check, and the golden frames' check and instant (design CK-4; 0.19.6 A-33).

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/branden-thompson/watchpost/platform/lineup"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// StripANSI removes SGR sequences for column math in tests.
func StripANSI(s string) string {
	return regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(s, "")
}

// FirstDiffLine is the first line, counted from 1, at which two frames differ, and
// what each has there ("" past a frame's end).
func FirstDiffLine(want, got string) (int, string, string) {
	ws, gs := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := range max(len(ws), len(gs)) {
		var w, g string
		if i < len(ws) {
			w = ws[i]
		}
		if i < len(gs) {
			g = gs[i]
		}
		if w != g {
			return i + 1, w, g
		}
	}
	return 0, "", ""
}

// ContainsToken reports whether s holds sub, and an empty sub is held by
// nothing: a token that resolved to "" fails the check rather than matching
// every frame.
func ContainsToken(s, sub string) bool {
	return sub != "" && len(s) >= len(sub) && indexOfSub(s, sub) >= 0
}

func indexOfSub(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func Card(t *testing.T, id, subject string) lineup.Card {
	t.Helper()
	c, err := lineup.Propose(lineup.Card{ID: id, Slot: lineup.LocationReport, Subject: subject, Headline: subject, State: lineup.Proposed})
	if err != nil {
		t.Fatalf("proposing %s: %v", id, err)
	}
	// The lineup holds ADMITTED cards only — its own invariant, and it refuses
	// a proposed one. The fixture follows the real lifecycle rather than
	// side-stepping it.
	c, err = c.To(lineup.Admitted)
	if err != nil {
		t.Fatalf("admitting %s: %v", id, err)
	}
	return c
}

// MastheadSnap is a snapshot with providers, so the API summary has something
// to count.
func MastheadSnap() *snapshot.Snapshot {
	at := time.Date(2026, 8, 28, 19, 15, 0, 0, time.UTC)
	return &snapshot.Snapshot{Providers: []snapshot.ProviderStatus{
		{ID: "a", Status: snapshot.ProviderOK, FetchedAt: at},
		{ID: "b", Status: snapshot.ProviderOK, FetchedAt: at},
	}}
}

// LoadedPoolSize is the pool's own cap, stated here because `modes/tty` may not
// import `domains/locations` (make lint-imports) — the same tie the service
// radius bounds already carry.
const LoadedPoolSize = 25

// MastheadMoved reports whether a change moved a surface's masthead, and fails
// the test when it did and the key did not. The keys are the kit's, compared
// with ==, so a test outside the kit need not name their type (design CK-4).
func MastheadMoved(t *testing.T, surface, field string, before, after string, k0, k1 any) bool {
	t.Helper()
	if before == after {
		return false
	}
	if k0 == k1 {
		t.Errorf("%s: changing %s changes the masthead and NOT mastheadKey: the masthead memo (internal/frame's masthead.go, MastheadSlot) will draw the old masthead; add what %s changes to MastheadKeyOf", surface, field, field)
	}
	return true
}

// GoldenNow is the instant every surface golden is drawn at.
func GoldenNow() time.Time { return time.Date(2026, 8, 24, 1, 2, 0, 0, time.UTC) }

// CheckGolden compares a frame with its golden file, or writes the file when
// update is set. Each package's tests own their -update-golden flag and pass
// its value (0.19.6 A-33).
func CheckGolden(t *testing.T, path, got string, update bool) {
	t.Helper()
	if update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s (%d bytes)", path, len(got))
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("no golden yet: run with -update-golden (%v)", err)
	}
	if got != string(want) {
		line, w, g := FirstDiffLine(string(want), got)
		t.Fatalf("%s differs from its golden at line %d:\n want: %q\n  got: %q\n"+
			"If the change is intended, re-run with -update-golden and record why in the release's build log.",
			filepath.Base(path), line, w, g)
	}
}

// MsgsOf runs a command, and a batch's commands, and returns what they say,
// in the order they run: each batch's commands in turn, a nested batch's
// whole before the next.
//
// A TIMER IS NOT WAITED OUT, AND NOTHING ELSE IS ABANDONED. A tea.Tick's
// command sleeps its interval, and these tests do not look for it past a
// moment. Every other command runs to its end: a short fixed budget per
// command would drop the late ones silently - and under -race the radar's
// decode takes ~600 ms, so its answer would be dropped while its goroutine
// kept writing the map the test then reads. A command that does not end
// within CmdLimit fails the test, loudly.
func MsgsOf(t testing.TB, cmd tea.Cmd) []tea.Msg {
	t.Helper()
	var all []tea.Msg
	todo := []tea.Cmd{cmd}           // the commands still to run, the next last
	for n := 0; len(todo) > 0; n++ { // bounded (P10-02): a batch past maxCmds is a test bug
		if n == maxCmds {
			t.Fatalf("one command ran more than %d: a batch that never ends", maxCmds)
		}
		c := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if c == nil {
			continue
		}
		msg, ok := cmdMsg(t, c)
		if !ok {
			continue // a timer, not waited out
		}
		if batch, isBatch := msg.(tea.BatchMsg); isBatch {
			for i := len(batch) - 1; i >= 0; i-- { // bounded by the batch (P10-02)
				todo = append(todo, batch[i])
			}
			continue
		}
		all = append(all, msg)
	}
	return all
}

// maxCmds is the most commands MsgsOf runs for one: far past any batch the
// surfaces build.
const maxCmds = 1 << 12

// cmdMsg runs one command as MsgsOf does: to its end, or a timer for a
// moment, false when it is not waited out.
func cmdMsg(t testing.TB, cmd tea.Cmd) (tea.Msg, bool) {
	t.Helper()
	limit := CmdLimit
	if IsTimer(cmd) {
		limit = 200 * time.Millisecond
	}
	out := make(chan tea.Msg, 1)
	go func() { out <- cmd() }()
	select {
	case msg := <-out:
		return msg, true
	case <-time.After(limit):
		if limit != CmdLimit {
			return nil, false
		}
		t.Fatalf("a command did not end within %v: %s", CmdLimit, CmdName(cmd))
		return nil, false
	}
}

// CmdLimit is how long MsgsOf waits for a command that is not a timer: far
// past any honest one, so reaching it is a hang, not a slow machine.
const CmdLimit = 30 * time.Second

// IsTimer: the command is bubbletea's Tick or Every, which sleep by design.
func IsTimer(cmd tea.Cmd) bool {
	n := CmdName(cmd)
	return strings.HasPrefix(n, "charm.land/bubbletea/v2.Tick.") || strings.HasPrefix(n, "charm.land/bubbletea/v2.Every.")
}

// CmdName is the function a command is, by its full name.
func CmdName(cmd tea.Cmd) string {
	if f := runtime.FuncForPC(reflect.ValueOf(cmd).Pointer()); f != nil {
		return f.Name()
	}
	return "?"
}

// isBraille reports a braille cell, the picture's.
func IsBraille(r rune) bool { return r >= 0x2800 && r <= 0x28ff }

// HeldTick is a timed message a test's model armed: the command answers at
// once with this, so a test reads that a tick was armed without waiting it out.
type HeldTick struct {
	After time.Duration
	Msg   tea.Msg
}

// HeldTicks is the tick maker the Propagation tests give a model: its
// command answers at once with a HeldTick.
func HeldTicks(d time.Duration, m tea.Msg) tea.Cmd {
	return func() tea.Msg { return HeldTick{After: d, Msg: m} }
}
