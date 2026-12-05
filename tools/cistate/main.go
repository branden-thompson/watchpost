// Command cistate is the exit gate that reads hosted CI (0.19.6 D-118, 0.15.0
// F-63): it fails unless the newest ci.yml run on the checked-out commit has
// completed with every job green, holds every leg ci.yml's matrix makes and
// ran the full tier's step on its leg (red team CQ-18), and names the run and
// each leg. `make quality` runs it at phase exit and a batch's close reads it,
// because every other exit gate runs on this machine, and a platform it is
// not can be red unread, as this branch was from B0 to B9 (0.19.6 D-116).
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/branden-thompson/watchpost/tools/internal/hostedci"
)

func main() {
	run := run
	if len(os.Args) > 1 && os.Args[1] == "--self-test" {
		run = selfTest
	}
	ok, err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "cistate: FAIL", err)
		os.Exit(1)
	}
	fmt.Println(ok)
}

// selfTest is the gate's control, offline: this tree's go.mod names its
// repository, a run with a red leg, a run in progress and a run without the
// legs and full tier this tree's ci.yml makes are refused, and a run with
// every leg green passes Green. It says nothing wrong when the judge can
// still fail.
func selfTest() (string, error) {
	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		return "", fmt.Errorf("self-test: this tree's go.mod: %w", err)
	}
	if _, err := hostedci.Repo(gomod); err != nil {
		return "", fmt.Errorf("self-test: this tree's repository: %w", err)
	}
	green := hostedci.Run{ID: 1, Status: "completed", Conclusion: "success", HeadSha: "0", Jobs: []hostedci.Job{{Name: "verify", Conclusion: "success"}}}
	red, busy := green, green
	red.Jobs = []hostedci.Job{{Name: "verify", Conclusion: "success"}, {Name: "verify (windows-latest)", Conclusion: "failure"}}
	busy.Status = "in_progress"
	g, r, b := hostedci.Green(green), hostedci.Green(red), hostedci.Green(busy)
	wf, err := os.ReadFile(".github/workflows/" + hostedci.Workflow)
	if err != nil {
		return "", fmt.Errorf("self-test: this tree's CI workflow: %w", err)
	}
	want, err := hostedci.Expected(wf)
	if err != nil {
		return "", fmt.Errorf("self-test: this tree's CI workflow: %w", err)
	}
	if hostedci.Complete(green, want) == nil {
		return "", errors.New("self-test: a run holding one leg of the matrix, and no full tier, passed")
	}
	if g != nil {
		return "", fmt.Errorf("self-test: a run with every leg green was refused: %w", g)
	}
	if r == nil {
		return "", errors.New("self-test: a run with a red leg passed")
	}
	if b == nil {
		return "", errors.New("self-test: a run in progress passed")
	}
	return "cistate self-test: OK a red leg, a run in progress and a run missing legs refused, every leg green passed", nil
}

// run judges HEAD's run, and names it and each leg when it is green.
func run() (string, error) {
	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		return "", fmt.Errorf("run it from the repository's root: %w", err)
	}
	repo, err := hostedci.Repo(gomod)
	if err != nil {
		return "", err
	}
	head, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("the checked-out commit could not be read: %w", err)
	}
	r, err := hostedci.Latest(repo, strings.TrimSpace(string(head)))
	if err != nil {
		return "", err
	}
	if err := hostedci.Green(r); err != nil {
		return "", err
	}
	wf, err := os.ReadFile(".github/workflows/" + hostedci.Workflow)
	if err != nil {
		return "", fmt.Errorf("the CI workflow, whose legs a run must hold: %w", err)
	}
	want, err := hostedci.Expected(wf)
	if err != nil {
		return "", err
	}
	if err := hostedci.Complete(r, want); err != nil {
		return "", err
	}
	legs := make([]string, 0, len(r.Jobs))
	for _, j := range r.Jobs {
		legs = append(legs, j.Name+" "+j.Conclusion)
	}
	return fmt.Sprintf("cistate: OK run %d on %.8s, %s", r.ID, r.HeadSha, strings.Join(legs, "; ")), nil
}
