package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/branden-thompson/watchpost/tools/internal/hostedci"
)

// TestThePushedTreeIsTheTested is the BUILD red team's H-9: the hook reads
// the working tree, so a tree with changes to tracked files is refused - the
// tests would read what the push does not carry - and a push of commits other
// than the one checked out is let through with a note; a push of the
// checked-out commit, or of a deletion, runs the tests.
func TestThePushedTreeIsTheTested(t *testing.T) {
	head := "1111111111111111111111111111111111111111"
	if _, err := treeIsPushed(" M app/app.go", head, ""); err == nil || !strings.Contains(err.Error(), "commit or stash") {
		t.Errorf("a changed tree: %v; refused", err)
	}
	other := "refs/heads/x 2222222222222222222222222222222222222222 refs/heads/x 3333333333333333333333333333333333333333"
	if note, err := treeIsPushed("", head, other); err != nil || !strings.Contains(note, "not the checked-out commit") {
		t.Errorf("another commit pushed: note %q, %v", note, err)
	}
	for _, line := range []string{"refs/heads/main " + head + " refs/heads/main " + zeroSHA, "(delete) " + zeroSHA + " refs/heads/old 4444444444444444444444444444444444444444", ""} {
		if note, err := treeIsPushed("", head, line); err != nil || note != "" {
			t.Errorf("%q: note %q, %v; the tests run", line, note, err)
		}
	}
}

// TestHooksAreNeverSilenced is the BUILD red team's I-8: make hooks refuses
// where another core.hooksPath, or hooks in git's own folder, would stop
// running, and says how to keep both; with nothing in place, or watchpost's
// own path already set, it installs.
func TestHooksAreNeverSilenced(t *testing.T) {
	ours := "/clone/.git/watchpost-hooks"
	if err := mayInstall("/elsewhere", ours, nil); err == nil || !strings.Contains(err.Error(), "go run ./tools/prepush") {
		t.Errorf("another core.hooksPath: %v; refused with the way to keep both", err)
	}
	if err := mayInstall("", ours, []string{"pre-commit"}); err == nil || !strings.Contains(err.Error(), "pre-commit") {
		t.Errorf("a hook in git's own folder: %v; refused, naming it", err)
	}
	for _, cur := range []string{"", ours, ".git/watchpost-hooks"} {
		if err := mayInstall(cur, ours, nil); err != nil {
			t.Errorf("core.hooksPath %q: %v; installed", cur, err)
		}
	}
}

// TestAPushWaitsForTheRunInProgress is 0.19.6 D-118, the plan's item 9: a push
// to a branch with a hosted run in progress is refused, naming the run; a
// branch with none, or a deletion, passes; where GitHub cannot be asked the
// push passes with a note saying so.
func TestAPushWaitsForTheRunInProgress(t *testing.T) {
	line := "refs/heads/f 1111111111111111111111111111111111111111 refs/heads/f 2222222222222222222222222222222222222222"
	var asked []string
	running := func(b string) ([]hostedci.Run, error) {
		asked = append(asked, b)
		return []hostedci.Run{{ID: 46901418281, Status: "in_progress"}}, nil
	}
	if note, err := noneBusy(line, running); err == nil || !strings.Contains(err.Error(), "run 46901418281 on f is in_progress") || note != "" {
		t.Errorf("a run in progress: note %q, %v; refused", note, err)
	}
	if len(asked) != 1 || asked[0] != "f" {
		t.Errorf("asked about %q; f", asked)
	}
	idle := func(string) ([]hostedci.Run, error) { return nil, nil }
	if note, err := noneBusy(line, idle); err != nil || note != "" {
		t.Errorf("no run in progress: note %q, %v; passed", note, err)
	}
	asked = nil
	if note, err := noneBusy("(delete) "+zeroSHA+" refs/heads/old 3333333333333333333333333333333333333333", running); err != nil || note != "" || len(asked) != 0 {
		t.Errorf("a deletion: note %q, %v, asked %q; passed unasked", note, err, asked)
	}
	offline := func(string) ([]hostedci.Run, error) { return nil, errors.New("gh run: dial tcp: no route") }
	if note, err := noneBusy(line, offline); err != nil || !strings.Contains(note, "could not be asked") || !strings.Contains(note, "no route") {
		t.Errorf("GitHub unreachable: note %q, %v; passed with a note", note, err)
	}
}
