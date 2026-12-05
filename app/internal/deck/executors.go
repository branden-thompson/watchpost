package deck

// executors.go — the Director's effect executors (0.14.0 T2.2): adapters over
// the code that already works. The Director describes work as effects
// (platform/lineup); the pump dispatches them; this is what performs each one
// and reports what it learned as an event. IT DECIDES NOTHING — which card,
// in what order, for how long, is Step's. What lives here is only "how does
// this station do that".
//
// THE SET IS CLOSED (PL-6) AND WALKED IN FULL: every effect is either performed
// or DECLINED BY NAME. The duck, the restore and the tune are PERFORMED. What is
// refused is a slot no producer proposes: the location report and the severe
// read. A refusal is loud, and a card-effect among them fails its card so the
// schedule re-plans rather than waiting for words that will never come (0.14.0 DR-21).

import (
	"context"
	"errors"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/app/internal/runshare"
	"github.com/branden-thompson/watchpost/domains/globalfeed"
	"github.com/branden-thompson/watchpost/domains/radio/cast"
	"github.com/branden-thompson/watchpost/domains/radio/script"
	"github.com/branden-thompson/watchpost/domains/radio/synth"
	"github.com/branden-thompson/watchpost/platform/invariant"
	"github.com/branden-thompson/watchpost/platform/lineup"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/report"

	"github.com/branden-thompson/watchpost/modes/tty/console"
)

