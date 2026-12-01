package tty

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/modes/tty/internal/controls"
	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

func TestSetupWindowOpensOnSAndAtLaunch(t *testing.T) {
	// UAT 100: [s] Setup at any time; first run / `watchpost setup` opens it
	// at once, over the dashboard like every other modal.
	m := dash(t)
	m, _ = m.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	d := m.(Dashboard)
	if d.modal != modalSetup {
		t.Fatal("[s] must open the Setup window")
	}
	if view := ttytest.StripANSI(d.View().Content); !strings.Contains(view, "Settings") || !strings.Contains(view, "Default location:") {
		t.Fatalf("Settings window missing:\n%s", view)
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.(Dashboard).modal == modalSetup {
		t.Fatal("esc closes it without saving")
	}
	first, err := NewDashboard(Config{Version: "t", OpenSetup: true})
	if err != nil || first.modal != modalSetup {
		t.Fatalf("OpenSetup opens the window at launch (%v)", err)
	}
	if view := ttytest.StripANSI(first.View().Content); !strings.Contains(view, "Default location:") {
		t.Fatalf("an empty dashboard with the Setup window must render:\n%s", view)
	}
}

func TestSetupFormNoKeyIsTheDefaultDataSet(t *testing.T) {
	// UAT 100 / 111.3: one form, both questions visible; enter on question 1
	// takes the pick and moves the focus to question 2; enter there with an
	// empty key saves — the default data set, no key.
	h := &setupHarness{}
	m, err := NewDashboard(h.config())
	if err != nil {
		t.Fatal(err)
	}
	var model tea.Model = m
	model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	model, _ = model.Update(SnapshotMsg{Snap: ttytest.Snap()}) // an existing watchlist stays, below the new default
	model, _ = model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	view := ttytest.StripANSI(model.(Dashboard).View().Content)
	for _, want := range []string{"› Default location:", "NASA FIRMS key:", "Key: ▌", "[tab] Next tab", "[enter] Next"} /* D-62: tab switches tabs */ {
		if !strings.Contains(view, want) {
			t.Fatalf("the form shows every question at once, missing %q:\n%s", want, view)
		}
	}
	// UAT 111.4: the chip row wraps by chip inside the inset — no line
	// runs to the window's edge, no chip is split.
	d0 := model.(Dashboard)
	for _, l := range d0.setupLines(d0.opts()) {
		if w := render.Width(ttytest.StripANSI(l)); w > d0.modalWidth()-7 {
			t.Fatalf("setup line runs past the inset (%d): %q", w, ttytest.StripANSI(l))
		}
	}
	// The reveal chip appears only when there is a TYPED key to reveal: the
	// stored key is never shown (the app hands this window only its tail).
	if strings.Contains(view, "ctrl+r") {
		t.Fatalf("nothing typed yet: no reveal chip\n%s", view)
	}
	model = typeText(model, "oce")
	if view := ttytest.StripANSI(model.(Dashboard).View().Content); !strings.Contains(view, "› Oceanside, CA (92057)") {
		t.Fatalf("type-ahead hint missing:\n%s", view)
	}
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	view = ttytest.StripANSI(model.(Dashboard).View().Content)
	// The key row is a TEXT FIELD, so its chip reads Next: enter commits the
	// field and moves on. Saving from a field would make it unreachable
	// (UAT #12).
	if !strings.Contains(view, "Default location: Oceanside, CA (92057)") || !strings.Contains(view, "› NASA FIRMS key") || !strings.Contains(view, "[enter] Next") {
		t.Fatalf("enter accepts the pick and focuses the key row:\n%s", view)
	}

	// The key field commits and moves on; the next row is not a field, so
	// enter there saves.
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	_, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("enter past the text fields saves")
	}
	model = drain(t, model, cmd)
	d := model.(Dashboard)
	if d.modal == modalSetup || h.setups != 1 || h.key != "" || h.def == nil || h.def.Zip != "92057" {
		t.Fatalf("no key: Setup hook once with the location and an empty key: %+v key=%q open=%v", h.def, h.key, d.modal == modalSetup)
	}
	if len(h.watch) != 1 || h.watch[0].Zip != "92057" || d.selected != 0 { // the fixture's only favourite IS Oceanside: kept once, on top
		t.Fatalf("the default leads the committed watchlist, never duplicated, focus on it: %+v", h.watch)
	}
	// tab moves between the questions both ways; saving without a location
	// on a first run sends the focus back with the reason.
	first, _ := NewDashboard(h.config())
	var fm tea.Model = first
	fm, _ = fm.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	// tab moves between GROUPS (five stops), so the key row is reached
	// with ↓ within DATA; tab from DATA lands on the events group.
	fm, _ = fm.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if !strings.Contains(ttytest.StripANSI(fm.(Dashboard).View().Content), "› NASA FIRMS key") {
		t.Fatal("down moves to the key row")
	}
	fm, _ = fm.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // the key field commits and moves on
	fm, _ = fm.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // → Save (no location on a first run)
	if fd := fm.(Dashboard); fd.setup.focus != rowLocation || !strings.Contains(ttytest.StripANSI(fd.View().Content), "choose your default location first") {
		t.Fatalf("saving without a location goes back to question 1 with the reason:\n%s", ttytest.StripANSI(fd.View().Content))
	}
	fm, _ = fm.Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	// shift+tab from the FIRST tab wraps to the LAST (D-62) — derived from the
	// tabs this surface shows, not named, so the next tab added moves the
	// target here rather than turning this into a failure about nothing.
	tabs := fm.(Dashboard).tabsShown()
	last, _ := fm.(Dashboard).firstRowOfTab(tabs[len(tabs)-1])
	if got := fm.(Dashboard).setup.focus; got != last {
		t.Fatalf("shift+tab from the first tab wraps to the last (%v), got %v", last, got)
	}
}

