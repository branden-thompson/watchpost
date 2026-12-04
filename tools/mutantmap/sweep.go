package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// THE FULL SWEEP ON GITHUB (0.19.6 D-39). `.github/workflows/mutant-sweep.yml`
// judges the corpus in eight Linux shards, each a `mutant-verdicts.sh` run over
// its slice. A few killers skip off macOS, where the record was judged, so a
// Linux verdict that is not the record's catch is judged again on macOS; then
// one record is written, in the script's own format, which `make
// promote-verdicts` reads as any sweep's. The release's close compares it with
// the record it began from.
//
//	rejudge  the mutants Linux did not settle: not caught, or caught by a test
//	         that is not the record's killer
//	merge    the shards and the macOS re-judge, one record
//	close    the record against the one the release began from (0.19.6 A-3)

// sweepHead is a sweep log's first line: its count and the commit it judged.
var sweepHead = regexp.MustCompile(`^mutant-verdicts: (\d+) mutant\(s\), commit ([0-9a-f]{40}),`)

// sweepSum is the summary a finished sweep ends with.
var sweepSum = regexp.MustCompile(`^mutant-verdicts: (\d+) mutant\(s\) — `)

// sweep is one finished sweep log: the commit it judged and each mutant's
// verdict line, its text after the position.
type sweep struct {
	commit string
	lines  map[string]string
}

// readSweep reads a log only a finished sweep writes: its first line names the
// commit, its baseline was green, its summary is there, and it judged as many
// mutants as it says, each once.
//
// A promoted record opens with the line `make promote-verdicts` adds, the
// commit and the date, and the log follows it.
func readSweep(name, text string) (sweep, error) {
	all := strings.Split(text, "\n")
	if strings.HasPrefix(all[0], "commit: ") {
		all = all[1:]
	}
	h := sweepHead.FindStringSubmatch(all[0])
	if h == nil {
		return sweep{}, fmt.Errorf("%s: its first line names no commit", name)
	}
	s, green, total := sweep{commit: h[2], lines: map[string]string{}}, false, -1
	for _, line := range all { // bounded by the log (P10-02)
		if line == "baseline ./... ... green" {
			green = true
		}
		if m := sweepSum.FindStringSubmatch(line); m != nil {
			total, _ = strconv.Atoi(m[1])
		}
		m := verdictLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if _, twice := s.lines[m[2]]; twice {
			return sweep{}, fmt.Errorf("%s: %s judged twice", name, filepath.Base(m[2]))
		}
		_, rest, _ := strings.Cut(line, "] ")
		s.lines[m[2]] = rest
	}
	switch {
	case !green:
		return sweep{}, fmt.Errorf("%s: no green baseline", name)
	case total < 0:
		return sweep{}, fmt.Errorf("%s: no summary, so the sweep did not finish", name)
	case total != len(s.lines) || h[1] != strconv.Itoa(total):
		return sweep{}, fmt.Errorf("%s: says %s and %d, judged %d", name, h[1], total, len(s.lines))
	}
	return s, nil
}

// verdicts are a sweep's lines as the comparator reads them.
func (s sweep) verdicts() map[string]verdict {
	var b strings.Builder
	for _, rest := range s.lines {
		b.WriteString("[0/0] " + rest + "\n")
	}
	return parseLog(b.String())
}

