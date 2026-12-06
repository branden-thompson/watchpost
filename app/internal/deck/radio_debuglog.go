package deck

// radio_debuglog.go — the radio diagnostic WATCHPOST_DEBUG_RADIO turns on: its
// one writer, the file's name and place under the cache root, and its
// rotation. Moved from radio.go whole, to hold that file to its size (0.19.6
// D-130).

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/branden-thompson/watchpost/app/internal/runshare"
	"github.com/branden-thompson/watchpost/platform/private"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// debugLog appends one timestamped line to the file named by
// WATCHPOST_DEBUG_RADIO (diagnostic, opt-in, off by default): engine
// statuses, the synth's segments as they reach the air, and why a cycle
// ended. The one writer for the radio diagnostic.
func (d *radioDeck) debugLog(line string) { radioDebugLog(line) }

// radioDebugLog is the package-level form. The ticker writes the `breaking:`
// entry of the M4 live instrument (perf-protocol.md §1 item 2) and has no deck,
// so the body lives here and the deck method delegates — one writer, two
// callers, rather than two implementations of the same file format.
func radioDebugLog(line string) {
	if path := radioDebugPath(); path != "" {
		writeRadioDebug(path, line)
	}
}

// radioDebugOn reports whether the diagnostic is enabled, so a caller on a
// latency-sensitive path can skip BUILDING its line.
//
// It matters: the takeover path's entry log is one string concatenation, and
// the diagnostic is off by default, so building it unasked is pure cost on the
// one path M4 measures.
func radioDebugOn() bool { return os.Getenv(radioDebugEnv) != "" }

const (
	radioDebugEnv = "WATCHPOST_DEBUG_RADIO"

	// radioDebugMax is the size one log may reach before it is rotated. A 24/7
	// process writing three to ten lines per event needs a ceiling, and eight
	// mebibytes is days of them.
	radioDebugMax = 8 << 20

	// radioDebugNameMax bounds the name the environment may choose.
	radioDebugNameMax = 32
)

// radioDebugName is the file name the environment asked for, and "" when what
// it asked for is not a name.
//
// A NAME, NOT A PATH (0.15.0 FR-9.2). A path the writer appends to would put an
// unvalidated append-anywhere file write one environment variable away on a
// process that runs all day. The variable picks WHICH log under the cache root,
// which is the only part of the decision a caller has any business making.
// Anything else falls back to the default name rather than failing, because a
// diagnostic that refuses to start is a diagnostic nobody collects.
//
// The rule is debugAddr's, one file down: the environment may choose the
// harmless half of the decision and nothing else.
func radioDebugName(v string) string {
	if v == "" || v == "1" || len(v) > radioDebugNameMax {
		return "radio"
	}
	for _, r := range v { // bounded by the name (P10-02)
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return "radio" // a separator, an upper case, a dot: not a name
		}
	}
	return v
}

// radioDebugPath is where the diagnostic goes, or "" when it is off:
// <OS cache dir>/watchpost/debug/<name>.log.
//
// UNDER THE CACHE ROOT, with the other things this app writes and deletes
// freely. "" when the OS gives no cache directory, which turns the diagnostic
// off rather than guessing at a location.
func radioDebugPath() string {
	v, ok := os.LookupEnv(radioDebugEnv)
	if !ok || v == "" {
		return ""
	}
	dir := runshare.UserCacheSubdir("debug")
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, radioDebugName(v)+".log")
}

// writeRadioDebug appends one timestamped line, rotating the log once it has
// grown past its ceiling.
//
// ONE GENERATION. The previous log is kept as .1 and the one before it is
// dropped: a diagnostic is read while the thing it describes is still fresh,
// and keeping more is disk nobody asked for on a process that runs all day.
//
// 0600 ON BOTH THE FILE AND THE DIRECTORY, and on Windows, which has no mode
// bits, a DACL granting the user alone (0.19.6 D-120). It carries station
// names, mount URLs and the listener's own locations.
func writeRadioDebug(path, line string) {
	// NO LINE CARRIES A POSITION (0.16.0 FR-9.4). Card IDs, tune refs and the
	// Director's trace are keyed by the coordinate pair, and the transmitter is
	// a pool member: the ONE writer rewrites every pair to an opaque, stable
	// name, so the file never names where the operator is whatever a caller
	// composed. TestTheRadioDiagnosticFileCarriesNoCoordinates reads the file.
	line = snapshot.ReplaceKeys(line, snapshot.Opaque)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	if fi, err := os.Stat(path); err == nil && fi.Size() >= radioDebugMax {
		_ = os.Rename(path, path+".1") // best effort: a failed rotation must not stop the log
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	_ = private.OwnerOnly(path) // Windows has no mode bits: its DACL is the user's alone (0.19.6 D-120)
	_, _ = fmt.Fprintf(f, "%s %s\n", time.Now().UTC().Format(time.RFC3339Nano), line)
}