// TestTheFirstRunSetupsEscKeepsTheLocation is 0.19.0 D-336: on a first run
// esc keeps the location the listener chose, as enter does, the window gone at
// once and a window opened before the save lands left open; once a file
// exists, esc on the location row discards an unsaved pick as Settings always
// has.
func TestTheFirstRunSetupsEscKeepsTheLocation(t *testing.T) {
	h := &setupHarness{}
	cfg := h.config()
	cfg.FirstRun = true
	m, err := NewDashboard(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var model tea.Model = m
	model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	model, _ = model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	model = typeText(model, "oce")
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // the pick, shown as the default
	if v := ttytest.StripANSI(model.(Dashboard).View().Content); !strings.Contains(v, "[esc] Save") && !strings.Contains(v, "esc Save") {
		t.Fatalf("the first-run window with a pick says esc does something else:\n%s", v)
	}
	model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if d := model.(Dashboard); d.modal == modalSetup {
		t.Fatal("esc on a first run left the window open until the save lands; a key pressed meanwhile would be the window's")
	}
	model, _ = model.Update(tea.KeyPressMsg{Code: 'w', Text: "w"}) // a window opened before the save lands
	model = drain(t, model, cmd)
	if d := model.(Dashboard); d.modal != modalSevere {
		t.Fatalf("the save landing closed window %v, opened after esc; it closes the Setup window alone", d.modal)
	}
	if d := model.(Dashboard); h.setups != 1 || h.def == nil || h.def.Zip != "92057" || d.cfg.FirstRun {
		t.Fatalf("esc on a first run: Setup hook %d times with %+v, first run %v; want once with Oceanside, over", h.setups, h.def, d.cfg.FirstRun)
	}
	later := &setupHarness{}
	m2, _ := NewDashboard(later.config()) // a file exists: not a first run
	var lm tea.Model = m2
	lm, _ = lm.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	lm, _ = lm.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	lm = typeText(lm, "oce")
	lm, _ = lm.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	lm, cmd = lm.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	_ = drain(t, lm, cmd)
	if later.setups != 0 {
		t.Fatalf("esc outside a first run saved the location pick (%d Setup calls); it discards the typed data rows", later.setups)
	}
}

// TestAFirstRunSaveRefusedKeepsThePick is D-336 with a mistyped FIRMS key
// (the VALIDATE red team's VC-1): the save is refused, and the window reopens
// with the location and the key still in it.
func TestAFirstRunSaveRefusedKeepsThePick(t *testing.T) {
	h := &setupHarness{}
	cfg := h.config()
	cfg.FirstRun = true
	cfg.Setup = func(def snapshot.LocationRef, key string) error {
		h.setups++
		return fmt.Errorf("a FIRMS MAP_KEY is 32 hex characters")
	}
	m, err := NewDashboard(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var model tea.Model = m
	model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	model, _ = model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	model = typeText(model, "oce")
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // the pick; focus on the key row
	model = typeText(model, "abc123")
	model, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	model = drain(t, model, cmd)
	d := model.(Dashboard)
	if h.setups != 1 || d.modal != modalSetup || d.setup.ref == nil || d.setup.ref.Zip != "92057" || d.setup.key != "abc123" {
		t.Fatalf("a refused first-run save: %d tries, window open %v, pick %+v, key %q; want the window back with Oceanside and the key", h.setups, d.modal == modalSetup, d.setup.ref, d.setup.key)
	}
}

func TestSetupAlertPreferenceTogglesAndPersists(t *testing.T) {
	h := &setupHarness{}
	m, err := NewDashboard(h.config())
	if err != nil {
		t.Fatal(err)
	}
	var model tea.Model = m
	model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	model, _ = model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	model = typeText(model, "oce")
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // location → key
	// The events group's two options are two ROWS rather than one line with
	// two marks, reached with ↓ on the General tab (D-62).
	model = walkTo(t, model, rowEventsAll)

	view := ttytest.StripANSI(model.(Dashboard).View().Content)
	if !strings.Contains(view, "● All locations (Default)") || !strings.Contains(view, "○ Within [    ] mi") {
		t.Fatalf("the events group starts on All, empty distance:\n%s", view)
	}
	model = typeText(model, "50")
	view = ttytest.StripANSI(model.(Dashboard).View().Content)
	if !strings.Contains(view, "○ All locations") || !strings.Contains(view, "● Within [50") {
		t.Fatalf("typing a distance selects Filtered:\n%s", view)
	}
	// Save persists the radius: enter on the group's LAST row.
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	_, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	drain(t, model, cmd)
	if !h.radiusSet || h.radius != 50 {
		t.Fatalf("the alert radius persists: set=%v radius=%d", h.radiusSet, h.radius)
	}
}

func TestSetupAlertAllPersistsZero(t *testing.T) {
	h := &setupHarness{}
	cfg := h.config()
	cfg.AlertRadiusMi = 25 // a stored radius: the form opens on Filtered [25]
	m, _ := NewDashboard(cfg)
	var model tea.Model = m
	model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	model, _ = model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	model = typeText(model, "oce")
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = walkTo(t, model, rowEventsAll) // → the events group, on General (D-62)
	if view := ttytest.StripANSI(model.(Dashboard).View().Content); !strings.Contains(view, "● Within [25") {
		t.Fatalf("a stored radius opens on Filtered [25]:\n%s", view)
	}
	// space selects the focused radio (the one keyboard rule); ↑↓ move.
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	_, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	drain(t, model, cmd)
	if !h.radiusSet || h.radius != 0 {
		t.Fatalf("switching to All persists 0 (global): set=%v radius=%d", h.radiusSet, h.radius)
	}
}

func TestSetupFormKeyMasksAndStoresIt(t *testing.T) {
	h := &setupHarness{}
	m, err := NewDashboard(h.config())
	if err != nil {
		t.Fatal(err)
	}
	var model tea.Model = m
	model, _ = model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	model = typeText(model, "oce")
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	key := "0123456789abcdef0123456789abcdef"
	model = typeText(model, key)
	view := ttytest.StripANSI(model.(Dashboard).View().Content)
	if strings.Contains(view, key) || !strings.Contains(view, "Key: "+strings.Repeat("•", 32)) {
		t.Fatalf("the key is masked while typed:\n%s", view)
	}
	model, _ = model.Update(tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	if view := ttytest.StripANSI(model.(Dashboard).View().Content); !strings.Contains(view, "Key: "+key) {
		t.Fatalf("ctrl+r reveals it:\n%s", view)
	}
	// Enter on a text field commits it and moves on; enter on the next row —
	// which is not a field — saves.
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // key field → the events group
	_, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})  // → Save
	model = drain(t, model, cmd)
	if model.(Dashboard).modal == modalSetup || h.key != key {
		t.Fatalf("enter stores the key: %q", h.key)
	}
	// A refused key (the hook's word) keeps the window open with the reason.
	h2 := &setupHarness{}
	cfg := h2.config()
	cfg.Setup = func(snapshot.LocationRef, string) error { return fmt.Errorf("a FIRMS MAP_KEY is 32 hex characters") }
	m2, _ := NewDashboard(cfg)
	model = m2
	model, _ = model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	model = typeText(model, "oce")
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // oce → key field
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // key field → the events group
	_, cmd = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})   // → Save
	model = drain(t, model, cmd)
	d := model.(Dashboard)
	if d.modal != modalSetup || !strings.Contains(ttytest.StripANSI(d.View().Content), "setup failed: a FIRMS MAP_KEY is 32 hex") {
		t.Fatalf("a failed setup stays open with the reason:\n%s", ttytest.StripANSI(d.View().Content))
	}
}

