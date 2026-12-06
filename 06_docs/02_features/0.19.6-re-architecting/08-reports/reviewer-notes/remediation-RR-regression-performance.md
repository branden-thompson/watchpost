# Regression and performance risk (RR): red team of 0.19.6 BUILD's remediation batch (`30ab9416`..index)

**What I checked, all read-only.** Code was run only in `<scratch>/RR/tree` (9b110ac5 plus the staged patch):
- **Every move is a pure move.** For each of the six splits I compared the multiset of lines removed from the old file with the lines added to the new one. Nothing was removed without being added again, and only the header comment and imports were new.
- **Every rename commit is a pure rename.** A word-diff of `53bfd64c`, `9b110ac5` and `442a5a01` showed only renamed tokens (`442a5a01` also adds `tools/graph`'s new figure code).
- **All 1,071 mutant anchors apply to the index.** I ran a Python harness with the file writes stubbed out.
- **The graph figures hold.** `tools/graph`'s `TestTheRepositoryKeepsItsFigures` on the final index reads every figure equal to `figures-0.19.6.tsv`.
- **The packages build on Linux and Windows.** `GOOS=windows` and `GOOS=linux` `go vet` passed on every touched package.
- **The long-files rows are exact.** Line counts against `long-files.tsv` match row for row.

## 1. Proof of no regression, by kind of behaviour

- **A frame drawn** (the card lane moved to `broadcaster_card.go`, the map feed to `map_feed.go`): the bodies are unchanged by the line comparison. `TestTheTwoTreesDeclarationsAreConserved` would also catch any edit, and its golden was not re-captured for the staged change. The console goldens back this up.
- **A key handled** (the four handlers lose their always-nil `tea.Cmd`; `menuApplied` loses its always-true bool): `Press` (`modes/tty/mapview/map_model.go:286-303`) still returns a nil `cmd` for those windows. `overlaysMenuKey` now returns a literal nil where before it returned a nil variable. The behaviour is identical. m130, m131, m134 and m205 and their killers guard it.
- **A message routed**: `Step`'s values are unexported, but the root only compares against `StepNone` (`modes/tty/observer_map.go:85`), so the compiler proves this.
- **A file written** (the radio diagnostic, the cast save, `runshare.UserCacheSubdir`): no string literal changed, and the cache paths do not depend on the package name. The union test covers it.
- **Startup wiring**: `Dress`→`WireRadio` and `run`→`runshare` are token renames. `runshare` holds no package-level state and no `init`, so the change in its import-path sort order cannot reorder initialisation.
- **A sound started, a command run**: nothing changed.

**What no gate would catch:** kill verdicts for the mutants that moved (see question 3). Every other kind is caught, by the union test, the compiler or the mutant anchors.

## 2. Test changes

Every changed test line I found is in a build-log table. `runselector_test.go` keeps `//go:build !windows` and `package main`, and its killer stays in `cmd/watchpost`, so `mutantmap`'s killer-location check holds. `file_length_test.go` is `!windows`, as D-119 requires. No assertion is weaker than its row says:
- the model sizes go 7,136 to 7,032 and 6,584 to 6,480, a tighter check;
- the graph baseline is tighter;
- `p10floor` refuses more than before;
- the parity test's planted drop and planted swap are inside the test itself.

`tools/wires`' scenario move and gcprobe's `parseExcuse` split behave the same as before. I checked the empty-platform and too-short-line branches by hand.

## 3. The mutant net

The anchors all followed their code with the mutation unchanged, and all 1,071 apply. The judging has two defects.

**F1. The new file-length check kills mutants the way the union test did before D-84.** Severity: **Important**. D-84 ruled exactly this failure for `TestTheTwoTreesDeclarationsAreConserved`, and the fix was to leave that test out of every sweep step. `TestNoGoFileGrowsPastItsLength` holds 12 files at exactly their current length, and it is not in `MUTANT_SKIP`. Fifteen existing mutants add lines to a capped file:
- six in `platform/lineup/director.go`, five in `modes/tty/router.go`, two in `broadcaster.go`, and one each in `radio.go` and `map_pane.go`;
- among them **mSC3, a kept equivalent** (it takes `router.go` to 1,245 lines against its 1,243 row).

At the sweep's `./...` step, mSC3 will read "CAUGHT [caught only against ./...]", which is what D-84 found for mAA3. A recorded mutant whose real killer stops catching it will be re-attributed to the length check. A *new* mutant in one of these files is settled by any catch (`tools/mutantmap/sweep.go:96`), so it would pass with no real killer at all.
- Evidence: `scripts/quality/mutant-verdicts.sh:323` (the skip list holds only the union test), `:296` (the `./...` step), `cmd/watchpost/file_length_test.go:30`, `cmd/watchpost/testdata/long-files.tsv:14`, `06_docs/mutants/mSC3_the_router_takes_the_model_it_did_not_handle.py:10-13`, and D-84 at `rulings.md:107`.
- Simplify/Delete? N.
- Action: set `MUTANT_SKIP='^(TestTheTwoTreesDeclarationsAreConserved|TestNoGoFileGrowsPastItsLength)$'` and extend D-84's comment to cover it. Prove it with `MUTANT_ONLY=mSC3_`, which must read SURVIVED.

**F2. The 19 re-pointed mutants have no kill verdict since they moved, and the record says they were "re-judged".** Severity: **Minor**. The tables say "the same mutations, re-judged by the commit's tier". But the commit tier and the full tier (`mutant-check`) only check that a mutant applies, compiles and is not inert. They never run its killer.
- The 19 are m130, m131, m134, m205, m385, m450, m557, m567 and the eleven card-lane mutants.
- Every batch from B2 to B9 closed with a scoped sweep. This batch has none, and D-147 schedules none before REVIEW. Without F1's fix, the next sweep would be contaminated anyway.
- Evidence: `04-development/build-log.md:3822`, `:3849`, `:3886`, `:3929-3930`; `06_docs/mutants/mutants_test.go:315-327`.
- Simplify/Delete? N.
- Action: after F1, run `make mutant-scoped BATCH_BASE=30ab9416` and record it, or reword "re-judged" to "re-vetted".

No mutant now points at code that does something other than what its name says. m450's anchor is a comment. The re-pointed mutants for the handlers keep their mutation and their meaning.

## 4. Performance

No hot path changed. The moves stay within one package, and inlining does not depend on which file a function is in. The handlers return fewer values. The model structs did not change after `442a5a01`, where the sizes were recorded.
- **Baselines re-recorded on the batch:** the graph baseline was recorded at `442a5a01`, and I confirmed it equal on the final index. The model sizes hold for the same reason.
- **gcprobe:** the four new rename rows map baseline keys forward (`Model.chartKeyMap` → `ChartKeys` → `chartBindings` chains correctly), and the three excuse rows are re-keyed with their counts unchanged at 0. Nothing is excused that was not excused before.
- **Alloc pins and speed budgets:** not re-recorded; they still hold the batch through `make verify`.
- **Looser than before, and all ratified:** the P10 floors for the deck (0.66→0.65), `mapview` (0.43→0.42, D-152) and `tools/graph` (0.61→0.56, D-148). These are not performance budgets. No performance budget was loosened.

No finding.

## 5. Concurrency and order

No change. `LockedCopy`'s body is the same; only its comment changed. RR F8's mutex is declined and untouched. None of the moved files carries a package-level variable with side effects or an `init`. The only package-level variables in new files are regexes and slices in tests (`runselector_test.go:36,67`, the parity test's lists). The deck's startup order (FillConfig, WireRadio, Attach…) is unchanged except for the rename.

No finding.

## 6. Platforms

The new production files carry no build constraint, the same as the files they came from. `private.OwnerOnly` in `radio_debuglog.go` builds for Windows. Windows and Linux `go vet` pass on every touched package. All five legs are 64-bit, so the model-size skip stays dormant. The length, run-selector, union, graph and anchor checks are Unix-only, as before. The code they guard has no OS branch.

Hosted CI has not run `9b110ac5` or the staged change on any leg yet; the cross-platform vet above is the only evidence so far.

**F3. A CI comment still names the old graph baseline.** Severity: **Minor**. The comment on `make graph` says "held at or below their e57afeaf baseline". The Makefile now uses `figures-0.19.6.tsv`. Evidence: `.github/workflows/ci.yml:107` against `Makefile:663-670`. Simplify/Delete? N. Action: update the comment.

**F4. A living doc places `cardLane` in the wrong file.** Severity: **Minor**. `docs/extending.md:270` says `cardLane` is in `modes/tty/console/broadcaster.go`. It is now at `modes/tty/console/broadcaster_card.go:44`. `TestExtendingNamesRealSymbols` checks symbol names, not files, so it does not catch this. Simplify/Delete? N. Action: correct the path.

## Opinion

**Do not ship until F1 is fixed.** The code is a faithful refactor, and I found nothing a user would notice. But the batch brings back the exact mutation-sweep defect D-84 ruled out. The next sweep would read a kept equivalent (mSC3) as CAUGHT, and it could settle a new mutant with no real killer. Once F1 is fixed and the scoped sweep in F2 is green, ship.

**Fix first: F1**, adding `TestNoGoFileGrowsPastItsLength` to `MUTANT_SKIP` at `scripts/quality/mutant-verdicts.sh:323`.
