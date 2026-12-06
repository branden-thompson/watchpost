# Red team, BUILD remediation batch (`30ab9416`..index): Docs Quality

Scope: `git diff --cached 30ab9416`, which covers four commits plus the staged D-130 change. I ran nothing and wrote nothing in the tree. My scratch is `<scratch>` and holds only text extracts. I checked the batch's line counts, function counts and moves against `git show :path`. All six moves are whole declarations with no line changed apart from the file headers and imports, as the log says.

## 1. Does each document answer the question its title asks?

**F1. The required reading lists finished work under "BUILD left open", and a reader cannot tell what is done from what is pending.** The runshare rename, `WireRadio`, `SavesFirst` and the baselines are all done (`9b110ac5`). The M5 shrink is staged and under its gate now. The page puts all of them under "BUILD left open", in mixed tenses: "is now", "brings them back", "re-recorded". It also never says that hosted CI on `53bfd64c` is running, or that `9b110ac5` and the staged change are not pushed.
- Severity: Minor
- Evidence: `06_docs/02_features/0.19.6-re-architecting/00-REQUIRED-READING.md:47`, `:49`
- Simplify/Delete? Y
- Action: split each line into done (commit) and open (red team, gate, hosted CI, re-presented report).

**F2. `figures-0.19.6.tsv` does not say what it is.** Its header is copied word for word from `figures-e57afeaf.tsv`: "0.19.6 M3's figures (B0.12)". This file is the ratchet recorded at BUILD's close, not M3's baseline, and no commit is named. M3 is still judged against the e57afeaf file (A-121(5)), so the two files claim the same identity.
- Severity: Minor
- Evidence: `06_docs/graph/figures-0.19.6.tsv:1`, `06_docs/graph/figures-e57afeaf.tsv:1`
- Simplify/Delete? N
- Action: change the header to "the ratchet at BUILD's close (D-147, A-121), recorded on `<sha>`; M3 reads figures-e57afeaf.tsv".

## 2. Does anything contradict the code, or another document?

**F3. Three line counts in A-123 and the build log do not match the tree.** Measured with `git show :f | wc -l`, the same count `goFileLengths` makes:

| File | Documents say | Tree has |
|---|---|---|
| `setup.go` | 971 | 970 |
| `tools/gcprobe/main.go` | 937 | 936 |
| `gates_test.go` | 762 | 759 |

- Severity: Minor
- Evidence: `06_docs/02_features/0.19.6-re-architecting/04-development/build-log.md:3902`, `:3903`, `:3904`; `06_docs/02_features/0.19.6-re-architecting/02-analysis/rulings.md:306`
- Simplify/Delete? N
- Action: re-measure on the staged tree and correct both documents.

**F4. A-123 says `tools/gcprobe/main.go` was "new in B0 at 1,294". It was not.** The file had 765 lines at B0 (`d33fc847`), 1,270 at B9 and 1,272 at `30ab9416`. This batch's own A-122 split (`7baf4596`) took it to 1,294.
- Severity: Minor
- Evidence: `06_docs/02_features/0.19.6-re-architecting/02-analysis/rulings.md:306`
- Simplify/Delete? N
- Action: replace with "765 at B0, past 1,000 by B9, 1,294 after A-122".

**F5. An open follow-up still cites the diagnostic's old file.** F-242 is a live row filed for 0.19.7. It cites `app/internal/deck/radio.go:radioDebugOn` and `radioDebugPath`, which the staged move put in `radio_debuglog.go`. The batch updated `where-things-happen.md` for this move, and updated `follow-ups.md` for the `Dress` rename (F-248), but missed this row.
- Severity: Minor
- Evidence: `06_docs/follow-ups.md:111`
- Simplify/Delete? N
- Action: re-point the row to `radio_debuglog.go`. The doc-cite check evidently does not read `follow-ups.md`; consider adding it.