func TestSetupFormShowsAStoredFIRMSKeyAndItsHealth(t *testing.T) {
	// UAT 111: on a re-run the form shows the current default and the stored
	// key's tail with how the provider is doing, from the first screen; a
	// bare enter keeps the default, an empty key keeps the stored key.
	h := &setupHarness{}
	cfg := h.config()
	cfg.FIRMSKey = func() string { return "cdef" }
	m, err := NewDashboard(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var model tea.Model = m
	s2 := ttytest.Snap()
	s2.Providers = append(s2.Providers, snapshot.ProviderStatus{ID: "firms", Status: snapshot.ProviderOK, FetchedAt: time.Now()})
	model, _ = model.Update(SnapshotMsg{Snap: s2})
	model, _ = model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	first := ttytest.StripANSI(model.(Dashboard).View().Content)
	for _, want := range []string{"Default location: Oceanside, CA (92057)", "NASA FIRMS key: stored (…cdef) — ✔ working", "empty keeps"} {
		if !strings.Contains(first, want) {
			t.Fatalf("re-run first screen missing %q:\n%s", want, first)
		}
	}
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // keeps the default, focus to the key
	if view := ttytest.StripANSI(model.(Dashboard).View().Content); !strings.Contains(view, "Default location: Oceanside, CA (92057)") || !strings.Contains(view, "› NASA FIRMS key") {
		t.Fatalf("bare enter keeps the default:\n%s", view)
	}
	// Enter on a text field commits it and moves on; enter on the next row —
	// which is not a field — saves.
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // key field → the events group
	_, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})  // → Save
	model = drain(t, model, cmd)
	if h.key != "" || h.setups != 1 || h.def == nil || h.def.Zip != "92057" {
		t.Fatalf("empty key keeps the stored one; the kept default is saved: %q %+v", h.key, h.def)
	}
	// A rejected key says so, in the window, before the user hunts through [S].
	s3 := ttytest.Snap()
	s3.Providers = append(s3.Providers, snapshot.ProviderStatus{ID: "firms", Status: snapshot.ProviderDegraded})
	s3.Warnings = []snapshot.Warning{{Code: "provider_error", Provider: "firms", Message: "firms: FIRMS rejected the MAP_KEY — open Setup ([s]) and paste it again"}}
	model, _ = model.Update(SnapshotMsg{Snap: s3})
	model, _ = model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	if view := ttytest.StripANSI(model.(Dashboard).View().Content); !strings.Contains(view, "stored (…cdef) — ✘ rejected — replace it") {
		t.Fatalf("rejected key must be said in the window:\n%s", view)
	}
}