// executors performs effects. Every field is a seam into the running station,
// set once by whoever wires it; the executors hold no state of their own but
// the band record.
type executors struct {
	// voice is the narration arbiter. Speak runs THROUGH it rather than over
	// render and play directly, so the duck keeps its one owner (RD-2): the
	// arbiter ducks when a sequence takes the air and restores when it leaves.
	voice   *arbiter
	scripts *script.Library // the spoken lines; nil = the built-in tree
	clock   func() render.Clock
	now     func() time.Time // injected (0.14.0 DR-20): a line composes "at Four Fifty PM" against it
	// mc is the one owner of both outputs — the band and the duck — so no second
	// file constructs the takeover message: two carriers of one rule is what D-1
	// forbids.
	mc *mastercontrol
	// compose builds a location report's segments for the card path (0.16.0
	// P3). It is the deck's own composition, reached as a SEAM rather than a
	// dependency: the executors know how to turn segments into a script and
	// nothing about how a report is assembled.
	compose func(ctx context.Context, ref string, want report.Set) ([]synth.Segment, error)

	// read puts a main-track card — the programme — on the air and returns nil
	// when its words ran out, errReadStopped when something deliberate ended it
	// early (the operator went to standby, the pump is stopping), and any other
	// error when the station could not perform — a voice that would not render,
	// a player that failed (0.16.0 F-91, BD-9, F-150, REVIEW 2026-09-17).
	//
	// A SECOND PERFORMER, AND THAT IS THE RULING RATHER THAN A CHOICE. The rail
	// reads through the arbiter because an alert speaks OVER whatever is on;
	// 0.16.0 D-33 rules that a chosen read REPLACES the bed, so the programme is a
	// source swap on the broadcast engine and cannot travel the narration path.
	// The fork is `onTheRail`, in one place, and each side names the other.
	//
	// IT BLOCKS FOR THE LENGTH OF THE READ, like the arbiter's Run: the Speak
	// effect comes home Finished when the card has actually been said.
	//
	// Nil is a station with no broadcast engine — the pathless build and the
	// tests that wire no deck — and the executor declines by name.
	read func(ctx context.Context, v lineup.Speak) error

	// propose asks the Producer what cards COULD exist, so the Director can top
	// the line-up up to its depth (0.16.0 D-40).
	//
	// A SEAM, LIKE compose, and for the same reason: the executors know how to
	// carry an offer and nothing about where locations come from. The producer
	// may offer more than the Director needs, may offer what is already
	// scheduled, and may offer on every publish — none of that costs anything,
	// because THE DIRECTOR HOLDS THE DEPTH. Proposing is cheap by construction:
	// a proposal is a name and a headline, and 0.14.0 DR-7 puts the words at standby.
	//
	// Nil is a station with no producer, which offers nothing.
	propose func() []lineup.Proposal

	// publish hands the settled schedule to the console. Nil when no surface
	// is listening, as in every test that does not care.
	publish func(tea.Msg)

	// audible is false when there is nothing to hear — no device, no voice. The
	// visuals still run and nothing dips: a station with no sound card still
	// shows the alert on the band.
	audible func() bool

	// muted is the LISTENER saying "do not speak to me" (`[M]`), which is a
	// different question from whether the machine can make a sound.
	//
	// CONFLATING THE TWO IS THE TRAP. A read is declined when muted, so the
	// alerts stay new and are offered again; a read on a voiceless machine goes
	// ahead, so the band still shows the hazard. One predicate for both would
	// either swallow a hazard on mute or blank the marquee on a laptop with no
	// audio, depending on which way it was pointed.
	muted func() bool

	// alert is the producer's record for ONE of its own ids — an alert, not a
	// card. A takeover is one card made of several alerts (MVS-D-77), so the
	// card cannot be the key; the Director carries the ORDER on the effect
	// (BuildCard.Refs) and this answers what each id IS. The card stays
	// domain-free (0.14.0 DR-1), the way the [space] read keeps its own row.
	alert func(id string) (globalfeed.Event, bool)

	// mark records that an alert was READ ALOUD, so no later cycle offers it
	// again. It is the producer's store, not the schedule's: the Director's own
	// record is the card's state, which ends when the lineup lets the card go.
	//
	// WITHOUT IT EVERY BURST REPEATS. The producer filters its arrivals against
	// this store before it sends them, so an unmarked alert arrives again on the
	// next cycle and is read a second time.
	//
	// IT TAKES THE ID, NOT THE EVENT (red team 2026-09-05). The seen-store reads
	// only the id, and taking an event would mean looking one up to obtain the id
	// already in hand — a round trip that can MISS: a record evicted between the
	// burst arriving and its read would leave the alert unmarked, and it would be
	// read a second time.
	mark func(id string)

	// readAloud is whether one alert has ALREADY been read — the same store
	// mark writes to, asked in the other direction.
	//
	// TWO CARDS CAN CARRY THE SAME ALERT (red team 2026-09-05, I-7). The
	// producer filters its arrivals against the store before it sends them, and
	// the Director refuses a card whose ID it already holds — but a burst's ID
	// is its LEAD's, so a later burst with a different lead can overlap the one
	// on air, and the store is written line by line AS EACH IS SAID, so an
	// alert queued but not yet spoken is in neither filter. The overlapping
	// alerts would then be read a second time, back to back. On a weather radio
	// an alert that repeats itself is an alert a listener stops trusting.
	//
	// Narrow in Observer, where one read rarely outlives a cycle. STRUCTURAL in
	// Broadcaster: OffAir holds the rail while nothing is marked, so every cycle
	// queues another overlapping burst and the pile reads back on resume.
	readAloud func(id string) bool

	// report sees every effect that could not be performed, with why. It is
	// the 0.14.0 DR-23 record's input: a declined effect is the only sign the wiring
	// and the schedule disagree.
	report func(lineup.Effect, string)

	// cutTo cuts the bed over to a location, by the key the Director names.
	//
	// NAMED cutTo, NOT tune, and the reason is the tool rather than the code:
	// P10 resolves by NAME, so a field called `tune` collides with
	// radioDeck.tune — which genuinely sits in a call cycle and carries its own
	// exemption — and the collision reports this seam as recursion it has no
	// part in.
	//
	// IT MUST NOT LIFT THE DUCK, and that is the whole reason this seam is a
	// function rather than the deck itself. Every tune the Director asks for is
	// AUTOMATIC — the dwell elapsed, a cycle ended — and nobody pressed
	// anything. Lifting the dip here would bring the next location's report in
	// at full volume over a breaking alert still reading. The duck has one owner
	// (T2.3); the wiring calls the deck's unexported tune, and a future caller
	// must not reach for the exported one.
	cutTo func(ref string)

	// bedLabel turns the bed's ref into the words the console shows for it
	// (0.16.0 F-79). Nil in the modes with no radio, where the bed is never tuned.
	bedLabel func(ref string) string

	// selected is the relay the OPERATOR chose on the console's bed row, and ""
	// until they choose one (0.16.0 F-98, D-90).
	//
	// IT EXISTS BECAUSE THE ROW HAS TWO PUBLISHERS AND THE FREQUENT ONE IS
	// BLIND. The selector publishes the relay it tuned; this executor publishes
	// `describeBed` — the DIRECTOR's bed ref, a watchlist LOCATION key the
	// station's relay selector never touches — on every settle, which is every
	// tick. Without this, the operator's choice would revert to "(no relay tuned)"
	// about a second after every keypress (HUM LEAD, UAT 2026-09-11).
	//
	// The same shape as `noteBed` for `Carrying`, one field along.
	selected func() string

	// noteBed records whether the bed is carrying, so the relay SELECTOR can
	// publish a truthful row without asking the Director (0.16.0 F-79, D-78). Nil
	// where there is no console.
	noteBed func(carrying bool)

	// band is the post-hoc record of what the band was asked (0.14.0 DR-18): a cue
	// is fire-and-trust, so this is what a test and a diagnostic read after.
	band *bandRecord
}