**F6. The BUILD-exit red-team report still says this work happens in REVIEW.** `red-team-build.md` is the disposition table the required reading points to. It says D-130's shrink happens "in REVIEW" and the baselines are re-recorded "at REVIEW's close", and it defines "REVIEW" as "rides with REVIEW's move commits (A-120)". D-147 moved all of that to BUILD, and the report carries no pointer to D-147.
- Severity: Minor
- Evidence: `06_docs/02_features/0.19.6-re-architecting/08-reports/red-team-build.md:64`, `:85`, `:94`
- Simplify/Delete? N
- Action: add one line under the table: "D-147 moved every REVIEW item here to BUILD's remediation."

**F7. A-121 describes a check by type information; the code checks by name.** A-121 says the new graph figure "leaves out methods that interfaces from outside the module ask for". The code instead leaves out any exported method named `Init`, `Update`, `View`, `String` or `Error`, whether or not an interface asks for it.
- Severity: Minor
- Evidence: `tools/graph/index.go:116`, `06_docs/02_features/0.19.6-re-architecting/02-analysis/rulings.md:304`
- Simplify/Delete? N
- Action: say "by name" in A-121 (and in the comment above `exportsOf`, `tools/graph/index.go:93`), or test the method against the interfaces.

**F8. D-150 and the build log give four different finding totals and never reconcile them.**
- D-150 has 39 live findings, 33 of them function-level, plus "about 100" tables and "187" in the tree.
- The build log has "149" uncapped findings in the files the release changed.
- D-151 counts 106 table names (91 inherited, 15 new).

Nothing says which totals include which, or that the 39 came from a capped run.
- Severity: Minor
- Evidence: `06_docs/02_features/0.19.6-re-architecting/02-analysis/rulings.md:173`, `:174`; `06_docs/02_features/0.19.6-re-architecting/04-development/build-log.md:3832`
- Simplify/Delete? N
- Action: add one sentence or table: capped live findings, uncapped findings in changed files, uncapped findings in the tree, and what the 84 rows cover.

## 3. Is a claim made that nothing verifies, in a document that reads as verified?