// UAT 2026-08-30 (#2): saving a cast, closing Setup and re-opening it shows the
// cast just saved, not the LAUNCH-TIME one.
//
// The window is seeded from cfg, and cfg is captured once when the app is
// built — so the save's outcome carries what it wrote, and the model seeds the
// next open from that.
func TestReopeningSetupShowsTheCastThatWasSaved(t *testing.T) {
	h := &setupHarness{}
	cfg := h.config()
	var savedCast CastView
	cfg.Voices = func() []string { return []string{"Samantha", "Rishi", "Daniel"} }
	cfg.SetCast = func(v CastView) error { savedCast = v; return nil }
	cfg.SetTones = func(ToneState) error { return nil }
	m, err := NewDashboard(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var model tea.Model = m
	model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	model, _ = model.Update(SnapshotMsg{Snap: ttytest.Snap()})

	// V opens at the first correspondent row; → picks a voice for it. There is
	// no mode radio and no enabling checkbox.
	model, _ = model.Update(tea.KeyPressMsg{Code: 'V', Text: "V"})
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	picked := model.(Dashboard).setup.cast.Names[roleAlerts]
	if picked == "" {
		t.Fatal("the fixture must pick a voice, or this proves nothing")
	}

	// Save: enter on the group's last row.
	d := model.(Dashboard)
	d.setup.focus = rowCastSeismic
	_, cmd := d.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = drain(t, d, cmd)

	if savedCast.Names[roleAlerts] != picked || savedCast.Mode != castModeOn {
		t.Fatalf("the save must carry what the rows showed: %+v", savedCast)
	}
	if model.(Dashboard).modal == modalSetup {
		t.Fatal("a successful save closes the window")
	}
	// RE-OPEN: the rows must show what was saved, not what was there at launch.
	model, _ = model.Update(tea.KeyPressMsg{Code: 'V', Text: "V"})
	got := model.(Dashboard).setup
	if got.cast.Mode != castModeOn || got.cast.Names[roleAlerts] != picked {
		t.Fatalf("re-opening Setup must show the saved cast, got %+v", got.cast)
	}
}

// UAT 2026-08-30 (#3): ctrl+r works wherever the focus is, because the chip
// that names it is read from anywhere.
func TestCtrlRRevealsFromAnyRow(t *testing.T) {
	h := &setupHarness{}
	m, _ := NewDashboard(h.config())
	var model tea.Model = m
	model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	model, _ = model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyDown}) // → the key row
	model = typeText(model, "abc123")
	if v := ttytest.StripANSI(model.(Dashboard).View().Content); !strings.Contains(v, "Key: •••••") {
		t.Fatalf("the typed key is masked:\n%s", v)
	}
	// From the key row.
	model, _ = model.Update(tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	if v := ttytest.StripANSI(model.(Dashboard).View().Content); !strings.Contains(v, "Key: abc123") {
		t.Fatalf("ctrl+r reveals from the key row:\n%s", v)
	}
	// And from somewhere else entirely.
	model, _ = model.Update(tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl}) // hide again
	model = walkTo(t, model, rowEventsAll)                                // → the events group
	model, _ = model.Update(tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	if v := ttytest.StripANSI(model.(Dashboard).View().Content); !strings.Contains(v, "Key: abc123") {
		t.Fatalf("ctrl+r is a window key, not a row key:\n%s", v)
	}
}

