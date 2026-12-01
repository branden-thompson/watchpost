package mapview

// map_model_test.go — the map model's seam (0.19.6 design MS-1, MS-2): its
// values and their translation, and how a test calls the model.

import (
	"reflect"
	"testing"
)

// TestTheEnvLendsNoFuncButTheClockAndTheTicks holds 0.19.6 D-21: the map's
// Env carries plain values - no hook, no interface - and no func field but
// the Dashboard's own clock and tick hook, at any depth of its fields.
func TestTheEnvLendsNoFuncButTheClockAndTheTicks(t *testing.T) {
	type at struct {
		path string
		ty   reflect.Type
	}
	queue := []at{{"mapEnv", reflect.TypeOf(MapEnv{})}}
	seen := map[reflect.Type]bool{}
	var funcs []string
	for len(queue) > 0 { // each type once: bounded by the types the Env names (P10-02)
		next := queue[0]
		queue = queue[1:]
		switch next.ty.Kind() {
		case reflect.Func:
			funcs = append(funcs, next.path)
			continue
		case reflect.Interface:
			t.Errorf("%s is an interface: the Env lends plain values (0.19.6 design MS-2)", next.path)
			continue
		}
		if seen[next.ty] {
			continue
		}
		seen[next.ty] = true
		switch next.ty.Kind() {
		case reflect.Struct:
			for i := range next.ty.NumField() { // bounded by the struct (P10-02)
				f := next.ty.Field(i)
				queue = append(queue, at{next.path + "." + f.Name, f.Type})
			}
		case reflect.Slice, reflect.Array, reflect.Pointer:
			queue = append(queue, at{next.path + "[]", next.ty.Elem()})
		case reflect.Map:
			queue = append(queue, at{next.path + "{key}", next.ty.Key()}, at{next.path + "{}", next.ty.Elem()})
		}
	}
	if want := []string{"mapEnv.Now", "mapEnv.Ticks"}; !reflect.DeepEqual(funcs, want) {
		t.Errorf("the Env's func fields are %v; want %v, the Dashboard's clock and tick hook alone (0.19.6 D-21)", funcs, want)
	}
}
