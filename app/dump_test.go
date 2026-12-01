package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/branden-thompson/watchpost/app/internal/apptest"
	"github.com/branden-thompson/watchpost/app/internal/mapdata"
	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/modes/tty/mapview"
	"github.com/branden-thompson/watchpost/platform/config"
	"github.com/branden-thompson/watchpost/platform/history"
	"github.com/branden-thompson/watchpost/platform/httpx"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// Quality pass Q0 (plan §2.1, Q0 task 4): the diagnostic dump — files,
// permissions, counters.json content, the rate bound, retention, and the
// invariant that a missing directory is an error, never a panic.

// testDumper builds a dumper whose process started 90 s before `started`
// and whose disk gauges point at the temp dir (never the developer's
// real cache).
func testDumper(t *testing.T, dir string, started time.Time) *dumper {
	t.Helper()
	c, err := httpx.New(httpx.Config{UserAgent: "t (t@example.com)"})
	if err != nil {
		t.Fatal(err)
	}
	return newDumper(dir, started.Add(-90*time.Second),
		func() diagSources {
			return diagSources{clients: []*httpx.Client{c}, cacheDir: dir, profilesDir: dir, voicesDir: dir}
		},
		func() tty.Stats { return tty.Stats{Requests: c.RequestStats()} })
}

func TestDumpWritesProfilesAndCounters(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 8, 26, 12, 0, 0, 0, time.UTC)
	d := testDumper(t, root, now)
	dir, err := d.Dump(now)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(dir) != "20260826T120000Z" {
		t.Fatalf("dump dirs are UTC timestamps, got %s", dir)
	}
	for _, name := range []string{"heap.pb.gz", "allocs.pb.gz", "goroutine.pb.gz", "threadcreate.pb.gz", "counters.json"} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("%s must be written: %v", name, err)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
			t.Fatalf("%s must be 0600, got %v", name, info.Mode().Perm())
		}
		if info.Size() == 0 {
			t.Fatalf("%s must not be empty", name)
		}
	}
	if info, _ := os.Stat(dir); runtime.GOOS != "windows" && info.Mode().Perm() != 0o700 {
		t.Fatalf("the dump dir must be 0700, got %v", info.Mode().Perm())
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "counters.json"))
	var rec dumpRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatalf("counters.json must parse: %v", err)
	}
	if rec.Mem.HeapAlloc == 0 || rec.Goroutines == 0 || rec.Threads == 0 || rec.UptimeS < 89 {
		t.Fatalf("counters must carry live memory, goroutines, threads and uptime: %+v", rec)
	}
	want := map[string]bool{"httpx.mem.entries": false, "httpx.neg.entries": false, "tz.cache": false, "disk.cache": false, "disk.profiles": false, "disk.voices": false}
	for _, g := range rec.Gauges {
		if _, ok := want[g.Name]; ok {
			want[g.Name] = true
		}
	}
	for name, seen := range want {
		if !seen {
			t.Fatalf("gauge %s missing from counters.json", name)
		}
	}
	if _, ok := rec.Pipelines["priority"]; !ok {
		t.Fatal("pipelines must be present even before a publish")
	}
	if d.note() == "" || d.note()[len(d.note())-len(dir):] != dir {
		t.Fatalf("the [S] note must name the dump: %q", d.note())
	}
}

func TestDumpRateBound(t *testing.T) {
	d := testDumper(t, t.TempDir(), time.Now())
	now := time.Now()
	if _, err := d.Dump(now); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Dump(now.Add(30 * time.Second)); err != errDumpTooSoon {
		t.Fatalf("a second dump within a minute must be refused, got %v", err)
	}
	if _, err := d.Dump(now.Add(61 * time.Second)); err != nil {
		t.Fatalf("a dump a minute later must succeed: %v", err)
	}
}

