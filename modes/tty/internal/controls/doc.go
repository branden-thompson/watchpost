// Package controls is the D-147 controls (0.18.0 D-147, 0.19.6 D-25): the
// marks, chips, pickers and toggles a Settings row and the map's Overlays
// menu are drawn and operated by, the blink a press makes, the one wrap a
// picker steps through its list by, and a notice's tone. The root's Settings
// window and the map both import it; it imports platform/render, and the kit
// for a model's clock.
//
// The files, by what they own. TestEveryFileIsInItsPackagesMap holds every
// non-test file in this package to a row.
//
//	`marks.go`   the focus mark, a row's label and support grey, a Settings row, the boxes
//	`chips.go`   the ←→ chips: the toggle and picker cells, a press's blink and when it ends
//	`cycle.go`   the one wrap a picker steps through its list by
//	`tone.go`    a notice's tone and its colour
package controls