**F9. Nothing in the record shows a passing `make p10` on any commit of the batch.** That includes the run that would show the linter leg seeing after the fix. The P10 section records the failing run (39 live findings), a dry run "in a scratch worktree" (D-151) and the measured floors (D-152). Every later "gate on this" line records `make verify` only, and `make p10` is not part of `make verify` (`Makefile:365-370`; the brief's M6). M6 requires "green at the end of every batch, with its summary in the batch's build log (A-7)". The batch's whole P10 story is that a past 0/0/0 was blind. Yet the log never states the figure that now proves the leg reads something: the real leg's raw count. The only count in the log is the planted 125 in a test row.
- Severity: **Important**
- Evidence: `06_docs/02_features/0.19.6-re-architecting/04-development/build-log.md:3852`, `:3871`, `:3889`; `06_docs/02_features/0.19.6-re-architecting/01-objectives/project-brief.md:74`
- Simplify/Delete? N
- Action: run `make p10` on `9b110ac5` and on the staged commit. Record "0 live / 0 unmatched / 0 unratified, golangci-lint leg read N raw, staticcheck M" in the log.

**F10. The batch publishes three verdicts with no record of how they were reached.**
- "The model sizes ... the same on all five platforms", stated in A-121 as "type-checked identical". The model-size test runs only on the host, and no command or output is recorded.
- D-151's dry run: "`a2dh p10 check` reads 0 live" in a scratch worktree that no longer exists, with no output kept.
- D-152's "the other four splits keep or raise their packages' figures", with no figures given.
- Severity: Minor
- Evidence: `06_docs/02_features/0.19.6-re-architecting/04-development/build-log.md:3800`; `06_docs/02_features/0.19.6-re-architecting/02-analysis/rulings.md:174`, `:175`
- Simplify/Delete? N
- Action: name the command (for example `types.SizesFor` per GOOS/GOARCH) and keep its output, or soften the sentence to "on darwin/arm64".

**F11. The density arithmetic behind the two re-ratified floors does not add up as written.**
- The deck's ledger row says six functions moved and "five joined" the measured set (78 to 83).
- The map's row says twelve functions moved and the set "went from 456 to 476": twenty more.
- The map's previous ratified figure was 452, and nothing explains the step from 452 to 456.

The HUM LEAD ratified D-152 on "no function body changed". Eight of the map's twenty joiners have no stated source, so the reason does not demonstrably cover the figure ratified.
- Severity: Minor, bordering on Important, because a ratification rests on it.
- Evidence: `06_docs/p10-ledger.md:210`, `:211`; `06_docs/02_features/0.19.6-re-architecting/02-analysis/rulings.md:175`
- Simplify/Delete? N
- Action: list the joining functions for both packages, or name what else entered the set. If a body did change, the HUM LEAD should re-see D-152.

## 4. Is the audience order right: designers, then PMs, then engineers?

No user-facing or design content is in scope, and the required reading opens with R1 (what users notice) before engineering status. One fork for the HUM LEAD, which I am not ruling on:

**F12. The required reading's first status line has grown past the shape D-144 ruled.** D-144 ruled "a three-line Phase cell (where the release is, what is next, the ship condition)". The first bullet is now six lines and ends with P10 tooling: `tools/p10floor` and ledger rows. The options are to move the P10 sentence into "BUILD left open", or to accept the longer bullet.
- Severity: Minor
- Evidence: `06_docs/02_features/0.19.6-re-architecting/00-REQUIRED-READING.md:26-32`
- Simplify/Delete? Y
- Action: present the fork to the HUM LEAD.

## 5. Is a number published without its blind spots beside it (INST-5)?

**F13. "`tools/p10floor` now refuses a blind leg" overclaims.** The code refuses only a golangci-lint leg that did not run, that read 0 raw findings, or that is missing. These all pass it:
- A leg that analyses part of the module.
- A leg capped at 50 issues per linter (F-251).
- A tool on PATH that changes version; D-150's own cause was "builds on the path".
- The staticcheck leg, which A-122(5) leaves unheld.

None of this is said beside the claim.
- Severity: Minor
- Evidence: `tools/p10floor/main.go:85`; `06_docs/02_features/0.19.6-re-architecting/00-REQUIRED-READING.md:32`; `06_docs/02_features/0.19.6-re-architecting/04-development/build-log.md:3842`
- Simplify/Delete? N
- Action: change the claim to "refuses a leg that read nothing", and list the blind spots above beside it.

**F14. The new graph figure reads 0 with none of its blind spots stated.** "Map exports no file outside reads 0" does not say that:
- exported struct fields are not counted;
- methods are excused by name;
- a reader that is a root test counts as a reader, so an export only tests use passes.

`exportsOf`'s comment states two of these, but the number is published in the TSV, the Makefile and A-121 without them.
- Severity: Minor
- Evidence: `06_docs/graph/figures-0.19.6.tsv:14`, `Makefile:664`, `tools/graph/index.go:93`
- Simplify/Delete? N
- Action: add a blind-spot clause in the Makefile comment and in A-121.

**F15. The build log calls the CQ-5 test a parity test without saying what kind.** It says the test "holds the test host's Want applier to the Dashboard's". The test actually compares, syntactically, which Want fields each applier names and in what order, minus `hostIgnores` and `anyOrder`. An applier that reads a field and does something different with it passes. A-121 says "structural"; the log's bullet does not.
- Severity: Minor
- Evidence: `06_docs/02_features/0.19.6-re-architecting/04-development/build-log.md:3798`, `modes/tty/observer_map_parity_test.go:28-33`
- Simplify/Delete? N
- Action: change the log bullet to "a syntactic check of which fields each reads and their order; not what each does with them".

## Opinion

**Do not ship. Hold the re-presentation until F9 is fixed.** The batch's code moves are clean and the record is unusually traceable. But this batch exists partly because a P10 "0/0/0" was believed without evidence (D-150). It then closes without recording a passing `make p10`, or the real leg's raw count, on any of its own commits. Fix F9 first, and while doing it pin down F11's joining-function counts, since a ratified floor rests on them. Everything else is a single-line correction.
