// Package hostedci reads the repository's hosted CI runs through the GitHub
// CLI, for the exit gate that a commit's run is green and the pre-push hook
// that refuses a push while a run is in progress (0.19.6 D-118, 0.15.0 F-63).
// It reads; it never starts, re-runs or cancels a run.
package hostedci

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// Workflow is the CI workflow whose runs an exit reads.
const Workflow = "ci.yml"

// Run is one hosted run, as gh names its fields.
type Run struct {
	ID         int64  `json:"databaseId"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	HeadSha    string `json:"headSha"`
	Branch     string `json:"headBranch"`
	Jobs       []Job  `json:"jobs"`
}

// Job is one job of a run; a matrix leg is a job of its own.
type Job struct {
	Name       string `json:"name"`
	Conclusion string `json:"conclusion"`
	Steps      []Step `json:"steps"`
}

// Step is one step of a job, which a job's own conclusion does not show: a
// step skipped by its own condition leaves its job "success".
type Step struct {
	Name       string `json:"name"`
	Conclusion string `json:"conclusion"`
}

// Want is what a green run holds beyond every job's success (red team CQ-18):
// each leg the workflow's matrix names, and the full tier's step run on its
// leg (0.19.6 D-38, D-116).
type Want struct {
	Legs     []string // the job names the matrix makes, each present and green
	Full     string   // the leg the full tier runs on
	FullStep string   // the step that runs it there, green
}

// Expected is the Want a CI workflow's text makes: "verify (<os>)" for each os
// of its matrix, and the mutant-check step on the one leg its condition names.
// A workflow it cannot read so is an error, never an empty Want.
func Expected(workflow []byte) (Want, error) {
	text := string(workflow)
	m := matrixOS.FindStringSubmatch(text)
	if m == nil {
		return Want{}, errors.New("the CI workflow names no matrix os list: the legs a run must hold cannot be read")
	}
	var w Want
	for _, os := range strings.Split(m[1], ",") { // bounded by the matrix (P10-02)
		if os = strings.TrimSpace(os); os != "" {
			w.Legs = append(w.Legs, "verify ("+os+")")
		}
	}
	at := strings.Index(text, "- name: "+fullStep)
	if at < 0 {
		return Want{}, fmt.Errorf("the CI workflow has no %s step: the full tier cannot be read", fullStep)
	}
	leg := fullLeg.FindStringSubmatch(text[at:])
	if leg == nil {
		return Want{}, fmt.Errorf("the CI workflow's %s step names no leg", fullStep)
	}
	w.Full, w.FullStep = "verify ("+leg[1]+")", fullStep
	return w, nil
}

// fullStep is the CI step that runs the whole mutant corpus (0.19.6 D-38).
const fullStep = "mutant-check"

var (
	matrixOS = regexp.MustCompile(`(?m)^\s*os: \[([^\]]+)\]`)
	fullLeg  = regexp.MustCompile(`matrix\.os == '([^']+)'`)
)

// Complete says what a run lacks of a Want, or nothing: a leg it should hold
// and does not, by name, and the full tier's step when it did not succeed on
// its leg, skipped included.
func Complete(r Run, w Want) error {
	jobs := map[string]Job{}
	for _, j := range r.Jobs { // bounded by the jobs (P10-02)
		jobs[j.Name] = j
	}
	var lack []string
	for _, l := range w.Legs { // bounded by the matrix (P10-02)
		if j, ok := jobs[l]; !ok || j.Conclusion != "success" {
			lack = append(lack, l+" did not run green")
		}
	}
	step := "absent"
	for _, s := range jobs[w.Full].Steps { // bounded by the leg's steps (P10-02)
		if s.Name == w.FullStep {
			step = s.Conclusion
		}
	}
	if step != "success" {
		lack = append(lack, fmt.Sprintf("the full tier's %s step on %s is %s", w.FullStep, w.Full, step))
	}
	if len(lack) > 0 {
		return fmt.Errorf("run %d on %s is not the full gate on every platform: %s", r.ID, short(r.HeadSha), strings.Join(lack, "; "))
	}
	return nil
}

// gh runs the GitHub CLI and returns what it printed.
var gh = func(args ...string) ([]byte, error) {
	out, err := exec.Command("gh", args...).Output()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return nil, fmt.Errorf("gh %s: %s", args[0], strings.TrimSpace(string(ee.Stderr)))
	}
	return out, err
}

