//go:build !windows

package main

import "testing"

// headless leaves the session as it is: Bubble Tea opens /dev/tty when stdin
// is not a terminal, and a job with no controlling terminal, CI's or the
// gate's, has none to open (0.19.6 A-102).
func headless(*testing.T) {}