// UAT 2026-08-30 (#4): the picker's press blink must not stay lit "for an
// extended period" — it needs a tick to END it as well as one to START it, or
// it survives until something else happens to redraw the window.
func TestThePickerBlinkIsClearedByATick(t *testing.T) {
	h := &setupHarness{}
	cfg := h.config()
	cfg.Voices = func() []string { return []string{"Samantha", "Rishi"} }
	m, _ := NewDashboard(cfg)
	var model tea.Model = m
	model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	model, _ = model.Update(tea.KeyPressMsg{Code: 'V', Text: "V"})
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyRight})

	d := model.(Dashboard)
	if d.setup.flash != controls.FlashRight {
		t.Fatalf("→ must blink the right chip, got %v", d.setup.flash)
	}
	// The frame must keep ticking while it is lit, or nothing will come back
	// to clear it.
	if !d.tickNeeded() {
		t.Fatal("a lit blink must keep the tick armed, or nothing clears it")
	}
	// After its window, the next tick clears it.
	d.setup.flashEnd = time.Now().Add(-time.Millisecond)
	if got := d.applyTick(); got.setup.flash != controls.FlashNone {
		t.Errorf("the tick after expiry clears the blink, got %v", got.setup.flash)
	}
	// ← blinks the other one.
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	if got := model.(Dashboard).setup.flash; got != controls.FlashLeft {
		t.Errorf("← must blink the left chip, got %v", got)
	}
}

// UAT 2026-08-30 (#8): the window RECORDS every cast change as it is made and
// APPLIES them when it CLOSES.
//
// Needing enter to "lock in" a choice the screen already shows is not
// intuitive; applying each change as it happens would be worse, because a save
// re-casts the deck and the broadcast would hand over on every ←→ press while
// a listener cycles through voices. Recording continuously and applying once
// is both.
func TestSetupAppliesTheCastWhenItCloses(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  tea.KeyPressMsg
	}{
		// esc and the enter-save are the only two exits: while the window is
		// open it owns the keyboard, so s and V type rather than toggle it shut.
		{"esc", tea.KeyPressMsg{Code: tea.KeyEsc}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := &setupHarness{}
			cfg := h.config()
			var saved CastView
			var saves int
			cfg.Voices = func() []string { return []string{"Samantha", "Rishi"} }
			cfg.SetCast = func(v CastView) error { saved, saves = v, saves+1; return nil }
			cfg.SetTones = func(ToneState) error { return nil }
			m, _ := NewDashboard(cfg)
			var model tea.Model = m
			model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
			model, _ = model.Update(tea.KeyPressMsg{Code: 'V', Text: "V"})
			model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyRight}) // pick
			model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyRight}) // and again

			// Nothing has been written yet: the broadcast must not hand over
			// on every keypress while a voice is being chosen.
			if saves != 0 {
				t.Fatalf("no write before the window closes, got %d", saves)
			}
			picked := model.(Dashboard).setup.cast.Names[roleAlerts]

			_, cmd := model.Update(tc.key)
			drain(t, model, cmd)
			if saves != 1 {
				t.Fatalf("closing applies exactly once, got %d", saves)
			}
			if saved.Mode != castModeOn || saved.Names[roleAlerts] != picked {
				t.Errorf("the applied cast must be what the rows showed: %+v", saved)
			}
		})
	}
}

// And a window nobody changed writes nothing at all.
func TestClosingAnUntouchedSetupWritesNothing(t *testing.T) {
	h := &setupHarness{}
	cfg := h.config()
	saves := 0
	cfg.SetCast = func(CastView) error { saves++; return nil }
	m, _ := NewDashboard(cfg)
	var model tea.Model = m
	model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	model, _ = model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	_, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	drain(t, model, cmd)
	if saves != 0 {
		t.Errorf("an untouched window writes nothing, got %d", saves)
	}
}