func TestDumpKeepsOnlyTheNewest(t *testing.T) {
	root := t.TempDir()
	for i := range dumpKeep + 3 {
		if err := os.Mkdir(filepath.Join(root, time.Date(2026, 1, 1+i, 0, 0, 0, 0, time.UTC).Format(dumpTimeLayout)), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	d := testDumper(t, root, time.Now())
	dir, err := d.Dump(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(root)
	if len(entries) != dumpKeep {
		t.Fatalf("retention keeps %d dumps, found %d", dumpKeep, len(entries))
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatal("the newest dump must survive pruning")
	}
	if _, err := os.Stat(filepath.Join(root, "20260101T000000Z")); err == nil {
		t.Fatal("the oldest dump must be pruned")
	}
}

func TestDumpRequiresADirectory(t *testing.T) {
	d := testDumper(t, "", time.Now())
	if _, err := d.Dump(time.Now()); err == nil {
		t.Fatal("no cache directory must be an error, not a panic")
	}
	if d.note() != "" {
		t.Fatal("a refused dump leaves no note")
	}
}

func TestDirGauge(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "a"), []byte("12345"), 0o600)
	_ = os.Mkdir(filepath.Join(dir, "sub"), 0o700)
	_ = os.WriteFile(filepath.Join(dir, "sub", "b"), []byte("123"), 0o600)
	if g := dirGauge("x", dir, false); g.Len != 1 || g.Bytes != 5 {
		t.Fatalf("flat gauge counts regular files in the directory only: %+v", g)
	}
	if g := dirGauge("x", dir, true); g.Len != 2 || g.Bytes != 8 {
		t.Fatalf("recursive gauge counts the subtree: %+v", g)
	}
	if g := dirGauge("x", filepath.Join(dir, "missing"), true); g.Len != 0 || g.Bytes != 0 {
		t.Fatalf("a missing directory is a zero gauge: %+v", g)
	}
	if g := dirGauge("x", "", false); g.Len != 0 {
		t.Fatal("an empty path is a zero gauge")
	}
}

func TestPublisherCountsPublishesAndFoldedTriggers(t *testing.T) {
	pb := &publisher{run: func() *snapshot.Snapshot { return nil }}
	pb.Trigger()
	pb.Trigger() // inside the window: folds (a loaded runner may let the window fire between calls)
	pb.Trigger()
	// Every trigger ends as a publish or a fold, but a publish counts only
	// after its run — and a loaded runner (ubuntu CI under -race, PR #4) can
	// have a second one in flight when the first is done. Wait for the sum,
	// not for the first publish.
	apptest.WaitUntil(t, "three triggers published or folded", func() bool {
		st := pb.stats()
		return st.Publishes+st.Folded == 3
	})
	st := pb.stats()
	if st.Publishes < 1 || st.Publishes+st.Folded != 3 {
		t.Fatalf("every trigger is either published or folded, at least one publish: got %+v", st)
	}
	if st.Publishes == 1 && st.Folded != 2 {
		t.Fatalf("triggers inside one window fold into it, got %+v", st)
	}
}

// Quality pass Q7: the counters' memory rows are read after a GC — the
// post-GC series the soak statistic is defined on — not just the dump's.
func TestCountersRecordRunsAGCFirst(t *testing.T) {
	d := testDumper(t, t.TempDir(), time.Now())
	var before runtime.MemStats
	runtime.ReadMemStats(&before)
	rec := d.record(time.Now())
	if rec.Mem.NumGC <= before.NumGC {
		t.Fatalf("record must collect before it reads: NumGC %d -> %d", before.NumGC, rec.Mem.NumGC)
	}
}

// A PATH ON SCREEN MUST NOT CARRY THE ACCOUNT NAME. README captures of the [S]
// window shipped the maintainer's username publicly from 0.13.0, and no grep
// could have found it — by the time it is in a PNG it is pixels. The fix is at
// the source so every future capture is safe without anyone remembering.
func TestTheDumpHintNeverShowsTheHomePath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Skip("no home directory on this host")
	}
	got := dumpHint(4242, filepath.Join(home, "Library", "Caches", "watchpost", "profiles"))
	if strings.Contains(got, home) {
		t.Errorf("the [S] dump hint carries the home path: %q", got)
	}
	if !strings.Contains(got, "~") {
		t.Errorf("the home prefix was not abbreviated: %q", got)
	}
	// A path outside the home is left exactly as it is — half-rewriting is worse.
	if out := abbreviateHome("/var/tmp/watchpost"); out != "/var/tmp/watchpost" {
		t.Errorf("a path outside the home was rewritten: %q", out)
	}
	// The bare home abbreviates, and a sibling directory that merely SHARES the
	// prefix must not (…/homeless is not under …/home).
	if out := abbreviateHome(home); out != "~" {
		t.Errorf("the bare home did not abbreviate: %q", out)
	}
	if out := abbreviateHome(home + "extra"); out != home+"extra" {
		t.Errorf("a sibling sharing the prefix was rewritten: %q", out)
	}
}

