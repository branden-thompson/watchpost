package main

// moves.go — how a count keyed to e57afeaf's tree is read against the split
// trees: renames.tsv's renamed functions, moves.tsv's moved packages, and the
// names a move re-qualifies. Moved from main.go whole, so no file newly passes
// 1,000 lines (0.19.6 D-130).

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"github.com/branden-thompson/watchpost/platform/invariant"
)

// readMap reads "old<TAB>new" lines; "" is no file and no renames.
func readMap(path string) ([]rename, error) {
	if path == "" {
		return nil, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []rename
	for _, line := range strings.Split(string(raw), "\n") { // bounded by the file (P10-02)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) < 2 || len(f) > 3 || f[0] == "" {
			return nil, fmt.Errorf("%s: %q is not old<TAB>new, or old<TAB>new<TAB>package", path, line)
		}
		r := rename{old: f[0], new: f[1]}
		if len(f) == 3 {
			r.pkg = f[2]
		}
		out = append(out, r)
	}
	return out, nil
}

// rename is one line of the map: old's whole name made new, in every key, or
// in the keys of pkg alone when it is named.
type rename struct{ old, new, pkg string }

// renamed is c with every rename applied to each key's fields; keys that
// become one are summed.
func renamed(c counts, renames []rename) counts {
	if len(renames) == 0 {
		return c
	}
	out := counts{}
	for k, n := range c { // bounded by the keys (P10-02)
		fields := strings.Split(k, "\t")
		for i := range fields { // the key's three fields (P10-02)
			for _, r := range renames { // bounded by the map (P10-02)
				if r.pkg == "" || r.pkg == fields[0] {
					fields[i] = replaceWhole(fields[i], r.old, r.new)
				}
			}
		}
		out[strings.Join(fields, "\t")] += n
	}
	return out
}

// replaceWhole is s with every occurrence of old that no identifier
// character touches on either side replaced by new: `tick` in `tick` and in
// `tick.func1`, not in `tickerRow` or `armtick`.
func replaceWhole(s, old, new string) string {
	var b strings.Builder
	for i := 0; i < len(s); { // advances by at least one byte a pass (P10-02)
		j := strings.Index(s[i:], old)
		if j < 0 {
			b.WriteString(s[i:])
			break
		}
		at, end := i+j, i+j+len(old)
		b.WriteString(s[i:at])
		if (at == 0 || !identByte(s[at-1])) && (end == len(s) || !identByte(s[end])) {
			b.WriteString(new)
		} else {
			b.WriteString(old)
		}
		i = end
	}
	return b.String()
}