// THE RELAY REPLAY GROUP: its own heading, one picker, seven choices.
//
// A group rather than a sixth correspondent (HUM LEAD, UAT 2026-09-04): the rows
// above are about who reads, this is about pacing, and the heading leaves
// somewhere for the next pacing setting to land.
func TestTheRelayReplayGroupCyclesTheRotation(t *testing.T) {
	if got := setupGroupTitle(groupRelay); got != "WATCHPOST RADIO - RELAY REPLAY" {
		t.Errorf("the group heading is %q", got)
	}

	// SEVEN CHOICES, shortest first, and the ends are what the support line
	// promises: 30 seconds to 5 minutes.
	list := relayDwells()
	if len(list) != 7 {
		t.Fatalf("want seven rotation choices, got %d", len(list))
	}
	if list[0].d != 30*time.Second || list[0].label != "30s" {
		t.Errorf("the shortest is %v (%q), want 30s", list[0].d, list[0].label)
	}
	if last := list[len(list)-1]; last.d != 5*time.Minute || last.label != "5m" {
		t.Errorf("the longest is %v (%q), want 5m", last.d, last.label)
	}
	for i := 1; i < len(list); i++ {
		if list[i].d <= list[i-1].d {
			t.Errorf("the choices are not shortest-first at %d: %v then %v", i, list[i-1].d, list[i].d)
		}
	}

	// THE PICKER WRAPS AT BOTH ENDS, like every other picker in the window.
	if got := cycleRelayDwell(5*time.Minute, true); got != 30*time.Second {
		t.Errorf("→ from the longest wraps to the shortest, got %v", got)
	}
	if got := cycleRelayDwell(30*time.Second, false); got != 5*time.Minute {
		t.Errorf("← from the shortest wraps to the longest, got %v", got)
	}
	if got := cycleRelayDwell(time.Minute, true); got != 90*time.Second {
		t.Errorf("→ from 1m is 1m 30s, got %v", got)
	}

	// A VALUE THE LIST DOES NOT CARRY reads as the default rather than blank —
	// a config written by hand, or one from a build with different choices.
	if got := relayDwellLabel(7 * time.Minute); got != "5m" {
		t.Errorf("an unknown duration labels as %q, want the default's label", got)
	}
}

// THE ROW DRAWS ITS LABEL AND THE SUPPORT LINE UNDER IT.
func TestTheRelayRowDrawsTheRotationAndItsRange(t *testing.T) {
	d := dash(t).(Dashboard)
	d.setup.relayDwell = 30 * time.Second
	d.setup.focus = rowRelayDwell
	lines := d.relayLines(d.opts())
	if len(lines) < 2 {
		t.Fatalf("want the picker row and its support line, got %d", len(lines))
	}
	row := ttytest.StripANSI(lines[0])
	if !strings.Contains(row, "Repeat: Watchlist - Rotate every") || !strings.Contains(row, "30s") {
		t.Errorf("the row reads %q", row)
	}
	if support := ttytest.StripANSI(lines[1]); !strings.Contains(support, "Shortest: 30 seconds / Longest: 5 minutes") {
		t.Errorf("the support line reads %q", support)
	}
}

// THE RELAY GROUP IS REACHABLE, and tab lands on it.
//
// Drawing the lines proves they render; it does not prove a listener can get
// there. The window scrolls, so the group sits below the fold at every width —
// which is exactly the state in which "it renders" and "it exists" look the
// same from a golden.
func TestTheRelayGroupIsReachableFromTheWindow(t *testing.T) {
	d := dash(t).(Dashboard)
	d = d.open(modalSetup)

	// tab walks the tabs (D-62), and ↓ walks the Watchpost Radio tab to the
	// relay group, its last.
	for i := 0; i < len(setupTabs())*2 && d.setupTab() != tabRadio; i++ { // twice round, so the wrap is covered
		d.setup.focus = d.stepTab(1)
	}
	seen := map[setupGroupID]bool{}
	for i := 0; i < int(setupRowCount); i++ {
		seen[setupTable()[d.setup.focus].group] = true
		d.setup.focus = nextRow(d.setup.focus, d.rowVisible)
	}
	if !seen[groupRelay] {
		t.Fatal("the Watchpost Radio tab never reaches the RELAY REPLAY group; the setting is unreachable")
	}

	// And with it focused, the window draws its heading.
	d.setup.focus = rowRelayDwell
	body, _, _ := d.setupBody(d.opts())
	joined := ttytest.StripANSI(strings.Join(body, "\n"))
	if !strings.Contains(joined, "WATCHPOST RADIO - RELAY REPLAY") {
		t.Error("the window does not draw the group's heading when its row is focused")
	}
	if !strings.Contains(joined, "Repeat: Watchlist - Rotate every") {
		t.Error("the window does not draw the rotation row when it is focused")
	}
}

