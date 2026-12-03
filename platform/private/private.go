// Package private makes a file its user's alone where the mode it is written
// with cannot (0.13.0 NFR-13; 0.19.6 D-120, D-121). On Unix the 0600 a caller writes
// with is the privacy, and OwnerOnly sets nothing more; on Windows, which has
// no mode bits, it gives the file a protected DACL granting the user the
// process runs as full control and no one else anything. The seen store and
// the radio diagnostic call it after each write.
package private

import "errors"

// errNoPath is OwnerOnly's refusal of an empty path, on every platform.
var errNoPath = errors.New("private: no file named")