// newExecutors checks every seam once, here, rather than on the first effect —
// where a nil would panic on a worker, be contained, and read as a fault of
// the card instead of the wiring bug it is.
func newExecutors(x executors) *executors {
	if err := invariant.Check(x.voice != nil, "executors are built over a narrator, silent or not"); err != nil {
		return nil
	}
	if err := invariant.Check(x.clock != nil && x.now != nil, "executors are built with a clock and a time"); err != nil {
		return nil
	}
	if err := invariant.Check(x.mc != nil && x.audible != nil, "executors are built with an effector and a mute state"); err != nil {
		return nil
	}
	if err := invariant.Check(x.alert != nil, "executors are built with a producer to ask"); err != nil {
		return nil
	}
	if err := invariant.Check(x.mark != nil, "executors are built with somewhere to record what was read aloud"); err != nil {
		return nil
	}
	if err := invariant.Check(x.readAloud != nil, "executors are built with a way to ask what was already read"); err != nil {
		return nil
	}
	if err := invariant.Check(x.muted != nil, "executors are built with the listener's mute to ask"); err != nil {
		return nil
	}
	if err := invariant.Check(x.report != nil, "executors are built with somewhere to report a declined effect"); err != nil {
		return nil
	}
	if err := invariant.Check(x.cutTo != nil, "executors are built with a bed to cut over"); err != nil {
		return nil
	}
	x.band = &bandRecord{}
	return &x
}

// offer is the producer's answer to a settled schedule, or nothing.
//
// AN EMPTY OFFER IS NOT AN EVENT. Returning `Offered{}` with no proposals would
// be a step the Director takes for no reason, once per publish, for ever.
func (x *executors) offer() []lineup.Event {
	if x.propose == nil {
		return nil // a station with no producer offers nothing
	}
	ps := x.propose()
	if len(ps) == 0 {
		return nil
	}
	return []lineup.Event{lineup.Offered{Proposals: ps}}
}

// run is the pump's runEffect: one effect in, what it learned out. It may
// block for as long as the work takes; it runs on a worker, never the pump.
//
// Why each effect is performed as it is:
//   - Publish hands the console the line-up and the station's power together,
//     with the bed as the third fact (0.16.0 P2; F-79, D-62): told separately,
//     the console could hold a torn set, a new line-up beside a stale power.
//     The bed's selector is told Carrying too, so it never guesses it. After a
//     publish the Producer is asked to top the line-up off (0.16.0 D-40); no new effect
//     is needed, and the chain stops by itself when a full line-up admits
//     nothing, so onOffered returns no effects.
//   - Duck and Restore are both constructed in production (0.16.0 D-139):
//     Director.givingWay decides and settle emits the change. MVS-D-67 (one dip
//     per drain) holds because a burst is one card (MVS-D-77) and
//     giveOrTakeBack emits only the change.
//   - Duck is idempotent at its owner, so it and the arbiter's own duck cannot
//     dip twice between them.
//   - Restore releases through the arbiter, not mastercontrol: acquiring is one
//     critical section inside mastercontrol (F-D5), but the arbiter takes d.mu
//     and then mc.mu, so a release taking mc.mu first would invert the lock
//     order and deadlock. arbiter.releaseBed unholds and re-settles under d.mu.
//   - Escalate is graded by the Director already; it is said in the station's
//     own band (0.16.0 NFR-7) through the seam the clear uses, so no
//     build can deliver one without the other, and logged for a build with no
//     console.
//   - An effect with no executor is reported, never dropped: the set is closed,
//     so this is unreachable today and the safe direction for a member added
//     later.
func (x *executors) run(ctx context.Context, f lineup.Effect) []lineup.Event {
	if err := invariant.Check(f != nil, "an effect is something"); err != nil {
		return nil
	}
	switch v := f.(type) {
	case lineup.BuildCard:
		return x.build(ctx, v)
	case lineup.Speak:
		return x.speak(ctx, v)
	case lineup.CueTicker:
		return x.runCue(v)
	case lineup.ReleaseTicker:
		return x.runRelease(v)
	case lineup.Publish:
		if x.publish != nil {
			x.publish(console.LineupMsg{Lineup: v.Lineup})
			x.publish(console.StationMsg{Power: v.Power})
			x.publish(console.BedMsg{Relay: x.describeBed(v.Bed), Carrying: v.Bed.Carrying})
			if x.noteBed != nil {
				x.noteBed(v.Bed.Carrying)
			}
		}
		return x.offer() // the Producer tops the line-up off (0.16.0 D-40)
	case lineup.Duck:
		x.mc.hold() // idempotent at the owner
		return nil
	case lineup.Restore:
		x.voice.releaseBed() // NOT x.mc.unhold(): the release goes through the arbiter for the lock order (see Why)
		return nil
	case lineup.Tune:
		return x.runTune(v)
	case lineup.Escalate:
		radioDebugLog("schedule:escalate:" + v.Reason)
		if x.publish != nil {
			x.publish(console.StationFaultMsg{Run: v.Run, Reason: v.Reason})
		}
		return nil
	}
	return x.fault(f, "", "the effect set grew a member with no executor")
}

