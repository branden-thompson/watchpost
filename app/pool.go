package app

// pool.go — the station's own location pool, and what re-derives it (D-72).
//
// THE OBSERVER'S WATCHLIST IS NOT THE BROADCASTER'S LINE-UP (F-81, F-82). The
// Producer offers the station's own pool rather than `lp.currentWatch`, so the
// station reads its service area and not only the places the LISTENER happens to
// be watching — often a handful, against a console that draws ten slots.
//
// DERIVED, NOT PERSISTED. The pool is a pure function of the transmitter, the
// service radius and the embedded tables; storing it would create a second
// answer that could drift from the settings that produced it, and re-deriving
// costs about forty milliseconds on the two occasions it happens — startup, and
// a change to either setting.

import (
	"context"
	"errors"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/domains/globalfeed"
	"github.com/branden-thompson/watchpost/domains/locations"
	"github.com/branden-thompson/watchpost/modes/tty/console"
	"github.com/branden-thompson/watchpost/platform/config"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// stationArea is where the broadcast comes from and how far it reaches.
//
// NOT NAMED `station`, WHICH THIS PACKAGE'S TESTS ALREADY USE for a wired-up
// fixture. The word is right and it was taken; the service area is what this
// actually describes.
type stationArea struct {
	transmitter snapshot.LocationRef
	radiusMi    float64

	// followsDefault is whether the transmitter came from the LISTENER's default
	// location rather than from a setting of the station's own. It has to be
	// remembered, not re-derived: once the fallback has been taken, nothing
	// downstream can tell a borrowed epicentre from a chosen one — and only a
	// borrowed one should move when the listener changes their watchlist.
	followsDefault bool
}

// stationFrom reads the station's settings out of the configuration, with the
// transmitter falling back to the listener's default location (config.Station).
func stationFrom(cfg config.Config) stationArea {
	loc, ok := cfg.Station()
	if !ok {
		return stationArea{radiusMi: cfg.Broadcaster.ServiceRadius()}
	}
	refs := refsFromConfig([]config.Location{loc})
	if len(refs) == 0 {
		return stationArea{radiusMi: cfg.Broadcaster.ServiceRadius()}
	}
	own := cfg.Broadcaster.Transmitter.Lat != 0 || cfg.Broadcaster.Transmitter.Lon != 0
	return stationArea{transmitter: refs[0], radiusMi: cfg.Broadcaster.ServiceRadius(), followsDefault: !own}
}

// setStation records where the station transmits from and re-derives its pool.
//
// THE POOL IS REPLACED WHOLE. A pool edited in place would let the Producer see
// a half-built list on the update that follows a settings change — and the one
// thing the Producer must never do is offer a location the station cannot reach.
// IT DOES NOT PUBLISH, AND THAT IS LOAD-BEARING. It is called from
// `startPipelines`, BEFORE `p.Run()` — and `tea.Program.Send` on a program whose
// loop has not started blocks for ever, which deadlocks the entire app at launch
// (and `TestRunWithoutArgsStartsTheDashboard` hangs under `-race` rather than
// failing with a reason). The console opens with the area on `tty.Config`
// instead; only CHANGES are sent.
func (lp *livePipelines) setStation(s stationArea) {
	pool := lp.poolFor(s)
	lp.mu.Lock()
	lp.station, lp.poolRefs = s, pool
	lp.mu.Unlock()
}

// transmitterOf is the station's OWN transmitter, or nil when it is borrowing
// the listener's default location (D-115).
//
// NIL IS THE POINT. "Not set" and "set to the same place the listener happens to
// have chosen" are different states — the first MOVES with the watchlist and the
// second does not — and the window says which one the operator is looking at.
func transmitterOf(cfg config.Config) *snapshot.LocationRef {
	tx := cfg.Broadcaster.Transmitter
	if tx.Lat == 0 && tx.Lon == 0 {
		return nil
	}
	refs := refsFromConfig([]config.Location{tx})
	if len(refs) == 0 {
		return nil
	}
	return &refs[0]
}

// setTransmitter records where the station transmits from, re-derives its pool
// and tells the console (D-115).
//
// THE THREE ARE ONE ACT. A transmitter written without re-deriving would leave
// the Producer offering the old region for the life of the process — which is
// exactly the defect `reStationOnCommit` exists for on the borrowed path — and a
// pool re-derived without publishing would leave the console naming a region the
// station has left.
//
// IT STOPS BORROWING. Writing a transmitter of the station's own is what ends
// the D-72 fallback, so `followsDefault` goes false and the listener's watchlist
// no longer moves the station.
func (lp *livePipelines) setTransmitter(ref snapshot.LocationRef) {
	if err := config.Mutate(func(cfg *config.Config) error {
		// THROUGH THE ONE CONVERTER, so the station's transmitter is stored in
		// exactly the shape every other saved location is — the derived tag
		// included, which is what the config's own reader expects.
		if out := configLocations([]snapshot.LocationRef{ref}); len(out) == 1 {
			cfg.Broadcaster.Transmitter = out[0]
		}
		return nil
	}); err != nil {
		return // the console keeps showing what is in force; nothing was written
	}
	lp.restationTo(stationArea{transmitter: ref, radiusMi: lp.currentStation().radiusMi})
}

// setServiceRadius records how far the station serves, and re-derives with it.
//
// THE RADIUS IS HALF THE POOL. `locations.Pool` is a function of the transmitter
// AND the radius, so a radius written without a re-derivation is a console whose
// candidate list disagrees with its own stated service area.
func (lp *livePipelines) setServiceRadius(mi int) {
	if err := config.Mutate(func(cfg *config.Config) error {
		cfg.Broadcaster.ServiceRadiusMi = float64(mi)
		return nil
	}); err != nil {
		return
	}
	now := lp.currentStation()
	lp.restationTo(stationArea{transmitter: now.transmitter, radiusMi: float64(mi),
		followsDefault: now.followsDefault})
}

// restationTo installs a station area, re-derives its pool and publishes both.
//
// ONE HELPER FOR BOTH CALLERS: the transmitter and the radius each change one
// half of the same derivation, and two copies of "set, derive, publish" would be
// two places for one of the three to be forgotten.
func (lp *livePipelines) restationTo(s stationArea) {
	lp.setStation(s)
	lp.mu.Lock()
	p, pool, ctx := lp.program, lp.poolRefs, lp.ctx
	lp.mu.Unlock()
	if p != nil {
		publishArea(p.Send, s, pool)
	}
	// THE DECK IS TOLD THE STATION MOVED (D-154, D-117): the rail is re-tested
	// against the new fence and the bed re-resolves with the region.
	//
	// AFTER `setStation`, NOT BEFORE. The fence is ASKED of the scope in force,
	// and the scope in force is the one that was just installed a few lines up —
	// asking first would re-fence the rail to the region the station has left.
	lp.deck.StationMoved(ctx)
}

// publishArea tells the console where the station transmits from.
//
// PUBLISHED RATHER THAN READ. The console draws both facts and holds neither —
// the same rule the line-up and the power already follow — so there is one
// answer to what the station's service area is, and it is the one the Producer
// just used.
// IT IS FOR CHANGES ONLY. At launch the console reads the area off `tty.Config`
// — see setStation for why sending it then cannot work.
// IT TAKES A SEND SEAM, NOT A PROGRAM (D-93). `*tea.Program` cannot be driven by
// a test without running one, so the only other way to check what this publishes
// is a second copy of it in the test — which measures the copy. `func(tea.Msg)`
// is what the executors' own `publish` seam already is.
func publishArea(send func(tea.Msg), s stationArea, pool []snapshot.LocationRef) {
	if send == nil {
		return // no program (a test), or none attached yet: nothing to tell
	}
	// THE POOL GOES WITH IT (D-93). It is derived from the very two fields above,
	// so sending them apart would let the console hold a pool belonging to an
	// area it has stopped showing.
	send(console.StationAreaMsg{Transmitter: s.transmitter, RadiusMi: s.radiusMi, Pool: pool})
}

// poolFor derives a station's pool and takes NO LOCK, so a caller already
// holding `lp.mu` can compute it before it needs one. The scan reads only the
// embedded tables and its argument, which is what makes that safe to state.
func (lp *livePipelines) poolFor(s stationArea) []snapshot.LocationRef {
	return locations.Pool(lp.idx, s.transmitter, s.radiusMi, locations.PoolCap)
}

// currentPool is what the Producer offers the Director — the station's pool,
// never the listener's watchlist.
func (lp *livePipelines) currentPool() []snapshot.LocationRef {
	lp.mu.Lock()
	defer lp.mu.Unlock()
	return lp.poolRefs
}

// producer is what the station's Producer may offer, and it is THE ONE PLACE
// that choice is made (D-72).
//
// A FUNCTION RATHER THAN A CALL SITE, deliberately. `startSchedule` takes three
// seams that all read the same list — what may be proposed, what a ref resolves
// against, and what the bed cuts to — and the easiest defect to make here is a
// wiring nothing drives. A call site cannot be asserted; this can, and a test
// does.
func (lp *livePipelines) producer() func() []snapshot.LocationRef { return lp.currentPool }

// stationReach is the station's transmitter and service radius: the station as
// the deck asks for it (0.19.6 design AP-1.2).
func (lp *livePipelines) stationReach() (snapshot.LocationRef, float64) {
	s := lp.currentStation()
	return s.transmitter, s.radiusMi
}

// currentStation is where the console says the station transmits from.
func (lp *livePipelines) currentStation() stationArea {
	lp.mu.Lock()
	defer lp.mu.Unlock()
	return lp.station
}

// reStationOnCommit re-derives the pool when the watchlist's FIRST entry moves
// and no transmitter of its own has been set.
//
// IT EXISTS BECAUSE THE FALLBACK IS REAL. `config.Station` reads the listener's
// default location when the station has no transmitter, so changing that
// default silently moves the station's epicentre — and a pool derived once at
// startup would go on offering the old region for the life of the process.

// reStation is the station and pool a commit should leave behind, computed
// WITHOUT the lock so `commit` can assign them under the one it already holds.
//
// IT EXISTS BECAUSE THE FALLBACK IS REAL. A station with no transmitter of its
// own borrows the listener's default location, so changing that default moves
// the station's epicentre — and a pool derived once at startup would go on
// offering the old region for the life of the process.
//
// A STATION WITH ITS OWN EPICENTRE DOES NOT MOVE, which is the whole point of
// the split: the operator's watchlist is not the station's service area.
func (lp *livePipelines) reStation(watch []snapshot.LocationRef) (stationArea, []snapshot.LocationRef, bool) {
	now := lp.currentStation()
	if !now.followsDefault || len(watch) == 0 {
		return stationArea{}, nil, false
	}
	if snapshot.Key(watch[0]) == snapshot.Key(now.transmitter) {
		return stationArea{}, nil, false // the default did not move
	}
	next := stationArea{transmitter: watch[0], radiusMi: now.radiusMi, followsDefault: true}
	return next, lp.poolFor(next), true
}

// withPool adds the station's pool to a location set, skipping what is already
// there and what is watched (D-99, D-208): the priority pipeline fetches every
// watched place, and the pool's rows read it from that snapshot.
//
// THE POOL JOINS THE RECENT PIPELINE RATHER THAN GETTING ONE OF ITS OWN. That
// pipeline already fetches a bounded set at the slow cadence, publishes into one
// assembler, and coalesces — building a third of it for twenty-five locations
// would be a second copy of all of that.
//
// THE CADENCE IS THAT PIPELINE'S, AND IT IS SLOWER THAN THE RULING ASKED FOR IN
// THE HALF THAT MATTERS. The HUM LEAD approved fifteen minutes (2026-09-12);
// `recentTiers` gives observations every TEN — fresher — and the forecast every
// HOUR, which is the source's own refresh interval and what R-8.2 bounds a cadence
// by. Fifteen minutes on a forecast NWS republishes hourly would re-read cache
// four times for the same bytes. Recorded rather than silently substituted.
//
// DEDUPED BY KEY, because a watched location inside the service area is one
// location, and fetching it twice would double its cost for no new data.
func withPool(recent, pool, watch []snapshot.LocationRef) []snapshot.LocationRef {
	seen := make(map[snapshot.LocationKey]bool, len(recent)+len(pool)+len(watch))
	for _, w := range watch { // the watchlist, ten at most (P10-02)
		seen[snapshot.Key(w)] = true
	}
	out := make([]snapshot.LocationRef, 0, len(recent)+len(pool))
	for _, r := range append(append([]snapshot.LocationRef(nil), recent...), pool...) { // bounded (P10-02)
		k := snapshot.Key(r)
		if r.Label == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, r)
	}
	return out
}

