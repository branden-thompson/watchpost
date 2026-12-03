//go:build race

package geodata

// raceEnabled: the race detector slows pure CPU work 5–10×, and more on a
// loaded runner, so a wall-clock budget skips under it and `make speed-budget`
// measures it without (0.19.6 D-124, A-105).
const raceEnabled = true
