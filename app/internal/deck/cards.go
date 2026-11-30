package deck

// cards.go — the operator's acts on the station's cards (move, drop, request)
// and the requests the Composer may resolve beyond the pool, with the bed's
// re-resolve they share the station's seams with (0.19.6 design AP-1.6).

import (
	"context"

	"github.com/branden-thompson/watchpost/platform/report"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// moveCard and dropCard are the console's two card controls, routed to the one
// thing that may change a schedule (0.16.0 D-118).
//
// THROUGH MASTERCONTROL, LIKE EVERY OTHER DECLARATION. It is the band's and the
// bed's one owner already (T2.3), and a second path into the Director would be a
// second answer to who may change the running order.
func (dk *Deck) moveCard(id string, to int) {
	if dk == nil || dk.arbiter == nil {
		return
	}
	dk.arbiter.mc.MoveCard(id, to)
}

func (dk *Deck) dropCard(id string) {
	if dk == nil || dk.arbiter == nil {
		return
	}
	dk.arbiter.mc.DropCard(id)
}

// rebed re-resolves the station's relays, through a seam a test can hold.
//
// A SEAM BECAUSE THE REAL ONE IS NETWORK WORK AND A GOROUTINE. Without it
// nothing can observe whether the re-resolve on a move happens, so a mutant that
// stops it survives — and "a moved station goes on offering the relays of the
// region it left" is exactly the rule that must not be unpinned. `rp.newFor` is
// the same shape for the same reason.
func (dk *Deck) rebed(ctx context.Context) {
	dk.mu.Lock()
	f := dk.bedRefresh
	dk.mu.Unlock()
	if f == nil {
		f = dk.refreshBedRelays
	}
	f(ctx)
}

// requestCard carries the operator's request to the Director.
//
// IT REMEMBERS THE REF BEFORE IT ASKS, and that ordering is load-bearing
// (0.16.0 D-140). The card the Director mints carries only a KEY; the Composer turns
// that key back into a location by looking it up in `resolvable`. Were the ref
// looked for only in the station's POOL, a request for somewhere inside the
// service radius but outside the capped 25 would mint fine, close the window as
// though scheduled, and then fail to build. `Failed{Routed:true}` is treated as
// deliberate and self-healing, so nothing would surface: the operator would be
// shown an action nothing took, which is 0.16.0 FR-3.3's named trap.
//
// IT REMEMBERS EVEN WITH NO DIRECTOR. The remembering is about what this
// process must be able to RESOLVE, not about what it managed to schedule.
func (dk *Deck) requestCard(ref snapshot.LocationRef, kinds report.Set, at int) {
	if dk == nil {
		return
	}
	dk.rememberRequested(ref)
	if dk.arbiter == nil {
		return
	}
	dk.arbiter.mc.RequestCard(ref, kinds, at)
}

// requestedCap bounds what the operator's requests may cost in memory.
//
// NOT THE MAIN TRACK'S DEPTH (0.16.0 D-152). "A request that has fallen off the bottom
// of the running order can no longer be built" describes an eviction this code
// does not perform: it drops the OLDEST REMEMBERED, while `Insert` sheds the LAST
// VISIBLE. With the request window's default slot those are opposite ends, so a
// cap at that depth lets sixteen requests at the bottom evict the ref of the
// card sitting at the TOP, still unbuilt — and 0.16.0 D-140's defect returns silently.
//
// SO THE CAP IS SIZED TO MAKE EVICTION UNREACHABLE IN A SESSION rather than
// pretending to track the schedule. A `snapshot.LocationRef` is about a hundred
// bytes; sixty-four of them is single-figure kilobytes, and an operator would
// have to request sixty-four DISTINCT locations — repeats are deduped by
// identity — before the oldest is forgotten. The cost of being wrong the other
// way is a card the Composer cannot resolve, which is silent.
//
// TYING IT TO THE RUNNING ORDER PROPERLY would mean dropping a ref when its card
// leaves the schedule, which needs the schedule here. That is a wiring decision,
// not a constant, and it is recorded rather than guessed at.
const requestedCap = 64

// rememberRequested records a location the operator asked for, so the Composer
// can resolve it later.
//
// DEDUPED BY IDENTITY, NOT BY LABEL. `snapshot.Key` is what the schedule uses
// to refuse a duplicate card, so it is what this must agree with; two zip
// centroids of one town are two locations to everything downstream.
func (dk *Deck) rememberRequested(ref snapshot.LocationRef) {
	if dk == nil || ref.Label == "" {
		return
	}
	dk.mu.Lock()
	defer dk.mu.Unlock()
	key := snapshot.Key(ref)
	for _, have := range dk.requestedRefs { // bounded by requestedCap (P10-02)
		if snapshot.Key(have) == key {
			return
		}
	}
	dk.requestedRefs = append(dk.requestedRefs, ref)
	if n := len(dk.requestedRefs) - requestedCap; n > 0 {
		dk.requestedRefs = dk.requestedRefs[n:]
	}
}

// resolvable is what the COMPOSER may turn a card's key back into: the station's
// pool, plus whatever the operator has asked for.
//
// TWO QUESTIONS, NOT ONE (0.16.0 D-140). One list cannot be both what the Producer may
// offer and what the Composer resolves against once the operator can request a
// place outside the pool (0.16.0 D-130). The Producer stays bounded by the pool:
// widening what may be PROPOSED would let the station offer a location it never
// chose.
func (dk *Deck) resolvable() []snapshot.LocationRef {
	if dk == nil {
		return nil
	}
	pool := dk.pool()
	dk.mu.Lock()
	defer dk.mu.Unlock()
	out := make([]snapshot.LocationRef, 0, len(pool)+len(dk.requestedRefs))
	out = append(out, pool...)
	return append(out, dk.requestedRefs...)
}
