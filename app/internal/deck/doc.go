// Package deck is the shared deck, whole: the ticker, the producer of breaking
// alerts; the radio player both surfaces read through; the arbiter, the one
// owner of the correspondent's voice, and MasterControl, which gates the player
// from the air; the bed; and the Director's schedule, its executors and the
// pump (0.19.6 A-20, design AP-1).
//
// The composition root builds it with New and takes it through RunDashboard's
// steps in their order: FillConfig, WireRadio, Attach, StartVoice, StartDirector,
// and at the end StopProducer and StopDirector; StationMoved when the station
// moves, SetLocations on every publish. It reads the station, its pool and
// the listener's watchlist through the funcs Config hands it, and its lock is
// the root's, by pointer (0.19.6 D-16). It imports no package under app but
// the run kit.
//
// The files, by what they own. TestEveryFileIsInItsPackagesMap holds every
// non-test file in this package to a row.
//
//	`deck.go`, `hooks.go`, `cards.go`            the entry point, its hooks, the operator's cards
//	`ticker.go`, `seen_store.go`, `alert_store.go`, the producer: what arrived, what was announced,
//	`burst_words.go`, `compose_takeover.go`,     and the words and Composer for a takeover;
//	`severe.go`, `severe_read.go`, `metro.go`    the severe index and its reads
//	`radio*`, `livesource.go`, `cast.go`,        the radio player: relays, the watchlist queue, synth,
//	`voices.go`, `hostfacts.go`, `bed*`,         the cast and its voices, the host's facts, the bed
//	`rotation_script.go`, `read_script.go`,      the rotation's script, the Reader, and the main track
//	`mainread.go`, `maintrack.go`
//	`arbiter.go`, `mastercontrol.go`,            the voice's one owner and the air's effector,
//	`air_boundary.go`, `airscope.go`             who may reach the air, and what the rail is scoped to
//	`schedule.go`, `executors.go`, `pump.go`,    the Director's schedule, its executors and the pump,
//	`inject.go`, `shared.go`                     the test-alert injection seam, and the helpers they share
package deck
