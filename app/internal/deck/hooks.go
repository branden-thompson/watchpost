package deck

// hooks.go — the deck's hooks: the rows FillConfig fills (the window's reads,
// the relay's settings, the display save) and the radio wiring Dress hands the
// model (the cast, the tones, the kept choices), with the arbiter they speak
// through (0.19.6 design AP-1.4, AP-1.7).

import (
	"path/filepath"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/app/internal/run"
	"github.com/branden-thompson/watchpost/domains/radio/cast"
	"github.com/branden-thompson/watchpost/domains/radio/stream"
	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/platform/config"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// uiHook is what Settings calls when it closes: it persists the display
// preferences AND updates the clock the running ticker pipeline reads.
//
// Two places, like [M]'s hook. The ticker builds its tape in this package, so a
// tape that kept the launch-time clock would be the one surface in the app not
// writing times the way the setting says.
func uiHook(clock *atomic.Int32, persist func(tty.UIPrefs) error) func(tty.UIPrefs) error {
	return func(u tty.UIPrefs) error {
		clock.Store(int32(render.ClockByKey(u.Clock)))
		return persist(u)
	}
}

// scriptsDir is where the user's script overrides live: <config dir>/scripts
// — the same directory as config.toml, a scripts/ folder beside it. "" when
// the config dir cannot resolve (built-in scripts only).
func scriptsDir() string {
	path, err := config.Path()
	if err != nil {
		return ""
	}
	return filepath.Join(filepath.Dir(path), "scripts")
}

// buildArbiter builds the voice arbiter over the radio player (a silent one
// without audio: the typed-nil player must become a nil interface), and the
// effector it performs through.
func (dk *Deck) buildArbiter(send func(tea.Msg)) *arbiter {
	if dk.player == nil {
		return newArbiter(nil, newMastercontrol(nil, send))
	}
	nar := newArbiter(dk.player, newMastercontrol(dk.player, send))
	// THE PLAYER CAN END A READ, and this is the only place both exist: the player
	// is built first and the arbiter takes it as its voice (0.15.0 FR-9).
	dk.player.abandonRead = nar.abandonOnAir
	return nar
}

// wireDeckWarnings lets the radio player report a down relay directory as a
// radio_unavailable warning in [S] (Q1, PR-9), through the priority
// assembler's warn; no player (no audio) or no warn is fine.
func (dk *Deck) wireDeckWarnings(warn func(snapshot.Warning)) {
	if dk.player != nil && warn != nil {
		dk.player.warn = warn
	}
}

// saveCast persists the cast the Setup window shows and re-casts the player.
//
// It re-reads the config first so THIS platform's half is written over
// whatever is on disk while the other platform's half — and every key this
// build does not know — survives (0.14.0 FR-8, NFR-5).
func saveCast(player *radioDeck, v tty.CastView) error {
	// `next` ESCAPES THE TRANSACTION by capture, because the player needs the
	// value the write produced. It is the one caller of the six that cannot be
	// expressed as edit(*Config) error alone — a second signature for one
	// caller would be a second write path, which is what 0.15.0 FR-1.1 removes.
	var next cast.Config
	if err := config.Mutate(func(cfg *config.Config) error {
		next = castFromView(v, castLoaded(*cfg))
		*cfg = castToConfig(next, *cfg)
		return nil
	}); err != nil {
		return err
	}
	if player != nil {
		player.setCast(next)
	}
	return nil
}

// reloadCast re-reads the config and installs it on the player. One reload, not a
// field-by-field patch: the file is the source of truth after a save, and
// patching would let the player and the file disagree about a key this build
// preserved but does not read.
func reloadCast(player *radioDeck) error {
	if player == nil {
		return nil
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	player.setCast(castLoaded(cfg))
	return nil
}

// saveTones persists the per-class tone mute and tells the player, WITHOUT a
// recast: [M] must be instant and must not disturb a broadcast in flight — no
// config reload on the player, no re-resolution, no install pass (Task 2.10).
func saveTones(player *radioDeck, t cast.Tones) error {
	if player != nil {
		player.setTones(t)
	}
	return run.SavePreference(func(cfg *config.Config) {
		cfg.Radio.Tones = config.Tones{Mode: t.Mode, Muted: t.Muted}
		// Save is the one owner of the ticker_muted mirror; nothing here writes it.
	})
}

// saveRadioMode persists the [m] source pick (UAT 97).
func saveRadioMode(mode tty.RadioMode) error {
	return run.SavePreference(func(cfg *config.Config) { cfg.Radio.Mode = mode.Key() })
}

// keptRadio gives the player and the panel the radio's kept choices (0.18.0 D-214):
// the relay's pacing and language, the volume before anything plays, and the
// panel's repeat and visualizer with the hook that keeps them.
func keptRadio(player *radioDeck, model tty.Dashboard, cfg config.Config) tty.Dashboard {
	player.relayDwell, player.relayLang = relayPrefsFrom(cfg)
	prefs := radioPrefsFrom(cfg)
	if player.engine != nil {
		player.SetVolume(prefs.Volume)
	}
	return model.WithRadioPrefs(prefs, saveRadioPrefs)
}

// defaultVolume is the radio's volume with none kept.
const defaultVolume = 55

// saveRadioPrefs keeps the radio panel's choices (0.18.0 D-214).
func saveRadioPrefs(p tty.RadioPrefs) error {
	return run.SavePreference(func(cfg *config.Config) {
		vol := p.Volume
		cfg.Radio.Volume, cfg.Radio.Repeat, cfg.Radio.Visualizer = &vol, p.Repeat.Key(), p.Viz
	})
}

// radioPrefsFrom is the panel's kept choices: the default volume where none
// is kept.
func radioPrefsFrom(cfg config.Config) tty.RadioPrefs {
	vol := defaultVolume
	if cfg.Radio.Volume != nil {
		vol = min(max(*cfg.Radio.Volume, 0), 100)
	}
	return tty.RadioPrefs{Volume: vol, Repeat: tty.ParseRepeatMode(cfg.Radio.Repeat), Viz: cfg.Radio.Visualizer}
}

// relayPrefsFrom is the relay's kept pacing and language: zero and "" where
// none is kept, which the player reads as unset.
func relayPrefsFrom(cfg config.Config) (time.Duration, string) {
	d, err := time.ParseDuration(cfg.Radio.RelayDwell)
	if err != nil || d < 0 {
		d = 0
	}
	return d, cfg.Radio.RelayLang
}

// relayDwell is what the Settings window opens showing. Nil-safe: the player is
// not built in every mode, and a window that cannot show the setting is better
// than one that cannot open.
func (dk *Deck) relayDwell() time.Duration {
	if dk.player == nil {
		return envWatchlistDwell()
	}
	return dk.player.watchlistDwell()
}

// tuneRelay tunes to one named transmitter — the listener's answer to the
// relay-fault window (MVS-D-76). It goes through the player's own tune so the
// duck is not lifted: an alert may be reading while they answer.
func (dk *Deck) tuneRelay() func(string) {
	return func(callsign string) {
		if dk.player == nil || callsign == "" {
			return
		}
		dk.player.tuneCallsign(callsign)
	}
}

// readReport is the fall-through: stop trying relays and read the synthesized
// report for wherever the player is pointed. It is what the countdown takes, so
// it must work with nobody at the keyboard.
func (dk *Deck) readReport() func() {
	return func() {
		if dk.player == nil {
			return
		}
		dk.player.readSynth()
	}
}

// relayLang is what the Settings window opens showing.
func (dk *Deck) relayLang() string {
	if dk.player == nil {
		return stream.LangEnglish
	}
	return dk.player.watchlistLang()
}

// setRelayLang records which language wins a co-located tie. It takes effect on
// the NEXT tune rather than at once: re-tuning mid-sentence to swap languages
// would cut off whatever is being said, and the listener changing this is
// setting a preference, not asking for an interruption.
func (dk *Deck) setRelayLang() func(string) {
	return func(lang string) {
		_ = run.SavePreference(func(cfg *config.Config) { cfg.Radio.RelayLang = lang }) // kept (0.18.0 D-214); a failed write keeps the session's choice
		if dk.player == nil {
			return
		}
		dk.player.mu.Lock()
		dk.player.relayLang = lang
		dk.player.mu.Unlock()
	}
}

// setRelayDwell applies a new rotation interval at once.
//
// IT GOES STRAIGHT TO THE DIRECTOR, through the same SetRepeat the [r] key uses,
// because the Director holds the dwell and a setting it has not been told is a
// setting that does not apply. Re-sending the current repeat mode is how the new
// number reaches it — the player translates the mode to a dwell in one place, and
// this asks it to do that again with the new value.
func (dk *Deck) setRelayDwell() func(time.Duration) {
	return func(d time.Duration) {
		_ = run.SavePreference(func(cfg *config.Config) { cfg.Radio.RelayDwell = d.String() }) // kept (0.18.0 D-214); a failed write keeps the session's choice
		if dk.player == nil {
			return
		}
		dk.player.mu.Lock()
		dk.player.relayDwell = d
		mode, queue := dk.player.repeat, dk.player.queue
		dk.player.mu.Unlock()
		dk.player.SetRepeat(mode, queue)
	}
}

// endEventRead is the window's close hook: a read belongs to the window that
// started it (MVS-D-75).
func (dk *Deck) endEventRead() func() {
	return func() {
		if dk.reader != nil {
			dk.reader.Cancel() // a keypress never waits: the frame redraws now
		}
	}
}

// narrateEvent is the window's [space] hook — a play/PAUSE (MVS-D-74). The player is built AFTER the
// dashboard is (Dress needs the model), so the hook decides at
// the press, not at wiring: with no player to speak through the press is inert
// — no ▶ mark, no busy reader for a silent record (R5-B-04). A wiring-time
// check would mute the chip for everyone.
func (dk *Deck) narrateEvent() func(string) {
	return func(key string) {
		if dk.player == nil {
			return
		}
		// THE [w] WINDOW'S READ IS THE OPERATOR'S OWN LISTENING (0.16.0 D-91), and it
		// ducks the broadcast to happen — so on the console it would duck the
		// STATION. It is NOT the hazard rail, which 0.16.0 D-74 exempts from air
		// ownership deliberately: the rail reads in either mode, and this is a
		// person pressing space on a row.
		if !dk.monitorMayReachTheAir() {
			return
		}
		dk.reader.Toggle(key)
	}
}
