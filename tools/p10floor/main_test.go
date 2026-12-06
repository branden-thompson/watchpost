package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestARowUnderItsFloorFails is D-264: an exempted density row whose package
// measures under the floor its reason states fails, naming it; one at or over
// passes; a file a row holds to its own floor is held to that one, and every
// other file to the row's (0.19.6 D-61); a firing row stating no floor fails,
// named with what it measures (D-277); a live finding is not this check's; a finding whose figure cannot
// be read, or a report that is not JSON, fails closed; a report whose linter
// leg read nothing, or has none, fails (0.19.6 D-150); so do a root with no
// leg (D-154), staticcheck under its floor, and a function over the size its
// row was ratified at (A-124).
func TestARowUnderItsFloorFails(t *testing.T) {
	row := func(file, density, reason string) string {
		return `{"file":"` + file + `","rule_id":"P10-05-INVARIANT-DENSITY","message":"P10-05: invariant density ` + density + ` < 2.0 across 9 changed function(s)","exempted":true,"exempt_reason":"` + reason + `"}`
	}
	sized := func(n string) string {
		return `{"file":"a/a.go","rule_id":"P10-04-SMALL-FUNCTIONS","message":"Function 'f' has too many statements (` + n + ` > 40)","exempted":true,"exempt_reason":"INHERITED AT ITS SIZE: 42 statements (funlen, over 40)"}`
	}
	for _, c := range []struct {
		name, findings string
		code           int
		says           string
	}{
		{"at its floor", row("a/a.go", "0.43", "FLOOR 0.43 over 339 changed functions"), 0, "1 density row(s) at or over"},
		{"over its floor", row("a/a.go", "0.50", "FLOOR 0.43 over 339"), 0, "1 density row(s) at or over"},
		{"under its floor", row("a/a.go", "0.42", "FLOOR 0.43 over 339"), 1, "a/a.go: 0.42, under its floor 0.43"},
		{"no floor stated", row("a/a.go", "0.10", "ratified by precedent"), 1, "a/a.go: measures 0.10 over 9 changed functions, its row states no floor"},
		{"a file at its own floor", row("a/b.go", "0.33", "FLOOR 0.61 over 49. a/b.go FLOOR 0.33 over 3 (0.19.6 D-61)"), 0, "1 density row(s) at or over"},
		{"another file under the row's", row("a/a.go", "0.33", "FLOOR 0.61 over 49. a/b.go FLOOR 0.33 over 3 (0.19.6 D-61)"), 1, "a/a.go: 0.33, under its floor 0.61"},
		{"a file under its own floor", row("a/b.go", "0.20", "FLOOR 0.61 over 49. a/b.go FLOOR 0.33 over 3 (0.19.6 D-61)"), 1, "a/b.go: 0.20, under its floor 0.33"},
		{"a live finding", `{"file":"a/a.go","rule_id":"P10-05-INVARIANT-DENSITY","message":"invariant density 0.10","exempted":false,"exempt_reason":"FLOOR 0.43"}`, 0, "0 density row(s)"},
		{"another rule", `{"file":"a/a.go","rule_id":"P10-01-CONTROL-FLOW","message":"recursion","exempted":true,"exempt_reason":"FLOOR 0.43"}`, 0, "0 density row(s)"},
		{"no figure measured", `{"file":"a/a.go","rule_id":"P10-05-INVARIANT-DENSITY","message":"P10-05: density unreadable","exempted":true,"exempt_reason":"FLOOR 0.43"}`, 2, "states no density"},
		{"a blind linter leg", row("a/a.go", "0.43", "FLOOR 0.43 over 339") + `],"tools":[{"tool":"golangci-lint","status":"RAN","detail":"0 raw finding(s), 9 linters"}`, 1, "leg is RAN"},
		{"a skipped linter leg", row("a/a.go", "0.43", "FLOOR 0.43 over 339") + `],"tools":[{"tool":"golangci-lint","status":"SKIPPED","detail":"absent"}`, 1, "leg is SKIPPED"},
		{"no linter leg", row("a/a.go", "0.43", "FLOOR 0.43 over 339") + `],"tools":[{"tool":"staticcheck","status":"RAN","detail":"3 raw finding(s)"}`, 1, "has 0 golangci-lint leg(s)"},
		{"staticcheck under its floor", row("a/a.go", "0.43", "FLOOR 0.43 over 339") + `],"tools":[{"tool":"golangci-lint","status":"RAN","detail":"125 raw finding(s), 9 linters"},{"tool":"staticcheck","status":"RAN","detail":"0 raw finding(s)"}`, 1, "staticcheck leg is RAN"},
		{"a function at its ratified size", sized("42"), 0, "1 sized function(s) at or under"},
		{"a function over its ratified size", sized("43"), 1, "a/a.go: 43 statements, over the 42"},
	} {
		p := filepath.Join(t.TempDir(), "p10.json")
		report := `{"findings":[` + c.findings + `]}`
		if !strings.Contains(c.findings, `"tools"`) {
			report = `{"findings":[` + c.findings + `],"tools":[{"tool":"golangci-lint","status":"RAN","detail":"125 raw finding(s), 9 linters"},{"tool":"staticcheck","status":"RAN","detail":"3 raw finding(s)"}]}`
		}
		if err := os.WriteFile(p, []byte(report), 0o600); err != nil {
			t.Fatal(err)
		}
		var out, errOut bytes.Buffer
		code := run([]string{p}, &out, &errOut)
		if code != c.code || !strings.Contains(out.String()+errOut.String(), c.says) {
			t.Errorf("%s: exit %d, said %q; want %d and %q", c.name, code, out.String()+errOut.String(), c.code, c.says)
		}
	}
	p := filepath.Join(t.TempDir(), "p10.json")
	if err := os.WriteFile(p, []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{p}, &out, &errOut); code != 2 {
		t.Errorf("a report that is not JSON: exit %d; want 2", code)
	}
	if code := run(nil, &out, &errOut); code != 2 {
		t.Errorf("no report named: exit %d; want 2", code)
	}
	cfg := filepath.Join(t.TempDir(), "a2dh.yml")
	if err := os.WriteFile(cfg, []byte("languages:\n  - lang: go\n  - lang: go\n    root: tools/graph # a nested module\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(`{"findings":[],"tools":[{"tool":"golangci-lint","status":"RAN","detail":"125 raw finding(s), 9 linters"},{"tool":"staticcheck","status":"RAN","detail":"3 raw finding(s)"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	errOut.Reset()
	if code := run([]string{"-config", cfg, p}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "declares 2 Go root(s)") {
		t.Errorf("a declared root with no leg: exit %d, said %q; want 1 and the roots counted", code, errOut.String())
	}
	if code := run([]string{"-uncapped", p}, &out, &errOut); code != 2 {
		t.Errorf("the uncapped leg with no ledger: exit %d; want 2", code)
	}
	out.Reset()
	if code := run([]string{"--self-test"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "(OK)") {
		t.Errorf("the self-test: exit %d, said %q; want it to pass in this tree", code, out.String())
	}
}
