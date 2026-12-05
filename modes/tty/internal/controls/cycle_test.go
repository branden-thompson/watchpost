package controls

import "testing"

// TestCycleInStepsAndWraps (red team CQ-16): a step forward or back from each
// choice lands on its neighbour, the ends wrap, a value not in the list starts
// from the first, and an empty list gives its zero value.
func TestCycleInStepsAndWraps(t *testing.T) {
	list := []string{"a", "b", "c"}
	for _, c := range []struct {
		cur     string
		forward bool
		want    string
	}{
		{"a", true, "b"}, {"b", true, "c"}, {"c", true, "a"},
		{"a", false, "c"}, {"b", false, "a"}, {"c", false, "b"},
		{"gone", true, "b"}, {"gone", false, "c"},
	} {
		if got := CycleIn(list, Itself, c.cur, c.forward); got != c.want {
			t.Errorf("from %q forward=%v: %q; want %q", c.cur, c.forward, got, c.want)
		}
	}
	if got := CycleIn([]string(nil), Itself, "a", true); got != "" {
		t.Errorf("an empty list gave %q; want its zero value", got)
	}
}
