package tty

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strings"
	"testing"
)

// The map's Want is applied in two places: the Dashboard's applyMapAsks, and
// the map's own test host, which stands in for the Dashboard in the map's
// tests (0.19.6 D-109). A change to the seam must be made in both, and this
// holds them in step (0.19.6 CQ-5, D-147).

// hostIgnores is the asks the test host leaves to the Dashboard: the Settings
// window's own state, its layers row and a note's row and tone, which a map
// test reads through the root's tests, and the settle, which the host has no
// window to do.
var hostIgnores = []string{"LayerAt", "LayerAtSet", "NoteRow", "NoteTone", "Settled"}

// anyOrder is the asks the two may read in different places: the host marks
// a touch dirty beside Dirty, where the Dashboard settles the window late.
var anyOrder = []string{"Touched"}

// TestTheTwoWantAppliersReadTheSameAsksInTheSameOrder holds the test host's
// applier to the Dashboard's: every field of Want and SettingsWant but Then
// and Settings, which carry the step and the rest, is read by the Dashboard's
// applyMapAsks, and by the host's unless hostIgnores lists it; the asks both
// read come in the same order, and hostIgnores lists nothing the host reads.
// It reads names, not effects: an applier that reads an ask and does
// something else with it passes (0.19.6 D-155). Seen failing on a planted
// host that drops an ask, one that reorders two, one that reads a listed
// ask, and a read off another value.
func TestTheTwoWantAppliersReadTheSameAsksInTheSameOrder(t *testing.T) {
	fields := wantFields(t, "mapview/map_model.go")
	prod := applierReads(t, readSource(t, "observer_map.go"), fields)
	host := applierReads(t, readSource(t, "mapview/map_host_test.go"), fields)
	for _, f := range parityFaults(prod, host, fields) { // bounded by the faults (P10-02)
		t.Error(f)
	}
	dropped := slices.DeleteFunc(slices.Clone(host), func(s string) bool { return s == "ScrollSet" })
	if len(parityFaults(prod, dropped, fields)) == 0 {
		t.Error("COULD NOT RUN: a host that drops ScrollSet passed")
	}
	swapped := slices.Clone(host)
	i, j := slices.Index(swapped, "Close"), slices.Index(swapped, "Nav")
	if i < 0 || j < 0 {
		t.Fatalf("COULD NOT RUN: the host reads %v, without Close or Nav", host)
	}
	swapped[i], swapped[j] = swapped[j], swapped[i]
	if len(parityFaults(prod, swapped, fields)) == 0 {
		t.Error("COULD NOT RUN: a host that swaps Close and Nav passed")
	}
	listed := slices.DeleteFunc(slices.Clone(prod), func(s string) bool { return s != "LayerAt" && !slices.Contains(host, s) })
	if len(parityFaults(prod, listed, fields)) == 0 {
		t.Error("COULD NOT RUN: a host that reads an ask hostIgnores lists passed")
	}
	elsewhere := []byte("package p\nfunc (h host) applyMapAsks(w Want, cmd int) {\n\ts := w.Settings\n\t_, _, _, _, _ = w.Close, w.Open, s.Dirty, w.Nav, w.ModalNav\n\t_ = h.ScrollSet\n}\n")
	if slices.Contains(applierReads(t, elsewhere, fields), "ScrollSet") {
		t.Error("COULD NOT RUN: a ScrollSet read off another value counted as the ask's")
	}
}

// parityFaults is what the host's reads, against the Dashboard's, leave out
// or put in another order.
func parityFaults(prod, host, fields []string) []string {
	var out []string
	for _, f := range fields { // bounded by the fields (P10-02)
		switch {
		case !slices.Contains(prod, f):
			out = append(out, "the Dashboard's applyMapAsks never reads Want's "+f)
		case !slices.Contains(host, f) && !slices.Contains(hostIgnores, f):
			out = append(out, "the test host's applyMapAsks never reads Want's "+f+": apply it there, or list it in hostIgnores with why")
		case slices.Contains(host, f) && slices.Contains(hostIgnores, f):
			out = append(out, "hostIgnores lists "+f+", which the test host's applyMapAsks reads: take it off the list")
		}
	}
	ordered := func(reads []string) []string {
		return slices.DeleteFunc(slices.Clone(reads), func(s string) bool {
			return slices.Contains(anyOrder, s) || !slices.Contains(prod, s) || !slices.Contains(host, s)
		})
	}
	if p, h := ordered(prod), ordered(host); !slices.Equal(p, h) {
		out = append(out, "the two applyMapAsks read their shared asks in different orders: the Dashboard "+strings.Join(p, " ")+"; the host "+strings.Join(h, " "))
	}
	return out
}

// wantFields is Want's and SettingsWant's field names, less Then and
// Settings, which carry the step and the rest.
func wantFields(t *testing.T, file string) []string {
	t.Helper()
	f := parseSource(t, file, readSource(t, file))
	var out []string
	ast.Inspect(f, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok || ts.Name.Name != "Want" && ts.Name.Name != "SettingsWant" {
			return true
		}
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			t.Fatalf("COULD NOT RUN: %s's %s is no longer a struct", file, ts.Name.Name)
		}
		for _, fl := range st.Fields.List { // bounded by the struct (P10-02)
			for _, name := range fl.Names { // bounded by the field list (P10-02)
				if name.Name != "Then" && name.Name != "Settings" {
					out = append(out, name.Name)
				}
			}
		}
		return false
	})
	if len(out) < 15 {
		t.Fatalf("COULD NOT RUN: %s's Want and SettingsWant hold %d fields; they hold eighteen", file, len(out))
	}
	return out
}

// applierReads is the Want fields a file's applyMapAsks reads, each once, in
// the order it first reads them. A read counts only through the applier's
// Want parameter or the local it binds to that Want's Settings, so a field of
// the same name on anything else is not a read of the ask.
func applierReads(t *testing.T, src []byte, fields []string) []string {
	t.Helper()
	f := parseSource(t, "applier.go", src)
	var out []string
	for _, d := range f.Decls { // bounded by the file (P10-02)
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Name.Name != "applyMapAsks" {
			continue
		}
		bases := wantNames(fd)
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok || !slices.Contains(fields, sel.Sel.Name) || slices.Contains(out, sel.Sel.Name) {
				return true
			}
			if base, ok := sel.X.(*ast.Ident); ok && slices.Contains(bases, base.Name) {
				out = append(out, sel.Sel.Name)
			}
			return true
		})
	}
	if len(out) < 5 {
		t.Fatalf("COULD NOT RUN: an applyMapAsks read %d of Want's fields: %v", len(out), out)
	}
	return out
}

// wantNames is the names an applier reads its Want through: its first
// parameter, and each local assigned that parameter's Settings.
func wantNames(fd *ast.FuncDecl) []string {
	params := fd.Type.Params.List
	if len(params) == 0 || len(params[0].Names) == 0 {
		return nil
	}
	w := params[0].Names[0].Name
	names := []string{w}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
			return true
		}
		sel, ok := as.Rhs[0].(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Settings" {
			return true
		}
		x, isW := sel.X.(*ast.Ident)
		id, isLocal := as.Lhs[0].(*ast.Ident)
		if isW && isLocal && x.Name == w {
			names = append(names, id.Name)
		}
		return true
	})
	return names
}

// readSource is a file of the package's directory.
func readSource(t *testing.T, name string) []byte {
	t.Helper()
	src, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return src
}

// parseSource is a file's syntax.
func parseSource(t *testing.T, name string, src []byte) *ast.File {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), name, src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	return f
}