// Repo is the GitHub owner/name a go.mod's module path names. The clone's
// remote may name its host by an SSH alias gh cannot resolve; the module path
// is the repository's one public name.
func Repo(gomod []byte) (string, error) {
	for _, line := range strings.Split(string(gomod), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && f[0] == "module" {
			p := strings.Split(f[1], "/")
			if len(p) < 3 || p[0] != "github.com" {
				return "", fmt.Errorf("the module %s is not on github.com", f[1])
			}
			if p[1] == "" || p[2] == "" {
				return "", fmt.Errorf("the module %s names no owner or no repository", f[1])
			}
			return p[1] + "/" + p[2], nil
		}
	}
	return "", errors.New("go.mod names no module")
}

// newest is how many runs the lists read: the newest, whatever their
// branch or commit, which an exit or a push is looking for.
const newest = "100"

// runs reads gh's newest runs. It never asks gh to filter by branch or commit:
// the API's branch and commit filters miss a new run for twenty minutes and
// more, where its plain list has it at once (run 46929684740, 0.19.6 A-95), and
// a push let through on a missed run is the one this reading exists to stop.
func runs(repo string, args ...string) ([]Run, error) {
	out, err := gh(append([]string{"run", "list", "-R", repo, "--limit", newest, "--json", "databaseId,status,conclusion,headSha,headBranch"}, args...)...)
	if err != nil {
		return nil, err
	}
	var rs []Run
	if err := json.Unmarshal(out, &rs); err != nil {
		return nil, fmt.Errorf("gh run list printed what is not a run list: %w", err)
	}
	return rs, nil
}

// Latest is the newest run of Workflow on a commit, with its jobs.
func Latest(repo, sha string) (Run, error) {
	rs, err := runs(repo, "--workflow", Workflow)
	if err != nil {
		return Run{}, err
	}
	at := -1
	for k, r := range rs {
		if r.HeadSha == sha {
			at = k
			break
		}
	}
	if at < 0 {
		return Run{}, fmt.Errorf("no %s run on %s among the newest %s: push it, and read the run when it completes", Workflow, short(sha), newest)
	}
	r := rs[at]
	out, err := gh("run", "view", fmt.Sprint(r.ID), "-R", repo, "--json", "jobs")
	if err != nil {
		return Run{}, err
	}
	var v struct{ Jobs []Job }
	if err := json.Unmarshal(out, &v); err != nil {
		return Run{}, fmt.Errorf("gh run view printed no jobs: %w", err)
	}
	r.Jobs = v.Jobs
	return r, nil
}

// Busy are the runs on a branch that have not completed, of any workflow.
func Busy(repo, branch string) ([]Run, error) {
	rs, err := runs(repo)
	if err != nil {
		return nil, err
	}
	var busy []Run
	for _, r := range rs {
		if r.Branch == branch && r.Status != "completed" {
			busy = append(busy, r)
		}
	}
	return busy, nil
}

// Green says why a run is not green, or nothing: it has completed, it has at
// least one job, and every job succeeded, a job skipped by its own condition
// aside. Each leg is named in what it says.
func Green(r Run) error {
	if r.Status != "completed" {
		return fmt.Errorf("run %d on %s is %s: read it when it completes", r.ID, short(r.HeadSha), r.Status)
	}
	if len(r.Jobs) == 0 {
		return fmt.Errorf("run %d on %s has no jobs", r.ID, short(r.HeadSha))
	}
	var red []string
	passed := 0
	for _, j := range r.Jobs {
		switch j.Conclusion {
		case "success":
			passed++
		case "skipped":
		default:
			red = append(red, j.Name+": "+j.Conclusion)
		}
	}
	if len(red) > 0 {
		return fmt.Errorf("run %d on %s concluded %s: %s", r.ID, short(r.HeadSha), r.Conclusion, strings.Join(red, "; "))
	}
	if passed == 0 {
		return fmt.Errorf("run %d on %s skipped every job", r.ID, short(r.HeadSha))
	}
	return nil
}

// short is a commit's first eight characters, as the record cites one.
func short(sha string) string {
	if len(sha) > 8 {
		return sha[:8]
	}
	return sha
}
