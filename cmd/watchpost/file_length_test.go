//go:build !windows

// A check of the repository, not of the binary: the four Unix legs run it,
// and Windows runs the product's tests (0.19.6 D-119).

package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// longFileLines is P2-11's line (0.19.6 project brief): a Go file past it may
// not grow, and no file may newly pass it (0.19.6 D-130).
const longFileLines = 1000

// TestNoGoFileGrowsPastItsLength holds every tracked Go file to its length:
// a file testdata/long-files.tsv lists at most its row, any other at most
// longFileLines; a row whose file is gone or back under the line is stale.
// Seen failing on a planted file past the line, one over its row, and a row
// whose file is gone.
func TestNoGoFileGrowsPastItsLength(t *testing.T) {
	caps := readLongFiles(t, filepath.Join("testdata", "long-files.tsv"))
	for _, f := range lengthFaults(goFileLengths(t, filepath.Join("..", "..")), caps) { // bounded by the faults (P10-02)
		t.Error(f)
	}
	planted := []struct {
		name          string
		lengths, caps map[string]int
	}{
		{"an unlisted file past the line", map[string]int{"a.go": longFileLines + 1}, map[string]int{}},
		{"a listed file over its row", map[string]int{"b.go": 1201}, map[string]int{"b.go": 1200}},
		{"a row whose file is gone", map[string]int{}, map[string]int{"c.go": 1200}},
	}
	for _, p := range planted { // bounded by the plants (P10-02)
		if len(lengthFaults(p.lengths, p.caps)) == 0 {
			t.Errorf("COULD NOT RUN: %s passed", p.name)
		}
	}
}

// lengthFaults is each file over its length, and each row with no file over
// the line to hold.
func lengthFaults(lengths, caps map[string]int) []string {
	var out []string
	for _, path := range slices.Sorted(maps.Keys(lengths)) { // bounded by the files (P10-02)
		n := lengths[path]
		limit, listed := caps[path]
		switch {
		case listed && n > limit:
			out = append(out, fmt.Sprintf("%s is %d lines, over its %d in testdata/long-files.tsv: a file past %d lines may not grow (0.19.6 D-130)", path, n, limit, longFileLines))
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

// readLongFiles is the rows of the baseline: a path and the most lines it
// may hold, past longFileLines.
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
		n, err := 0, error(nil)
		if len(f) == 2 {
			n, err = strconv.Atoi(f[1])
		}
		if len(f) != 2 || err != nil || n <= longFileLines {
			t.Fatalf("%s:%d: want a path, a tab and a length past %d, got %q", path, i+1, longFileLines, line)
		}
		caps[f[0]] = n
	}
	if len(caps) < 5 {
		t.Fatalf("COULD NOT RUN: %s holds %d rows", path, len(caps))
	}
	return caps
}

// goFileLengths is the line count of every Go file the index holds.
func goFileLengths(t *testing.T, root string) map[string]int {
	t.Helper()
	out, err := exec.Command("git", "-C", root, "ls-files", "-z", "--", "*.go").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v — this check measures nothing without it", err)
	}
	lengths := map[string]int{}
	for _, p := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") { // bounded by the index (P10-02)
		b, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			t.Fatal(err)
		}
		lengths[p] = bytes.Count(b, []byte("\n"))
	}
	if len(lengths) < 300 {
		t.Fatalf("COULD NOT RUN: the index holds %d Go files", len(lengths))
	}
	return lengths
}
