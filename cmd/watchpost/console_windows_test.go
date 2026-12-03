package main

import (
	"testing"

	"golang.org/x/sys/windows"
)

// headless leaves the test's console for the test's length, as a job with no
// terminal has none to open. Bubble Tea opens CONIN$ when stdin is not a
// console, and Windows' runner gives every step one, so a bare `watchpost`
// drew the dashboard and waited on it until the race run's 30 minutes ran
// out (0.19.6 A-102). The console is taken back from the parent, `go test`,
// when the test ends.
func headless(t *testing.T) {
	t.Helper()
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	if r, _, _ := kernel32.NewProc("FreeConsole").Call(); r == 0 {
		return // no console to leave
	}
	t.Cleanup(func() {
		const attachParentProcess = ^uintptr(0) // ATTACH_PARENT_PROCESS, (DWORD)-1
		_, _, _ = kernel32.NewProc("AttachConsole").Call(attachParentProcess)
	})
}
