package hostedci

import (
	"errors"
	"strings"
	"testing"
)

// TestTheRepositoryIsTheModulesPath: the owner and name come from go.mod's
// module path, whatever the clone's remote calls its host; a module elsewhere,
// one with no owner or no name, or none, is refused.
func TestTheRepositoryIsTheModulesPath(t *testing.T) {
	if r, err := Repo([]byte("// c\nmodule github.com/o/r\n\ngo 1.27\n")); err != nil || r != "o/r" {
		t.Errorf("a GitHub module: %q, %v; o/r", r, err)
	}
	if r, err := Repo([]byte("module github.com/o/r/v2\n")); err != nil || r != "o/r" {
		t.Errorf("a major version's path: %q, %v; o/r", r, err)
	}
	for _, m := range []string{"module example.invalid/o/r\n", "module github.com/o\n", "module github.com//r\n", "module github.com/o//v2\n", "go 1.27\n"} {
		if r, err := Repo([]byte(m)); err == nil {
			t.Errorf("%q: %q; refused", m, r)
		}
	}
}

// TestARunIsGreenWhenEveryLegIs: a completed run is green when every job
// succeeded, a job skipped by its own condition aside; a run in progress, a
// red or cancelled leg, no jobs, or every job skipped is not, and what it says
// names the run, the commit and each red leg.
func TestARunIsGreenWhenEveryLegIs(t *testing.T) {
	sha := "e6100852f6d090e8079771163aadd507f36ac20d"
	ok, skip := Job{Name: "verify (ubuntu-24.04)", Conclusion: "success"}, Job{Name: "release", Conclusion: "skipped"}
	if err := Green(Run{ID: 7, Status: "completed", Conclusion: "success", HeadSha: sha, Jobs: []Job{ok, skip}}); err != nil {
		t.Errorf("every leg green: %v", err)
	}
	for _, c := range []struct {
		r    Run
		want []string
	}{
		{Run{ID: 7, Status: "in_progress", HeadSha: sha, Jobs: []Job{ok}}, []string{"run 7", "e6100852", "in_progress"}},
		{Run{ID: 7, Status: "completed", Conclusion: "failure", HeadSha: sha, Jobs: []Job{ok, {Name: "verify (windows-latest)", Conclusion: "failure"}, {Name: "verify (macos-latest)", Conclusion: "cancelled"}}},
			[]string{"verify (windows-latest): failure", "verify (macos-latest): cancelled"}},
		{Run{ID: 7, Status: "completed", Conclusion: "success", HeadSha: sha}, []string{"no jobs"}},
		{Run{ID: 7, Status: "completed", Conclusion: "success", HeadSha: sha, Jobs: []Job{skip}}, []string{"skipped every job"}},
	} {
		err := Green(c.r)
		if err == nil {
			t.Errorf("%+v: green; not", c.r)
			continue
		}
		for _, w := range c.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%+v: %q does not name %q", c.r, err, w)
			}
		}
	}
}