// build composes a card's words at standby (0.14.0 DR-7).
func (x *executors) build(ctx context.Context, v lineup.BuildCard) []lineup.Event {
	switch v.Slot {
	case lineup.BreakingAlert:
		// THE COMPOSER, ON THE DIRECTOR'S ORDER (MVS-D-77, 0.14.0 S-7). The Refs are
		// the burst's alerts in read order — the Director planned them — and
		// this asks the producer what each one IS. Neither half is guessed at:
		// composing from a re-plan here would be a second planner, and holding
		// the events on the card would put the domain inside the schedule.
		evs, ok := x.eventsFor(v.Refs)
		if !ok {
			return x.decline(v, v.ID, "the producer holds no alert for this card")
		}
		// A BURST IS SEVERAL ALERTS, and that is what earns the head and the
		// tail. One alert carries its own broadcast tail inside its line, so it
		// gets neither — the same rule composeTakeover states, asked here
		// because only the effect knows how many alerts this card reads.
		sc := composeTakeover(x.scripts, evs, len(evs) > 1, v.Divert, x.clock(), x.now())
		// A Built with no words trips the Director's own invariant and the
		// card would sit at standby for ever: a card that cannot be delivered.
		if sc.Empty() {
			return x.fault(v, v.ID, "the script rendered nothing to say")
		}
		return []lineup.Event{lineup.Built{ID: v.ID, Script: sc}}
	case lineup.LocationReport:
		// THE EXECUTOR KNOWS NOTHING ABOUT HOW A REPORT IS ASSEMBLED (0.16.0 P3). It asks
		// the composer for segments and turns them into a script; the deck
		// owns what a report IS, exactly as the producer owns what an alert is
		// on the rail path.
		if x.compose == nil {
			return x.fault(v, v.ID, "no composer is wired for the main track")
		}
		segs, err := x.compose(ctx, v.Subject, v.Reports)
		if err != nil {
			return x.fault(v, v.ID, "the report could not be composed: "+err.Error())
		}
		sc, contents := scriptFromSegments(segs), contentsFromSegments(segs)
		if sc.Empty() {
			// A CARD ON THE AIR WITH NO WORDS IS SILENCE under a callout the
			// band has already promised (0.14.0 DR-18) — the same rule the takeover
			// path states two cases above.
			return x.fault(v, v.ID, "the report composed nothing to say")
		}
		return []lineup.Event{lineup.Built{ID: v.ID, Script: sc, Contents: contents}}
	case lineup.SevereRead:
		return x.decline(v, v.ID, "read by the severe window's own reader, not the schedule")
	}
	return x.decline(v, v.ID, "a structural card's words are fixed at proposal; nothing builds them")
}