// rejudge is every mutant a Linux verdict does not settle: one not caught, and
// one caught by a test other than the record's killer, which is what a killer
// that skips off macOS looks like. A mutant the record lacks is settled by any
// catch.
//
// A record that holds no verdicts is refused: read as one, it would settle
// every catch, the record's killers unread.
func rejudge(record map[string]verdict, logs []sweep) ([]string, error) {
	if len(record) == 0 {
		return nil, errors.New("the record holds no verdicts")
	}
	var out []string
	for _, s := range logs {
		for m, v := range s.verdicts() {
			was, known := record[m]
			if v.class != "CAUGHT" || (known && was.killer != "" && was.killer != v.killer) {
				out = append(out, m)
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

// merge is one record of the shards' verdicts, the macOS re-judge's in place of
// each it judged, over the corpus at the shards' commit in corpus order. Every
// log judged that commit; the shards judged the corpus once between them; the
// re-judge judged exactly its list.
func merge(corpus []string, shards []sweep, mac *sweep, macList []string) (string, error) {
	if len(shards) == 0 {
		return "", errors.New("no shard logs")
	}
	commit, lines := shards[0].commit, map[string]string{}
	for _, s := range shards {
		if s.commit != commit {
			return "", fmt.Errorf("the shards judged %s and %s", commit, s.commit)
		}
		for m, rest := range s.lines {
			if _, twice := lines[m]; twice {
				return "", fmt.Errorf("%s judged by two shards", filepath.Base(m))
			}
			lines[m] = rest
		}
	}
	if err := sameSet("the shards", lines, corpus); err != nil {
		return "", err
	}
	var notes []string
	if len(macList) > 0 {
		if mac == nil {
			return "", fmt.Errorf("%d mutant(s) to re-judge on macOS and no macOS log", len(macList))
		}
		if mac.commit != commit {
			return "", fmt.Errorf("the macOS re-judge judged %s, the shards %s", mac.commit, commit)
		}
		if err := sameSet("the macOS re-judge", mac.lines, macList); err != nil {
			return "", err
		}
		for _, m := range macList {
			notes = append(notes, fmt.Sprintf("    %s: on Linux %s", filepath.Base(m), lines[m]))
			lines[m] = mac.lines[m]
		}
	}
	return render(commit, corpus, lines, len(shards), notes), nil
}

// sameSet fails a judged set that is not the wanted one.
func sameSet(who string, judged map[string]string, want []string) error {
	in := map[string]bool{}
	for _, m := range want {
		in[m] = true
		if _, ok := judged[m]; !ok {
			return fmt.Errorf("%s did not judge %s", who, filepath.Base(m))
		}
	}
	for m := range judged {
		if !in[m] {
			return fmt.Errorf("%s judged %s, which is not theirs", who, filepath.Base(m))
		}
	}
	return nil
}

// render writes the record as `mutant-verdicts.sh` does, so `make
// promote-verdicts` reads its commit, its summary and its count the same way.
func render(commit string, corpus []string, lines map[string]string, shards int, notes []string) string {
	var b strings.Builder
	n := len(corpus)
	fmt.Fprintf(&b, "mutant-verdicts: %d mutant(s), commit %s, %d Linux shards and a macOS re-judge (0.19.6 D-39)\n", n, commit, shards)
	fmt.Fprintf(&b, "  %d mutant(s) re-judged on macOS, each Linux verdict replaced:\n", len(notes))
	for _, note := range notes {
		b.WriteString(note + "\n")
	}
	b.WriteString("  every line carries its position, so any read of this file says where the run is\n\n")
	b.WriteString("baseline ./... ... green\n")
	count := map[string]int{}
	for i, m := range corpus {
		rest := lines[m]
		class, _, _ := strings.Cut(rest, " ")
		count[class]++
		fmt.Fprintf(&b, "[%d/%d] %s\n", i+1, n, rest)
	}
	caught, survived := count["CAUGHT"], count["SURVIVED"]
	fmt.Fprintf(&b, "\nmutant-verdicts: %d mutant(s) — %d CAUGHT, %d SURVIVED, %d NO EVIDENCE\n", n, caught, survived, n-caught-survived)
	return b.String()
}

// closing compares the release's closing record with the one it began from
// (0.19.6 A-3, B9): it judged the whole corpus, every recorded mutant is still
// in it and kept its class and its killer, and every new one is caught. A
// mutant whose class a ruling changed fails here too, and its ruling says why.
//
// A record that holds no verdicts is a problem of its own: every mutant would
// read as new.
func closing(record map[string]verdict, log sweep, corpus []string) []string {
	if len(record) == 0 {
		return []string{"the record holds no verdicts"}
	}
	got := log.verdicts()
	var probs []string
	in := map[string]bool{}
	for _, m := range corpus {
		in[m] = true
		if _, ok := got[m]; !ok {
			probs = append(probs, filepath.Base(m)+": in the corpus, not judged")
		}
	}
	for m := range got {
		if !in[m] {
			probs = append(probs, filepath.Base(m)+": judged, not in the corpus")
		}
	}
	for m := range record {
		if !in[m] {
			probs = append(probs, filepath.Base(m)+": in the record, not in the corpus")
		}
	}
	for _, m := range corpus {
		probs = append(probs, classLoss(m, record, got)...)
	}
	sort.Strings(probs)
	return probs
}

// readSweeps reads each named log as a finished sweep.
func readSweeps(files []string) ([]sweep, error) {
	out := make([]sweep, 0, len(files))
	for _, f := range files {
		text, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		s, err := readSweep(filepath.Base(f), string(text))
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

// runRejudge prints the mutants the macOS job judges again, one per line.
func runRejudge(args []string) error {
	fs := flag.NewFlagSet("rejudge", flag.ContinueOnError)
	rec := fs.String("record", "", "the record the shards read their killers from, as rev:path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *rec == "" || fs.NArg() == 0 {
		return errors.New("rejudge needs -record and the shards' logs")
	}
	_, record, err := setup(*rec)
	if err != nil {
		return err
	}
	logs, err := readSweeps(fs.Args())
	if err != nil {
		return err
	}
	list, err := rejudge(record, logs)
	if err != nil {
		return err
	}
	for _, m := range list {
		fmt.Println(m)
	}
	return nil
}

// runMerge writes the one record of a sweep run on GitHub.
func runMerge(args []string) error {
	fs := flag.NewFlagSet("merge", flag.ContinueOnError)
	out := fs.String("out", "", "the record to write")
	macf := fs.String("macos", "", "the macOS re-judge's log")
	listf := fs.String("macos-list", "", "the mutants the macOS job re-judged")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" || fs.NArg() == 0 {
		return errors.New("merge needs -out and the shards' logs")
	}
	root, err := repoRoot()
	if err != nil {
		return err
	}
	shards, err := readSweeps(fs.Args())
	if err != nil {
		return err
	}
	var macList []string
	if *listf != "" {
		text, err := os.ReadFile(*listf)
		if err != nil {
			return err
		}
		macList = strings.Fields(string(text))
	}
	var mac *sweep
	if *macf != "" && len(macList) > 0 {
		got, err := readSweeps([]string{*macf})
		if err != nil {
			return err
		}
		mac = &got[0]
	}
	corpus, err := newTree(root, shards[0].commit).mutants()
	if err != nil {
		return err
	}
	sort.Strings(corpus)
	text, err := merge(corpus, shards, mac, macList)
	if err != nil {
		return err
	}
	return os.WriteFile(*out, []byte(text), 0o644)
}

// runClose judges the closing record; any problem fails it.
func runClose(args []string) error {
	fs := flag.NewFlagSet("close", flag.ContinueOnError)
	rec := fs.String("record", "", "the record the release began from, as rev:path")
	logf := fs.String("log", "", "the closing sweep's record")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *rec == "" || *logf == "" {
		return errors.New("close needs -record and -log")
	}
	root, record, err := setup(*rec)
	if err != nil {
		return err
	}
	logs, err := readSweeps([]string{*logf})
	if err != nil {
		return err
	}
	corpus, err := newTree(root, logs[0].commit).mutants()
	if err != nil {
		return err
	}
	probs := closing(record, logs[0], corpus)
	for _, p := range probs {
		fmt.Println("  " + p)
	}
	if len(probs) != 0 {
		return fmt.Errorf("the closing sweep lost %d verdict(s) of %d", len(probs), len(corpus))
	}
	fmt.Printf("mutantmap: %d mutant(s) at %s, every recorded class and killer kept, every new one caught\n", len(corpus), logs[0].commit[:8])
	return nil
}