// THE CHOSEN ROTATION REACHES THE RADIO.
//
// Drawing the picker, cycling it and reaching the group all pass while the
// value goes nowhere — the window saves the cast, the tones and the radius
// through separate hooks, and a setting simply left out of setupFinishCmd
// looks perfect on screen and changes nothing: every part correct except the
// wire.
func TestTheChosenRotationIsSavedToTheRadio(t *testing.T) {
	h := &setupHarness{}
	m, err := NewDashboard(h.config())
	if err != nil {
		t.Fatal(err)
	}
	var model tea.Model = m
	model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	model, _ = model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	model = typeText(model, "oce")
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	// Walk to the relay group by its identity, not by counting tabs: a group
	// added between here and there must not silently retarget this test.
	d := model.(Dashboard)
	for i := 0; i < len(setupTabs())+1 && d.setupTab() != tabRadio; i++ {
		d.setup.focus = d.stepTab(1) // D-62: tab walks the tabs
	}
	for i := 0; i < int(setupRowCount) && setupTable()[d.setup.focus].group != groupRelay; i++ {
		d.setup.focus = nextRow(d.setup.focus, d.rowVisible)
	}
	if setupTable()[d.setup.focus].group != groupRelay {
		t.Fatal("never reached the relay group")
	}
	model = d

	// One press right: five minutes wraps to the shortest.
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	if got := model.(Dashboard).setup.relayDwell; got != 30*time.Second {
		t.Fatalf("the picker cycles to 30s, got %v", got)
	}
	_, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	drain(t, model, cmd)

	if !h.dwellSet {
		t.Fatal("saving the window never told the radio the new rotation")
	}
	if h.dwell != 30*time.Second {
		t.Fatalf("the radio was told %v, the listener chose 30s", h.dwell)
	}
}

// BOTH EXITS SAVE THE SAME SETTINGS.
//
// The window's esc case claims this — "no group can be saved by one route and
// dropped by the other" (HUM LEAD, UAT 2026-09-04) — and a comment is not a
// guard.
//
// This drives the WINDOW, changing settings by keypress and leaving by each
// door in turn, so a setting whose write is spelled out inside one exit fails
// here rather than in a listener's session.
func TestBothExitsSaveTheSameSettings(t *testing.T) {
	// exercise opens the window, changes the radius and the rotation, and
	// leaves by the given key.
	exercise := func(t *testing.T, leave tea.KeyPressMsg) *setupHarness {
		t.Helper()
		h := &setupHarness{}
		m, err := NewDashboard(h.config())
		if err != nil {
			t.Fatal(err)
		}
		var model tea.Model = m
		model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
		model, _ = model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
		model = typeText(model, "oce")
		model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter}) // location → key

		// The alert radius: type a distance into the events group.
		d := model.(Dashboard)
		d.setup.focus = firstOfGroup(groupEvents)
		model = typeText(d, "50")

		// The rotation: one press right on the relay row.
		d = model.(Dashboard)
		d.setup.focus = rowRelayDwell
		model, _ = d.Update(tea.KeyPressMsg{Code: tea.KeyRight})

		_, cmd := model.Update(leave)
		drain(t, model, cmd)
		return h
	}

	for _, tc := range []struct {
		door string
		key  tea.KeyPressMsg
	}{
		{"enter", tea.KeyPressMsg{Code: tea.KeyEnter}},
		{"esc", tea.KeyPressMsg{Code: tea.KeyEsc}},
	} {
		t.Run(tc.door, func(t *testing.T) {
			h := exercise(t, tc.key)
			if !h.dwellSet || h.dwell != 30*time.Second {
				t.Errorf("leaving by %s must save the rotation: set=%v dwell=%v", tc.door, h.dwellSet, h.dwell)
			}
			if !h.radiusSet || h.radius != 50 {
				t.Errorf("leaving by %s must save the alert radius: set=%v radius=%d", tc.door, h.radiusSet, h.radius)
			}
		})
	}
}

// THE LANGUAGE CHOICE REACHES THE RADIO, by both doors.
//
// A row can draw perfectly and be inert when nothing presses a key at it; this
// is the rotation row's shape, so it gets the same test — pressed from the
// window, saved by each exit, checked at the hook.
func TestTheLanguageChoiceIsSavedToTheRadio(t *testing.T) {
	for _, door := range []struct {
		name string
		key  tea.KeyPressMsg
	}{
		{"enter", tea.KeyPressMsg{Code: tea.KeyEnter}},
		{"esc", tea.KeyPressMsg{Code: tea.KeyEsc}},
	} {
		t.Run(door.name, func(t *testing.T) {
			h := &setupHarness{}
			m, err := NewDashboard(h.config())
			if err != nil {
				t.Fatal(err)
			}
			var model tea.Model = m
			model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
			model, _ = model.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
			model = typeText(model, "oce")
			model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

			d := model.(Dashboard)
			if got := d.setup.relayLang; got != "en" {
				t.Fatalf("the window opens on English, got %q", got)
			}
			d.setup.focus = rowRelayLang
			model, _ = d.Update(tea.KeyPressMsg{Code: tea.KeyRight})
			if got := model.(Dashboard).setup.relayLang; got != "es" {
				t.Fatalf("→ cycles to Spanish, got %q", got)
			}
			_, cmd := model.Update(door.key)
			drain(t, model, cmd)

			if !h.langSet || h.lang != "es" {
				t.Errorf("leaving by %s must save the language: set=%v lang=%q", door.name, h.langSet, h.lang)
			}
		})
	}
}