// speak reads a card's words and comes home Finished, or Failed (routed) when
// the read ended before its words did. The main track's cards are broadcast;
// only the rail reads through the narration arbiter.
//
// Why:
//   - A card with no words is refused here as well as by Card.To(OnAir): it is
//     the last thing between the schedule and a silent hold with a callout
//     already promised (0.14.0 DR-18), and it is asked before the fork because it is
//     dead air for either reader.
//   - Only the rail reads through the arbiter (0.16.0 D-33, HUM LEAD 2026-09-09): a
//     chosen read REPLACES the bed rather than speaking over it, so it is the
//     engine's Source adapter (BD-9), which broadcast performs. The fork is the
//     track, not the slot, because a transition belongs to the lane of the card
//     it bookends.
//   - A rail card is never consumed in silence (MVS-D-78). [M] can land between
//     an arrival and its read, and reading it inaudibly would mark every alert
//     read and swallow a tornado warning. It is declined, not held: the alerts
//     stay new and are offered again on the producer's next cycle (0.14.0 DR-21).
//     Muted is not inaudible: a voiceless station still reads, and the band
//     still shows the hazard.
//   - It reads through the one Reader (readScript, T3.8), which owns MVS-D-72's
//     tone, pauses and overlap; the live takeover reads through the same one.
//     One class reaches here, because one lane does.
//   - The read's own cues are recorded on the band record, which says whether
//     each card was cued and released.
//   - Alerts are marked as each line is said, not when the card ends, so a
//     takeover cut short has read the ones it reached and only those.
//   - A read that ended early always says so (0.14.0 DR-24): Failed, not Finished,
//     because the words did not finish; not nothing, because a card that says
//     nothing stays ON AIR for ever. It is unconditional, even while the pump
//     stops, and Routed, because esc, a pre-empting takeover or a stopping pump
//     is not the station failing (I-2).
func (x *executors) speak(ctx context.Context, v lineup.Speak) []lineup.Event {
	if v.Script.Empty() {
		return x.fault(v, v.ID, "a card took the air with nothing to say")
	}
	if v.Track != lineup.AlertRail {
		return x.broadcast(ctx, v)
	}
	if x.muted() {
		return x.decline(v, v.ID, "the listener is muted; the alerts stay new and will be offered again")
	}
	read := false
	class, role := narrateBreaking, cast.Breaking // the takeover's class and role: the breaking correspondent reads (0.14.0 FR-3)
	x.voice.Run(ctx, class, role, x.audible(), func(ctx context.Context, s *speaker) {
		read = readScript(s, v.Script, readHooks{
			cue: func(ref string) {
				if x.cueFor(ref) {
					x.band.note("cue(" + ref + ")")
				}
			},
			mark: x.mark, // as each line is said
		})
	})
	if !read {
		return []lineup.Event{lineup.Failed{ID: v.ID, Reason: "the read ended before the words did", Routed: true}}
	}
	return []lineup.Event{lineup.Finished{ID: v.ID}}
}

// broadcast performs a MAIN-TRACK card: the programme, on the broadcast engine
// (0.16.0 F-91, BD-9). It is `speak`'s other half, and the two are one function split
// at `onTheRail` rather than two readers that happen to be called from the same
// place.
//
// THE LISTENER'S MUTE IS NOT ASKED HERE, and the asymmetry with the rail is the
// point. `[M]` is "do not speak ALERTS to me" — the rail path declines under it
// because reading a burst inaudibly would MARK every alert read and swallow a
// tornado warning (MVS-D-78). A location report marks nothing and consumes
// nothing: declining it would silence a station the operator has deliberately
// put ON AIR, over a control that belongs to the other programme. The air is
// what decides who performs, and the Director has already asked it
// (`advances(MainTrack)`).
func (x *executors) broadcast(ctx context.Context, v lineup.Speak) []lineup.Event {
	// A HAZARD IS NEVER READ AS THE PROGRAMME, and this is the one cross-check
	// the track cannot perform on itself: `Track`'s zero value is MainTrack, so
	// an effect built without one arrives HERE by default. A rail card read
	// down this path would lose its attention tone — the engine source plays
	// words, and the Script's tone is the arbiter's to sound — and its
	// per-alert callouts with it: a tornado warning, delivered as the weather.
	//
	// The SLOT is what makes that constructible and therefore testable. It is
	// the direction a mistake would actually go, which is why there is no
	// matching check on the rail's side.
	if onTheRail(v.Slot) {
		return x.fault(v, v.ID, "a rail card reached the programme's reader: its tone and its callouts would be lost")
	}
	if x.read == nil {
		return x.fault(v, v.ID, "no reader for the main track: this station has no broadcast engine")
	}
	if err := x.read(ctx, v); err != nil {
		// THE SAME VERDICT THE RAIL RETURNS, and for the same reason (0.14.0 DR-24): a
		// Finished would tell the schedule a read happened that did not, and a
		// card that says nothing at all stays ON AIR for ever. A DELIBERATE end
		// — the operator went to standby, the pump is stopping — is routed; a
		// voice that could not render is the station failing to perform, and
		// that is a fault the operator is owed (0.16.0 F-150, REVIEW 2026-09-17).
		if errors.Is(err, errReadStopped) {
			return []lineup.Event{lineup.Failed{ID: v.ID, Reason: "the read ended before the words did", Routed: true}}
		}
		return x.fault(v, v.ID, "the voice could not render the card: "+err.Error())
	}
	if x.publish != nil {
		x.publish(console.StationFaultMsg{}) // a read that finished clears the fault band
	}
	return []lineup.Event{lineup.Finished{ID: v.ID}}
}