// FR-9.4 — A DEBUG DUMP CARRIES NO COORDINATES. The transmitter is a real
// person's antenna at metre precision; the operator is told it never reaches a
// dump, and this is the assertion behind that sentence: nothing the dumper
// writes names a latitude, a longitude, a transmitter, or a location.
func TestADumpCarriesNoCoordinates(t *testing.T) {
	dir := t.TempDir()
	d := testDumper(t, dir, time.Now())
	path, err := d.Dump(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("the dump wrote nothing; there is nothing to assert over")
	}
	for _, e := range entries { // bounded by the dump's files (P10-02)
		if !strings.HasSuffix(e.Name(), ".json") {
			continue // runtime profiles: heap, allocs, goroutine, threadcreate
		}
		raw, err := os.ReadFile(filepath.Join(path, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		body := strings.ToLower(string(raw))
		for _, word := range []string{`"lat"`, `"lon"`, "transmitter", "location", "coordinate"} { // bounded by the word list (P10-02)
			if strings.Contains(body, word) {
				t.Errorf("%s carries %q — a dump must not name where the operator is (FR-9.4)", e.Name(), word)
			}
		}
	}
}

// TestTheHistoryStoresCachesAreGauged is 0.19.0 D-242: the counters carry the
// days the history store holds for readers, with their weight, and the days
// it indexes for recording, so a soak sees them; with no store, neither.
func TestTheHistoryStoresCachesAreGauged(t *testing.T) {
	gauge := func(gs []Gauge, name string) (Gauge, bool) {
		for _, g := range gs {
			if g.Name == name {
				return g, true
			}
		}
		return Gauge{}, false
	}
	none := (&livePipelines{}).sources().gauges()
	if _, ok := gauge(none, "history.days"); ok {
		t.Error("no store, yet a history gauge")
	}
	hourly := history.Dataset{Name: "hourly", Version: 1, Step: time.Hour, Fields: []history.Field{{Name: "t"}}}
	store := history.Open(t.TempDir(), time.Now, hourly)
	at := time.Now().UTC().Truncate(time.Hour)
	if !store.Record(hourly.Name, history.Record{Key: history.Key{Source: "ndfd", Place: "us-a"}, At: at, IssuedAt: at, Doc: []byte(`{"t":1}`)}) {
		t.Fatal("not recorded")
	}
	gs := diagSources{history: store}.gauges()
	days, okD := gauge(gs, "history.days")
	index, okI := gauge(gs, "history.index")
	if !okD || !okI || days.Len != 0 || index.Len != 1 {
		t.Errorf("after one record: days %+v (%v), index %+v (%v); want none held for readers, one indexed", days, okD, index, okI)
	}
}

// TestThePropagationClientsWireBytesReachTheCounters is 0.19.0 G1's
// downloads (D-141, DN-12), the dump's half: the counters record carries what
// the propagation client read off the wire, nothing before the first update
// makes it, and the root hands the dump the map data to read it from. The map
// data's half is TestTheMapDataCountsWhatThePropagationClientRead.
func TestThePropagationClientsWireBytesReachTheCounters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("grid")) }))
	defer srv.Close()
	client, err := httpx.NewPlain(httpx.PlainConfig{UserAgent: "watchpost-test"})
	if err != nil {
		t.Fatal(err)
	}
	d := newDumper(t.TempDir(), time.Now(), func() diagSources { return diagSources{wire: plainWire{client}} }, func() tty.Stats { return tty.Stats{} })
	if got := d.record(time.Now()).PropagationWireBytes; got != 0 {
		t.Fatalf("%d bytes counted before any update", got)
	}
	if _, err := client.Get(context.Background(), srv.URL, "", ""); err != nil {
		t.Fatal(err)
	}
	if got := d.record(time.Now()).PropagationWireBytes; got <= int64(len("grid")) || got != client.WireBytes() {
		t.Errorf("the counters carry %d wire bytes; the client read %d", got, client.WireBytes())
	}
	lp := &livePipelines{}
	lp.maps = mapdata.New(mapdata.Config{Mu: &lp.mu})
	if src := lp.sources(); src.wire != lp.maps || src.timings != lp.maps {
		t.Error("the root does not hand the dump the map data's counters")
	}
}

// TestTheTimingsReachTheCounters is W14's instrument (D-154), the counters'
// half: the intervals the map data's hook keeps are in the counters record, in
// order. The log's own bound is TestTheTimingLogKeepsTheNewestInOrder.
func TestTheTimingsReachTheCounters(t *testing.T) {
	t.Setenv("WATCHPOST_DEBUG_TIMING", "1")
	lp := &livePipelines{}
	lp.maps = mapdata.New(mapdata.Config{Mu: &lp.mu})
	var c tty.Config
	lp.maps.FillConfig(&c, config.Default(), nil)
	for i := range 3 {
		c.FrameTimed(mapview.Timing{Trigger: "open", Event: "settled", After: time.Duration(i) * time.Millisecond})
	}
	d := testDumper(t, t.TempDir(), time.Now())
	src := d.sources
	d.sources = func() diagSources { s := src(); s.timings = lp.maps; return s }
	rec := d.record(time.Now())
	if len(rec.Timings) != 3 || rec.Timings[0].Seq != 1 || rec.Timings[2].MS != 2 {
		t.Errorf("the counters record carries %+v; want the three intervals in order", rec.Timings)
	}
}

// plainWire hands the dump a client's own wire count under the map data's
// method name (0.19.6 D-22).
type plainWire struct{ *httpx.Plain }

func (p plainWire) PropagationWireBytes() int64 { return p.WireBytes() }