// identByte reports whether c can be part of a Go identifier written in ASCII,
// which every name the compiler reports in these keys is.
func identByte(c byte) bool {
	return c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

// total is a multiset's size.
func total(c counts) int {
	n := 0
	for _, v := range c { // bounded by the keys (P10-02)
		n += v
	}
	return n
}

// ---- the move map -------------------------------------------------------------

// move is one line of the move map: declarations that left the package from
// for the package to, both module-relative paths. Which ones is read from
// to's source, never listed by hand, so the map cannot fall out of step with
// the code it describes.
type move struct {
	from, to string
	fromPkg  string          // from's package name, the qualifier a third package wrote
	pkg      string          // to's package name, the qualifier its callers write
	names    map[string]bool // every top-level name to's non-test files declare
}

// readMoves reads "from<TAB>to" lines and each destination's names; "" is no
// file and no moves.
func readMoves(dir, path string) ([]move, error) {
	if path == "" {
		return nil, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []move
	for _, line := range strings.Split(string(raw), "\n") { // bounded by the file (P10-02)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 2 || f[0] == "" || f[1] == "" || f[0] == f[1] {
			return nil, fmt.Errorf("%s: %q is not from<TAB>to, two packages", path, line)
		}
		pkg, names, err := declaredNames(filepath.Join(dir, f[1]))
		if err != nil {
			return nil, fmt.Errorf("%s: %q: %w", path, line, err)
		}
		fromPkg, err := packageName(filepath.Join(dir, f[0]))
		if err != nil {
			return nil, fmt.Errorf("%s: %q: %w", path, line, err)
		}
		out = append(out, move{from: f[0], to: f[1], fromPkg: fromPkg, pkg: pkg, names: names})
	}
	return out, nil
}

// declaredNames is a package's name and every top-level name its non-test
// files declare: its functions, types, constants and variables. A method goes
// with its type, and a closure with its function, by the name a key's function
// begins with. The package's name is its files', which must agree: it is the
// qualifier the compiler writes, and a directory's last element is that name
// only by convention.
func declaredNames(pkgDir string) (string, map[string]bool, error) {
	entries, err := os.ReadDir(pkgDir)
	if err != nil {
		return "", nil, err
	}
	pkg, names := "", map[string]bool{}
	for _, e := range entries { // bounded by the directory (P10-02)
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(pkgDir, e.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			return "", nil, err
		}
		if err := invariant.Check(pkg == "" || f.Name.Name == pkg, pkgDir+"'s files name two packages: "+pkg+" and "+f.Name.Name); err != nil {
			return "", nil, err
		}
		pkg = f.Name.Name
		for _, d := range f.Decls { // bounded by the file (P10-02)
			addDeclared(names, d)
		}
	}
	if err := invariant.Check(len(names) > 0, pkgDir+" declares nothing: a move's destination holds the code that moved"); err != nil {
		return "", nil, err
	}
	return pkg, names, nil
}

// packageName is the package a directory's Go files declare, read from the
// first one's clause: the qualifier a third package's keys wrote for it before
// the move. A directory with no Go file has no package to name.
func packageName(pkgDir string) (string, error) {
	entries, err := os.ReadDir(pkgDir)
	if err != nil {
		return "", err
	}
	for _, e := range entries { // bounded by the directory (P10-02)
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(pkgDir, e.Name()), nil, parser.PackageClauseOnly)
		if err != nil {
			return "", err
		}
		return f.Name.Name, nil
	}
	return "", fmt.Errorf("%s holds no Go file: a move's source names the package it left", pkgDir)
}

// addDeclared adds one top-level declaration's names; a method adds none.
func addDeclared(names map[string]bool, d ast.Decl) {
	switch d := d.(type) {
	case *ast.FuncDecl:
		if d.Recv == nil {
			names[d.Name.Name] = true
		}
	case *ast.GenDecl:
		for _, sp := range d.Specs { // bounded by the declaration (P10-02)
			switch sp := sp.(type) {
			case *ast.TypeSpec:
				names[sp.Name.Name] = true
			case *ast.ValueSpec:
				for _, n := range sp.Names { // bounded by the spec (P10-02)
					names[n.Name] = true
				}
			}
		}
	}
}

// moved is c with every move applied, to a baseline's keys or to the tree's
// (0.19.6 A-52). In a baseline, a key of from's whose function is a moved
// name's becomes to's, as it reads once moved; any other key of from's names
// the moved declarations qualified, as from's code calls them; a key of a
// third package's names them through to, as that package's code now does. A
// key no function owns, the compiler's <autogenerated> wrappers, bodies
// inlined from another module's file and package-scope initializers, is
// counted across both packages, in the baseline and in the tree alike: a move
// takes some of them with it, and which ones no name says (0.19.6 A-60).
func moved(c counts, moves []move, baseline bool) counts {
	if len(moves) == 0 {
		return c
	}
	out := counts{}
	for k, n := range c { // bounded by the keys (P10-02)
		fields := strings.Split(k, "\t")
		for _, m := range moves { // bounded by the map (P10-02)
			fields = movedKey(fields, m, baseline)
		}
		out[strings.Join(fields, "\t")] += n
	}
	return out
}