// runTune cuts the bed over to the location the Director named (T3.2b).
//
// FIRE AND TRUST, like the cue: the schedule does not wait for a relay to
// resolve, which can take seconds, and a Director that blocked on it would stop
// stepping while a station connected. The deck reports where the bed actually
// landed through a Tuned event, and the dwell starts from THAT rather than from
// here — a resolve charged to the listener's five minutes would cut every turn
// short by however slow the network was.
func (x *executors) runTune(v lineup.Tune) []lineup.Event {
	if v.Ref == "" {
		return x.decline(v, "", "a tune named no location")
	}
	x.cutTo(v.Ref)
	return nil
}

// onTheRail reports whether a slot is one the alert rail reads through the
// narrator. Named here, in the executor that needs the distinction, rather than
// as a registry column nobody else asks for.
//
// IT DOES NOT DECIDE WHO READS (0.16.0 F-91). Both lanes perform, and which one a
// card is on is the TRACK, carried on the effect. What it answers is the
// question only the SLOT can answer: does this kind of card put its own
// callout up as it reads.
func onTheRail(s lineup.Slot) bool { return s == lineup.BreakingAlert }

// cue asks the band to show the callout for the card taking the air (0.14.0 DR-18).
// Fire and trust: it returns no event, and a band that cannot be cued is a
// diagnostic, never a reason to take the card off the air — the words still
// read.
func (x *executors) runCue(v lineup.CueTicker) []lineup.Event {
	// A TAKEOVER CUES ITSELF, LINE BY LINE (T3.10b).
	//
	// A burst is ONE card made of several alerts (MVS-D-77) and the band shows a
	// different callout as each is spoken, so one callout for the whole card
	// would be wrong for every line after the first. Those cues come from INSIDE
	// the read (cueFor), which is also what keeps them from outliving it: issued
	// from here they would go up for a read the arbiter then cancelled, which is
	// the stale-band defect 0.14.0 DR-24 exists to prevent, arrived at from the other
	// side.
	//
	// The card is NOT looked up before this returns. Asking the producer for a
	// burst's id and finding nothing is the normal case, and a report on every
	// takeover would bury the one that means something.
	// THE BAND IS THE RAIL'S (0.16.0 D-82). It shows HAZARDS — `cueFor` asks the
	// producer for the alert behind the id — and a main-track card has none, so
	// this lookup would find nothing and report a decline for every rotation
	// turn; and a report reads UNDER a hazard, so the two would be competing for
	// one callout.
	if v.Track != lineup.AlertRail {
		return nil
	}
	if onTheRail(v.Slot) {
		return nil
	}
	// THROUGH THE ONE CARRIER (D-1, red team 2026-09-05): cueFor's three steps —
	// look the record up, give up quietly on a miss, cue through the band's one
	// owner. Two copies of "put the callout up for an alert id" is two places for
	// it to drift, and the modularity standard says extract at the second caller.
	if !x.cueFor(v.ID) {
		x.report(v, "the producer holds no alert for this card; the band keeps what it shows")
		return nil
	}
	x.band.note(lineup.Describe(v))
	return nil
}

