package main

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// sweepLog is a finished sweep's log at commit c over the given verdict lines,
// as `mutant-verdicts.sh` writes one.
func sweepLog(c string, lines ...string) string {
	var b strings.Builder
	b.WriteString("mutant-verdicts: " + strconv.Itoa(len(lines)) + " mutant(s), commit " + c + ", 4 workers\n")
	b.WriteString("  log: dist/x.log\n\nbaseline ./... ... green\n")
	for i, l := range lines {
		b.WriteString("[" + strconv.Itoa(i+1) + "/" + strconv.Itoa(len(lines)) + "] " + l + "\n")
	}
	b.WriteString("\nmutant-verdicts: " + strconv.Itoa(len(lines)) + " mutant(s) — 0 CAUGHT, 0 SURVIVED, 0 NO EVIDENCE\n")
	return b.String()
}

const (
	c40   = "0123456789abcdef0123456789abcdef01234567"
	other = "fedcba9876543210fedcba9876543210fedcba98"
	mF    = "06_docs/mutants/mF.py"
	mG    = "06_docs/mutants/mG.py"
	mN    = "06_docs/mutants/mN.py"
)

func mustSweep(t *testing.T, text string) sweep {
	t.Helper()
	s, err := readSweep("log", text)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestOnlyAFinishedSweepIsRead is 0.19.6 D-39: a shard's log counts only when
// its sweep finished on a green baseline and judged what it says it judged.
func TestOnlyAFinishedSweepIsRead(t *testing.T) {
	good := sweepLog(c40, "CAUGHT   "+mF+" — TestF (0.00s)")
	if _, err := readSweep("log", good); err != nil {
		t.Fatalf("a finished sweep: %v", err)
	}
	if _, err := readSweep("log", "commit: "+c40+" — 2026-12-03T00:00Z\n"+good); err != nil {
		t.Errorf("a promoted record: %v", err)
	}
	cases := map[string]string{
		"no green baseline": strings.Replace(good, "baseline ./... ... green", "baseline ./... ... RED", 1),
		"no summary":        good[:strings.LastIndex(good, "\nmutant-verdicts:")],
		"no commit":         strings.Replace(good, "commit "+c40, "commit HEAD", 1),
		"judged twice":      strings.Replace(good, "\n\nmutant-verdicts:", "\n[1/1] CAUGHT   "+mF+" — TestF (0.00s)\n\nmutant-verdicts:", 1),
		"short of its word": strings.Replace(good, "[1/1] CAUGHT   "+mF+" — TestF (0.00s)\n", "", 1),
	}
	for name, text := range cases {
		if _, err := readSweep("log", text); err == nil {
			t.Errorf("%s: read as a finished sweep", name)
		}
	}
}

// TestTheRejudgeListIsWhatLinuxDidNotSettle is 0.19.6 D-39: a mutant Linux
// did not catch, or caught by another test than the record's killer, is judged
// again on macOS, where the record was judged; a new mutant caught is settled.
func TestTheRejudgeListIsWhatLinuxDidNotSettle(t *testing.T) {
	record := parseLog("[1/2] CAUGHT   " + mF + " — TestF (0.00s)\n[2/2] CAUGHT   " + mG + " — TestG (0.00s)\n")
	cases := []struct {
		name  string
		lines []string
		want  string
	}{
		{"the record's catches", []string{"CAUGHT   " + mF + " — TestF (0.00s)", "CAUGHT   " + mG + " — TestG (0.00s)"}, ""},
		{"a survivor", []string{"CAUGHT   " + mF + " — TestF (0.00s)", "SURVIVED " + mG + " — NOTHING FAILS."}, mG},
		{"another killer", []string{"CAUGHT   " + mF + " — TestG (0.00s)", "CAUGHT   " + mG + " — TestG (0.00s)"}, mF},
		{"no evidence", []string{"INVALID  " + mF + " — the edit does not compile", "CAUGHT   " + mG + " — TestG (0.00s)"}, mF},
		{"a new mutant caught", []string{"CAUGHT   " + mN + " — TestF (0.00s)"}, ""},
		{"a new mutant not caught", []string{"SURVIVED " + mN + " — NOTHING FAILS."}, mN},
	}
	for _, c := range cases {
		list, err := rejudge(record, []sweep{mustSweep(t, sweepLog(c40, c.lines...))})
		if got := strings.Join(list, " "); err != nil || got != c.want {
			t.Errorf("%s: re-judges %q (%v); want %q", c.name, got, err, c.want)
		}
	}
	if _, err := rejudge(map[string]verdict{}, []sweep{mustSweep(t, sweepLog(c40, "CAUGHT   "+mF+" — TestG (0.00s)"))}); err == nil {
		t.Error("a record with no verdicts was read as one, its killers unread")
	}
}

// TestTheMergeIsOneRecordOfTheCorpus is 0.19.6 D-39: the shards' verdicts, the
// macOS re-judge's in place of each it judged, every mutant once in corpus
// order, in the form `make promote-verdicts` reads.
func TestTheMergeIsOneRecordOfTheCorpus(t *testing.T) {
	corpus := []string{mF, mG}
	a := mustSweep(t, sweepLog(c40, "CAUGHT   "+mF+" — TestF (0.00s)"))
	b := mustSweep(t, sweepLog(c40, "SURVIVED "+mG+" — NOTHING FAILS."))
	mac := mustSweep(t, sweepLog(c40, "CAUGHT   "+mG+" — TestG (0.10s)"))
	got, err := merge(corpus, []sweep{b, a}, &mac, []string{mG})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"[1/2] CAUGHT   " + mF + " — TestF (0.00s)\n[2/2] CAUGHT   " + mG + " — TestG (0.10s)\n",
		"    mG.py: on Linux SURVIVED " + mG + " — NOTHING FAILS.\n",
		"mutant-verdicts: 2 mutant(s) — 2 CAUGHT, 0 SURVIVED, 0 NO EVIDENCE\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the record lacks %q:\n%s", want, got)
		}
	}
	// What `make promote-verdicts` reads: the commit from the first line, the
	// count from the summary.
	first, _, _ := strings.Cut(got, "\n")
	if m := regexp.MustCompile(`, commit ([0-9a-f]*),`).FindStringSubmatch(first); m == nil || m[1] != c40 {
		t.Errorf("promote-verdicts reads no commit from %q", first)
	}
	if !regexp.MustCompile(`(?m)^mutant-verdicts: 2 mutant\(s\) .* CAUGHT, `).MatchString(got) {
		t.Error("promote-verdicts reads no summary")
	}
	if _, err := readSweep("record", got); err != nil {
		t.Errorf("the record is not read back as a finished sweep: %v", err)
	}

	bad := []struct {
		name    string
		shards  []sweep
		mac     *sweep
		macList []string
	}{
		{"a mutant no shard judged", []sweep{a}, nil, nil},
		{"a mutant two shards judged", []sweep{a, a, b}, nil, nil},
		{"a shard on another commit", []sweep{a, mustSweep(t, sweepLog(other, "CAUGHT   "+mG+" — TestG (0.00s)"))}, nil, nil},
		{"a re-judge with no log", []sweep{a, b}, nil, []string{mG}},
		{"a re-judge that judged another", []sweep{a, b}, &mac, []string{mF}},
		{"a mutant outside the corpus", []sweep{a, b, mustSweep(t, sweepLog(c40, "CAUGHT   "+mN+" — TestF (0.00s)"))}, nil, nil},
	}
	for _, c := range bad {
		if _, err := merge(corpus, c.shards, c.mac, c.macList); err == nil {
			t.Errorf("%s: merged", c.name)
		}
	}
}

