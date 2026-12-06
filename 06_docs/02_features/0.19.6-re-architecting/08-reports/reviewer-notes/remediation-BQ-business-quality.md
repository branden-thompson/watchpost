# Business Quality: 0.19.6 BUILD remediation batch (`30ab9416`..index)

Scratch: `<scratch>`. I ran nothing in the repository and nothing in scratch. Everything below comes from `git diff`, `git show`, `git grep` and reading files.

## 1. Does the work meet the requirement that was written down, or the one that was remembered?

Mostly the written one, with two exceptions.
- **Met:** D-130's sizes (radio.go 1,257 against 1,346; broadcaster.go 1,348 against 1,646; map_pane.go 1,488 against 1,694; setup.go 971 against 1,021).
- **Met:** P2-11's check, compared against every file over 1,000 lines at `e57afeaf`. No file newly passes the line.
- **Met:** D-142's three renames, D-148, D-149, D-151 and D-152.
- **For the HUM LEAD:** D-130 was met by splitting each file, not by removing lines. broadcaster.go plus broadcaster_card.go is 1,776 lines, against 1,762 before. The 243 comment lines behind DQ-4 are still there. The build log says the files were split, and I judge the split sections coherent. Still, someone who remembers "shrink" may expect fewer lines.

**F1. The HUM LEAD's D-147 ruling covered CQ-10 and RR F8. The agent declined both in an A-row, and they are neither done nor filed.**
- D-147 offered option A, "every code item done in BUILD", and option B, "CQ-10 and RR F8 filed for 0.19.7". The HUM LEAD chose A.
- A-121 (2) and (3) then decline both items. The reasons are plausible, but an A-row is self-issued, and declining a ruled item overrides a human-authority decision.
- Neither item has an F-row, so the result is weaker than option B, which the HUM LEAD rejected.
- The required reading says "the red team's code findings (A-120)", so a reader takes them as done.

Severity Important. Evidence `06_docs/02_features/0.19.6-re-architecting/02-analysis/rulings.md:170`, `:304`; `06_docs/follow-ups.md:119-120` (the only new F-rows are F-250 and F-251); `06_docs/02_features/0.19.6-re-architecting/00-REQUIRED-READING.md:49-51`. Simplify/Delete? N. Action: put both declines to the HUM LEAD as a D-row with three options: do, decline, or file for 0.19.7. Correct the required-reading line before the report is re-presented.

**F2. CQ-5 asked for a test that drives both appliers with the same Wants. The batch delivered a test that only reads source.**
- The new test parses `applyMapAsks` in both files and compares which Want field names each reads, and in what order.
- It catches a field one applier forgets to read. It cannot see what an applier does with a field. That is the gap CQ-5 named: the host "batches `pendingCmd` after close and open".
- A-121 (4) explains why one shared applier was not built (a dynamic dispatch on the key path). It does not say why the driving test was not built either. The likely reason is that the host is a `_test.go` file in `mapview`, which `tty` cannot reach.
- CQ-5 was ruled Important.

Severity Important. Evidence `modes/tty/observer_map_parity_test.go:35-38`, `:108-124`; `modes/tty/mapview/map_host_test.go:518`; `modes/tty/observer_map.go:98`; `06_docs/02_features/0.19.6-re-architecting/08-reports/reviewer-notes/build-CQ-code-quality.md:23-24`. Simplify/Delete? N. Action: record why the driving test is not built and which divergence stays unguarded, and present the HUM LEAD with the choice: accept the structural test, or move the host where both sides can drive it.

## 2. What does the user lose if this ships as it stands?

Nothing a user can see, as far as I can establish.
- **The staged splits are pure moves.** For each of the six pairs, the sorted removed lines equal the sorted added lines, apart from imports, package clauses and the new file-header comments.
- **A-122's four handlers only drop a command that was always nil.** The caller `Press` returns `nil` in that position as before (`modes/tty/mapview/map_model.go`, `Press`).
- **The renames change no function body.**
- **Still open:** `9b110ac5` and the staged change have no hosted CI yet, and their gate is in flight. No wall-time measurement ran in this batch; REVIEW's second `bench-pair` covers that. This batch is moves, renames and nil-return removals, so I see no performance risk.

## 3. What was cut, and is the cut recorded where the next reader will find it?

**Recorded where the next reader looks:**
- F-250 and F-251.
- D-152's lowered floors, in both the tracked mirror and the untracked ledger (`.a2dh-p10-exemptions.yml:1928`, `:1962`).
- The re-keyed `runshare` rows.

**Owed:** D-150's restatement of M6 ("0/0/0 at every close" was blind on the linter leg) goes in the re-presented BUILD report, and no build report is in `08-reports/` yet.

**Not recorded where the next reader will find them:** F1 above, and the following.

**F3. `make p10`'s new blind-leg guard checks golangci-lint only. staticcheck, which D-150 found blind too, is left unguarded, and only an A-row says so.**
- `blind` checks only the golangci-lint leg.
- A-122 (5) justifies leaving staticcheck out: "a tree that fixed them would read 0 honestly". Until that happens, a blind staticcheck passes silently, which is the failure this batch exists to close.

Severity Minor. Evidence `tools/p10floor/main.go:79-90`; `06_docs/02_features/0.19.6-re-architecting/02-analysis/rulings.md:173`, `:305`. Simplify/Delete? N. Action: require staticcheck to report RAN with at least as many raw findings as its exempted ledger rows (3 today), or file an F-row.

**F4. `docs/extending.md` still sends contributors to `broadcaster.go` for `cardLane`, which moved.**
- `cardLane` is now at `modes/tty/console/broadcaster_card.go:44`, and its `inner` at `:172`.
- `extending.md`'s check confirms only that names exist (`cmd/watchpost/extending_symbols_test.go:265`), so it cannot catch a wrong file.

Severity Minor. Evidence `docs/extending.md:270`. Simplify/Delete? N. Action: point the line at `broadcaster_card.go`.

## 4. Is there a cheaper way to get the same outcome for the user?

Yes, in two places in the new file-length check.

**F5. The file-length check also covers `third_party/go-studs`, which every other repository check leaves out.**
- That code is synced from upstream (`third_party/go-studs/sync-exclude.txt`, `patches/`).
- The check's advice for a file that passes 1,000 lines is "split it", which is wrong for a synced file. An upstream sync that grows one fails the gate on someone else's code.
- P2-11 is about watchpost's own files.

Severity Minor. Evidence `cmd/watchpost/file_length_test.go:61`, `:104`; `cmd/watchpost/testdata/long-files.tsv:17`; `cmd/watchpost/docs_test.go:228-229`. Simplify/Delete? Y. Action: leave out `third_party/` as `docs_test.go` does, and drop its row.

**F6. A file that shrinks keeps its old limit until someone edits the table by hand.**
- The check fails only when a listed file is over its row. If a file shrinks, its unused allowance can be grown back into.
- D-147 asked for baselines that ratchet the gains, and this one does not.

Severity Minor. Evidence `cmd/watchpost/testdata/long-files.tsv:4`; `cmd/watchpost/file_length_test.go:58`. Simplify/Delete? N. Action: also fail when a listed file is below its row, so the row is lowered in the same commit.

Beyond these: the union golden was re-captured in all four commits, but D-133 already retires it at SHIP. I found nothing else cheaper.

## Opinion

**Ship the batch:** re-present the BUILD report once F1 is ruled. The code is behaviour-safe and the written rulings are met. F1 is the one to fix first, because two items the HUM LEAD ruled into this batch were dropped by the agent's own A-row, without the HUM LEAD's decision and without a follow-up row. That cannot be defended to someone who did not build the release.