// release gives the band its rotation back — the cue's other half (0.14.0 DR-24).
//
// AND ONLY THE RAIL'S (0.16.0 F-71, D-82). A LocationReport is routinely on the air
// without a cue, and 0.16.0 D-82 puts a report and a hazard on the air together — so
// a release on the report's exit would wipe the callout for a tornado warning
// still being read.
//
// DECIDED HERE, FROM THE EFFECT: making it conditional inside mastercontrol
// "would put the rule in two places, and the copy here could not see the
// schedule that decides it." The lane rides on the effect, so the executor can
// see it without asking anybody.
func (x *executors) runRelease(v lineup.ReleaseTicker) []lineup.Event {
	if v.Track != lineup.AlertRail {
		return nil // it never held the band; giving back what it did not take would take it from the rail
	}
	x.mc.clearBand()
	x.band.note(lineup.Describe(v))
	return nil
}

// decline reports an effect the station will DELIBERATELY not perform — a
// muted listener, a producer holding nothing, a card another reader owns — and,
// when it named a card, fails that card so the schedule re-plans around it
// (0.14.0 DR-21). A decline is ROUTED: the executor refused by name and said why, and
// the producer offers the alerts again. It is not the station going quiet.
func (x *executors) decline(f lineup.Effect, id, why string) []lineup.Event {
	return x.failed(f, id, why, true)
}

// fault reports an effect the station CANNOT perform as wired — no composer, a
// compose error, a report with no words, no reader at all. It is NOT routed:
// `escalation()` grades a failure by whether it was deliberate (I-2), and when
// a fault stops the schedule the operator is owed the window (0.16.0 F-150).
func (x *executors) fault(f lineup.Effect, id, why string) []lineup.Event {
	return x.failed(f, id, why, false)
}

func (x *executors) failed(f lineup.Effect, id, why string, routed bool) []lineup.Event {
	x.report(f, why)
	if id == "" {
		return nil
	}
	return []lineup.Event{lineup.Failed{ID: id, Reason: why, Routed: routed}}
}

// bandRecord is what the band was asked, most recent last, bounded (P10-03).
// A ring rather than a log: it answers "was this card cued, and released?"
// for a test and for the diagnostic, and it never grows with the day.
type bandRecord struct {
	mu    sync.Mutex
	lines []string
}

// bandRecordCap is how many band requests the record keeps — a few bursts'
// worth of cue/release pairs, which is as far back as a diagnostic looks.
const bandRecordCap = 32

// note records one request.
func (b *bandRecord) note(line string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lines = append(b.lines, line)
	// The trim IS the bound; a check beside it saying the same thing would be a
	// second carrier that hides the first going missing (build log, m83).
	if len(b.lines) > bandRecordCap {
		b.lines = b.lines[len(b.lines)-bandRecordCap:]
	}
}

// has reports whether the record holds this request.
func (b *bandRecord) has(line string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, l := range b.lines { // bounded by the cap (P10-02)
		if l == line {
			return true
		}
	}
	return false
}

// recent is the record, oldest first, as a copy.
func (b *bandRecord) recent() []string { return runshare.LockedCopy(&b.mu, &b.lines) }

// cueFor puts the band's callout up for the producer's record behind a part.
// The record is asked for, never constructed here: the band has ONE owner and
// the producer owns what an alert IS (D-1).
func (x *executors) cueFor(ref string) bool {
	if ref == "" {
		return false
	}
	e, ok := x.alert(ref)
	if !ok {
		return false
	}
	x.mc.cue(breakingItem(e))
	return true
}

// eventsFor is the producer's records for a card's refs, in the card's order.
//
// ALL OR NOTHING FOR WHAT IT CANNOT SEE; SKIP WHAT HAS LAPSED (0.16.0 F-110).
//
// A burst missing one of its alerts reads as a shorter burst than the one the
// schedule planned — quieter than the truth, with nothing to say a line went
// absent. That still governs the two exits below that mean "I do not know": a
// ref the producer does not hold, and one already read aloud. Both decline the
// whole card, and declining is self-healing because nothing was marked.
//
// A LAPSED ALERT IS DIFFERENT, AND THE HUM LEAD RULED IT (2026-09-16): "valid
// alerts need to be read, expired alerts must never be." An expired hazard is
// not a line that went missing, it is a line that must not be spoken — so it is
// SKIPPED and its live siblings are read. Declining the whole card instead
// would silence a live tornado warning because a flood advisory beside it had
// expired.

