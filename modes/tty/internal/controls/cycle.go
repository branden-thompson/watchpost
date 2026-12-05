package controls

// cycle.go — the one wrap a picker steps through its list by (metric D, W14 S-7).

// Itself is CycleIn's key for a list of the choices themselves.
func Itself[T any](t T) T { return t }

// CycleIn moves one entry through a picker's list, wrapping at both ends.
//
// ONE OWNER FOR THE WRAP ARITHMETIC (metric D, W14 S-7): every picker that
// steps through a list of choices - the relay language and dwell, a role's
// voice, the map's scale, detail level, fire, nearby distance, quakes, UV
// cities and hours ahead, the Settings tabs - steps through this, so
// `((at+step)%len+len)%len`, the expression that makes -1 wrap to the end,
// exists once and an off-by-one cannot hide in one copy.
//
// A value not in the list starts at index 0: a config written by hand can
// name a choice a later build removed, and the picker has to land somewhere.
//
// An empty list has no choice to land on: its zero value, never a division by
// zero (P10-05, red team CQ-16).
func CycleIn[T any, K comparable](list []T, key func(T) K, cur K, forward bool) T {
	if len(list) == 0 {
		var none T
		return none
	}
	at := 0
	for i, it := range list { // bounded by the list (P10-02)
		if key(it) == cur {
			at = i
			break
		}
	}
	step := 1
	if !forward {
		step = -1
	}
	return list[((at+step)%len(list)+len(list))%len(list)]
}