// movedKey is one key's fields under one move.
func movedKey(fields []string, m move, baseline bool) []string {
	q := m.pkg
	if baseline {
		fields[1], fields[2] = repathed(fields[1], m), repathed(fields[2], m)
	}
	switch {
	case unowned(fields[1]) && fields[0] == m.to:
		fields[0] = m.from
		fields[1], fields[2] = qualified(fields[1], m.names, q), qualified(fields[2], m.names, q)
	case baseline && fields[0] == m.from && !unowned(fields[1]) && m.names[leadingName(fields[1])]:
		fields[0] = m.to
	case baseline && fields[0] == m.from:
		fields[1], fields[2] = qualified(fields[1], m.names, q), qualified(fields[2], m.names, q)
	case baseline && fields[0] != m.to:
		fields[1], fields[2] = requalified(fields[1], m, q), requalified(fields[2], m, q)
	}
	return fields
}

// unowned reports whether a key's function field names no function of the
// package: a compiler wrapper, another module's file a body came from, or a
// package-level variable's initializer (0.19.6 A-60).
func unowned(fn string) bool {
	return fn == "<autogenerated>" || fn == "package scope" || strings.Contains(fn, "/")
}

// leadingName is the name a key's function begins with: a function's, or a
// method's type, with or without its pointer.
func leadingName(fn string) string {
	fn = strings.TrimPrefix(fn, "(*")
	return fn[:nameEnd(fn, 0)]
}

// qualified is s with each moved name that stands alone, after no dot,
// qualified as the compiler writes a name from another package: q.Name,
// *q.Name, and q.(*Name) for a method on its pointer. A struct shape's field
// name, "{ Name Type" or "; Name Type", is not a type, however it is spelled;
// an embedded field, "{ Name;", is its type (0.19.6 A-85).
func qualified(s string, names map[string]bool, q string) string {
	var b strings.Builder
	for i := 0; i < len(s); { // advances by at least one byte a pass (P10-02)
		star := strings.HasPrefix(s[i:], "(*")
		at := i
		if star {
			at = i + 2
		}
		end := nameEnd(s, at)
		free := i == 0 || (!identByte(s[i-1]) && s[i-1] != '.')
		field := (strings.HasSuffix(s[:i], "{ ") || strings.HasSuffix(s[:i], "; ")) && strings.HasPrefix(s[end:], " ") && !strings.HasPrefix(s[end:], " }")
		if end > at && free && !field && names[s[at:end]] {
			b.WriteString(q + "." + s[i:end])
			i = end
			continue
		}
		if end > at && !star {
			b.WriteString(s[i:end]) // a name, not moved or not free, whole
			i = end
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// requalified is s with each moved name a third package wrote through from,
// from.Name or from.(*Name), written through to instead, as the compiler
// writes it once the name has moved; a name that did not move keeps from.
func requalified(s string, m move, q string) string {
	var b strings.Builder
	lead := m.fromPkg + "."
	for i := 0; i < len(s); { // advances by at least one byte a pass (P10-02)
		free := i == 0 || (!identByte(s[i-1]) && s[i-1] != '.')
		if free && strings.HasPrefix(s[i:], lead) {
			at := i + len(lead)
			if strings.HasPrefix(s[at:], "(*") {
				at += 2
			}
			if end := nameEnd(s, at); end > at && m.names[s[at:end]] {
				b.WriteString(q + "." + s[i+len(lead):end])
				i = end
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// repathed is s with each moved name written under from's import path, as a
// generic's shape writes a type argument, written under to's instead, as the
// compiler writes it once the name has moved (0.19.6 A-83).
func repathed(s string, m move) string {
	lead := module + m.from + "."
	var b strings.Builder
	for i := 0; i < len(s); { // advances by at least one byte a pass (P10-02)
		if strings.HasPrefix(s[i:], lead) {
			at := i + len(lead)
			if end := nameEnd(s, at); end > at && m.names[s[at:end]] {
				b.WriteString(module + m.to + "." + s[at:end])
				i = end
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// nameEnd is where the identifier starting at from ends: from itself when no
// identifier starts there.
func nameEnd(s string, from int) int {
	for i := from; i < len(s); i++ { // bounded by the string (P10-02)
		if !identByte(s[i]) {
			return i
		}
	}
	return len(s)
}