// AND IT RE-ASKS WHETHER THE ALERT IS STILL LIVE (red team 2026-09-05, I-8).
// The record is snapshotted when the burst ARRIVES and the card is composed
// later, so an alert that expires in between would be read aloud as current,
// with its original "until" time in the sentence. lineup.StaleAfter does not
// cover this: it bounds BuiltAt — how old the composed WORDS are — and
// firstStale skips any card whose BuiltAt is zero, which is every card still at
// Admitted. That bounds the sentence and not the fact: seconds of exposure in
// Observer; unbounded behind an emergency overrun, a [space] read, or
// Broadcaster's OffAir. stale.go's own header is the argument: "a station that
// says something false with confidence is the failure this whole release is
// about."
//
// DECLINING IS SELF-HEALING, which is why it is the same all-or-nothing exit:
// nothing was marked, so the producer offers the burst again next cycle and
// globalfeed.Active has dropped the expired alert by then.
func (x *executors) eventsFor(refs []string) ([]globalfeed.Event, bool) {
	if len(refs) == 0 {
		return nil, false
	}
	now := x.now()
	out := make([]globalfeed.Event, 0, len(refs))
	for _, ref := range refs { // bounded by the card (P10-02)
		e, ok := x.alert(ref)
		if !ok {
			return nil, false
		}
		// A LAPSED ALERT IS SKIPPED, NOT A REASON TO DROP THE CARD (0.16.0 F-110).
		//
		// HUM LEAD, 2026-09-16: "expired hazards should never make it to the
		// air, and ensuring that seems like the job of either the reader or the
		// composer, either way I agree with the end-user experience — valid
		// alerts need to be read, expired alerts must never be."
		//
		// THIS IS THE COMPOSER'S SEAM, which is why the rule lives here rather
		// than in the schedule. The Director's `firstExpired` removes a card
		// with NOTHING live left on it (0.16.0 D-155); a burst is one card carrying
		// many hazards (MVS-D-77), so the per-hazard half has to be decided
		// where the words are made.
		//
		// DECLINING THE WHOLE CARD WOULD FAIL BOTH WAYS AT ONCE: a tornado
		// warning would go unread because a flood advisory beside it had lapsed,
		// and the card would be re-offered and re-declined every cycle with
		// `heldNotice` counting it the whole time — held by the Director, refused
		// here, forever.
		//
		// THE BOUNDARY IS globalfeed.Active's, said the same way: an alert with
		// no Until (a quake's instant) never expires, and one expiring exactly
		// now is KEPT — the boundary errs towards telling the listener.
		if !e.Until.IsZero() && now.After(e.Until) {
			continue
		}
		// ALREADY SAID IS NOT SAID AGAIN (I-7). Declining is the same
		// self-healing exit as the two above: nothing was marked, so the
		// producer re-offers and its own unread filter drops the overlap.
		if x.readAloud(ref) {
			return nil, false
		}
		out = append(out, e)
	}
	// NOTHING LIVE IS NOTHING TO SAY. Every hazard on the card has lapsed, so
	// there are no words to make — and the Director's own sweep takes the card
	// off the rail on the next tick rather than leaving it to be re-offered.
	if len(out) == 0 {
		return nil, false
	}
	return out, true
}

// describeBed turns the bed's ref into the row the operator reads.
//
// THE APP IS WHERE A REF BECOMES A PLACE AGAIN (0.14.0 DR-1), which is `refFor`'s own
// rule: the card and the bed carry identifiers, and what an identifier MEANS is
// the app's. A Director that knew a relay's call sign would be a Director that
// knew about radios.
//
// NOTHING TUNED READS AS NOTHING, not as a blank: the console has its own words
// for that, and inventing a second set here would be two answers to one state.
func (x *executors) describeBed(b lineup.BedState) string {
	// THE OPERATOR'S CHOICE WINS, BECAUSE THE OPERATOR'S ARROWS ARE WHAT SET THIS
	// ROW (0.16.0 F-98, D-90). The Director's bed ref is the MONITOR's rotation — a
	// watchlist location key — and the console's selector walks the STATION's
	// fence (0.16.0 D-77/D-78). Two different facts rendered into one row, and the row
	// belongs to the control beside it.
	if x.selected != nil {
		if chosen := x.selected(); chosen != "" {
			return chosen
		}
	}
	if b.Ref == "" || x.bedLabel == nil {
		return ""
	}
	return x.bedLabel(b.Ref)
}
