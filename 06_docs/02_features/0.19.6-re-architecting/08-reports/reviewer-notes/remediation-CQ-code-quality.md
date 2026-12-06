# Code Quality red-team review: the 0.19.6 BUILD remediation batch (`30ab9416`..index)

**Method.** I read `git diff --cached 30ab9416`, the build log from "## BUILD's remediation batch (D-147)", and D-147 to D-152 and A-121 to A-123. I checked every split by line-diffing the removed side against the added side. All six are pure moves: the only new lines are package clauses, imports and file headers. In `<scratch>/tree` (the export plus the staged patch) I ran `TestTheTwoWantAppliersReadTheSameAsksInTheSameOrder` and `TestNoGoFileGrowsPastItsLength`, and both pass. I then broke the second one on purpose by planting a shrunken TSV; the result is under Q4. I ran nothing in the repository.

## 1. Understandability

- **A moved comment points the reader to the wrong place.** It says "The rule is debugAddr's, one file down", but `debugAddr` is in `app/debug.go:101`, which is a different package, not a file next to this one. The move into a new file makes the wrong pointer more visible. Severity Minor. Evidence `app/internal/deck/radio_debuglog.go:65`. Simplify/Delete N. Action: cite `app/debug.go:debugAddr`.
- **The test host's applier comment contradicts its body.** The comment says notes are "the Dashboard's", yet the body applies `s.Note` at `:524`. It also says the applier runs "in the Dashboard's order", but `Touched` is read first, which is why the parity test needs `anyOrder`. Severity Minor. Evidence `modes/tty/mapview/map_host_test.go:514-517`. Simplify/Delete N. Action: say which notes are skipped, and name `Touched` as the one exception to the order.
- **The graph baseline does not say what it was recorded on.** The header is hard-coded as "0.19.6 M3's figures (B0.12)", so the new BUILD-close baseline is labelled B0.12, the same as the `e57afeaf` one. Nothing in the file names the tree it was measured on. Severity Minor. Evidence `tools/graph/main.go:202`, `06_docs/graph/figures-0.19.6.tsv:1`. Simplify/Delete N. Action: have the tool write the tree or commit into the header.
- **The CI step's comment is now false.** It still says "held at or below their e57afeaf baseline", but `make graph` now reads `figures-0.19.6.tsv`. Severity Minor. Evidence `.github/workflows/ci.yml:107`. Simplify/Delete N. Action: update the comment.

## 2. Maintainability

- **The Makefile says "M3 measures against figures-e57afeaf.tsv", but no recipe or test reads that file any more.** M3's comparison is now done by hand and the comment hides that. Severity Minor. Evidence `Makefile:665-666`; `git grep figures-e57afeaf` outside the release folder finds only this comment. Simplify/Delete N. Action: say where M3 is computed, or add a report-only reader.
- **The graph loader now fails for any tree without a map package.** `load` refuses every load whose map export list is empty. That couples the shared loader to one figure: a future planted tree or tool use with no `mapview` cannot load at all. Severity Minor. Evidence `tools/graph/index.go:82`. Simplify/Delete N. Action: move the guard into `unreadExports`'s caller in `measure`.
- **The parity test's list of exceptions is never checked for staleness.** If the host starts reading `LayerAt`, the `hostIgnores` row stays and nothing complains. `file_length_test` does check its own rows for staleness, so the two checks are inconsistent. Severity Minor. Evidence `modes/tty/observer_map_parity_test.go:22`. Simplify/Delete N. Action: fail when the host reads a field that `hostIgnores` lists.

## 3. Complexity

- **The file-length test repeats a pattern for the third time.** It again writes "git ls-files -z, split, fail under N". Severity Minor. Evidence `cmd/watchpost/file_length_test.go:102-120`, `artifacts_test.go:66-74`, `identity_test.go:104-112`. Simplify/Delete Y. Action: one `trackedFiles(t, pathspec...)` helper.
- **The TSV parser has a contorted line.** `n, err := 0, error(nil)` followed by a conditional `Atoi` exists only to merge two error cases. Severity Minor. Evidence `cmd/watchpost/file_length_test.go:86-92`. Simplify/Delete Y. Action: check `len(f) != 2` first, then `Atoi`.
- **The TG-6 scenario moved for a count, not for its meaning (A-122(3)).** It went into `edgeScenarios` to keep `tools/wires`' density, and that function's comment was widened ("and as a closed set") to admit it. Severity Minor. Evidence `tools/wires/selftest.go:141-142`. Simplify/Delete N. Action: present to the HUM LEAD; the grouping now follows the metric.