// TestTheCloseHoldsTheWholeCorpusToTheRecord is 0.19.6 B9 (A-3): the closing
// record judged the corpus, kept every recorded class and killer, lost no
// recorded mutant, and caught every new one.
func TestTheCloseHoldsTheWholeCorpusToTheRecord(t *testing.T) {
	record := parseLog("[1/2] CAUGHT   " + mF + " — TestF (0.00s)\n[2/2] SURVIVED " + mG + " — NOTHING FAILS.\n")
	cases := []struct {
		name   string
		corpus []string
		lines  []string
		want   string
	}{
		{"the record kept", []string{mF, mG}, []string{"CAUGHT   " + mF + " — TestF (0.00s)", "SURVIVED " + mG + " — NOTHING FAILS."}, ""},
		{"a new mutant caught", []string{mF, mG, mN}, []string{"CAUGHT   " + mF + " — TestF (0.00s)", "SURVIVED " + mG + " — NOTHING FAILS.", "CAUGHT   " + mN + " — TestF (0.00s)"}, ""},
		{"a new mutant survived", []string{mF, mG, mN}, []string{"CAUGHT   " + mF + " — TestF (0.00s)", "SURVIVED " + mG + " — NOTHING FAILS.", "SURVIVED " + mN + " — NOTHING FAILS."}, "mN.py: a new mutant, SURVIVED"},
		{"a catch lost", []string{mF, mG}, []string{"SURVIVED " + mF + " — NOTHING FAILS.", "SURVIVED " + mG + " — NOTHING FAILS."}, "mF.py: was CAUGHT, now SURVIVED"},
		{"another killer", []string{mF, mG}, []string{"CAUGHT   " + mF + " — TestG (0.00s)", "SURVIVED " + mG + " — NOTHING FAILS."}, "mF.py: its killer was TestF, now TestG"},
		{"a recorded mutant gone", []string{mF}, []string{"CAUGHT   " + mF + " — TestF (0.00s)"}, "mG.py: in the record, not in the corpus"},
		{"a record with no verdicts", nil, nil, "the record holds no verdicts"},
		{"a corpus mutant not judged", []string{mF, mG, mN}, []string{"CAUGHT   " + mF + " — TestF (0.00s)", "SURVIVED " + mG + " — NOTHING FAILS."}, "mN.py: in the corpus, not judged"},
	}
	for _, c := range cases {
		rec := record
		if c.corpus == nil {
			rec, c.corpus, c.lines = map[string]verdict{}, []string{mF}, []string{"CAUGHT   " + mF + " — TestF (0.00s)"}
		}
		got := strings.Join(closing(rec, mustSweep(t, sweepLog(c40, c.lines...)), c.corpus), "; ")
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: the close says %q; want %q", c.name, got, c.want)
		}
	}
}
