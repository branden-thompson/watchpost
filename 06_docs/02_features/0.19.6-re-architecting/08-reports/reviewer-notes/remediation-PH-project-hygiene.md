# Project Hygiene: red team on 0.19.6's BUILD remediation batch (`30ab9416`..index)

Method: I read the diff, the rulings D-147 to D-152 and A-121 to A-123, the build log from line 3803, the ledger mirror, the Makefile and CI. I also made a clean `git clone` of `9b110ac5` into `<scratch>/clone`, applied the staged patch and ran four checks there one at a time with go1.27.4: the build, `tools/graph`'s build, the length and gate tests in `cmd/watchpost`, and `tools/p10floor`'s tests. I wrote nothing in the repository.

## 1. Is anything in the tree that should not be?

The batch's diff has no binaries, no secrets and no scratch files.

**PH-1. Nothing ignores a binary built inside a tool's directory, and the batch's first gate run tripped on exactly that.** `.gitignore:35-42` ignores only binaries at the repository root (`/dupes`, `/treelock` and so on). `go build` inside `tools/graph` leaves `tools/graph/graph`, which nothing ignores, and it was staged (`build-log.md:3813-3815`). The fix the log records is a habit: "built with `go run` or `go test` alone". The identity lint catches it, but only 47 s into a gate run.
- Severity: Minor. Evidence: `.gitignore:35`, `build-log.md:3813`. Simplify/Delete? N.
- Action: ignore each tool's own binary name inside its directory (`/tools/*/graph`, `/tools/*/gcprobe` and so on), or run `lint-identity` in the pre-commit hook.

Outside the tree but in the clone a successor inherits:
- `stash@{0}`, dated 2026-11-27, is B5-era work-in-progress on `modes/tty/map_settings.go`, a file that no longer exists (`.git/logs/refs/stash:1`).
- A worktree is still registered in scratch at `53bfd64c` (`.git/worktrees/wt4`).
- Severity: Minor. Simplify/Delete? Y. Action: drop the stash and prune the worktree once nothing is using them.

## 2. Does the build work from a clean clone, with the documented commands?

Yes, nothing found. In a clean clone plus the staged patch, under go1.27.4 as `README.md:589-607` documents:
- `go build ./...` and `go -C tools/graph build` succeed.
- `TestNoGoFileGrowsPastItsLength`, `TestTheThreeGateListsAgree` and the run-selector tests pass.
- `tools/p10floor`'s tests pass.

I did not run `make verify`; the brief forbids it.

## 3. Are the gates the project claims to run actually run, on every path?

The new file-length check is reached on every Unix leg: `make race` runs `./...` and the docs lane runs `go test ./...`. It is built `!windows`, as D-119 rules.

**PH-2. P10's linter leg never reads `tools/graph`, yet `make p10` reports 0 live.**
- The latest report says so itself: `dist/p10.json` has `nested-modules SKIPPED: 1 nested go.mod NOT analyzed by ./... legs: tools/graph`.
- `tools/p10floor/main.go:79-85` checks only the golangci-lint leg's total, so the skip passes silently.
- `make lint` does reach `tools/graph`, but under `.golangci.yml`'s default linters, which have no funlen, gocyclo or gochecknoglobals.
- Result: P10-04 and P10-06 have never judged the graph tool. The batch added code to it, including a new package-level table, `tools/graph/index.go:116` (`interfaceMethods`). The same kind of table in `tools/gcprobe` carries a ratified per-file row (`06_docs/p10-ledger.md:289`).
- D-148 re-ratified `tools/graph`'s density (`p10-ledger.md:212`), which reads as if P10 covers the module. Only the density count reaches it.
- Precedent: 0.19.0 D-268 had go-ionomaps declare its nested tool a root, with the HUM LEAD's approval.
- Severity: Important. Evidence: `tools/p10floor/main.go:85`, `tools/graph/index.go:116`, `p10-ledger.md:212`. Simplify/Delete? N.
- Action, a recommendation to the HUM LEAD: declare `tools/graph` a Go root in `.a2dh.yml`, with its findings fixed or brought for ratification; or have `p10floor` refuse an unratified `nested-modules SKIPPED`.

**PH-3. `p10floor`'s blind-leg guard is "read more than zero", so a partly blind leg passes.**
- `tools/p10floor/main.go:85` refuses only `0`. I fed it a report whose leg read `1 raw finding(s)`; it exited 0. The real leg reads about 115.
- The linter's version is not pinned by the repository. D-150's "pinned v2.15.0" (`rulings.md:173`) is a binary in a shared `~/go/bin`. `Makefile:740-750` neither checks the version nor records it, and the report carries none.
- The caps (F-251) mean each run reads a random subset. F-251's reason, "no subset can fail the gate" (`06_docs/follow-ups.md:120`), holds only for today's ratified tables. A new global in a file with no per-file row is judged only if it falls inside the subset that run reads.
- Severity: Important. Evidence: `tools/p10floor/main.go:85`, `Makefile:742`, `follow-ups.md:120`. Simplify/Delete? N.
- Action: have `make p10` assert golangci-lint's version against a pin, and hold the raw count to a floor (for example, at least the in-scope linter-driven ledger rows) rather than to more than zero. Until the harness's caps are 0, correct F-251's reason.