## 4. Necessity (primary lens)

- **The TSV's five-row minimum can be deleted, and it contradicts the rest of the check.** The stale rule makes a file that drops under 1,000 lines lose its row, so the TSV shrinks as the work succeeds. At four rows the minimum stops the test with `COULD NOT RUN` before it checks anything; I reproduced this in scratch. It also protects nothing: if the TSV were truncated, every unlisted long file would already fail as "past 1000". Severity Minor. Evidence `cmd/watchpost/file_length_test.go:95-97`. Simplify/Delete Y. Action: delete it, or make the floor 0.
- **`radioDeck.debugLog` is a one-line pass-through to `radioDebugLog`.** It moved in this batch, and its own comment admits the duplication. Severity Minor. Evidence `app/internal/deck/radio_debuglog.go:23`. Simplify/Delete Y. Action: point the callers at `radioDebugLog`. This is outside A-121(2)'s four declined pass-throughs, so it would need a ruling.
- **The "Moved from X whole, to hold that file to its size" sentences in five new file headers are history.** The rest of each header already says what the file holds. Severity Minor. Evidence `modes/tty/console/broadcaster_card.go:5`, `modes/tty/mapview/map_feed.go:4`, `app/internal/deck/radio_debuglog.go:5`, `tools/gcprobe/moves.go:5`, `cmd/watchpost/runselector_test.go:6`. Simplify/Delete Y. Action: delete the sentences. `setup_cast.go`'s header, which says only what the file holds now, is the model.
- Nothing else in the batch can be removed. The handlers that always returned a nil command were correctly reduced (`map_prop_ack.go`, `map_prop_freq.go`, `map_pane.go:menuApplied`).

## 5. Name semanticism (SN-01)

- **`SavesFirst` reads as the boolean partner of `SaveLast`.** It sits on the next line beside `SaveLast bool`, but it is `[3]tea.Cmd`, the commands that come after the save. The rename was meant to make this clearer, and it lands on a name a reader will take for a flag. A name like `AfterSave` would read better. The HUM LEAD ruled the name (D-142), so this is a choice for the HUM LEAD, not mine. Severity Minor. Evidence `modes/tty/mapview/map_model.go:226-227`, `observer_map.go:136`. Simplify/Delete N. Action: bring it back to the HUM LEAD with this evidence.
- **The `interfaceMethods` comment is wrong about what it does.** It says it skips methods "interfaces from outside the module ask for", but it actually matches on the bare names `Init`, `Update`, `View`, `String` and `Error`. Any directly called `Model.View` is silently excluded. Severity Minor. Evidence `tools/graph/index.go:116`. Simplify/Delete N. Action: either check that a method implements one of those interfaces with `types.Implements`, or rename the list and its comment to say "methods with these names".

## 6. Code documentation (SN-02, AP-HIST-01)

- The history sentences listed under Q4 are AP-HIST-01 by a reader's judgement; "Moved from" is not in `tools/authoring/rules.go`'s phrase list, so the lint cannot see them. The same applies to "at DISCOVER (PB-2) Router was 7,136 bytes and Dashboard 6,584". Severity Minor. Evidence `modes/tty/model_size_test.go:11-13`. Simplify/Delete Y. Action: delete; the build log keeps the history.
- **The build log's line counts do not match the index.** The table says gcprobe `main.go` is 937, `gates_test.go` 762 and `setup.go` 971 lines; the index holds 936, 759 and 970 (`wc -l` and the test's own count agree). The TSV rows are correct. Severity Minor. Evidence `04-development/build-log.md`, the "D-130's shrinks" table. Simplify/Delete N. Action: correct the figures.
- I ran no lint-checkable rule, so I am reporting none.

## 7. Testability

New logic is tested on planted data: `lengthFaults` (three plants), `blind` (three plants), `unreadExports` (a planted `StepUnread`), and the parity test (a dropped field and a swapped pair). Two gaps:

- **The parity test matches any selector with a field's name, on any receiver.** A host that stops reading `w.Scroll` but touches some other `.Scroll` would pass. It also checks only that fields are read, not what is done with them; A-121(4) accepts that scope. Severity Minor. Evidence `modes/tty/observer_map_parity_test.go:117`. Simplify/Delete N. Action: require the selector's base to be the applier's `w` or `s` parameter.
- **No plant tests the exact boundary.** Nothing checks that a file exactly at its row passes, or that a row whose file is back under 1,000 counts as stale. Severity Minor. Evidence `cmd/watchpost/file_length_test.go:39-41`. Simplify/Delete N. Action: add both plants.

## 8. P10 conformance

- **P10-07, in spirit: an unchecked type assertion.** `ts.Type.(*ast.StructType)` panics if `Want` ever stops being a struct. It is test code, so the tool does not judge it. Severity Minor. Evidence `modes/tty/observer_map_parity_test.go:90`. Simplify/Delete N. Action: use the `, ok` form and fail the test.
- **P10-02:** every new loop carries its bound comment. **P10-04:** the splits in A-122 bring `compare`, `typeOf`, `readExcused` and `readBaseline` under the limits, and I found no change in behaviour (`parseExcuse` handles an empty platform field as before). **P10-05:** the batch lowered or re-ratified three density floors: `tools/graph` 0.56 (D-148), and the deck 0.65 and the map 0.42 (D-152). All three are ratified, and D-152's own counter-argument stands: a floor that drops whenever code moves only holds against new code.

## 9. Evidence soundness (verifiers fail closed)

- **Important: 21 ledger rows claim functions are "held at their e57afeaf figure", but nothing in the tree compares a figure.** The rows say, for example, "INHERITED AT ITS SIZE … 42 statements … held at that figure". `tools/p10floor/main.go:158` judges only `P10-05-INVARIANT-DENSITY`, and the exemption matches by symbol. So `RunDashboard` could grow to 80 statements and `make p10` would still read 0 live. The 55 per-file table rows are the same: each lists its tables, but any new global in that file is exempt. (`a2dh` is outside the tree; if it holds figures, the tree cannot show it.) Severity Important. Evidence `06_docs/p10-ledger.md:94`, `:241`; `tools/p10floor/main.go:156-180`. Simplify/Delete N. Action: extend `p10floor` to read a ceiling such as `CEILING 42` on funlen/gocyclo rows, as it reads `FLOOR`, and refuse any figure above it. Until then, the build report should not say "held".
- **Important: `make p10` can still pass on a blind staticcheck leg.** D-150 found the staticcheck build blind too, but `blind` holds only golangci-lint (A-122(5)). Today the leg reads 3 exempted findings, so a blind run reading 0 is detectable, and it passes. Severity Important. Evidence `tools/p10floor/main.go:65`, `:79-91`. Simplify/Delete N. Action: refuse a staticcheck leg that reads fewer raw findings than its ledger exempts. That also covers the honest-zero case A-122 worries about, because fixing the findings removes their rows. This is A-122's, open to the HUM LEAD's veto.
- **Important, inherited: the 50-issue cap per linter means the P10 gate judges only a subset of findings.** With 187 `gochecknoglobals` findings, a new one can fall outside the 50 that are reported and pass unseen (F-251). F-251's own mitigation, "every in-scope table is ratified by file", covers only the files already ratified, not a new one. Severity Important. Evidence `06_docs/follow-ups.md:120`. Simplify/Delete N. Action: until the harness removes the cap, have `p10floor` refuse a leg whose per-linter count sits at the cap, if `a2dh` reports one.
- The batch's new checks themselves fail closed: an empty `git ls-files`, a malformed TSV, a missing applier, an empty export list and a missing linter leg each fail.

## 10. Evasion lens

The only recipe change is `make graph`'s baseline path (`Makefile:670`). I found no script that is sourced rather than run, no re-export of `PATH`, no check on the CI environment, and nothing added only to make a count agree. The tools/wires move (Q3) was driven by the count, but it is not in a recipe, and A-122 declares it.

## Verdict

**Ship, after one fix.** The moves are clean and the renames are exact. The new checks are fail-closed and were each shown failing on planted faults. The one I would fix first is Q9's first item: 21 ledger rows, and the build report built on them, say functions are "held at" a figure that no tool compares.
