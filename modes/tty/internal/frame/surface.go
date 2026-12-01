package frame

// surface.go — which UI is on screen (0.16.0 D-92), read by both surfaces and
// the map's role (0.19.6 design MS-3).

// Surface names which UI is on screen.
type Surface int

const (
	// SurfaceObserver is the zero value because Observer is what starts.
	SurfaceObserver Surface = iota
	SurfaceBroadcaster

	// NumSurfaces bounds the set; it is not itself a surface. A guard walks
	// the type rather than a hand-written list, so adding a surface cannot
	// leave a check silently green (INST-1).
	NumSurfaces
)