// The group draws both rows, with the language row's own note.
func TestTheRelayGroupDrawsBothRows(t *testing.T) {
	d := dash(t).(Dashboard)
	d = d.open(modalSetup)
	d.setup.focus = rowRelayLang
	body, _, _ := d.setupBody(d.opts())
	joined := ttytest.StripANSI(strings.Join(body, "\n"))
	for _, want := range []string{
		"WATCHPOST RADIO - RELAY REPLAY",
		"Repeat: Watchlist - Rotate every",
		"Preferred language",
		"English",
		"Used when two relays share a transmitter site.",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("the group must draw %q", want)
		}
	}
}

// TestTheApplicationsDefaultIsSHOWNAndNotUsed — T4.2 / R-4, both halves.
//
// "Bonsall, CA is SHOWN in Settings as the Default, NEVER USED SILENTLY" (HUM
// LEAD 2026-09-01). The two halves fail in opposite directions and only one of
// them is visible: a station that quietly scoped a listener's hazards to
// somebody else's town would look like it was working.
func TestTheApplicationsDefaultIsShownAndNotUsed(t *testing.T) {
	m, err := NewDashboard(Config{Version: "0.1.0-test"})
	if err != nil {
		t.Fatal(err)
	}
	var model tea.Model = m
	model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	d := model.(Dashboard).open(modalSetup)

	// SHOWN, with its zip, and SAID to be the application's rather than theirs.
	got := ttytest.StripANSI(d.modalView(d.opts()))
	origin := snapshot.DefaultOrigin()
	if !strings.Contains(got, origin.Label) || !strings.Contains(got, origin.Zip) {
		t.Errorf("the Default location row does not name %s (%s):\n%s", origin.Label, origin.Zip, got)
	}
	if !strings.Contains(got, "Watchpost's default") {
		t.Error("the row shows a location without saying it is the application's, not the listener's — " +
			"which reads as a location they already chose")
	}

	// AND NOT USED. The listener has set nothing, so nothing downstream may have
	// silently adopted it: no watchlist entry, and no location in the snapshot.
	if d.snap != nil && len(d.snap.Locations) > 0 {
		t.Errorf("the application's default reached the snapshot; it is shown, never used")
	}
	if len(refsOf(d.snap)) != 0 {
		t.Errorf("the application's default reached the watchlist as %v; it is shown, never used", refsOf(d.snap))
	}
}

// walkTo presses ↓ until a row has the focus, through the real key path; it
// fails a test whose row cannot be reached that way. Under D-62 tab switches
// tabs, so a row on the same tab is reached with ↓, as a listener reaches it.
func walkTo(t *testing.T, model tea.Model, id setupRowID) tea.Model {
	t.Helper()
	for range int(setupRowCount) + 1 {
		if model.(Dashboard).setup.focus == id {
			return model
		}
		model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	t.Fatalf("row %v cannot be reached with ↓ from where the window opened", id)
	return model
}

// TestAStoredPostcodeIsDrawnPlain is the REVIEW red team's R2I-2: a postcode
// is cleaned where it is entered, but one saved before that, or written into
// the config by hand, is drawn on every launch - so each place Settings draws
// a postcode draws it plain, an escape sequence in it inert; a place with no
// postcode draws no empty brackets.
func TestAStoredPostcodeIsDrawnPlain(t *testing.T) {
	d := setupGolden(t, 133, 44, false, rowLocation)
	hostile := snapshot.LocationRef{Label: "Springfield", Zip: "627\x1b]52;c;aGk=\x0701"}
	d.setup.ref, d.setup.txRef = &hostile, &hostile
	d.setup.hints = []snapshot.LocationRef{hostile}
	lines := append(d.setupLocationLines(render.Opts{}, ""), d.setupTransmitterLines(render.Opts{}, "")...)
	drawn := 0
	for _, l := range lines {
		if strings.Contains(l, "\x1b]") || strings.ContainsRune(l, '\x07') {
			t.Errorf("a stored postcode drawn raw: %q", l)
		}
		if strings.Contains(l, "Springfield (") {
			drawn++
		}
	}
	if drawn < 2 {
		t.Fatalf("control: the postcode is drawn on %d lines; the check needs the location's and the transmitter's", drawn)
	}
	abroad := snapshot.LocationRef{Label: "Reykjavik, IS"}
	d.setup.ref = &abroad
	if head := d.setupLocationLines(render.Opts{}, "")[0]; strings.Contains(head, "()") || !strings.Contains(head, "Reykjavik, IS") {
		t.Errorf("a place with no postcode drawn %q; want its name and no empty brackets", head)
	}
}
