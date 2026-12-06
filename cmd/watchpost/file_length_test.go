//go:build !windows

// A check of the repository, not of the binary: the four Unix legs run it,
// and Windows runs the product's tests (0.19.6 D-119).

package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// longFileLines is P2-11's line (0.19.6 project brief): a Go file past it may
// not grow, and no file may newly pass it (0.19.6 D-130).
const longFileLines = 1000

// TestNoGoFileGrowsPastItsLength holds every tracked Go file of watchpost's
// own to its length: a file testdata/long-files.tsv lists at exactly its row,
// so a file that shrinks lowers its row in the same commit and cannot grow
// back into it, any other at most longFileLines; a row whose file is gone or
// back under the line is stale. third_party is upstream's, synced and not
// split, and is left out as the repository's other checks leave it (0.19.6
// A-124). Seen failing on planted files past the line, over and under their
// rows, and on stale rows; a file at its row and one at the line pass.
func TestNoGoFileGrowsPastItsLength(t *testing.T) {
	caps := readLongFiles(t, filepath.Join("testdata", "long-files.tsv"))
	for _, f := range lengthFaults(goFileLengths(t, filepath.Join("..", "..")), caps) { // bounded by the faults (P10-02)
		t.Error(f)
	}
	planted := []struct {
		name          string
		lengths, caps map[string]int
		faults        int
	}{
		{"an unlisted file past the line", map[string]int{"a.go": longFileLines + 1}, map[string]int{}, 1},
		{"an unlisted file at the line", map[string]int{"a.go": longFileLines}, map[string]int{}, 0},
		{"a listed file at its row", map[string]int{"b.go": 1200}, map[string]int{"b.go": 1200}, 0},
		{"a listed file over its row", map[string]int{"b.go": 1201}, map[string]int{"b.go": 1200}, 1},
		{"a listed file under its row", map[string]int{"b.go": 1199}, map[string]int{"b.go": 1200}, 1},
		{"a row whose file is gone", map[string]int{}, map[string]int{"c.go": 1200}, 1},
		{"a row whose file is back under the line", map[string]int{"c.go": longFileLines}, map[string]int{"c.go": 1200}, 1},
	}
	for _, p := range planted { // bounded by the plants (P10-02)
		if got := len(lengthFaults(p.lengths, p.caps)); got != p.faults {
			t.Errorf("COULD NOT RUN: %s: %d fault(s), want %d", p.name, got, p.faults)
		}
	}
}

// lengthFaults is each file off its length, and each row with no file over
// the line to hold.
func lengthFaults(lengths, caps map[string]int) []string {
	var out []string
	for _, path := range slices.Sorted(maps.Keys(lengths)) { // bounded by the files (P10-02)
		n := lengths[path]
		limit, listed := caps[path]
		switch {
		case listed && n > limit:
			out = append(out, fmt.Sprintf("%s is %d lines, over its %d in testdata/long-files.tsv: a file past %d lines may not grow (0.19.6 D-130)", path, n, limit, longFileLines))
		case listed && n < limit && n > longFileLines:
			out = append(out, fmt.Sprintf("%s is %d lines, under its %d in testdata/long-files.tsv: lower its row to %d, so the file cannot grow back (0.19.6 A-124)", path, n, limit, n))
		case !listed && n > longFileLines:
			out = append(out, fmt.Sprintf("%s is %d lines, past %d: split it; no file newly passes the line (0.19.6 D-130)", path, n, longFileLines))
		}
	}
	for _, path := range slices.Sorted(maps.Keys(caps)) { // bounded by the rows (P10-02)
		if n, ok := lengths[path]; !ok || n <= longFileLines {
			out = append(out, fmt.Sprintf("testdata/long-files.tsv holds %s, which is gone or back under %d lines: remove its row", path, longFileLines))
		}
	}
	return out
}

// readLongFiles is the rows of the baseline: a path and the lines it holds,
// past longFileLines.
func readLongFiles(t *testing.T, path string) map[string]int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	caps := map[string]int{}
	for i, line := range strings.Split(string(b), "\n") { // bounded by the file (P10-02)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 2 {
			t.Fatalf("%s:%d: want a path, a tab and a length, got %q", path, i+1, line)
		}
		n, err := strconv.Atoi(f[1])
		if err != nil || n <= longFileLines {
			t.Fatalf("%s:%d: want a length past %d, got %q", path, i+1, longFileLines, f[1])
		}
		caps[f[0]] = n
	}
	return caps
}

// goFileLengths is the line count of every Go file of watchpost's own the
// index holds, third_party left out.
func goFileLengths(t *testing.T, root string) map[string]int {
	t.Helper()
	lengths := map[string]int{}
	for _, p := range trackedFiles(t, root, 300, "*.go", ":!third_party") { // bounded by the index (P10-02)
		b, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			t.Fatal(err)
		}
		lengths[p] = bytes.Count(b, []byte("\n"))
	}
	return lengths
}