// lookInPool answers what the operator typed into the request window from the
// station's pool and nothing else, which is what makes it safe to run on a
// keystroke. It answers the place, whether it was found, and whether it is in
// the pool (0.16.0 report-requests ruling 2): a place outside the pool is not a lookup failure, and
// the window names it and points at Observer, which needs the two kept apart.
func (lp *livePipelines) lookInPool(query string) (ref snapshot.LocationRef, found, inPool bool) {
	if lp == nil {
		return snapshot.LocationRef{}, false, false
	}
	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" {
		return snapshot.LocationRef{}, false, false
	}
	for _, ref := range lp.currentPool() { // bounded by the station's pool (P10-02)
		if matchesQuery(ref, q) {
			return ref, true, true
		}
	}
	return snapshot.LocationRef{}, false, false
}

// radiusLookupBudget bounds the resolve behind a location field. It is the
// Resolve hook's own budget, for the same reason: the operator is waiting.
const radiusLookupBudget = 5 * time.Second

// locateInRadius answers the ONE question both location fields ask: CAN THE
// STATION BROADCAST ABOUT THE PLACE THIS NAMES?
//
// THE POOL IS NOT THE TEST (D-130). The pool is capped at 25
// (locations.PoolCap) and is a DELIBERATE subset of the fence — so testing
// against it answers "not found" for a real place inside the service radius
// merely for being the 26th. HUM LEAD, UAT 2026-09-14: "location search should
// accept any value WITHIN the service radius, not just the 25 slot location
// pool."
//
// The offline data cannot answer it alone. Measured 2026-09-14: the
// embedded index holds 34,106 cities and 41,490 zips, and Rainbow, CA is in
// NEITHER — it is an unincorporated community with no postal code of its own.
// The geocoder places it 14.7 miles from Oceanside, inside a 25-mile radius.
// So the network is not an optimisation to avoid here; for a whole class of
// small places it is the only thing that knows they exist.
//
// WHICH IS WHY THE CALLER DEBOUNCES (platform/debounce). `setup.go` already
// carries the rule this would otherwise break — never the network per keystroke
// (AI-8, ToS) — and a 300 ms pause is what reconciles "ask the geocoder" with
// it. This function is therefore SLOW BY CONTRACT and must never be called from
// a render path or a key handler.
//
// The hyper-local case is the point, not an edge (HUM LEAD, ratified
// 2026-09-14): "the human operator should be able to lookup any valid location
// within their service radius, even if the initial sorting didn't include it
// into the default location pool. That value here again is exactly the
// hyper-local (Rainbow, CA) use case for human operator broadcasting a short
// range FRS/GMRS/CBRS station."
//
// THE POOL'S SORT IS WHY IT CANNOT BE THE TEST. `locations.Pool` fills from a
// POPULATION-FILTERED table, nearest first — so the 25 it keeps are structurally
// the BIGGEST places in range, and a short-range station's listeners are
// standing in the small ones. Rainbow is not an unlucky 26th; a pool ordered
// that way can never surface it, however large the cap.
//
// THE CONSOLE SAYS HOW MANY PLACES ARE IN REACH (REVIEW 2026-09-17, ruling 8), so
// a three-mile station reads "1 in reach at 3 mi" rather than looking like a
// fifty-mile one that is slow; the tiering itself is F-157.
//
// It answers Config.LocateInRadius's four values, in that order: the place,
// whether it is within the service radius, whether it was found at all, and
// whether the question could be asked. within tells a real place the station
// cannot reach, which points the operator at Observer, from a name that means
// nothing, which asks them to try again.
func (lp *livePipelines) locateInRadius(r *locations.Resolver) func(string) (ref snapshot.LocationRef, within, found, asked bool) {
	return func(query string) (ref snapshot.LocationRef, within, found, asked bool) {
		if lp == nil {
			return snapshot.LocationRef{}, false, false, true
		}
		q := strings.TrimSpace(query)
		if q == "" {
			return snapshot.LocationRef{}, false, false, true // nothing typed: answered, and the answer is nothing
		}
		// THE POOL FIRST, because it is free and it is what the Director already
		// offers. A prefix match here is the common case and never leaves the
		// machine.
		if ref, _, ok := lp.lookInPool(q); ok {
			return ref, true, true, true
		}
		if r == nil {
			return snapshot.LocationRef{}, false, false, false // no resolver: the question cannot be put
		}
		ctx, done := context.WithTimeout(lp.lookupCtx(), radiusLookupBudget)
		defer done()
		ref, _, err := r.Resolve(ctx, q)
		if err != nil {
			// A TIMEOUT IS NOT AN ANSWER (D-151). `found=false` is what a genuine
			// no-match returns, and reporting a failed lookup the same way tells the
			// operator a real place does not exist — and disables the key that would
			// retry it.
			return snapshot.LocationRef{}, false, false, !isLookupFailure(err)
		}
		if ref.Tag == "" {
			ref.Tag = deriveTag(ref.Label) // the same backfill Resolve does; a card names one
		}
		// Then the fence. A station with nowhere to transmit from reaches
		// nothing, which is the same reading `locations.Pool` and `lineup.Fence`
		// both take of an unset epicentre.
		s := lp.currentStation()
		if s.transmitter.Lat == 0 && s.transmitter.Lon == 0 {
			return ref, false, true, true
		}
		within = globalfeed.WithinMiles(s.transmitter.Lat, s.transmitter.Lon, ref.Lat, ref.Lon, s.radiusMi)
		return ref, within, true, true
	}
}

// lookupCtx is the pipeline's context when it has one, so a lookup in flight is
// cancelled at shutdown rather than holding the teardown for its budget.
func (lp *livePipelines) lookupCtx() context.Context {
	if lp.ctx != nil {
		return lp.ctx
	}
	return context.Background()
}

// matchesQuery is how a typed string names a pooled location: its label or its
// zip, case-folded, matched as a prefix so a half-typed city still resolves.
func matchesQuery(ref snapshot.LocationRef, q string) bool {
	return strings.HasPrefix(strings.ToLower(ref.Label), q) || strings.HasPrefix(ref.Zip, q)
}

// isLookupFailure separates "the question could not be put" from "there is no
// such place" (D-151).
//
// A CANCELLED OR TIMED-OUT CONTEXT IS THE FORMER, and so is a resolver that
// failed to build. Anything else — the offline index refusing a name, the
// geocoder answering with nothing — is a real no-match, which the window is
// right to draw as one.
func isLookupFailure(err error) bool {
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)
}