**PH-4. M3's comparison against `e57afeaf` has lost its instrument.**
- `Makefile:665-666` says "M3 measures against figures-e57afeaf.tsv". No code reads that file any more.
- `graph check` against it now fails: the new figure "map exports no file outside reads" has no row there, and `tools/graph/main.go:244-246` fails any figure missing from the baseline.
- Both baselines carry the same header (`tools/graph/main.go:202`), which names B0.12 and not the commit each was recorded on.
- Severity: Minor. Evidence: `Makefile:666`, `tools/graph/main.go:244`. Simplify/Delete? N.
- Action: give `figures-e57afeaf.tsv` the figure, or make it report-only against that file, and add a recipe for M3. Stamp each baseline's header with its commit.

**PH-5. The file-length check does not tighten when a file shrinks.** `cmd/watchpost/testdata/long-files.tsv:4` lets a row stay above its file's length, and `file_length_test.go:65` flags a row only when its file is gone or back under 1,000 lines. A file can shrink and then grow back to its old row. D-130 asks for "every file at or under its size".
- Severity: Minor. Evidence: `file_length_test.go:65`. Simplify/Delete? N.
- Action: fail when a row exceeds its file's current length, so the row comes down in the same commit.

## 4. Is anything named as owed that has quietly stopped being true?

**PH-6. D-150's "the cap goes to the harness project" has no record of delivery.** F-251 is filed in watchpost's own follow-ups with the harness as its owner (`follow-ups.md:120`). Neither the ruling (`rulings.md:173`) nor the log (`build-log.md:3826-3853`) says it was sent.
- Severity: Minor. Simplify/Delete? N.
- Action: record where and when it was sent, or list it as still owed.

Otherwise clean. The batch adds no TODO or FIXME. I found no ledger row keyed to a symbol that moved: no table and no ledgered function sits in the five new files. Mutant anchors resolve in the staged tree for every mutant that targets the split files.

## 5. Does the record say what happened, or what somebody intended?

**PH-7. Three of the record's "after" sizes are not the tree's.** `build-log.md:3902-3904` and A-123 (`rulings.md:306`) give `setup.go` 971, `gcprobe/main.go` 937 and `gates_test.go` 762. The staged files are 970, 936 and 759, which is the "before" figures (1,024, 1,294, 1,029) minus the staged deletions.
- Severity: Minor. Simplify/Delete? N. Action: re-measure before the commit.

**PH-8. The map's re-ratified floor rests on a count the record does not reconcile.** D-152 (`rulings.md:175`) and the ledger row (`p10-ledger.md:211`) say twelve functions moved and the measured set went from 456 to 476. `map_feed.go` holds 12 functions and 2 function literals, so 6 to 8 are unaccounted for. The row's previous floor reads "over 452" while D-152 says "over 456". The HUM LEAD ratified a figure whose derivation is not shown.
- Severity: Minor. Simplify/Delete? N.
- Action: attach a2dh's changed-function list from before and after the move.

**PH-9. Two statements stand as fact that the batch's record does not support.**
- `00-REQUIRED-READING.md:95` says "hosted CI green on all five platforms … on every commit since". The remediation section records no hosted run on `442a5a01`, `7baf4596` or `53bfd64c`, and the brief says the run on `53bfd64c` is still in progress. A push of several commits runs CI on the tip only.
- No `make p10` result is recorded on any of the batch's committed trees (`build-log.md:3826-3853`); only D-151's dry run in a scratch worktree is. Every earlier batch recorded "0 live, 0 unmatched, 0 unratified" at its close.
- Severity: Minor. Simplify/Delete? N.
- Action: give each commit its CI run ID, or say "not run"; record `make p10` on the batch's close.

**PH-10. The BUILD report that D-147 answers is not in the tree.** D-147 (`rulings.md:170`) rules on "the BUILD report as presented". `08-reports/` holds `discover-report.md` and `plan-report.md` but no build report, so what was presented and what was reversed cannot be read.
- Severity: Minor. Simplify/Delete? N.
- Action: file the report as presented, or state that phase reports are filed only once approved. That is the HUM LEAD's choice of layout.

## Opinion

**Ship the batch to its gate and the re-presentation, on one condition: PH-2 and PH-3 go to the HUM LEAD first.** The code-side hygiene is clean: the moves are whole declarations, the anchors follow them, and the build works from a clean clone. But the batch's main claim is that D-150 made the P10 linter leg "seen again", and that leg still never reads one module and can pass on a partial read.

**Fix first: PH-2.** Bring `tools/graph` under P10's linter leg, or have the skip ratified, before "`make p10` 0 live" is restated anywhere.
