// Command cistate is the exit gate that reads hosted CI (0.19.6 D-118, 0.15.0
// F-63): it fails unless the newest ci.yml run on the checked-out commit has
// completed with every job green, and names the run and each leg. `make
// quality` runs it at phase exit and a batch's close reads it, because every
// other exit gate runs on this machine, and a platform it is not can be red
// unread, as this branch was from B0 to B9 (0.19.6 D-116).
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/branden-thompson/watchpost/tools/internal/hostedci"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--self-test" {
		os.Exit(selfTest())
	}
	os.Exit(run())
}

// selfTest is the gate's control, offline: this tree's go.mod names its
// repository, a run with a red leg and a run in progress are refused, and a
// run with every leg green passes. 0 when the judge can still fail.
func selfTest() int {
	gomod, err := os.ReadFile("go.mod")
	if err == nil {
		_, err = hostedci.Repo(gomod)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "cistate self-test: FAIL this tree's repository:", err)
		return 1
	}
	green := hostedci.Run{ID: 1, Status: "completed", Conclusion: "success", HeadSha: "0", Jobs: []hostedci.Job{{Name: "verify", Conclusion: "success"}}}
	red, busy := green, green
	red.Jobs = []hostedci.Job{{Name: "verify", Conclusion: "success"}, {Name: "verify (windows-latest)", Conclusion: "failure"}}
	busy.Status = "in_progress"
	if hostedci.Green(green) != nil || hostedci.Green(red) == nil || hostedci.Green(busy) == nil {
		fmt.Fprintln(os.Stderr, "cistate self-test: FAIL the judge passes a red leg or a run in progress, or refuses a green one")
		return 1
	}
	fmt.Println("cistate self-test: OK a red leg and a run in progress refused, every leg green passed")
	return 0
}

// run judges HEAD's run: 0 green, 1 not.
func run() int {
	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		fmt.Fprintln(os.Stderr, "cistate: run it from the repository's root:", err)
		return 1
	}
	repo, err := hostedci.Repo(gomod)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cistate:", err)
		return 1
	}
	head, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "cistate: the checked-out commit could not be read:", err)
		return 1
	}
	r, err := hostedci.Latest(repo, strings.TrimSpace(string(head)))
	if err == nil {
		err = hostedci.Green(r)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "cistate: FAIL", err)
		return 1
	}
	legs := make([]string, 0, len(r.Jobs))
	for _, j := range r.Jobs {
		legs = append(legs, j.Name+" "+j.Conclusion)
	}
	fmt.Printf("cistate: OK run %d on %.8s, %s\n", r.ID, r.HeadSha, strings.Join(legs, "; "))
	return 0
}