// TestTheRunsAreReadFromGh: Latest asks for the workflow's newest run on the
// commit and then its jobs; Busy keeps a branch's runs that have not
// completed. Both read gh's newest runs unfiltered and pick by commit and
// branch themselves, since the API's filters miss a new run (0.19.6 A-95). No
// run, gh's refusal, or what is not JSON is an error.
func TestTheRunsAreReadFromGh(t *testing.T) {
	var asked []string
	answers := map[string]string{
		"run list":  `[{"databaseId":10,"status":"in_progress","headSha":"abf","headBranch":"other"},{"databaseId":9,"status":"completed","conclusion":"success","headSha":"abc","headBranch":"b"},{"databaseId":8,"status":"queued","headSha":"abd","headBranch":"b"},{"databaseId":7,"status":"completed","conclusion":"failure","headSha":"abc","headBranch":"b"}]`,
		"run view":  `{"jobs":[{"name":"verify (ubuntu-24.04)","conclusion":"success"}]}`,
		"run empty": `[]`,
	}
	key := "run list"
	defer func(g func(...string) ([]byte, error)) { gh = g }(gh)
	gh = func(args ...string) ([]byte, error) {
		asked = append(asked, strings.Join(args, " "))
		if args[1] == "view" {
			return []byte(answers["run view"]), nil
		}
		return []byte(answers[key]), nil
	}
	r, err := Latest("o/r", "abc")
	if err != nil || r.ID != 9 || len(r.Jobs) != 1 || r.Jobs[0].Name != "verify (ubuntu-24.04)" {
		t.Errorf("Latest: %+v, %v", r, err)
	}
	if !strings.Contains(asked[0], "-R o/r") || !strings.Contains(asked[0], "--limit 100") || !strings.Contains(asked[0], "--workflow ci.yml") || strings.Contains(asked[0], "--commit") || !strings.Contains(asked[1], "run view 9 -R o/r --json jobs") {
		t.Errorf("Latest asked %q", asked)
	}
	busy, err := Busy("o/r", "b")
	if err != nil || len(busy) != 1 || busy[0].ID != 8 {
		t.Errorf("Busy: %+v, %v; run 8 alone, not another branch's run 10", busy, err)
	}
	if strings.Contains(asked[2], "--branch") || !strings.Contains(asked[2], "--limit 100") {
		t.Errorf("Busy asked %q", asked[2])
	}
	if _, err := Latest("o/r", "abe"); err == nil || !strings.Contains(err.Error(), "no ci.yml run on abe among the newest 100") {
		t.Errorf("no run on the commit among the newest: %v; refused", err)
	}
	key = "run empty"
	if _, err := Latest("o/r", "abc"); err == nil || !strings.Contains(err.Error(), "no ci.yml run on abc") {
		t.Errorf("no run: %v", err)
	}
	answers[key] = "not json"
	if _, err := Busy("o/r", "b"); err == nil {
		t.Error("not JSON: read")
	}
	gh = func(...string) ([]byte, error) { return nil, errors.New("gh run: HTTP 401") }
	if _, err := Busy("o/r", "b"); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("gh refused: %v", err)
	}
}

// TestARunHoldsEveryLegAndTheFullTier (red team CQ-18): the legs and the full
// tier's step are read from the workflow's text, and a run that lost a leg, or
// skipped or failed the full tier's step, is refused by name, though every job
// it has is green. A workflow whose matrix or step cannot be read is an error.
func TestARunHoldsEveryLegAndTheFullTier(t *testing.T) {
	wf := []byte("    strategy:\n      matrix:\n        os: [ubuntu-24.04, windows-latest]\n    steps:\n      - name: mutant-check\n        if: >-\n          matrix.os == 'ubuntu-24.04' && (x)\n")
	w, err := Expected(wf)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(w.Legs, ",") != "verify (ubuntu-24.04),verify (windows-latest)" || w.Full != "verify (ubuntu-24.04)" || w.FullStep != "mutant-check" {
		t.Fatalf("read %+v from the workflow", w)
	}
	full := func(c string) Job {
		return Job{Name: "verify (ubuntu-24.04)", Conclusion: "success", Steps: []Step{{Name: "make race", Conclusion: "success"}, {Name: "mutant-check", Conclusion: c}}}
	}
	win := Job{Name: "verify (windows-latest)", Conclusion: "success"}
	if err := Complete(Run{ID: 9, Jobs: []Job{full("success"), win}}, w); err != nil {
		t.Errorf("every leg and the full tier green: %v", err)
	}
	for _, c := range []struct {
		name string
		jobs []Job
		want string
	}{
		{"a lost leg", []Job{full("success")}, "verify (windows-latest) did not run green"},
		{"the full tier skipped", []Job{full("skipped"), win}, "mutant-check step on verify (ubuntu-24.04) is skipped"},
		{"the full tier's leg lost", []Job{win}, "is absent"},
	} {
		err := Complete(Run{ID: 9, Jobs: c.jobs}, w)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v; want %q", c.name, err, c.want)
		}
	}
	for _, bad := range []string{"steps:\n  - name: mutant-check\n", "os: [a]\n", "os: [a]\n- name: mutant-check\n"} {
		if _, err := Expected([]byte(bad)); err == nil {
			t.Errorf("%q read as a workflow", bad)
		}
	}
}
