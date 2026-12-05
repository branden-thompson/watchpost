package deck

// The deck's hooks (hooks.go): the rows FillConfig fills, each driven as the
// console calls it.

import (
	"context"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/app/internal/apptest"
	"github.com/branden-thompson/watchpost/modes/tty"
)

// [space] Read decides at the PRESS whether there is a player to speak through
// (the player is built after the dashboard is): without one the press
// is inert — no ▶ mark, no busy reader (R5-B-04); with one the reader reads.
// A wiring-time check muted the chip for everyone (VALIDATE 2026-08-29).
func TestNarrateEventDecidesAtThePress(t *testing.T) {
	var reads []string
	dk := &Deck{mu: &sync.Mutex{}, reader: newEventReader(context.Background(), nil, nil, func(k string) (tty.SevereRow, bool) { reads = append(reads, k); return tty.SevereRow{}, false }, func(tea.Msg) {})}
	hook := dk.narrateEvent()
	if hook == nil {
		t.Fatal("the hook is always wired: the chip is live")
	}
	hook("k1") // no player yet: inert
	dk.reader.mu.Lock()
	busy := dk.reader.busy
	dk.reader.mu.Unlock()
	if busy || len(reads) != 0 {
		t.Fatal("no player: the press is inert")
	}
	dk.player = &radioDeck{} // attached later, as WireRadio does
	hook("k1")
	apptest.WaitUntil(t, "the read", func() bool { dk.reader.mu.Lock(); defer dk.reader.mu.Unlock(); return !dk.reader.busy })
	if len(reads) != 1 {
		t.Fatalf("a player: the read runs, got %v", reads)
	}
}

// TestTheDeckIsNilSafeBeforeWiring is the deck's half of
// TestLivePipelinesAreNilSafeBeforeWiring: with no player and no warn there is
// nothing to wire, and with nothing started there is nothing to stop.
func TestTheDeckIsNilSafeBeforeWiring(t *testing.T) {
	dk := &Deck{mu: &sync.Mutex{}}
	dk.wireDeckWarnings(nil)
	dk.StopProducer()
	dk.StopDirector()
}
