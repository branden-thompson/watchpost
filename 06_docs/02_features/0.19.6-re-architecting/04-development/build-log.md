---
title: "0.19.6 re-architecting — BUILD LOG"
date: 2026-11-16
phase: BUILD
sev: SEV-0
status: "In progress: one entry per batch commit, in order"
---

# Build log

Each entry names its plan items (`implementation-plan.md`), what changed, how each instrument was seen
failing before it passed, and the gate it landed on. Each push's remote ref is recorded (A-33).

## B0.1 and B0.2: the sweep's killers, the comparator, the scoped sweep

**What.**
- **The killer record (A-2, H-4).** `make mutant-verdicts` reads its killers through
  `go run ./tools/mutantmap killers`: the release's own record when it exists, else the newest
  `since-v*.log` by the version in its name, so `since-v0.19.10.log` follows `since-v0.19.5.log`. The
  sweep's log names the record it read. A record the sweep is told to read and cannot find stops the
  run at once (`scripts/quality/mutant-verdicts.sh`).
- **`MUTANT_LIST`.** The sweep judges exactly the mutants a file lists, and refuses one the corpus
  lacks. A listed run, like a `MUTANT_ONLY` run, records no timings.
- **`tools/mutantmap`.** One tool, three answers, each from git:
  - `sites <rev>`: where each mutant edits, found by running the mutant with its read served from the
    commit and its write caught, so the corpus has one parser, the harness's own. At `e57afeaf` all
    1,058 locate; five sit outside a function (three in the `Makefile`, one in the release workflow,
    one in `modes/tty/doc.go`). The baseline is committed as
    `06_docs/mutants/verdicts/anchors-e57afeaf.tsv` (A-30).
  - `derive -base <rev>`: the batch's re-vet list (A-11, A-30): mutants whose anchor's file or
    function changed, whose last killer's declaration changed, whose own file changed, and new ones.
    From `e57afeaf` to this branch it derives none, since only documents changed: 51 s over the
    corpus.
  - `compare`: a scoped sweep against the baseline record: the derived list judged exactly, each class
    and killer kept (by package and name), each anchor where the batch's maps say it went.
- **`make mutant-scoped BATCH_BASE=<rev>`** (D-30): derive, sweep with A-3's killers, compare, clean
  the build cache, never promote. Its verdict is the comparator's, because the sweep exits 1 for the
  seven kept equivalents that survive by ruling. Listed in `gates_test.go`'s exempt table.

**Seen failing first.**
- `tools/mutantmap`'s tests plant each loss in a throwaway repository: a mutant not judged, one judged
  but not derived, a catch lost, another killer, an anchor that moved function, a killer that moved
  package, and the same moves passing once the maps name them. The first run failed on two of them,
  a missing-file message git words two ways and a map that moved a test file's staying tests, both
  fixed before the tool was used.
- `TestTheSweepRefusesInputsItCannotHonour`: the committed script, given a missing killer record,
  reported only "no mutant matches" and said nothing of the record; the edited one refuses it by name.
  The list case was not run against the old script, which does not read `MUTANT_LIST` and would have
  started a full sweep.
- A smoke run on two mutants: m105 CAUGHT by `TestTheNextCardIsBuiltWhileThisOneReads`, m16 SURVIVED
  (a kept equivalent); the sweep exited 1, the comparator 0, as the target now reads it.

**P10.** `make p10` found one live finding, a scanner loop with no visible bound in
`tools/mutantmap/sites.go` (P10-02); it reads the driver's lines by `range` now. Then 0 live, 0
unmatched, 0 unratified.

Landed as `b1327208` on a full gate (2,152 s, green); pushed to `feature/re-architecting` on GitHub.

## B0.3: the quiet guards made loud

**What.**
- **`declset.Tree`, `SourcePaths` and `TestPaths`** walk a package and every package below it, testdata,
  hidden directories and nested modules left out. 18 structural rules that walked one directory now
  walk their tree, rooted where they were written: the two `runtime.GOOS` and voice-spec rules, the
  geodata loads, the debug tag, the power report, `startSynth`'s seam, the reachability walk, the
  program's model, the ZIP identity, the zone seeding (`app`); the held clock, the zone write, the map
  modes, the map tests' sockets, the colour literals, the vision ramps, the reply routing and the
  power reader (`modes/tty`). Each that had no floor has a fixed one now: 213 test files, 72 map test
  files, 48 map files, 160 production files.
- **`TestNoStructuralRuleScansOnlyItsOwnDirectory`** (`cmd/watchpost`) fails any test under the two
  trees that walks `"."` by `os.ReadDir`, `declset.Files`, a local glob, or a list that starts with one.
- **The file-map test derives its packages:** every package under `app` and `modes/tty` carries a
  `doc.go` with its file map, the two of today the floor.
- **`property`, `vet-tags`, `quality-bench` and `test-platforms`** name `./...` trees, and
  `property`'s tests are anchored by name. A `-run` that matches nothing passes empty, so
  `TestThePropertyGatesTestsExist` fails when a test the recipe names is declared nowhere under the
  tree it is run over. The first form checked in the recipe that each test printed PASS; the gate
  oracle runs every recipe with its tools stubbed to prove a gate can fail, and a stubbed `go` prints
  no PASS, so that `verify` FAILED (exit 2, 248 s, row kept) with `TestEveryRequiredGateCanFail`,
  `TestVerifyCanFail`, `TestEveryControlIsReached` and `TestNoFileSilencesARequiredGate` calling
  `property` unjudgeable. The check moved into the Go test, and the recipe is a plain `go test` again.
  The next `verify` FAILED too (exit 2, 387 s, row kept), at `dupes`: the pinned-set comparison in
  `tools/wires` was the same 65-node shape as `declset.Diff`. It calls `declset.Diff` now.
  `quality-bench` covers every benchmark in the two trees, benchstat pinned to the installed
  `v0.0.0-20261009192801-be2c69fb417e` (D-28).
- **TG-6's three export-sensitive checks.** `wires` reads `Num<Set>` as a sentinel too, and pins its
  17 closed sets (TG-6 counted 13; the tool finds 17), so a set that vanishes fails. The reply guard
  judges exported messages too, each named with the routing that delivers it, and fails on an excuse
  for a type that no longer exists. The band-writer check matches a construction under any qualifier.
- **`scripts/quality/p10-unmatched.sh`'s header** says its prefix rule for density rows is its own; the
  tool matches the exact directory (D-31).

**Seen failing first.**
- The new check listed all 18 rules before they were re-pointed, and passes after; its detector
  finds its five planted shapes.
- `wires -self-test` with the old lower-case-only sentinel: the planted `NumModes` scenario FAILED;
  with the change it passes. The file was restored by copy.
- The band-writer check with the old `tty`-only qualifier: its planted `deck.TickerBreakingMsg{}`
  control FAILED; restored by copy, it passes.
- `TestThePropertyGatesTestsExist` with the recipe naming `TestNoSuchPropertyTest`: FAILED, naming it;
  the recipe restored by copy, it passes.

**P10.** `make p10` shows no live finding, but two density rows now fire with no floor stated
(D-277): `platform/declset` measures 1.00 over 5 changed functions and `tools/wires` 0.20 over 5.
Writing a floor changes the ledger, which only the HUM LEAD ratifies. The HUM LEAD ratified both
and writes them into the ledger (D-34); the regenerated mirror lands with the commit after the edit.

Landed as `4d948def` on a full gate (2,129 s, green), after the two failed runs above; pushed.

## B0.4, B0.9 and B0.10: the TestMain ground, the import layers, the citations

B0 lands in five commits rather than the plan's four: this one carries the three lighter items, so a
failure here does not hold up the inventory, the order tests and the lock check (one more full gate).

**What.**
- **B0.4.** `modes/tty/internal/ttytest` holds `Main`, which pins the zone to UTC; `app/internal/apptest`
  holds `Main`, which gives a run its own config and state directories. Both are imported by test files
  only. `modes/tty`'s and `app`'s `TestMain` call them; `app`'s applies `WATCHPOST_TEST_GOOS` first, as
  D-24 asks of every package whose code reads the platform seam.
  `TestEveryPackageUnderTheTwoTreesCarriesItsParentsTestMain` (`cmd/watchpost`) holds every package with
  tests under each tree to its helper, and the GOOS rule; the two packages with tests at B0 are its
  floor. Each new package carries a `doc.go` with its file map, which the derived file-map test holds.
- **B0.9.** `scripts/lint-imports.sh` holds the 0.19.6 layers: `modes`, `platform` and `domains`
  never import `app`; `platform` never imports `modes`; the deck and the map data never import each
  other; `ttytest` and `apptest` have test importers only. Each rule refuses a planted file in the
  self-test, 13 controls in all.
- **B0.10.** AP-CITE-01 keys a file under `app` or `modes/tty` by the tree's root (`tools/authoring`,
  `citeKey`), so a comment moved below the root keeps the citations its tree carried at the base, and
  a new bare ID still fails. "`git log` on the file" reads `git log --follow` in
  `docs/where-things-happen.md` and `06_docs/ids.md`. The docs' symbol check resolves a bare file name
  only when one file has it: it found four bare names in `docs/extending.md` that already named two
  or three files (`report_test.go`, `themes.go` twice, `settings_kept_test.go`), now given their
  directories.

**Seen failing first.**
- The TestMain check on the committed `TestMain`s: both reported as not calling their helper; and its
  planted package without one.
- Every new import rule refused its planted file in the self-test.
- The authoring self-test's moved-comment specimen: MISSED on the committed `cite.go`, which looked
  the comment up under `app/internal/deck`; caught after.
- The bare-name rule: four real ambiguous names in `docs/extending.md`.

**P10.** The two new packages fire P10-05 at 0.00 (`ttytest` over 1 changed function, `apptest` over
2): each sets the zone, the directories and the exit, with no state worth a check, and none is added
for the count (0.19.5 D-27). Their density rows go to the HUM LEAD in this batch (D-31).

Landed as `fc39a8a7` on a full gate (2,899 s, green); pushed. The two rows are ratified (D-35); the
HUM LEAD adds them to the ledger with D-34's floors.

## B0.5, B0.8 and B0.11: the inventory and the union, the order that must not move, the shared lock

**What.**
- **B0.5.** `tools/testinv` records app's and modes/tty's tests and subtests with their outcomes from
  `go test -json` (`run -mode plain|property|race`), and compares a run with the committed baseline
  through the batch's move map and its reviewed renamings (`compare`). `make test-inventory` runs the
  three modes; it is the third exempt probe (D-36). The baseline in `06_docs/testinv/` is captured at
  B0's close. `TestTheTwoTreesDeclarationsAreConserved` (`cmd/watchpost`) holds every top-level
  declaration under the two trees, 3,319 at B0, with a hash of its tokens, comments and layout
  dropped and a split package's qualifier dropped, against `cmd/watchpost/testdata/union-decls.txt`:
  a move changes none, and a prep commit re-captures it with `-update-union` and lists the diff in the
  changed-line table.
- **B0.8.** `TestThePostUpdateStepsRunInTodaysOrder` holds `Dashboard.update`'s twelve steps, in order,
  each once; `TestANonMapMessageStillReasksAStaleSnapshot` drives GP-3's re-ask through
  `Dashboard.Update` on a message the map does not answer. `TestTheMapLayersKeepTheirOrder` pins the
  thirteen layers' registration order (PB-4). `TestTheMessageTypesArePinned` holds the 45 `Msg` types
  the two trees declare (R8).
- **B0.11.** `TestNoSectionUnderTheSharedLockTakesItOrLeavesItsPackage` finds the 25 sections under
  `livePipelines.mu` (its floor) and follows each one's static calls through the tree. It fails on a
  function reached that takes the lock again, on a call that crosses a package of the planned map,
  with no `…Locked` allowance (A-32), and on a `…Locked` function that takes the lock. A call through a
  func value passes only for the four values design AP-3.5 records, keyed by their declaration, five
  rows, and a row no section reaches fails as stale. The planned map is
  `app/testdata/sharedlock/planned.tsv`: package map §2's AS Map I, file by file, with A-23's four
  changes and design AP's 108 method rows. A file it does not place fails; it is deleted once B7 lands.
  `TestCommitAndStopAllFinishUnderTheSharedLock` runs commit, the bed's hooks, the fragment hook and
  the transmitter's re-station 200 times each, together, then `stopAll`. Its 2 s bounds progress, not
  the run (A-35): the paths' own work outside the lock, the pool scan and the config writes, takes
  3.4 s.

**Seen failing first.**
- **The union check.** A statement planted in `everyTick` failed it. A comment planted there passed.
  The first version hashed the printed source, which keeps comments, so it is now the tokens. Its
  controls hold the tokens' rules: a split qualifier, a comment and a blank line do not count, and
  another package's qualifier and a statement do.
- **The B0.8 checks.** The message pin reported a planted `plantedMsg`. The layer order failed on a
  swapped pair. The post-update order and the re-ask failed on edits to `dashboard.go`.
- **The lock check.** The planted fixture fails each of its four rules. In the tree, a call to
  `currentPool` planted in `setWatch`'s section was reported as a deadlock. A `…Locked` method planted
  in the deck's file and called there was reported as a crossing.
- **The two lock tests and mDL1.** Both are killed by the new vetted mutant `mDL1`
  (`06_docs/mutants/mDL1_commit_takes_the_shared_lock_again.py`), which plants a second lock in
  `commit`'s section; the deadlock test fails in 4.1 s with every goroutine's stack. `mDL2` needs
  the deck's `StopProducer`, so it is written and vetted in the deck batch (design AP-3.6).

**P10.** `tools/testinv` is at the density floor with checks that catch something. The comparison
fails two baseline tests mapped onto one key: without that check, a merge read the second as kept
and reported nothing (`TestCompareFailsTwoTestsMergedOntoOne`). An inventory with an unknown outcome
or a key listed twice is refused, and a run that records no test fails. Each check was seen failing
with its guard removed. Its stream reader ranges over lines rather than looping on a scanner (P10-02).
B0.10's `citeKey` measures `tools/authoring` under its stated floor; the floor is restated by A-36.
The live findings are the two test-support rows the HUM LEAD is adding (D-35).

**What the walk cannot see.** A method call on a value whose type it cannot read resolves to the
tree's methods of that name. When the tree has none, the call resolves to nothing, so a func field
on such a value goes unseen. The deadlock test runs the paths that would hide one.

Landed as `b531111d` on a full gate (2,184 s, green); pushed.

## B0.6's router trace and B0.13: the trace in its new form, the record, the floor

B0's fifth commit. B0.6's `app` trace, `TestTheDeckIsTheSameUnderRandomActs`, is the next commit's:
it drives the deck's act surface over a player and a synth that run on goroutines of their own, and a
byte-identical record of that needs its own harness work.

**What.**
- **B0.6, the router trace** (design CK-6, A-29, A-38). Each step is
  `<seed>.<step> m<index> surface=<n> cmd=<description> frame=<sha256>`, and nothing prints a Go type.
  - The Dashboard is built with a real map: the embedded basemap, offline feeds, a Settings save that
    records, a Propagation update that answers at once, and the map's ticks through `heldTicks`.
  - The alphabet is widened once: the map's keys, Propagation's, Settings', and `ctrl+b` / `ctrl+o`.
    The old trace had never reached the console.
  - Bubble Tea's timers and combinators are named; every other command is run and named by its
    reply's index in `traceReplies`, the reply fed back once.
  - Four walks on fixed seeds start from the dashboard, the map, the map in Propagation and the
    console, each place held to a fixed floor of frames.
  - The golden, 1,200 lines, was re-recorded on production code identical to `e57afeaf` (only the two
    test-support packages differ). It is on B0's list of re-recorded goldens.
- **B0.13, the record.** `releaseRecord` points at 0.19.6; the requirement checks and the FR-7 test
  read 0.19.0's record (A-37). The rulings check takes a bare suffix, a planned name and a fixed list
  of whole-file claims, and fails on a listed claim its row dropped. The 16 line citations in the
  brief, the architecture and the plan are now symbols.
- **B0.13, the floor** (D-12). `make vuln-floor` runs `govulncheck` under the toolchain `go.mod`
  names, as a plain recipe: a first version as a shell script was refused by the shell ledger's
  test, since a new script needs a ruling and this one is not necessary. It is required in
  `verify`, in CI and so in the release job. The floor is now go 1.26.11, `README.md`'s build section
  restates it, and the CHANGELOG has an `[Unreleased]` entry.

**Seen failing first.**
- **The router trace.** It failed at line 305 with zoom-in's `+` binding removed. It is
  byte-identical over three plain runs and under `-race`.
- **The reach floors.** Uniform draws showed Propagation in 0 frames and failed them, which is why
  the walks exist.
- **`vuln-floor` at go 1.26.10.** It found GO-2026-6859 reachable in `net/http@go1.26.10` (fixed in
  1.26.11) and failed. At 1.26.11 it found nothing.
- **The record checks.** On 0.19.6 they reported nine rows that name a whole file, and a plan
  citation of a file B3 creates.

**The gate, throttled from here on.** The first full gate on this commit was stopped at 33 minutes, in
`mutant-check`, by the HUM LEAD's direction: at Go's default parallelism (every package and every
thread on all 18 cores), with the machine's endpoint scanner reading each compiled test binary, the
load average reached about 50 and other applications shut down from power use or CPU temperature. A
stopped run writes no row to `06_docs/verify-runs.md`, so it is recorded here. A second run, under
`nice -n 19` with `GOFLAGS=-p=6`, was stopped too, at load 84 in `mutant-check`.
`TestEveryMutantAppliesAndCompiles` copies and compiles the whole tree once per mutant, 1,059 times,
four lanes at once, each lane's build taking its own `-p`. Every heavy run since is under macOS's
background priority, `taskpolicy -b nice -n 19` with `GOFLAGS=-p=2` and `GOMAXPROCS=4`: the
efficiency cores only, at low power, with the disk throttled. That changes the scheduling and not the
gates, so a run takes longer.

## B0.14: the testing infrastructure (D-37 to D-39)

The gate ran this machine into shutdowns (above), and the HUM LEAD asked for tests as effective,
using less, with full checks well inside 18 hours. The mutant check was about three quarters of every
gate: other gates ran 6 to 7 minutes before it began. Three rulings followed, one at a time. This
commit lands before the B0.6/B0.13 commit above, set aside as a patch until it does, so that commit
is gated by the new commit gate.

**What.**
- **D-37, the mutant check by overlay.** `judge` copies only a mutant's one target, runs the mutant
  there, and builds and vets with `-overlay` in the real tree. Every unchanged package is a cache hit,
  and the about 56 MB copy per mutant, about 59 GB written a gate, is gone. A target outside the tree
  is refused before the script runs. A script that writes to the real target is ESCAPED, a verdict the
  copy never returned. `TestEveryMutantAppliesAndCompiles` fails if `git status` differs after the
  corpus.
- **D-38, two tiers.** `MUTANT_SCOPE` is `commit` for `make verify`: `inScope` selects the mutants
  whose package, or a package it or its tests import, holds a changed file, a changed script, and every
  mutant on a change to `go.mod` or `go.sum`. `make verify-full` runs the same gates with
  `MUTANT_SCOPE=full` under its own lane in `06_docs/verify-runs.md`. CI's mutant step and the release
  job run full. On this commit the scope selects 0 of 1,059 (no product package changed); a probe line
  in `app/every.go` selected 161.
- **D-39** is the full sweep's GitHub workflow, written before B9 needs it.

**Seen failing first.**
- **`TestTheJudgeGivesEachVerdict`** on a throwaway module: the copy-based judge read the planted
  escape as INVALID, and its target can be an absolute path. With the overlay judge, all seven cases
  give their verdict.
- **`TestTheCommitScopeSelectsWhatAChangeReaches`**: with the test-import half of `reach` removed, it
  missed the mutant reached only through a test.

**Measured.**
- **A spike on 3 mutants** on the efficiency cores: 14 to 16 s each by copy, 7 to 8 s by overlay, and
  27.5 against 19.3 CPU-seconds for the widely imported `platform/render`.
- **The whole corpus by overlay**: `make mutant-check` exited 0 in 4,466 s, all 1,059 applying and
  compiling as on the last green gate, the tree unchanged. That ran on the efficiency cores at the
  lowest priority, never above 8 cores, against 1,907 to 3,512 s on every core at full power by copy.

Landed as `c68777a4` on `make verify-full` (6,803 s, green, the whole corpus); pushed. The B0.6/B0.13
patch was then applied back over it, its one conflict in the Makefile (`vuln-floor` beside
`verify-full`) resolved by keeping both.


## 2026-11-17: the P10 ledger at D-34, D-35 and A-36

The HUM LEAD approved the ledger edits ("Ledger edits approved") and vetoed none of A-34 to A-38 ("No
vetos at this time, will likely be contingent on UAT phase(s)").
- **D-34.** `platform/declset` carries "FLOOR 1.00 over 5 changed functions" and `tools/wires` "FLOOR
  0.20 over 5", each measured 2026-11-16.
- **D-35.** `modes/tty/internal/ttytest` and `app/internal/apptest` have their rows, FLOOR 0.00 over 1
  and over 2 changed functions.
- **A-36.** `tools/authoring`'s floor reads "FLOOR 0.25 over 4 changed functions".

`make p10` on the efficiency cores: the check found no live finding, every in-scope row matched one,
the 5 density rows in the diff stand at or over their floors, and all 167 rows carry a ratified date.
The mirror, `06_docs/p10-ledger.md`, is regenerated at 167 rows and committed with this entry.

## B0.6's app trace: `TestTheDeckIsTheSameUnderRandomActs`

`app/deck_trace_test.go` drives the act surface the entry point hands out (design AP-7.2) with four
fixed seeds of 150 acts each, and records every act's events, effects, reports, published messages,
voice calls and MasterControl's state, one block an act. The golden, `app/testdata/deck_trace.golden`,
is recorded on code identical to `e57afeaf`: since then B0 has added test support only (`apptest`,
`ttytest`, `platform/declset`, the shared-lock fixture). The harness's choices past the design's
words are A-39.

**Seen failing first.** The first recording never settled: a scripted read that came home at once
played the whole line-up inside one act, 10,000 steps. A read now stays on the air until the clock
moves. With `DropCard` emptied by hand, the trace fails at the first `drop` act; the file was
restored by copy.

**Measured.** 5,603 lines, 365 KB, in 1.6 s on the efficiency cores. The record is identical over 30
runs, and over 3 under `-race`. Its first form was 1.5 MB and `TestNoTrackedBinaries` refused it: a
card's id is its place's coordinates, and the proposals and the line-up were said in full after
every step. Cards are named by their place in the pool now, and a list that has not changed is said
`(same)` (A-39, point 6).

## B0.7, the pins: the comparator, its baseline, the three outside the gate, three new pins

Every pin `make alloc-budget` runs reports through `internal/allocpin`, one line a measurement, and
the recipe writes `go test -json` to a file that `tools/pins` reads, holding each to
`06_docs/perf/pins-e57afeaf.tsv`: 50 pins, each one's range over 10 clean runs, on this tree, whose
product code is `e57afeaf`'s. Any count above the range fails, any byte figure more than 0.1 % above
it, a baseline pin with no measurement, a measurement with no row, a test that reports none, and any
failed test or build in the stream. Its form past the plan's words is A-40.

**The three outside the gate (PB-7).** `TestEveryRaceSkippedPinIsInTheAllocBudget` fails a test that
skips under the race detector and measures allocations when alloc-budget's pattern misses it. On the
old pattern, `'AllocBudget'`, it named exactly PB-7's three: the Router's cost over the Observer, the
layout once a view and key, the running order's rows. They are named in the selector now. The pin
count's floor is 21.

**Three new pins.** A beat with Settings open, 2,642 allocations and 870,681 bytes: sixteen times
the idle beat, its frame laying out every tab's groups to measure the window's width. Recorded, not
cut (0.16.0 D-53). `Update` with the map open, 15 and 9,512. Time to tone, 183 to 185 allocations
(A-17's 185), its bytes not held.

**Made to repeat before the baseline was taken.** The first 10 runs showed the beat with Settings
open moving 0.4 % in bytes, and time to tone 0.2 %, both past the 0.1 % the comparator allows, so a
later run would have failed by chance. The beats now average a fixed 100 beats, which brought the
Settings beat to 0.08 %. A takeover's goroutines allocated inside the next run's window: the tone pin
now waits for them, and its count holds at 185 where it read 186. Its bytes still fell run by run,
21,726 to 21,680 over ten minutes, and its fixture is declared at the wall clock, so its count alone
is held.

**Seen failing.** The comparator on planted streams: a rise of one allocation, bytes past 0.1 %, a
fall (passes, said), a pin unmeasured, a row missing, a label twice, a test with no pin, a failed or
skipped test, a broken build, another platform (checked and said), another Go (fails). On the real
tree, one escaping 64-byte allocation planted in `advanceTicker` failed seven pins, `MAKE_EXIT=2`,
among them the idle beat at 169 allocations, which its own budget of 176 lets through. The file was
restored by copy. `make alloc-budget` on today's tree: "50 pin(s) held to the baseline, 0 fell".

**What the gates found.** The first form piped the run into the comparator, and
`TestEveryRequiredGateCanFail` showed `make alloc-budget` exiting 0 with only its `go test` red: a
pipe's exit is its last command's. The run goes to a file now. `TestEveryControlIsReached` asked for
the comparator's own control: `make pins-selftest` judges the committed baseline, every pin at its
maximum passing and six planted faults each failing, and is on all three gate lists.

**Measured, on the efficiency cores.** One alloc-budget run is about 45 s.

## B0.7, the rest: what the compiler decides, the models' sizes, the paired wall time, startup

**The compiler probe.** `tools/gcprobe` keys every escape to the heap by package, function and type,
and every inlined call by caller and callee, over the packages the binary links under `modes/tty` and
`app`. Its baselines are recorded on `e57afeaf` in a worktree, and `TestTheTreesKeepWhatTheCompilerDecided`
holds the tree to them: today's tree matches exactly, 4,001 escapes and 7,208 inlined calls.
`modes/tty`'s 4,040 inlined calls are PB-3's figure from DISCOVER, and `Router.Update`'s one escape of a
`Router` is PB-2's box at `router.go:463`. The form past the plan's words is A-41.

**Seen failing.** On a planted module with the repository's layout: a model moved to the heap fails
as a new escape of its type; a method marked `//go:noinline` fails as a lost inlining; a renamed
function fails until a `-map` carries it. On the real tree, `Router.View` planted to keep a pointer
to its model failed as `escape modes/tty | Router.View | Router`, and as one more escape of the type
`Router` across the trees. Restored by copy.

**Getting the types right.** The first record typed 331 of 2,839 keys. The compiler names a file
relative to the directory it builds in, and the probe joined that to a relative directory while it
indexed files absolutely. And the compiler places a binary expression at its operator, a call at its
bracket. The probe now makes the directory absolute, takes the innermost expression whose text is the
compiler's or that its position anchors, types a name only when it is a variable, and skips a
builtin's name for its call: 63 keys of 1,991 are left in the compiler's own text.

**The models.** `TestTheModelsAreNoLarger` holds Router, Dashboard and Broadcaster at PB-2's 7,136,
6,584 and 472 bytes. A field planted in `Broadcaster` failed both it and `Router`, which holds the
console by value.

**The paired wall time.** `make bench-pair` runs D-28's two pairs against a base commit and judges
them with benchstat at its pinned version. On planted arms through that benchstat: 5 % slower in both
pairs fails, in one pair alone passes, a benchmark that moved package keeps its pair, a base
benchmark with no pair fails, and a name two packages declare is refused. It is local and
HUM LEAD-run, declared `unlisted` with its reason.

**Startup and binary size at BUILD's open**, from `e57afeaf` built by `make build`:
32,732,082 bytes, PB's P-11. The inits take 11.5 to 12.4 ms in all over five runs, `platform/render`'s
about 7 ms of it; `modes/tty`'s init is 0.046 ms and 73,824 bytes, `app`'s 0.014 ms
(`06_docs/perf/startup-e57afeaf.txt`).

**What the gate found.** The first `make verify` failed in `race` after 1,359 s:
`TestThePublishedTreeNamesNoPersonOrMachine` read the toolchain's directory in the module cache, its
name, an at sign and its version, as an email address in both baselines. A file from the module cache
is keyed without its version now, the standard library as `std/`, so an upgrade renames no key
either, and the baselines were recorded again on `e57afeaf`: the same 4,001 escapes and 7,208
inlined calls.

**Three density rows, ratified (D-40).** `tools/pins` 0.84 over 19 functions, `tools/gcprobe` 1.00
over 32 and `tools/benchpair` 0.54 over 13, against P10-05's 2.0: development tooling never linked
into the binary, its checks where a broken input would read as clean. The HUM LEAD: "ratified; we
never inflate density with unnecessary assertions." The rows are in the ledger and its mirror.

## B0.12, the graph tool: M3's figures, rebuilt and reproduced on `e57afeaf`

`tools/graph` type-checks `modes/tty` and `app` with their tests and resolves every use to its
object, wherever it is declared. The scratch tool PLAN used saw only uses within a package
(CQ F-17). Its form past the plan's words is A-42.

**Reproduced on `e57afeaf`.** `Dashboard`'s 752 methods in 68 files (receiver `Dashboard` or
`*Dashboard`); the map's reach 72 (60 fields), Settings' 102 (93), the console's 13 (7); the map's
reach by type 93 (43 `Dashboard`, 21 `Config`, 20 `mapChoices`, 6 `setupState`, 3 `uiChoices`: members
declared outside the map's files); MS-7's 408 test functions in 86 files, 288 C3 and 120 C4. And `app`'s
unexported crossings under the planned map, 283, recorded for the first time.

**What did not reproduce, and the rulings.** The hub's fan-in is 70 counted across packages, which
the brief asks for: `app/dashboard.go` uses `tty.Dashboard`, and the scratch tool could not see it.
D-41 made it 70, the target 40. Settings' 102 reproduces only under JN's keying, a field by its bare
name. The agent first measured 103 by an object keying that was wrong, and D-42 was ruled on that
figure; by object the figure is 124, `Config` and `UIPrefs` mirroring 22 field names, and D-44
replaced D-42 with JN's keying, D-27's targets standing. MS-7's 408 needed the 2b plan's own
symbols, from `crossings-MS.tsv`: the four that go to the kit leave the map's side, the root
symbols that move join it. Its C3/C4 rule was in the lost `classify_tests.py`; MS-7's words applied
literally disagree on 127 of the 408. The committed boundary holds as data (D-43): the 91 root
symbols the design's C3 tests reach are the allowlist, and every C4 test reaches one outside it.

**Seen failing.** On a planted module: a pass-through, the map's package reading the model through
a carrier `Env` and through the hub across packages, counts each field reached, and without the
carrier on the area's row the carried field is not counted; the fan-in counts a file in `app`; a
test reaching a root field outside the allowlist is C4; a crossing under the planned map is found;
`check` fails a held figure that rose and reports a raised MS-7 count without failing.

**Today's tree** holds every figure at its baseline. MS-7 reads 289 and 122: B0's `Update` pin, its
re-ask behaviour test and its router trace reach the map's internals.

**Ratified (D-45):** `tools/graph`'s density row (D-10), 0.61 over 36 functions.

**What the gate found, for the pins.** The graph tool's second commit gate failed in
`alloc-budget`: "layout alone" read 4,543 bytes against a 10-run range of exactly 4,536, 2.5 bytes
past the comparator's 0.1 %, its count unchanged. Run alone it reads 4,536 every time. In the gate,
goroutines earlier tests left running allocate inside the window, a few allocations over 20 runs.
`allocpin` now measures each window three times and keeps the least count and bytes, since such an
allocation only adds (A-40, point 8). The next gate failed on counts: "Propagation window hit" 1,210
against 1,209, time to tone 185 against 183. A collection inside the window empties every `sync.Pool`,
and the path's next pooled buffer is a new allocation: this is M1's "flicker by one". With the
collector off inside the windows, after one collection to settle, three full runs repeated to the byte.
The baseline was recorded again by that method. The FAILED rows stay in `verify-runs.md`.

## B0.12, the surfaces held

`TestTheDecksExportedSurfaceIsHeld` (`app`) holds AP-1.5's tiers 2 and 3, the 43 exported methods on
the deck's unexported types, exactly, with the seven outside the deck listed beside them; `radioDeck`
and `mastercontrol` are held to the interfaces they are handed out as. `TestTheRootsExportOnlyWhatIsListed`
(`cmd/watchpost`) holds `modes/tty`'s 154 exported names and `app`'s 11 to
`06_docs/graph/exported-*.txt`. `TestOnlyD26sThreeExportsAreUsedOutsideByTestsAlone` finds exactly
`ChipKnown`, `FireAll` and `SameOverlay`. Their form is A-43.

**Seen failing.** A planted exported method on `radioDeck`; `RenderCast` taken off `app`'s list (the
floor first masked it, and was lowered to a floor against an empty list); a planted test-only use.
D-26's rule first found 21 names: scoped to the names the map's files declare, as MS C-6 counted, it
finds the three.

## B0's close: the golden gate, the inventory baseline, the plan's tests held

**The golden gate (B0.5).** `TestNoGoldenChangesOutsideABatchsList` (`cmd/watchpost`) holds every
file under `modes/tty`'s and `app`'s `testdata`, 108 at B0's close, to
`06_docs/testinv/goldens.tsv`, a hash and a path a file captured at this commit: a file whose content
matches a baseline file passes, so a pure rename does; any other must be named in a batch's list,
`06_docs/testinv/goldens-<batch>.txt` (A-33). B0's list names its five exactly: the router trace in
its new form, the app trace, and the shared lock's planned map and fixtures. Seen failing on a
planted re-capture of `about-133x44-ascii.golden` and a planted addition, both restored.

**The inventory baseline (B0.5, D-36).** `06_docs/testinv/plain.tsv` and `property.tsv` record 2,006
tests and subtests of the two trees, `race.tsv` 2,005 (`TestTheMapsOpenMeteoWeightIsWithinItsBudget`
is built without the race detector). The first race run lost 227 of `modes/tty`'s tests: `testinv`
ran `go test` with its default 10-minute timeout, and `modes/tty` under the race detector on the
efficiency cores runs past it. It now passes `make race`'s 30 minutes.

**The plan's tests held (A-37).** `TestEveryTestALandedBatchsPlanNamesExists` holds every test a
landed batch's section of the plan names to the tree; B0's names seven, all declared. A batch adds
itself to `landedBatches` in its closing commit.

**B0 in commits.** 13, the plan's 4: D-37 and D-38 split the gate in two mid-batch, and B0.6, B0.7 and
B0.12 each took more than one commit; the batch map says so. B0 closes on this commit's
`make verify-full`.

**B0 closed, 2026-11-20.** `make verify-full` on `d33fc847`: every gate green, the whole corpus of
1,059 mutants judged, 7,877 s on the efficiency cores. Pushed; the remote ref matched the commit.

## B1.2, the vocabulary: RM-8's and JN-5's names (D-46 to D-49, A-44)

**Put to the HUM LEAD singly.** JN-5's four that change code, not only comments: the receiver `d`
on four types (D-46, none renamed), the seven basenames `app` and `modes/tty` share (D-47, each move
batch rules), the duck path's four names (D-48, `dip` and `duck` unified) and `Dashboard` hosting
every window (D-49, its comment and row corrected with B1.3's stack).

**The one word is `duck`** (A-44). `mastercontrol.dip` is renamed for the interface call it makes,
`narrationVoice.duck`; the reverse would rename the interface, its ten test voices and the
`"duck()"` lines `app/pump_test.go` asserts. The vocabulary's duck row names the path's four calls
in order. `06_docs/perf/renames.tsv` is the release's renames file: gcprobe's tree test applies it,
seen failing without it (`mastercontrol.giveWay` and `.hold` each lose their inlined call to
`(*mastercontrol).dip`), and the scoped sweep takes it as `SCOPED_FUNCS`. `tools/mutantmap` reads
its comment lines as gcprobe does.

**The comments.** RM-8's seven places, and three of the same class outside RM's four files: the
deck's `abandonRead`, `renderSlots`, and the synth limiter's reserved pair, which called the
arbiter the Station Director. The Reader's header says one caller. `app/doc.go` names
`cmd/watchpost` as the subject of its import sentence (JN-5, RC-7 item 4).

**The changed-line table.** No test's setup or assertion line changed; one test comment
(`app/arbiter_race_test.go:25`, `dip` to `duck`). `union-decls.txt`: `(mastercontrol).dip` is
`(mastercontrol).duck`, and `giveWay` and `hold`, its two callers, re-hashed for the call's new
name. `app/testdata/declset.txt`: the one line, on B1's golden list. mE7's anchor text: `m.dip()`
to `m.duck()`, its replacement unchanged. The test inventory: one test added,
`TestTheMapsReadAsGcprobesDo` (`tools/mutantmap`, outside the two trees).

## B1.1, F-158's owed test (design AP-7.1, RM-4; A-45)

**The test.** `TestACutBackUnderAHazardReadKeepsTheBedDown` (`app/cutback_hazard_test.go`), on the
shipping path: the station goes on the air with the bed carrying, a Tornado Warning reaches the rail
and is held on the air, and the operator cuts back through MasterControl's `CutBed(false)`. The
Director answers with `Restore`, the precondition; the bed stays down while the hazard reads, and
comes back when the read ends. Stable over 50 runs under `-race` and 200 without.

**Seen failing.** Under the new mutant `mF158`, the Restore executor lifting the bed without the
arbiter, the test fails on its second assertion; mE6's killer catches it too. On a Director planted
to emit no `Restore`, the test fails with "no longer exercises F-158". Both were applied by hand and
restored by copy.

**Deck-only.** The graph tool's check (`make graph`) reports the file deck-only, and fails on a use
of `stationFrom` planted in it. The app trace reaches 22 root objects today, as AP-7.2 says it does
until the deck's prep commit, which adds it to the check's list.

**The changed-line table.** No changed test line. The test inventory: one test added in `app`, and
`TestADeckOnlyTestReachesTheDeckAlone` in `tools/graph`, outside the two trees. The corpus: one
mutant added, `mF158`.

## B1.3, RC-7's window stack and the window host (package map §9 row 2; D-49)

**The windows are a stack** (D-106, D-107), and the six places that said one window say so:
`docs/where-things-happen.md`'s window row and its `modal` vocabulary row; `docs/extending.md`'s
new-window recipe, which also names the window's keys in `window_keys.go:windowKeysOf`, the step
`TestEveryWindowDeclaresItsKeys` holds; and `open`'s comment, which said "alone" and "scrolled to the
top" where a window returned to keeps its scroll. **`Dashboard` hosts every window** (D-49): its type
comment and the Observer vocabulary row say so, with the four gates' file.

**Not here, by package map §9:** 0.16.0's required reading (`:190`, the single value as the trap;
`:204`, "three owners") moves with the console's and the deck's batches; the P10 ledger's stale reason
with D-10's re-key table; `modes/tty/doc.go:33`'s row with the move batches.

**The changed-line table.** No test line changed; no golden; no declaration.

## B1.4, M4's before: its doc findings (`../08-reports/m4-before.md`)

**Walkthrough 6** names its examples by step, not by a search: `ReduceMotion`, `reduceMotion`,
`rowReduceMotion` and `cycleReduceMotion` for the UI toggle, `MapQuakeFeed`, `mapQuakeFeed` and
`rowMapQuakes` (with `mapPrefArrow`) for the map picker. Step 10's golden is the row's own tab,
`setup-133x44-ui` or `setup-133x44-maps`. **The time row** names the two places that choose a date
themselves, `modes/tty/broadcaster_manifest.go:cardPulledShort` and `app/burst_words.go:spokenWhen`.
**`MapPropRefresh`'s two comments** said empty was each new grid; empty is hourly
(`platform/config/config.go:316-319`, `modes/tty/map_prop_settings.go:22`'s `propRefreshKeys`), and
each new grid is "every-10-min". **`cardPulledShort`'s cell count** compared forty-two cells with a
card of "about sixty"; its one card is UP NEXT (`readBody`, `broadcaster_slots.go:154`, called only from
`upNextBox`, `broadcaster_upnext.go:106`), 36 cells at the console's floor (`docs/extending.md:238`).

**The CHANGELOG** already had its `[Unreleased]` heading, opened by B0.13's floor entry, so only the
walkthrough line is new: `docs/extending.md`, under the invariants, says every user-visible change gets
an entry whichever walkthrough it follows.

**The changed-line table.** No test line changed; no golden; no declaration (two comments in
`modes/tty/dashboard.go`, one in `modes/tty/broadcaster_manifest.go`).

## B1.5, M4's midpoint (D-29; A-46)

**The trace.** A fresh blind reviewer traced the four tasks on `6060309b`, the before's brief word for
word, on a copy without this release's folder (`../08-reports/m4-mid.md`, `../08-reports/m4-mid-trace/`).
**0 of 4 pass, as before; on the sites and the routes, 2 of 4 (T3, T4), from 0.** Each of B1.4's fixes
was met and held. Every task fails D-24's ID test, on families `ids.md` has no row for (U2-, W, PD-, S-,
SAM-D-), which no batch clears: D-50 has `tools/ids` index them (B1.6).

**Fixed after the trace, the docs' and not the split's at REVIEW:**
- T1's D1: Walkthrough 6 step 10 sends a map Setting to README's MAP list; step 3 names `mapConfig`,
  where a map Setting's line is, beside `ttyConfig`;
- T2's wrong route: `modes/tty/map_boxes.go:7-8` named a legend box 0.18.0 D-103 retired; it names the
  colour row under the map and `scrubRows`, the caller the reviewer could not find;
- T3's test comment: `modes/tty/broadcaster_upnext_test.go:97-98` says 36 cells, as `cardPulledShort`'s does.

**The trace defined IDs.** Its tables are led by the ID a reviewer met, the shape of a defining row, so
`06_docs/ids.md` gained D-44, D-87, D-94 and others as 0.19.6 rows. `tools/ids/main.go:aboutIDs` now keeps
both measures' traces and keys (`08-reports/m4-`, `08-reports/m5-`) from defining any, and
`TestAReportAboutIDsDefinesNone`, which held only M5's keys, holds both: seen failing on the midpoint's
trace with the old filter, green with the new.

**The changed-line table.** One test comment (`broadcaster_upnext_test.go`); in `tools/ids`, one function
(`aboutIDs`) and its two callers, and `TestAReportAboutIDsDefinesNone`'s condition and message; no golden.

## B1.6, D-50's ID families (A-47)

**`06_docs/ids.md` resolves every ID of six more families the code cites:** U1- and U2- (UAT
findings, 67 cited), W tasks (90), PD- (5), S- (8), SAM-D- (11) and S-F (4).
`TestEveryIDOfD50sFamiliesTheCodeCitesIsIndexed` holds each to a row; `TestD50sFamiliesAreReadAsTheRecordWritesThem`
pins the forms: a task's decimal, a wave alone defining nothing, two UAT rounds as two sections, an
untabled task and an S-F finding at their mentions. `tools/authoring`'s self-test adds the families to
AP-CITE-01's controls. The index grows from 2,532 rows to 2,946, and past `TestNoTrackedBinaries`' 400 KB
floor (395,638 bytes to 468,405), so it joins `largeAllowed` with its reason.

**Two comments restated:** S-F3 and S-F4, 0.9.0 red-team findings the record never mentions
(`domains/radio/synth/install.go:252`, `:360`), now say what they ruled without the ID (A-47, after
0.19.5 D-37).

**The sweep's red baseline.** B1's first scoped sweep (`make mutant-scoped BATCH_BASE=40d3cfda`)
judged nothing: its baseline, `go test ./...` on `6060309b`, came back red while the blind trace and a
`cmd/watchpost` run shared the machine. The same command in a fresh worktree of the same commit is green
(`../.mutant-baseline-b1.log`, EXIT=0). The script discarded the baseline's output, so the cause cannot
be named; a red baseline now writes its failures into the sweep log. The sweep runs again at B1's close.

**Three mutants re-pointed.** The first gate failed at `make mutant-anchors`: m807, m809 and m810
anchored on `tools/ids/main.go` lines this batch rewrote (the qualified-mention test, now with its `own`
clause; the priority suffix, now after `idText`; the M5 reports' exclusion, now `readable`'s `aboutIDs`).
Each is re-pointed at its rule's line, applied by hand and seen killed by its own killer.

**The changed-line table.** No golden, no app or `modes/tty` declaration. `tools/ids`: `aboutIDs`
(B1.5), `readable`, `findingRows`, `samRows`, `taskRows`, `written`, `familyOrder`, and `mentionRows`'
`own` argument; `idset`: `Task`, `Grep`, `Parts`, `Written`; `tools/authoring`: `idKey` and one control.

## B1's close: the sweep's red baseline named, the inventory, the plan's tests held (A-48)

**The sweep's red baseline, named.** B1's second scoped sweep, on `6dd5bd5b`, came back red as the
first did, and B1.6's log named the test: `TestTheSweepRefusesInputsItCannotHonour`. The sweep runs its
baseline in a worktree with its own `MUTANT_KILLERS` and `MUTANT_LIST` set, and the test handed the
script the whole environment; its second case inherited `MUTANT_KILLERS=dist/mutant-scoped.killers`, a
path the worktree lacks, and was refused as a missing record. No full gate sets either variable, so
every `make verify` passed. `withoutSweepInputs` drops every `MUTANT_` variable before a case sets its
own; the old test was seen failing under the sweep's environment, the new one passing under it. The
sweep is re-run on this commit.

**The inventory (D-36).** `make test-inventory` against B0's baseline: every one of the 2,006 plain,
2,006 property and 2,005 race tests and subtests kept with its outcome; one new in each mode,
`TestACutBackUnderAHazardReadKeepsTheBedDown` (B1.1). B1 moved no test.

**The plan's tests held (A-37).** B1 joins `landedBatches`; every test its section names is declared.

**B1 in commits.** 6, the plan's 2: B1.1 to B1.4 each took a commit of their own, and the midpoint's
grade added B1.6 (D-50); the batch map says so. B1 closes on this commit's `make verify-full` and the
scoped sweep.

**B1 closed, 2026-11-21.** `make verify-full` on the closing tree: every gate green, the whole
corpus judged, 7,654 s. The scoped sweep on `da224fc8`: its baseline green, all 10 mutants CAUGHT by
their recorded killers; its one report, m810's anchor in `readable` where it sat in `followUpRows`, is
B1.6's re-pointing, and B1 closes on it (D-51). Pushed; the remote ref matched the commit.

## Before B2: the console's non-drawn references (D-52 to D-58)

**Put to the HUM LEAD singly, with their killers** (D-22, A-33): the nine references in seven tests
that design CK-5 left in class X. Two split by package, the internal half into the console with its
mutants (D-52: mAU2 and mW5; D-53); two assert the drawn value (D-54: the pool row's bold fire mark,
mAQ1 and mAQ2; D-57: an ASCII-only console frame); the two kit reads go through `frame.WeatherRow`,
already exported for production (D-55, D-56); the masthead's named inputs move to a kit-level test
(D-58: m744, m745, m747). No test-only export. Each is built in the batch whose move needs it: the
kit's in B2, the console's in B3.

**The first docs gate failed** on `TestEveryRulingNamingCodeCitesItsLine`: five sites in D-52 to D-58
named a Go file without its line or symbol. Each now cites one (`router.go:1058`, `:306`,
`view.go:renderModal`, `broadcaster_pool.go:fireBold`, `masthead.go:mastheadKeyOf`).

## B2: the kit and the test support (`modes/tty`)

**The re-check (step 1), on `76fbbb46`.** Design CK-1's and CK-4's facts against the code: the
closure's 41 declarations and 4 methods, the 25 names and 5 methods exported and 14 kept, each
exported name's non-test user outside the kit, `indentBody`'s one caller, the memo counters'
lines (`broadcaster_memo.go:139-147`, `memo.go:155-163`, `:505-513`) with no mutant on them, P3's
snapshot-message sites and `check_studs` (`scripts/lint-imports.sh:31`) all hold. Changed:
- `tickMsg`, `tickEvery`, `tick` and `armShimmer` sit 5 lines lower in `dashboard.go` (`:1058`,
  `:1064`, `:1068`, `:1122`);
- `tickEvery`'s row lists `map_prop_update.go` as a user, which only reads a struct field of the same
  name; its one root user is `Dashboard.after` (`dashboard.go:1076`), so M5's zero still holds;
- `mastheadSlot` has two users its row does not list, `body.go:32` and `broadcaster_header.go:26`,
  in the packages it names;
- the masthead guard is at `masthead_memo_test.go:56` and its named inputs span `:21-50`;
- **not in the design:** R8's pin, `cmd/watchpost/messages_test.go:pinnedMessages`, names `tickMsg`,
  so exporting it as `TickMsg` changes the pin's entry in the prep commit; the count is unchanged.

**Instruments first: a rename replaces a whole name (A-49).** B2's kit renames are bare names
(`tick`, `sides`, `trend`, `plural`), and `gcprobe` applied `renames.tsv` as a text replace in each
key's fields, which would have renamed the ticker's 96 keys with `tick`. `replaceWhole` matches a
name only where it stands whole; `TestARenameReplacesOnlyAWholeName` was seen failing under the text
replace. It lands before the prep, in a commit of its own.

## B2's prep: the kit and the test support cut in place (A-50; D-59 to D-61)

**A correction to B1's close.** B1 closed without `make p10`, which its close list named. Run on
B2's prep it found what B1 left: `tools/ids/idset`'s density, 1.00 over D-50's two functions (D-60,
a row ratified), and `app/mastercontrol.go` at 0.33 over the three functions B1.2's rename touched,
under `app`'s floor of 0.61 (D-61). The file row first ruled matched nothing, because the harness
keys density by directory; `tools/p10floor` now reads a file's floor from a note in its package's
row, seen failing under the old reading. `make p10`: 0 live, 0 unmatched, 0 unratified.

**The kit, in place (design CK-1).** 41 declarations and their methods cut whole, each with its doc
comment, into `kit_row.go`, `kit_cursor.go`, `kit_tick.go`, `kit_memo.go` and `kit_text.go`, and
into `masthead.go` for what the masthead alone reads. 25 names and 5 methods exported by
`gopls rename`, `tick` as `ShimmerTick` (D-59), and `NoTransmitter` moved in (A-31): 31 entries on
the root's export list until the move takes them out. `MemoStats` embeds its mutex, with `Hit` and
`Miss` (A-21). `renames.tsv` gains B2's 31 lines, each scoped to `modes/tty` (A-49), and
`TestTheTreesKeepWhatTheCompilerDecided` carries every key through them.

**The test support, in place (design CK-4).** The guard's engine and the pure helpers cut into
`ttytest_perturb_test.go` and `ttytest_helpers_test.go` under their exported names, for
`internal/ttytest` in the move commit.

**Mutants.** 21 re-pointed: 12 by name, 8 by path to the kit files, m241 to `NoTransmitter`. All
1,060 anchors match. m744, m745 and m747 were applied by hand: each fails
`TestTheMastheadKeyCoversItsNamedInputs` and no other test.

**The changed-line table.**

| File | Line | Kind | Mutants before | After |
|---|---|---|---|---|
| `masthead_memo_test.go` | the guard, split (D-58) | assertion | m744, m745, m747 by `TestTheMastheadKeyCoversEverythingTheMastheadShows` | by `TestTheMastheadKeyCoversItsNamedInputs` |
| `broadcaster_masthead_memo_test.go` | the console's half (D-58) | assertion, moved | (in the guard) | none recorded |
| `kit_masthead_test.go` | colour on at the start | setup | — | — |
| `broadcaster_pooldata_test.go` | the agreement line (D-55) | assertion | none | none |
| `detail_fire_test.go` | the row's count (D-56) | assertion | none | none |
| `router_lookup_test.go` | an exported message may be excused; `TickMsg`'s excuse | assertion | none | none |
| `cmd/watchpost/messages_test.go` | R8's pin: `TickMsg` for `tickMsg` | setup | — | — |
| the helpers' and the engine's call sites | renamed (A-50) | setup | — | — |

**The inventory's delta.** New: `TestTheConsolesMastheadKeyCoversEverythingItsMastheadShows` and
`TestTheMastheadKeyCoversItsNamedInputs`, the guard's two halves (D-58);
`TestARenameScopedToAPackageMapsThatPackageAlone` (`tools/mutantmap`). No test removed.

**AP-CAPS-01's soft warnings** rise from 1 to 87: the cut files' lines are new to the diff, and the
comments they carry open paragraphs as they always did. The prep moves them unchanged; nothing it
wrote opens a paragraph with AND, BUT or SO.

**The first gate failed** in `make race` on two of `cmd/watchpost`'s tests: the declaration golden
had been re-captured before D-59's rename, and D-59 to D-61 and A-50 named Go files without a line
or symbol. D-59 and D-60 now cite a symbol and a package; D-61's file floor and A-50's files are
claims about whole files, listed in `wholeFileClaims` as D-47's are.

The second gate was green, 5,306 s, and the prep is `5171b0cb`.

## B2's second prep: what the move found the prep had left (D-62, D-63; A-51 to A-53)

**The move, tried and set aside.** Built on `5171b0cb`, the move compiled `frame` and `ttytest` with
no edge back to the root, so the closure's 0 blocked edges hold, and every root reference the
compiler reported was an exported kit name. It also found four things the prep should have done
in place, and the move was set aside, unchanged, for this commit:
- `consoleCursor`'s parameter `frame` shadows the package at the one call it makes to the kit
  (design CK-10 named it for the prep);
- `missEveryMemo` sets two of the kit's unexported fields, which `tests-CK-refs.tsv` lists (rows
  120 and 121) with a zero slot for each. The zero cursor slot is not neutral: it adds 2
  allocations and 48 B to each of the five Observer miss pins, because a real miss keeps the held
  cursor and a zero slot drops it. The zero masthead slot leaves every pin equal (measured with
  each slot alone). Ruled D-62: `Field` writes the one field;
- two of the clip file's three tests call `clipToWidth`, which stays unexported in the kit, and the
  third is a console test (A-51);
- the union check counts the plan's test support as new code once its files stop being
  `_test.go` files: 13 byte-identical declarations. Ruled D-63: the union leaves out the
  test-support packages.

**The instruments, surveyed on the move.** This commit's first gate was stopped at its start
(MAKE_EXIT 143, no run row), because the move, applied in a worktree, showed one more instrument it
depends on: `gcprobe` failed on 92 keys, since its map could rename a key and not move one. A-52's
move map lands here, empty, and passes the moved tree with B2's one line. On the same worktree:
`make graph` is OK, the console's reach 13 to 10 as design CK-9 says; `make p10` has five live
findings, `walkAt` and `bump` (D-23), the kit's density (D-31) and two loops in the new `gcprobe`
code, written since with a bound; there is no P10-09 finding, because the engine's lines arrive
unchanged; and 23 anchors no longer match, 12 by path and 11 by text. Three of the 11 drop the kit
name here (A-53).

**The changed-line table.**

| File | Line | Kind | Mutants before | After |
|---|---|---|---|---|
| `tape_memo_test.go` | `missEveryMemo`: the masthead slot zeroed, the cursor un-primed through `Field` (D-62) | setup | — | — |
| `ttytest_field_test.go` | `Field`'s test (D-62) | assertion, new | — | none recorded |
| `broadcaster_heldband_test.go` | the held band's sweep across widths, from the clip file (A-51) | assertion, moved | none | none |
| `cmd/watchpost/union_decls_test.go` | test support left out, held to `lint-imports`' list both ways (D-63) | assertion | none | none |
| `tools/gcprobe/main_test.go` | the tree test reads `moves.tsv`; the move map's test (A-52) | assertion, new | — | none recorded |

The union golden's diff: `consoleCursor` edited, and `apptest`'s `Main` and `setDirs` and
`ttytest`'s `Main` left out. The five miss pins measure 5,525, 11,323, 14,235, 1,138 and 5,526
allocations, each its baseline.

**The inventory's delta.** New: `TestFieldWritesItsFieldAndRefusesWhatItCannotFind` and
`TestAMoveCarriesItsNamesKeysToTheirNewPackage` (`tools/gcprobe`). The held band's sweep keeps its
name and package. No test removed.

`make p10`: 0 live, 0 unmatched, 0 unratified. The new `gcprobe` code first measured 0.98 against
the package's floor of 1.00; the destination's package name is now read from its package clause,
which its files must agree on, rather than taken from the directory's last element.

**This commit's second gate failed** in `make lint` on two new findings, both in its own code:
staticcheck's QF1001 on a digit test in `tools/gcprobe/main.go:qualified`, which guarded nothing,
since a run that starts with a digit is never a declared name, and is gone; and `unused` on the
embedded struct in `Field`'s test, which the test now reads to show the write leaves a promoted
field alone.

The third gate was green, 5,165 s, and the second prep is `774eb4a0`.

## B2's move: the kit and the test support in their packages (D-64 to D-66; A-54)

**The move (A-54).** Eleven files `git mv`'d whole, by script, as the second prep
left them: the kit's six to `modes/tty/internal/frame`, with its masthead test and the two clip
tests; the engine, the helpers and `Field`'s test to `modes/tty/internal/ttytest`. Every other edit
to them is a package clause, an import or a qualifier the compiler asked for, in four rounds; the
headers and the comment pass follow. Each new package's `TestMain` calls `ttytest.Main`, and
CK-7's floor gains both.

**The instruments, each seen failing on a partial move.**
- **The union** (`TestTheTwoTreesDeclarationsAreConserved`) is unchanged by the move: the same
  golden, no re-capture. With `frame.Plural`'s body edited it fails, one declaration new and one
  gone; restored by copy, it passes.
- **`gcprobe`** with B2's line in `06_docs/perf/moves.tsv`: OK, 4,001 escapes in 1,992 keys and
  7,244 inlined calls in 4,571 keys, as at the baseline. Without the line: 91 failures, every kit
  key read as a new escape or a lost inlining.
- **The test inventory's comparison**, on the move's own keys (B0's plain record with the clip
  tests in `frame`): without `06_docs/testinv/accept-B2.tsv`, the two are gone and two are new;
  with it, all 2,006 kept; with it and one of the two removed, that one is lost. The three modes
  run at B2's close.
- **`make graph`**: OK, 11 figures, none above its baseline; the console's reach 13 to 10, as design
  CK-9 says. MS-7's reported figures move one test from C4 to C3,
  `TestTheOriginFollowsTheUIMode`, whose reach into the root loses `NoTransmitter`, now the kit's;
  they are re-measured at B4.4 (D-9).
- **`make mutant-anchors`**: all 1,060 match, after 12 re-points by path and 8 qualifiers (A-53).
- **The first gate on the move was red**, 5,506 s, at `mutant-check`: m241 and m425 left the tree
  uncompilable. Each deletes a line its qualifier made its file's one use of `frame`
  (`map_prop_origin.go`'s `frame.NoTransmitter`, `map_prop_ahead.go`'s `frame.Plural`), so the
  import was left unused; an anchor that matches is not a mutant that compiles. Each now drops the
  import too, asserting first that nothing else in the file names `frame`. In a worktree carrying
  the move, both compile, and each fails its recorded killer on that test's own assertion
  (`TestTheOriginFollowsTheUIMode`, `TestAnHourIsSaidSingly`), which passes on the clean tree.
- **The roots' export list**: `modes/tty` loses the kit's 31 entries, as A-50 counted.

**P10.** `make p10`'s live findings on the move were D-23's two, `walkAt` and `bump`, now rows,
and the kit's density, 0.64 across 33, ratified (D-64). `ttytest`'s row, ratified for `Main`
alone, is rewritten for the engine and the helpers at 0.14 across 14 (D-65). D-15's P10-09 row is
held: the checker raises no P10-09 finding, even for a new production package planted with
`unsafe` and `reflect`, and a row inside the diff that matches nothing fails the gate (D-66).
`make p10`: 0 live, 0 unmatched, 0 unratified, the mirror regenerated at 175 rows.

**The living documents (package map §9).** 0.19.6's as-built page,
`../03-architecture-design/as-built-packages.md`, draws B0–B2, and
`TestTheAsBuiltMapIsKeptInStep` holds it; the atlas reads it. `docs/architecture.md` gains
`frame`'s row, `docs/extending.md` the masthead key's new path, and the three `doc.go` files their
maps. The moved code's bare D-IDs take their releases (A-33); D-112, which 0.16.0's record lacks,
takes 0.16.0, the release that wrote it (A-54).

**The changed-line table.**

| File | Line | Kind | Mutants before | After |
|---|---|---|---|---|
| `cmd/watchpost/testmain_test.go` | CK-7's floor gains `frame` and `ttytest` | assertion | none | none recorded |
| `app/maps_test.go` | the as-built check reads a page and a heading per release; 0.19.6's row | assertion | none | none recorded |
| `frame/main_test.go`, `ttytest/main_test.go` | `TestMain` calls `ttytest.Main` | setup, new | — | — |
| `ttytest/helpers.go` | `MastheadMoved`'s message names the kit's `masthead.go` | message | — | — |
| `frame/clip_ansi_test.go`, `broadcaster_heldband_test.go` | each names the other's file in its new place | comment | — | — |
| the moved tests' and the root tests' call sites | qualified (`frame.`, `ttytest.`) | setup | — | — |

**The inventory's delta.** Moved, and accepted: `TestClippingCountsCellsAndNotEscapeBytes` and
`TestClippingNeverLeavesTheStylingOpen`, `modes/tty` to `modes/tty/internal/frame`. No test new;
no test removed.

**AP-CAPS-01's soft warnings** stay at 86, the second prep's count: the moved comments open their
paragraphs as they did, and nothing the move wrote opens one with AND, BUT or SO.

## B2's close: the inventory, the plan's tests held, the sweep's inputs (A-55)

**The inventory (D-36).** `make test-inventory INVENTORY_ACCEPT=06_docs/testinv/accept-B2.tsv`
against B0's baseline: every one of the 2,006 plain, 2,006 property and 2,005 race tests and
subtests kept with its outcome, the two clip tests in `modes/tty/internal/frame` by the accept
file. Four new in each mode: B1.1's, the prep's two masthead guards
(`TestTheConsolesMastheadKeyCoversEverythingItsMastheadShows`,
`TestTheMastheadKeyCoversItsNamedInputs`) and the second prep's
`TestFieldWritesItsFieldAndRefusesWhatItCannotFind`. No test removed.

**The plan's tests held (A-37).** B2 joins `landedBatches`; every test its section names is declared.

**The sweep's inputs (A-55).** `BATCH_BASE=ac68cbe8`, B1's closed commit, which derives 232 mutants,
the same 232 as `76fbbb46`; `SCOPED_PATHS` is `06_docs/mutants/scoped-paths-B2.tsv`, the two files
moved whole since that base; `SCOPED_FUNCS` is `06_docs/perf/renames.tsv`. `moves.tsv` is
`gcprobe`'s map by package, and the sweep reads its map by file or directory prefix.

**B2 in commits.** 5, the plan's 2: the instruments took a commit of their own first (A-49), and the
move's first build found what the prep had left, a second prep (D-62, D-63); the batch map says so.
The rulings before the re-check, `76fbbb46`, are counted with neither batch. B2 closes on this
commit's `make verify-full` and the scoped sweep.

## B2's closing sweep: 232 CAUGHT, 16 reports, the trace widened (D-67, D-68; A-56)

**The sweep** (`make mutant-scoped BATCH_BASE=ac68cbe8 SCOPED_PATHS=06_docs/mutants/scoped-paths-B2.tsv
SCOPED_FUNCS=06_docs/perf/renames.tsv` on `b3187507`, 3,502 s): its baseline green; 232 of 232
CAUGHT, 0 SURVIVED, 0 NO EVIDENCE; 16 reports, so B2 did not close on `b3187507`. By kind:
- **Re-pointed into the kit, 8:** the cursor's seven (m635, m636, m643 to m645, m649, m654) and
  mAG1, each anchor now in `internal/frame` while its old file stays in `modes/tty` with other code
  in it, which a file map cannot name (A-55).
- **The masthead's named inputs, 3:** m744, m745 and m747, caught by
  `TestTheMastheadKeyCoversItsNamedInputs`, the kit's half of the guard the prep split (D-58); the
  move's own check saw each fail that test and no other.
- **The import, 2:** m241 and m425 read "now in -" (A-56, below).
- **The trace, 3:** m684, mAI6 and mAS2 (D-67, below).

**The import (A-56).** The comparator takes a mutant's first changed line as its site, and the move's
fix to m241 and m425 made that line the import it dropped, outside any function. Each now keeps the
name used inside the function, as m134, m143 and m202 do; the comparator's driver puts the sites at
`propOriginNow` and `hoursWords`, and each fails its killer on that test's own assertion.

**The trace (D-67, D-68).** The Router trace caught m684, mAI6 and mAS2 in 0.19.5's record and
catches none of them now. Run alone on each, it fails at `e57afeaf` and passes at `ac68cbe8` and
at HEAD; the change is `8fee8f28`, B0.6's new walks, which never reach mute's last class, a borrowed
epicentre or a window with no bounds. No sweep compared killers in B0. Two walks are added from
the alphabet's own messages, with a Settings pool: Settings from the dashboard, tabbed to
ALERTS - TONE, a class muted and enabled again; Settings from the console, where the station's rows
are. The `M` key that opens the tone rows is not in the alphabet, and the alphabet is never
extended.
- **The golden:** the four walks' 1,200 lines byte-identical; the 600 new ones byte-identical
  recorded at HEAD and at `8fee8f28`, whose production code is `e57afeaf`'s; three plain runs and
  `-race` replay it.
- **Seen failing:** m684, mAI6 and mAS2 each fail it, and it passes on the clean tree. Two floors,
  the tone rows 50 and the station's rows 20, under the 137 and 54 frames the six walks show; with
  the two walks taken out, they fail at 21 and 0.
- **Cost:** the test takes about 12 s, from 10.

**B2 in commits, as it closes.** 6, the plan's 2; the batch map says so. B2 closes on this commit's
`make verify-full` and its scoped sweep.

**B2 closed, 2026-11-23.** `make verify-full` on the closing tree, committed as `9a3baba4`: every gate
green, the whole corpus judged, 6,837 s. The scoped sweep on `9a3baba4`: its baseline green, 232 of
232 CAUGHT, none SURVIVED, none NO EVIDENCE, in 3,086 s. Of the first sweep's 16 reports, the import's
two and the trace's three are gone. The 11 left are the move's: the eight re-points, the cursor's seven
and mAG1, each verdict and killer the record's (D-69), and the masthead's three, now killed by the kit's
half of the guard as D-58 split it, which neither root guard fails on, run by hand (D-70). B3's
instruments-first commit makes the report name the file where the file moved, and the four mutant
headers that still name the root's guard name the kit's. `make p10` on `9a3baba4`: 0 live, 0
unmatched, 0 unratified, the mirror unchanged at 175 rows. Pushed; the remote ref matched the commit.

## Before B3: the sweep's report and the masthead headers (A-57; D-69 to D-71)

**Instruments first: the sweep's report names the files, the headers their killer (A-57; D-69,
D-70).** The comparator reported an anchor by function alone, so B2's eight re-points read "sat in
focusCell, now in focusCell"; where the file is what the maps do not carry, the report now names
both files with the function. `TestAnAnchorMovedToAnotherFileSaysWhichFiles` holds it, seen failing
on the old report. The four masthead mutants' headers name the kit's half of the guard. It lands
before the prep, in a commit of its own.

**The first gate failed** (1,431 s) on `TestTheAsBuiltMapIsKeptInStep`: this section opened as
"## B3", which the test reads as B3 landed while the as-built page draws B0–B2. Until a batch's
move its work is under "Before", and its own heading opens in the move commit with the page
redrawn (D-71).

## Before B3: the console's API in place (A-58; D-72)

**The re-check (step 1), on `9aa93cfe`.** Design CK's facts against the code, by a read of every cited
site and a type-check of the console's files cut away from the root. No root name blocks the move: the
console reaches the root only through `SnapshotMsg` and `RecentSnapshotMsg` (P3) and the Observer's
card window, which the prep cuts out. Changed since the design:
- B2 moved `NoTransmitter` to the kit, so the console exports 39 declarations, not 40, and m241 no
  longer changes in B3;
- the console's two cursor methods sit in the root's cursor file, outside every file the plan names;
- `app/deck_trace_test.go`, written in B0.6, has 7 console sites the design does not list, and
  `app/schedule_test.go` has 12, not 11;
- the console's half of the masthead guard, written in B2 (D-58), reaches the Observer for its
  snapshot (D-72);
- two `router.go` anchors the design does not list lose their text when `Opening` and `Mirror` replace
  the field writes, mAQ1 and m622;
- `Dashboard.heldCursor` shares the console method's name, so a rename line names its receiver;
- `tools/graph`'s console-reach row reads files by the `broadcaster` prefix, which the move empties.

**The card window, cut (A-21).** All of `broadcaster_manage.go`, renamed by `git mv`, and the
Dashboard half of `broadcaster_detail.go` are `card_window.go`. mW6, m695 and mAL2 re-point by path.

**The console's API, in place (design CK-2).** `New(Opening)` replaces `NewBroadcaster` and the
Router's seven field writes; `SetMirror(Mirror)` its five per-update writes, one call where the last
stood, measured in the design to add no copy, escape or stack (CK-3); `SetListenerMuted` its two mute
writes; five getters its field reads; `WithSnapshot` and `WithRecent` the two snapshot arms of the
console's `Update`, the Router handing the snapshots over in `scopedMessage`. Sixteen names exported
by `gopls rename`.
- **A first rename pass renamed the wrong name:** its offsets counted characters where `gopls` counts
  bytes, and the files carry em-dashes, so `indexForSlot`'s offset landed on the type and renamed
  `Broadcaster` to `IndexForSlot` across 41 files. It was renamed back the same way, the diff checked
  to hold only the prep's own edits, and each rename then ran at a byte offset checked against the
  name, with a build after each.
- **A lost inlining, recovered:** `Router.cutBed` was at the inliner's budget at HEAD, cost 80, and
  the getter took it to 83. It changes nothing on the Router, so it returns nothing, at 79. `gcprobe`:
  4,001 escapes in 1,992 keys, none new; 7,268 inlined calls in 4,591 keys, none lost.
- **A P10-01 finding, avoided:** a `toConsole` helper calling `Update` raised one by bare name. The
  switch is in `scopedMessage`'s program-scoped arm, whose ratified row covers it with its reason
  unchanged: `Broadcaster` holds no Router field. `make p10`: 0 live, 0 unmatched, 0 unratified.
- **The clock (D-21):** `Opening.Now` is the Dashboard's; the router trace's console-clock line is
  deleted, and its 1,800-line golden replays byte-identical.

**Mutants.** 18 anchors follow the code: 3 by path to `card_window.go`, 11 by a renamed name, and
mAQ1, m622, m642 and m664 on the Router's new text, each in the function it sat in and each seen
failing its killer. Every mutant applies.

**The changed-line table.**

| File | Line | Kind | Mutants before | After |
|---|---|---|---|---|
| 30 test files | `NewBroadcaster()` as `New(Opening{})`, 62 sites | setup | — | — |
| `broadcaster_loaded_test.go`, `_memo_completeness_test.go`, `_pooldata_test.go`, `_pool_test.go` | a snapshot by `WithRecent` or `WithSnapshot`, 10 sites (design CK-1) | setup | — | — |
| `router_trace_test.go` | the console-clock line, deleted (D-21) | setup | the golden | the golden, byte-identical |
| `router_swap_test.go` | the power guard's walk reads the `Power` getter | assertion | none recorded | none recorded |
| `router_lookup_test.go` | the routing reasons say `Scoped` | setup | — | — |
| the renamed names' call sites | renamed (A-58) | setup | — | — |
| `cmd/watchpost/record_test.go` | A-21 names `card_window.go` whole | setup | — | — |
| `cmd/watchpost/testdata/union-decls.txt` | re-captured: 59 new or edited, 48 gone or edited | golden | — | — |
| `06_docs/graph/exported-tty.txt` | 28 console names until the move takes them out, `NewBroadcaster` gone | golden | — | — |

**The inventory's delta.** No test new or removed.

**AP-CAPS-01's soft warnings** rise from 86 to 103: the renames touch the console's test files, whose
comments open paragraphs as they always did. The one such line in the diff is a comment the rename
of `bcScheduledFrom` rewrote in place.

## Before B3: the tests across the console's boundary (A-59; D-52 to D-57, D-72)

**Prep 1's gate.** `make verify` green on its first run, 5,481 s, committed as `0df293cc`: the
mutants' compile check built the 689 of 1,060 mutants its changes reach.

**How the cut was found.** A type-checked walk of the package's tests, the design's landing rule
applied to every test declaration (design CK-5): the root if it reaches a root name, the console if it
reaches only console names, a pure helper with its users. It reproduces the design's twelve split
files exactly, and four whole-console files the design's count predates. Run again over the move's
file set, it reports every reach across the boundary; three are left, each package's `raceEnabled`
pair and the console's `-update-golden` flag, which the move adds (A-33).

**The cut.** Each declaration moves whole, its doc comment with it: the console's halves stay in the
files the move takes, and the root's go to ten files named for what they test. `Scoped` moves beside
the messages it names. The pure data both packages' tests build from moves into `ttytest`, its bodies
unchanged and its names exported; two package variables there are functions (P10-06).

**The rewrites (D-14, D-22).** A root test builds the console through `New`, its messages and
`ScrollQueue`, in `console_fixtures_test.go`, and reads it through its getters or as it is drawn:
- **setup:** sizes by `tea.WindowSizeMsg`, power by `StationMsg`, the pointer by `ScrollQueue`, the
  console's clock as the Dashboard's (D-21). A pointer past the pool's end, which a field write set,
  is reached as production reaches it: the pool empties under it;
- **the same value through the API:** `Width`, `Power`, `LineupSelection`, `render.Opts{ASCII}`'s
  glyphs;
- **drawn (D-22):** the height as the frame's rows; the gain as the number its control draws; the
  bed's refusal on the station row; the mute in the band; Reduce motion in the waiting rows' dots;
  the control row as the frame's line that names Quit;
- **the dark-background flag:** the design's observable, the window's ground, is one colour in every
  theme, the light ground filled from the dark, so a check of it passed against a console that never
  learns the flag. It is read as the UP NEXT box's ground under Synthwave '84, whose two modal grounds
  differ, and seen failing on that console;
- **D-54's bold mark** is matched up to its glyph: the frame re-arms each reset to its base tone, so a
  tint's closing reset is never in it;
- **D-52 and D-53** split as ruled, the console's halves `TestTheAlertBoxsWindowIsTheOneADigitBuilds`
  and `TestAnAlertCardCarriesItsCategorysTint`; **D-57's** whole frame; **D-72's** snapshot.

**The stacking test** compares the frame with the height its fixture sent, not with the frame's own
rows, which a frame cut short would shorten too.

**A-33's console golden.** The UP NEXT box over a composed card, its DATA PULL line stamped
`09/11/26  5:45:00 PM  (2 MIN AGO)`, at 160x74 on standby, plain and in colour; on
`06_docs/testinv/goldens-B3.txt`. The twelve console goldens replay byte-identical.

**The pins.** The console beat reads 377 allocations and 122,176 B on the rebuilt fixture and on
`0df293cc` alike; the console frame 291 and 9,164, a hit and a miss, on both.

**The test support's floor (D-73).** `make p10`'s floor check failed the new fixtures: `ttytest`'s
row, 0.14 over 14 changed functions, measured 0.11 over 27. The fixtures are data builders whose only
checks are their refusals, so the row is amended to 0.11 over 27, as ruled, and no check is added.

**Mutants.** Every mutant whose recorded killer is a test in a file the prep touches, 103 of them, was
applied and run against that killer, each caught: by the same test, or for mAU2 and mW5 by D-52's
console half, which the scoped sweep will report as their killer's new name. Tests no mutant covers
were proved on faults planted by hand and put back by copy: the Router's mute hand-off; the bed
refusal unmirrored, uncleared while the bed carries, uncleared on standby; the console not inheriting
`--ascii`; the dark-background flag never learned; the resize's height lost.

**The changed-line table.**

| File | Line | Kind | Mutants before | After |
|---|---|---|---|---|
| the twelve split files | each declaration whole into a file of its package (design CK-5) | setup | — | — |
| `internal/ttytest` | nine fixtures, `CheckGolden`, `GoldenNow`, `ContainsToken`, moved unchanged (A-33) | setup | — | — |
| their callers | the console's helpers as `ttytest`'s | setup | — | — |
| `card_window_open_test.go` | the console by `consoleOf`; the window router's clock the Dashboard's | setup | m755, m756, mAZ1, mAZ2, mCH4, mSC1, mW1, mW2, mW3, mW6 | the same |
| `card_window_open_test.go:TestTheAlertBoxsWayInOpensThePriorityCard` | its same-window half to the console (D-52) | assertion | mAU1, mAU2, mW5 | mAU1; mAU2 and mW5 by `TestTheAlertBoxsWindowIsTheOneADigitBuilds` |
| `card_window_tone_test.go:TestTheAlertWindowWearsTheCardsGround` | its card line to the console (D-53) | assertion | mAV1 | mAV1; the card line by `TestAnAlertCardCarriesItsCategorysTint` |
| `card_window_tone_test.go:TestTheOpenHazardWindowRefreshes` | the console by `consoleOf` | setup | mAV3 | mAV3 |
| `card_window_test.go` | the pointer by `ScrollQueue`; the line-up kept; the row's number cell written out | setup | mAL2, mAL3, mAL4, mAM1, mAO1, mV6 | the same |
| `console_enter_test.go` | the pointer by `ScrollQueue`; past the pool by the pool emptying | setup | mAB4, mAG2, mAG3 | the same |
| `console_fire_test.go` | hot as the drawn bold mark (D-54) | assertion | mAQ1, mAQ2 | the same |
| `console_mute_test.go` | the console by `New` and messages; the Router's hand-off as the band (D-22) | assertion | none recorded | none recorded; a planted fault fails it |
| `router_test.go` | the height as rows, the background as the UP NEXT ground, `--ascii` as the frame (D-57); `Width`, `Power` | assertion | none recorded | none recorded; three planted faults fail it |
| `router_bedplay_test.go` | the refusal on the station row (D-22) | assertion | none recorded | none recorded; three planted faults fail it |
| `router_diagnostics_test.go` | sizes by message; the gain and the control row as drawn; `Width`; the height as sent | setup, assertion | none recorded | none recorded |
| `request_slot_test.go`, `router_refusal_test.go` | power and size by message | setup | mRQ1, mRQ2, mSB1 | the same |
| `scroll_keys_test.go` | the pointer by `LineupSelection` | assertion | m721 | m721 |
| `cursor_test.go` | the glyphs by `render.Opts{ASCII}` | assertion | m641, m642 | the same |
| `motion_test.go` | the frame counter as the waiting rows' dots | assertion | m622, mSC2 | the same |
| `console_units_test.go` | the console's clock the Dashboard's | setup | m661, m662, m664 | the same |
| `memo_completeness_test.go` | the card window's console by `consoleOf` | setup | mV3, mV4 | the same |
| `beat_alloc_test.go` | the console by `loadedConsoleOf` | setup | m713, m737, m742, m752, mAR3, mAR5, mAR6 | the same; 377 and 122,176 B |
| `broadcaster_masthead_memo_test.go` | its snapshot `ttytest.MastheadSnap` (D-72) | setup | none recorded | none recorded |
| `broadcaster_loaded_test.go` | the station from `ttytest.Loaded` | setup | mAN1 | mAN1 |
| `golden_test.go`, `broadcaster_golden_test.go` | the golden check through `ttytest.CheckGolden` | setup | m694 | m694 |
| `broadcaster_golden_test.go` | A-33's DATA PULL golden, two files | golden | — | — |
| `cmd/watchpost/testdata/union-decls.txt` | re-captured | golden | — | — |

**The inventory's delta.** Three tests new, none removed: `TestTheAlertBoxsWindowIsTheOneADigitBuilds`,
`TestAnAlertCardCarriesItsCategorysTint`, `TestTheConsoleGoldenDrawsADataPull`.

**AP-CAPS-01's soft warnings** rise from 103 to 116: thirteen openers moved into new files or files the
prep touches, every one a line that was in the tree before it.

## Before B3: the move map, into a third package and into package scope (A-60)

**Prep 2's gate.** `make verify` green on its first run, 5,790 s, committed as `5060ceb2`.

**What the move showed.** B3's move, applied on `5060ceb2` and set aside for this commit, compiles
and vets on its first round, and `tools/gcprobe`'s tree test fails it on 34 keys, none a new escape:
- `app`'s keys name six of the console's messages as the compiler now writes them, `console.BedMsg`
  where the baseline has `tty.BedMsg`, at the same counts. The move map rewrote the source's own keys
  and the destination's, and no other package's; B2's move had no such key to show it;
- the root's 8 package-scope `[]string` escapes and its one `map[string][]string` are the console's
  once its files move. Which of a package's initializers a move takes, no name says.

**The fix (A-60).** A third package's key names a moved name through the destination, the source's
package name read from its clause; a name that did not move keeps its package. A package-scope
initializer is a key no function owns, counted across both packages as a compiler wrapper is.
`TestAThirdPackageNamesAMovedNameByItsNewPackage` and `TestAPackageScopeEscapeIsCountedAcrossTheMove`
were each seen failing on the map before the fix. On the moved tree, the fixed map compares OK: 4,001
escapes in 1,995 keys, none new, and 7,268 inlined calls in 4,599 keys, none lost; on `5060ceb2`, the
same totals in 1,992 and 4,591 keys.

**The changed-line table.**

| File | Line | Kind | Mutants before | After |
|---|---|---|---|---|
| `tools/gcprobe/main_test.go` | the move test's fixture as `movedFixture`, its source package given a file | setup | — | — |
| `tools/gcprobe/main_test.go` | a third package's keys; package scope; a source with no package refused (A-60) | assertion, new | — | none recorded |

**The inventory's delta.** Two tests new, none removed: `TestAThirdPackageNamesAMovedNameByItsNewPackage`
and `TestAPackageScopeEscapeIsCountedAcrossTheMove` (`tools/gcprobe`).

## B3: the console (`modes/tty/console`)

**The re-check (step 1)** is the first prep's, on `9aa93cfe`, in "Before B3: the console's API in
place"; the second prep's walk over the move's file set left three reaches across the boundary, each
the move's to add. On `5060ceb2` the move, applied by a type-checked plan of every use that crosses
it, compiled and vetted on its first round; it found the move map's two missing cases, which landed
first (A-60), and two tests that read a file by its path, which the move fixes.

## B3's move: the console in its package (A-61; D-74)

**The move (A-61).** Fifty-three files `git mv`'d whole, by script: the console's twelve
`broadcaster*.go` files and the 41 test files that hold its tests alone, the 37 `broadcaster*_test.go`
files and four more (`console_finish_test.go`, `heldcount_test.go`, `projection_cache_test.go`,
`station_wording_test.go`), with its fourteen goldens into `modes/tty/console/testdata`. The plan
was computed on the tree before the move, from the type checker's record of every use of a
package-level name: a root file's use of a moving name became `console.Name` (97 sites, 17 of them
non-test), and `app`'s `tty.Name` for a moving name `console.Name` (50 sites, 11 non-test: the six
messages and `MainTrackSlots`). Each edited file gained the import, or swapped it where it named
nothing else of `modes/tty`. No moving file named a root name but the three reaches prep 2 left, so
the console gains its own: `TestMain` through `ttytest.Main`, the `raceEnabled` pair and its
`-update-golden` flag (A-33). The first build and `go vet ./...` were clean; `gofmt` sorted the new
imports into their groups.

**Two tests that read a file by its path,** which no type check sees: `memo_positions_test.go` reads
the console's memo key from `console/broadcaster_memo.go`, and the rail test reads 0.16.0's mock one
directory further up.

**The comment pass (A-33).** The moved code's 405 bare citations take the release that wrote them,
which `06_docs/ids.md` says is the file's history: the first commit, following renames, whose diff
adds the ID, and the first release tag that contains it. 352 resolve to a release whose record has
the row; the 53 others were read one by one:
- 0.16.0's IDs its record never tabled (D-97, D-103, D-110, D-111, D-112, D-116, D-160) take 0.16.0,
  as A-54 ruled D-112, and so do NFR-3 and NFR-7, its requirements' bullets;
- DR-1, DR-7 and PD-3 are 0.14.0's director requirements (`multi-voice-support`);
- D-360, D-362 and D-367 are 0.19.0's, which O2 ruled; their lines were last written in 0.19.3 and
  0.19.6;
- a follow-up takes the release that opened it, the first tag containing the commit that added its
  row: F-30 0.14.0, F-55 0.15.0, F-205 0.18.0, the rest 0.16.0.
355 insertions qualify all 405, and a paragraph they pushed past its own widest line is re-wrapped
to that width, prose only. Comments elsewhere that named the console's files by their old place
name them where they are (`dashboard.go`, `masthead_memo_test.go`, `frame/clip_ansi_test.go`,
`platform/lineup/schedule_index_test.go`).

**The instruments, each seen failing on a partial move.**
- **The union** (`TestTheTwoTreesDeclarationsAreConserved`) is unchanged by the move and the comment
  pass: the same golden, no re-capture. With `Manageable`'s body edited it fails, one declaration new
  and one gone; restored by copy, it passes.
- **`gcprobe`** with B3's line in `06_docs/perf/moves.tsv`: OK, 4,001 escapes in 1,995 keys and
  7,268 inlined calls in 4,599 keys, none new and none lost. Without the line: 393 failures.
- **The test inventory's comparison**, on the move's own keys (B0's plain record with the console's
  tests in `modes/tty/console` and the clip tests in `frame`): without an accept file, 196 are gone;
  with `06_docs/testinv/accept-B3.tsv`, B2's two rows and B3's 194, all 2,006 kept; with
  `TestConsoleGoldens`' row removed, that one is lost.
- **`make graph`**: OK, 11 figures, none above its baseline. The console's reach into `dashboard.go`
  is 0 of 13: the row reads the twelve files where they are now, and their package cannot name the
  root's. Read by the old prefix, the row would count no files and say 0 for that reason instead.
- **`make mutant-anchors`**: 78 of 1,060 failed on the move, 77 by path and mAL2 by its text; all
  match after the re-points.

**Mutants.** 77 re-point by path. Three change their text (A-25): mAL2's anchor and mAB4's inserted
line take the qualifier, and mAN1, which gives the console the Observer's five day cells through the
root's `extRowDays`, writes the 5 that constant holds, since the console cannot name it. Every mutant
on a file the move edited, 97 on the importers and 77 on the console's, was applied and built: the
two that would not build were mAB4 and mAN1, before their re-texting. mAL2, mAB4 and mAN1 are each
caught by their recorded killers.

**P10.** The rail's P10-06 row re-keys to `modes/tty/console/broadcaster_rail.go`. `make p10`'s one
live finding on the move was the console's density, 0.41 across 56 changed functions, which rode the
root's row before the move: ratified at its measured figure (D-74). The root reads 0.51 across 53,
above its floor of 0.42. The seven Router rows and `Dashboard.View`'s still match, and are re-proved
per surface: the four findings left (`Router.update`, `Router.scopedMessage`,
`Router.throughToObserver`, `Dashboard.View`) are the checker matching a method's name, since the
console's `Update` and `View` are now in another package, which cannot import `modes/tty` and so
cannot hold a Router field; the Dashboard's are unchanged. The reasons stand as written. The
console's row first named the root's floor in its narrative, which `p10floor` read as the row's own,
the first figure after FLOOR; it now says "its floor". `make p10`: 0 live, 0 unmatched, 0
unratified, the mirror regenerated.

**The living documents (package map §9).** The console's `doc.go` maps its twelve files; the root's
loses their row. `docs/architecture.md` gains the console's row; `docs/extending.md`,
`docs/where-things-happen.md` (its vocabulary row's `New` among them), `docs/accepted-costs.md` and
`06_docs/follow-ups.md` name the console's files where they are, and 0.16.0's required reading's
D-51 row its `broadcaster_rail.go`. 0.19.6's as-built page draws B0–B3, the console between the root
and the kit and `app` sending it the six messages; the atlas reads it. The plan's citation of
`cardPulledShort` names its file where it is.

**The changed-line table.**

| File | Line | Kind | Mutants before | After |
|---|---|---|---|---|
| `console/main_test.go`, `console/race_test.go`, `console/norace_test.go` | `TestMain` calls `ttytest.Main`; the `-update-golden` flag; the `raceEnabled` pair (A-33) | setup, new | — | — |
| `memo_positions_test.go:TestEveryPositionFieldHasAReason` | the console's memo file by its path | setup | none recorded | none recorded |
| `console/broadcaster_rail_test.go:mockTrackColumns` | 0.16.0's mock one directory further up | setup | none recorded | none recorded |
| `cmd/watchpost/testmain_test.go` | CK-7's floor gains `modes/tty/console` | assertion | none | none recorded |
| `tools/graph/figures.go` | the console's reach reads `modes/tty/console/broadcaster` | assertion | none | none recorded |
| `06_docs/graph/exported-tty.txt` | the root's list loses the console's 39 names and methods | golden | — | — |
| `06_docs/testinv/goldens-B3.txt` | A-33's two goldens in the console's `testdata` | golden list | — | — |
| the root's and `app`'s tests | 119 qualifiers (`console.`) and their imports | setup | — | — |

**The inventory's delta.** Moved, and accepted: the console's 187 baseline tests and their subtests,
194 keys, `modes/tty` to `modes/tty/console`. No test new; no test removed.

**AP-CAPS-01's soft warnings** rise from 116 to 128: the comment pass and the qualifiers touch
paragraphs that open as they did, and every one of the 128 openers is at `5060ceb2`.

## B3's close: the inventory, the plan's tests held, the sweep's inputs (A-62)

**The move's gate.** `make verify` on the move, committed as `2ed2ac51`: every gate green, 5,492 s.

**The inventory (D-36).** `make test-inventory INVENTORY_ACCEPT=06_docs/testinv/accept-B3.tsv`
against B0's baseline: every one of the 2,006 plain, 2,006 property and 2,005 race tests and
subtests kept with its outcome, the console's 194 keys and B2's two clip tests by the accept file.
Seven new in each mode: B2's four, and the second prep's three
(`TestTheAlertBoxsWindowIsTheOneADigitBuilds`, `TestAnAlertCardCarriesItsCategorysTint`,
`TestTheConsoleGoldenDrawsADataPull`), each in `modes/tty/console`. No test removed.

**The plan's tests held (A-37).** B3 joins `landedBatches`; its section names no test by name.

**The sweep's inputs (A-62).** `BATCH_BASE=09bd1cbc`, B2's closed commit, which derives 136 mutants;
`SCOPED_PATHS` is `06_docs/mutants/scoped-paths-B3.tsv`, the card window's file and the 49 console
files moved whole since that base; `SCOPED_FUNCS` is `06_docs/perf/renames.tsv`, with prep 1's
sixteen exports. The changed-line table expects mAU2 and mW5 to report, killed since D-52's split by
`TestTheAlertBoxsWindowIsTheOneADigitBuilds`.

**B3 in commits.** 6, the plan's 2: the instruments took two commits, one before the prep (A-57) and
one before the move (A-60), and the prep two, the console's API in place (A-58), then the tests across
its boundary (A-59); the batch map says so. B3 closes on this commit's `make verify-full` and the
scoped sweep.

## B3 closed: the sweep, its seven reports, and three red baselines (D-75)

**Three red baselines.** The first three runs of `make mutant-scoped BATCH_BASE=09bd1cbc
SCOPED_PATHS=06_docs/mutants/scoped-paths-B3.tsv SCOPED_FUNCS=06_docs/perf/renames.tsv` on `ceee5635`
stopped at the baseline, each on `TestTheTreesKeepWhatTheCompilerDecided`, no mutant judged. Each was
started from a shell without the session's toolchain on its path, so Homebrew's go 1.27.4 ran: the same
version, which `compare`'s check accepts, with its standard library outside the module cache, where
`external` keys a file by its base name. 154 keys read as new and lost, every one a generic from
`slices`, `maps`, `cmp`, `net/http` and `sync/atomic`. Reproduced by running the test under that go:
the same 154. The script keeps a red baseline's failing lines and not the test's message, so the
message was read from a copy of its output taken while the run stood. Every green run before had the
toolchain on its path, the gates and the pre-checks among them. B4's instruments-first commit makes
`gcprobe` refuse a toolchain other than its baselines' (D-75).

**The sweep, with the toolchain.** Its baseline green, 136 of 136 CAUGHT, none SURVIVED, none NO
EVIDENCE, in 1,751 s; a run through a scratch copy of the target that kept the baseline's output gave
the same verdicts and reports. Seven reports, each a kind ruled before (D-75):
- **D-52's split, 2:** mAU2 and mW5, caught by `TestTheAlertBoxsWindowIsTheOneADigitBuilds`, as the
  changed-line table expects.
- **D-58's split, 3:** m744, m745 and m747, caught by the kit's `TestTheMastheadKeyCoversItsNamedInputs`,
  as at B2 (D-70).
- **The move, 1:** m694, its killer `TestConsoleGoldens` moved with the console (A-61).
- **Prep 1's cut, 1:** mW6, its anchor `Dashboard.showCard` in `card_window.go`, cut from a file that
  stays (D-69), its killer the record's.

**B3 closed, 2026-11-24.** `make verify-full` on the closing tree, committed as `ceee5635`: every gate
green, the whole corpus judged, 6,693 s. The scoped sweep on `ceee5635` as above. `make p10` on
`ceee5635`: 0 live, 0 unmatched, 0 unratified. B3 in commits: 6, the plan's 2 (the batch map).

## Before B4: `gcprobe` refuses a toolchain outside the module cache (A-63; D-75)

**Instruments first (D-75).** `gcprobe` keys a standard-library file as `std/<path>` only under the
module cache's toolchain, and B3's sweeps showed what a system go of the same version does to the
keys: 154 generics from `slices`, `maps`, `cmp`, `net/http` and `sync/atomic` read as new and lost,
and the version check passed them. `record` and `compare` now ask the go on the path for its GOROOT
and refuse one whose library `external` would not key as `std/`, exit 1, with the reason; the check
asks `external` itself. `TestAToolchainOutsideTheModuleCacheIsRefused` holds the module cache's root
and a system root, seen failing on a planted check that accepts every root. Under Homebrew's go the
tree test now fails on one line naming the toolchain, where it failed on 154 keys. It lands before
B4's re-check, in a commit of its own.

## Before B4: the re-check, the split sites' tests and the Overlays guards (A-64; D-76)

**The re-check (step 1), on `d434359f`.** Design MS's facts against the code. Most stand with their
lines moved: the 381 map methods in 30 `map_*.go` files and the six in root files, the adapters,
the split sites, `Env`'s sources and the hooks on `Config`. Changed since the design (A-64):
- the hook writes after construction are 39, all in `modes/tty`'s tests, 45 with `PropagationAck`'s
  six; the plan's 41 is that count at `e57afeaf`, and B0.6's trace added four;
- the anchors whose text changes are 146 in `map_*.go`, 147 with `motion.go`'s m613;
- `observerScoped` keeps 7 root types, not nine; `d.after` falls back to `frame.TickEvery`;
- the memo guard's walk is `internal/ttytest/perturb.go`, B2's move, its embedded-struct rule as MS-1
  describes;
- two closes as a last act and five terminal `uiTouched`/`settled` calls are not on MS-1's list: a
  plain `Want.Close` and S11's kind, no new split site.

**The field move waits for the methods (D-76).** `mapModel` embedded with its fields and no method
moved compiles every test unchanged and keeps `Dashboard` at 6,584 bytes (`mapModel` 3,424), but each
promoted access is one selector deeper, so `rainIsRadar` (81) and `radarChip` (82) cross the
inliner's budget of 80 and 14 inlined-call keys are lost; `gcprobe` fails it. The fields move with
the methods in B4.3, where `m.mapPane.x` is as deep as `d.mapPane.x` today. B4.1 is tests only.

**The split sites (A-31).** Each site's wrong order planted, 24 plants, `modes/tty`'s tests run on
each:

| Site | Plant | Caught by |
|---|---|---|
| S1 | the window opened after the map is built and drawn | tests that stand (`TestEveryEventThatChangesTheFrameDrawsIt` and eight more) |
| S2 | the frequency entry's two Enters: drawn, then closed | `TestTheFrequencyEntryClosesBeforeTheMapIsDrawn` |
| S3 | the finder closed after the recentre and the draw | `TestAFoundPlaceIsDrawnOnceTheFinderHasClosed` |
| S4 | the Propagation mode asked before the acknowledgement closes | `TestNothingIsFetchedBeforeTheAcknowledgement` |
| S5 | the selection followed before it moves | `TestTheMapFollowsTheSelection`, the router trace |
| S6 | the acknowledgement's scroll key, the chart's PgUp and PgDn, dropped | `TestTheAcknowledgementAndTheChartScrollAtTheFloor` |
| S7 | the clamp to the lines' end dropped: the menu's focus, PgDn, a place kept | `TestTheMenusScrollStopsAtTheTextsEnd`, `TestPgDnStopsAtTheWindowsLastPage`, `TestAPlaceKeptNeverScrollsPastTheWords` |
| S8 | the menu's save made after the switch is marked saved; the save last | `TestAMenuSwitchIsSavedFirst` (and, before, the router trace) |
| S9 | the same in the Propagation mode's tint; the save first | `TestAWeatherTintChosenInThePropagationModeIsSavedLast` |
| S10 | the same in R; the save last | `TestTheModeSwitchIsSavedFirst` (and, before, the router trace) |
| S11 | seven terminal `uiTouched` calls dropped | tests that stand (`TestAnArrowOnASavedSettingMarksItForSaving` and four more) |

S2 and S3's wrong order is redrawn by the update's own steps, so the frame left is the same; the test
holds every draw after the key to the map window's size, and the wrong order draws one at the entry's
111×29 first. Each new test passes on today's code and checks its premise.

**The Overlays guards (A-33; m4-before.md).** `TestEveryRegistryTheMenuIsBuiltFromHasItsRow` derives
the rows from the registries the menu is built from, each layer, alert category and detail switch
once, beside the HUM LEAD's hand-listed layout (0.18.0 D-141); seen failing on Tides and on Rail
dropped. `TestOnlyADetailRowReachesSwitchRowsFallThrough` reads `rowKind`'s constants and the kinds
`switchRow`'s cases name from `map_boxes.go`, so a new kind without its space case fails before any
row of it exists; seen failing on a planted kind and on the preset's case removed. The fall-through
is unchanged: a guard only.

**The changed-line table.** No test line changed; two test files are new
(`map_split_sites_test.go`, nine tests; `map_menu_guard_test.go`, two), and no production line.

## Before B4: the map's hooks held once (A-65; D-77, D-78)

**What B4.2 holds (D-77).** The hooks alone. `Env`, `Want`, `Step` and `Window` have no caller until
the map's methods take an `Env` and return a `Want`, so they land in B4.3 with `mapEnv`,
`applyMapWant` and the round-trip test, their 2a names put to the HUM LEAD first.

**The hooks.** The 17 hooks that were `Config` fields are one `Hooks` (`map_hooks.go`), carried by
`Config.Map` and taken once by `NewDashboard`. `app`'s `mapConfig` returns them as one keyed literal and
`ttyConfig` adds the finder, keeps the value on `livePipelines` and hands out its address. The
Router's ear is `Config.FrameTimed`, the map's `Hooks.Timed`, both from one value.

**Where the pointer is held (D-78).** On `Dashboard`, the field raises the map's reach to 73 against
72, the one new symbol of the model's files a `map_` file reads. Held in `mapModel`, declared now with
that field alone and embedded, the reach is 72 and `gcprobe` is clean: no lost inlining, no new escape.
B4.3 moves the map's other fields and its methods onto it.

**Three things the instruments found.**
- `gcprobe` failed the first build on two new escapes: an empty `&Hooks{}` in `NewDashboard`, now the
  shared `noHooks`, and `app`'s literal, now held by value on `livePipelines`.
- `make graph` failed it on four new crossings, names `mapConfig` gained (a parameter, a local and two
  imports), and on a fifth after the first fix; `mapConfig` now gains none, 283 against 283.
- The guard failed on four test lines that the first rewrite left as `d.mapHooks.NewMap, ownHooks(&d).MapFeed = …`,
  each a write through the pointer every copy shares; each now writes on one copy.

**The changed-line table.**

| Kind | Lines | What |
|---|---|---|
| production, `modes/tty` | 14 files, `map_hooks.go` and `map_model.go` new | `d.cfg.<hook>` reads become `d.mapHooks.<hook>` (36 in `map_*.go`, 2 in `dashboard.go`, 12 in `timing.go` with the Router's 4 renamed to `FrameTimed`: 50, where D-77's question said 21, the count of file-and-field pairs); `Config` loses the 17 fields and gains `Map` and `FrameTimed` |
| production, `app` | `dashboard.go` | `mapConfig`'s hooks one literal, `ttyConfig`'s wiring; most of the count is `gofmt` realigning the Settings lines' comments |
| tests, `modes/tty` and `app` | 59 files, +381 −180 | 139 literal elements moved into `Map: &Hooks{…}`; 38 writes to `ownHooks`, 4 to `configHooks`; `app`'s reads of a built `Config` through `.Map`; two timing tests set both ears; the guard and its helpers new (D-14 rows) |
| instruments | `tools/graph/figures.go`, `exported-tty.txt`, `record_test.go`, m772 | `Hooks` the map's carrier; `Hooks` listed; A-20's claim on `map_model.go`; m772's anchor, old `d.cfg.MapAreaName(centre, viewWidthKm(v, centre.Lat))`, new `d.mapHooks.MapAreaName(centre, viewWidthKm(v, centre.Lat))` |
| goldens | `model-from-config.golden` (+2), `union-decls.txt` | `mapHooks` among the fields built from the `Config`; 41 declarations edited, `Hooks`, `mapModel` and `noHooks` new |

## Before B4: the map's model, its fields and its methods (A-66; D-79 to D-82)

**The names (D-79, D-80).** The seam's types are unexported and `map`-prefixed in 2a: `mapEnv`,
`mapWant`, `mapStep`, `mapPick`, `mapStation`, `mapModal`, and MS-4's view and want as
`mapSettingsView` and `mapSettingsWant`. The model's receiver is `mm`, so the library's map stays `m`.

**The model.** `mapModel` holds the pane, the choices, the cost, the closings and release delay, the
keymaps, the hooks and `ackSeen`. The 387 methods moved onto it by a type-aware rewrite: the receiver
`(mm mapModel)`, `Dashboard` results `mapModel`, `e mapEnv` last on the 284 that read the root, each
root read its Env field, and each call to one of them passing `e`. 84 sites the rewrite could not map
were cut by hand: the eleven split sites, the Settings rows, and five method values.

**The split sites.** Each write the map made to the root is now an ask the Dashboard applies after the
call (`applyMapWant`), and where the map read what the write changed, the call ends at the write and
the map's own step runs after it with a fresh Env. Two things the tests found:
- `erase_test` showed the five key adapters must each name their window, not ask the Dashboard's
  `modal`: a test may hand an adapter a key with no window open.
- The router trace showed a save first in the batch nested the map's batch inside the Dashboard's
  (`batch(r04,batch(r03,…))` where it had `batch(r04,r03,…)`). The calls that save first hand their
  commands back with the save (`Settings.Led`), so the Dashboard batches them flat after it, as the
  map's code did; the trace golden is unchanged.

**The named field (D-81).** Embedded, the model's 387 methods were promoted onto the `Dashboard`, and
because the `Dashboard` is a `tea.Model`, the compiler emitted a wrapper for each: `gcprobe` counted a
small body's escapes three times. Named, no wrapper is left. Every path that read through the
embedding was re-pointed by a second type-aware pass, 1,693 selectors in 93 files, before the field was
named. With the field named, the memo guard's walk descended into the model once and stopped, leaving
the pane and the choices unperturbed and the guard green: it now walks the model as a model of its own
(A-31's twice). Planted, `mapPane.failed` out of the memo key fails it with the second walk and passes
silently without it.

**The compiler (D-82).** Against `e57afeaf`, `gcprobe` failed four ways. The shared bodies' wrappers
made callers inline more than they had (`after`, `clock`, `markEnds`, the selection): the map now calls
the shared functions direct, and five methods came back under the inline budget. Two more stayed over
it, `rainIsRadar` and `radarChip`, until each took the one value it reads (`radarFace` the ASCII flag;
`rainIsRadar` its caller's mode, asked once before the loop). What no rename can carry, the code carved
into new functions and the calls the seam made field reads, is `excused-B4.tsv`'s 135 keys, each with
its class; `gcprobe` fails on a key outside it, past its count, or no longer needed, seen failing with
one line held out. The alloc pins pass, and the trees inline more calls in all than at baseline.

**The mutants.** 159 anchors drifted. 133 were carried by the rewrite's own rules, anchor and
replacement alike, each accepted only where it matched once; 26 by hand at the sites the split cut,
each the same fault in the new code. `06_docs/mutants/repoint-B4.tsv` is A-11's old-and-new table.
Seven new, mMS1 to mMS7, over the switches A-31 names: run against the whole tty suite, five were
killed and two survived, the scroll a call reads after its own write; `TestPgDnKeepsTheMenusFocusInView`
now holds that site, green on B4.2's tree, and kills both.

**The first gate failed at `make dupes`** (`verify-runs.md`): two new groups, `openPropFind` and
`openPropFreq` once each had the mode's test in place, and the two translations between the
Dashboard's windows and the map's, mirrored switches. The two entries now wrap one `openPropEntry`,
which is not inlined, so they inline into `onMapKey` as at baseline; the translations read one table,
`mapWindows`, mMS1 re-pointed to it and killed again.

**The second gate failed at `make mutant-check`** (4,727 s, `verify-runs.md`): m123, m364 and m399 left
the tree uncompilable. Their anchors held through the move, so the drift list never named them, and
their replacements still read the Dashboard's `d`. The replacements now read the model and its Env,
the same fault; each compiles and is killed by the test it names, in a scratch copy. The table carries
the three, the same anchor before and after.

**A finding for B4.4.** `propRadiusKm`, in the memo key's choices part, reads the station and the role
from the Env, where A-31 has 2b's `MemoKey` choices part take none.

**The changed-line table.**

| Kind | Lines | What |
|---|---|---|
| production, `modes/tty` | 50 files, +3,140 −2,526; `observer_map.go` and `map_timing.go` new | the 387 methods re-homed; the seam's types; the split sites; the shared bodies' owners; `timing.go` split at the receiver |
| tests, `modes/tty` | 83 files, +1,521 −1,311 | the calls re-pointed (`withModel`, `withMap`, `envOf`); 330 assertion lines change only the path through the named field (D-81) and 319 the path and the Env a method gained (A-31); the rest are the tests new here, the Config listing's walk, the memo guard's second walk, and `ackSeen` read where it now lives |
| production, `app` | `timing.go` | a comment names both halves of the instrument |
| instruments | `tools/gcprobe`, `renames.tsv`, `excused-B4.tsv`, `record_test.go`, `measure_test.go` | the reviewed list and its test; 387 re-homes, the shared bodies, the receiver's text, `rainIsRadar`; A-20's claims on `map_timing.go` and `observer_map.go` |
| mutants | 169 files | 162 re-pointed, 7 new; the table |
| goldens | `model-from-config.golden` (+2), `union-decls.txt` | `ackSeen` among the fields built from the `Config`; 505 declarations new or edited, 439 gone or edited |
| docs | `where-things-happen.md`, `doc.go` | the map's open and its keys through the seam's adapters; `observer_map.go`'s row |

## Before B4: the hook audit and MS-7 re-measured (A-67; D-83)

**The audit.** Design MS-7 left one thing unverified: that no test copies a model and then writes a
hook, which would show in both copies once the hooks are one pointer. On `04d48c50` the writes after
construction are 38 lines in 19 test files, each through `ownHooks` on a local `Dashboard`, each
replacing B4.2's `d.cfg.X =` on the same value. At `e57afeaf` `Dashboard.cfg` was a value, so each
write reached that copy and the copies taken after it; `ownHooks` gives the value hooks of its own,
which keeps the same reach. None is affected. The acknowledgement's six writes are `ackSeen`, a value
field since B4.3, and no production code writes a hook after `NewDashboard`.

**The re-measure.** B0.12's tool read C4 as 416: the allowlist predates the seam, so a test reaching
the model through `d.mapModel` and `d.mapEnv()` counted as reaching the root. D-43 has the list
re-keyed through the move. `06_docs/graph/ms7-seam-B4.tsv` lists the seam's eight new root names, each
with the allowed names it stands for, and the tool reads it beside the allowlist; its planted test
was seen failing with the list ignored. Every baseline test keeps its class, 288 C3 and 120 C4; the
24 tests added since are 9 C3 and 15 C4. C4 is 135.

**Against D-22.** Three readers took disjoint thirds of the 135, the shared helpers judged once, and
each unserved claim was checked against the code and go-tuimaps v0.3.2's API. 69 are set up through
production entry points, 24 read through MS-6's planned API, 33 asserted as drawn, 9 unserved
(`06_docs/graph/ms7-c4-B4.tsv`). 22 verdicts carry a mark for a run to confirm, chiefly harness
filters that widen from one reply type to the 18 `Answers` takes. The 9: six read the library-call
log or the views drawn, from fields marked "tests only"; one the service-area circle handed to the
library; one the raw role table; one the map's reply types by name. **D-83:** they split at the
package line in B8, the map's half in `mapview` with what it reads, a static guard on the join.

**For the pilot.** MS-6 has no method for `mapActions` or `mapMinBody`, both read by the root in
production, and lists `HelpRows` without the keys and ASCII flag its caller passes. `mapPane.changed`
has no production reader.

**The changed-line table.**

| Kind | Lines | What |
|---|---|---|
| instruments | `tools/graph/main.go`, `main_test.go` | the seam's list read beside the allowlist; its planted test |
| data | `06_docs/graph/ms7-seam-B4.tsv`, `ms7-c4-B4.tsv` | the eight seam names; the 135 C4 tests' classes |
| docs | `rulings.md`, `implementation-plan.md`, this section | A-67, D-83; B8's first item names the 9 splits |

## B4's close: the inventory, the plan's tests held, the sweep's inputs (A-68)

**The inventory (D-36).** `make test-inventory INVENTORY_ACCEPT=06_docs/testinv/accept-B3.tsv`
against B0's baseline, on `71482d5a`: every one of the 2,006 plain, 2,006 property and 2,005 race
tests and subtests kept with its outcome. 24 new in each mode, B3's seven and B4's seventeen: the
split sites' and the Overlays guards' (B4.1), the hooks' (B4.2), the seam's and the PgDn test
(B4.3). B4 moved no test between packages, so it adds no accept file. No test removed.

**The plan's tests held (A-37).** B4 joins `landedBatches`; every test its section names is declared.

**The sweep's inputs (A-68).** `BATCH_BASE=7a4a10ed`, B3's closed commit, which derives 316
mutants. No `SCOPED_PATHS`: B4 moved no file whole, and the two it created have no old path.
`SCOPED_FUNCS` is `06_docs/perf/renames.tsv`. The reports expected are the anchors the split carved
into new functions, those `timing.go` gave to `map_timing.go`, m386's corrected killer, and the seven
new mMS mutants, each to be CAUGHT.

**The as-built page (A-68).** The first `make verify-full` on this close failed in `-race` after
1,305 s (`verify-runs.md`): `TestTheAsBuiltMapIsKeptInStep` reads this section's heading as B4 landed,
and `as-built-packages.md` still drew B0 to B3. The page now draws B4: the map's model in place in
`modes/tty`, reading the Observer only through its Env and answering with a Want; `architecture-atlas.html`
re-rendered from it.

**B4 in commits.** 6, the plan's 4: the instruments took a commit first (A-63) and the close one of
its own; the batch map says so. B4 closes on this commit's `make verify-full` and the scoped sweep.

## B4's closing sweep: 316 CAUGHT, 3 reports, the union left out (D-84, D-85)

**The sweep** (`make mutant-scoped BATCH_BASE=7a4a10ed SCOPED_FUNCS=06_docs/perf/renames.tsv` on
`2e451991`, 3,787 s): its baseline green; 316 of 316 CAUGHT, 0 SURVIVED, 0 NO EVIDENCE; 3 reports, so
B4 did not close on `2e451991`.
- **The split's carve, 2:** m386 and m441, each anchor moved from `Dashboard.applyPropFound` into
  `mapModel.foundRecentre`, the step the split carved from it to run after the finder closes (MS-1's
  S3), each killer the record's, as A-68 (4) expects.
- **The union, 1:** mAA3, one of A-3's seven kept equivalents, "was SURVIVED, now CAUGHT", caught only
  at the sweep's `./...` step by `TestTheTwoTreesDeclarationsAreConserved`. That test hashes every
  declaration under `app` and `modes/tty`, so it fails on every mutant there. Since B0.5 it would read
  the four kept equivalents in those trees (m16, mAA3, mAA4, mSC3) as CAUGHT, and any real survivor
  there the same way, in the release's full verdict sweep, where no comparison reports a killer
  changed. None of the other 315 reached that step.

**The fix (D-84).** `06_docs/mutants/run.sh` takes `MUTANT_SKIP`, a pattern passed as `-skip` to the
runs on the mutated tree, and `scripts/quality/mutant-verdicts.sh` sets it to the union at every step.
`TestTheSweepLeavesTheUnionOut` (`cmd/watchpost`) holds the pattern to the union's name, read from the
function, so a rename the pattern misses fails there.

**Seen failing first.**
- The guard, pointed at the committed script, fails with no `MUTANT_SKIP`; pointed at a copy whose
  pattern names another test, it fails naming the union; on the fixed script it passes.
- mAA3 alone through the fixed sweep (`MUTANT_ONLY=mAA3_`, on `2e451991`, 1,703 s): CAUGHT again,
  now by `TestTheTreesKeepWhatTheCompilerDecided` (`tools/gcprobe`), caught only against `./...`.
  The whole suite run on mAA3 in a scratch worktree fails exactly two tests, the union and that one:
  "FAIL inlining modes/tty | Dashboard.openSetup | nextRow: 0, against 1 at baseline", and the same
  of `stepRow`, the calls the mutant deletes.

**The compiler's baselines stay a killer (D-85).** mAA3 is CAUGHT by gcprobe's tree test, no longer a
kept equivalent that survives; six do. Its header, the comment on
`TestTheWindowOpensOnARowThisSurfaceDraws` and the Makefile's note on the scoped sweep say so. The
sweep run after the fix still reports it as "was SURVIVED, now CAUGHT", against 0.19.5's record,
and D-85 is that report's row.

**B4 in commits.** 7, the plan's 4: the instruments took a commit first (A-63), the close one of its
own (A-68), and the sweep's fix one more (D-84); the batch map says so. B4 closes on the scoped sweep
run on this commit.

## B4 closed: the sweep, its three reports, the union left out (D-84, D-85)

**The sweep, on the fix.** `make mutant-scoped BATCH_BASE=7a4a10ed SCOPED_FUNCS=06_docs/perf/renames.tsv`
on `54473be3`, 5,184 s: its baseline green; 319 of 319 CAUGHT, none SURVIVED, none NO EVIDENCE. The
three more than on `2e451991` are the `Makefile`'s mutants, m378, m673 and m674, derived because the fix
edited its note; each is caught by the record's killer. Three reports, each ruled:
- **The split's carve, 2:** m386 and m441, each anchor in `mapModel.foundRecentre`, carved from
  `Dashboard.applyPropFound` (A-68 (4)), each killer the record's.
- **The compiler's baselines, 1:** mAA3, "was SURVIVED, now CAUGHT", by
  `TestTheTreesKeepWhatTheCompilerDecided` against `./...`, as D-85 rules; the union caught nothing.

**B4 closed, 2026-11-26.** `make verify-full` on the closing tree, committed as `2e451991`: every gate
green, the whole corpus judged, 5,904 s. The sweep's fix, `54473be3`, on `make verify` (4,668 s), and
the scoped sweep on it as above. `make p10` on `54473be3`: 0 live, 0 unmatched, 0 unratified, the
mirror unchanged at 176 rows. B4 in commits: 7, the plan's 4 (the batch map).

## Before B5: the paired wall time, its arms in turn and alone (D-86)

**The first run.** `make bench-pair` on `31bca85f` against `e57afeaf`, under the standing
`taskpolicy -b` throttle, failed D-28: 7 benchmarks slower in both pairs, by 3 to 18 %. Six of them
(`Key`, `Parse27k`, `Overlay`, `KitDisplayWidth_styledRow` and both `LocationTable`s) are in
`platform/snapshot`, `platform/render` and `domains/fire/hms`, whose production code is the same at
both commits. The A/A comparison, `base1` against `base2`, the same commit, moved 18 of 28 benchmarks
significantly, by -23 % to +14 %. On the efficiency cores a frame took about 3.5 times as long as on
the performance cores; the tree's arm ran after the base's in both pairs; and the session's
`GOFLAGS=-p=2` ran two packages' benchmarks at once.

**The seventh, alone.** `ConsoleFrame_Miss` is in code B2 and B3 moved. Its two test binaries, built
once, run alternately for 12 rounds in ABBA order at `nice` alone, `-count 2` each, n = 24 an arm:
1.89 % faster on the tree (p = 0.000); the controls `ConsoleFrame` and `Key` unchanged; allocations
the same.

**The fix (D-86).** `tools/benchpair` runs pair 1 base then tree and pair 2 tree then base, so a
drift through the run slows the second arm of each and fails one pair at most; each arm's
`go test` takes `-p 1`. `make bench-pair` starts at `nice -n 19` alone, the one heavy run outside
`taskpolicy -b`; the Makefile's note and the plan's throttle line say so.
`TestTheArmsRunInTurnAndAlone` holds both: seen failing with pair 2 in the old order, and again with
`-p 1` taken out.

**The first gate failed** in `lint-authoring` after 1,595 s (`verify-runs.md`): `pairArms`'s comment cited
D-28 without its release (AP-CITE-01); it reads "0.19.6 D-28" now.

**The re-run** on this commit judges B2 to B4 on all 28 benchmarks.

## Before B5: the Settings window's redraw, its seam and its table (D-87 to D-89)

**The re-run.** `make bench-pair` on `61d93b7e` against `e57afeaf`, at `nice` alone, D-86's form:
the A/A comparisons within 1 to 4 %; one benchmark fails, `Setup_133x44_Miss`, +7.22 % and +6.34 %
with the arms in opposite orders, its allocations the same.

**The seam (D-87).** `Dashboard.mapSettings` asked `rowVisible` of all 31 of the map's rows each
time it was built, and `setupBlock` built it for each of the three map groups the window measures;
the map reads three. Run four ways interleaved, n = 24: HEAD +5.97 %, the three rows asked +1.73 %,
the view built once a frame as well +1.82 %. `mapSettingsView` now carries `MapsOnShown`,
`LayersShown` and `DetailLevelShown` in place of the mask, so a new read needs a new field. mMS5 is
re-pointed to the same fault, the three answers false; `TestTheLayersRowTogglesAndSaves` and
`TestSetupGoldenEveryTab` fail on it and pass restored.

**The hunt (D-88).** Bisected, interleaved, n = 20 to 24: B2's close and B3's unchanged against
`e57afeaf`; B4.1, tests only, unchanged against B3; B4.2 +2.03 %. Moving `mapModel` to the end of
`Dashboard` changed nothing (+1.14 % against the tree's +1.26 %), and the compiler's inlining on the
Settings rows is the same on both sides of B4.2. A profile diff of B4.1 against B4.2, 20,000
iterations each, puts it in `setupTable`: 16 instructions at the same alignment in both, copying a
4,104-byte static table into each caller, which the frame asks hundreds of times. `setupTable` alone
is 2.28 % slower in B4.2's binary; the table's source sits 40 bytes past a 64-byte line in both fast
builds and 8 in both slow ones. The residual was where the linker put the table.

**The table (D-88).** `setupRows` is the table built once at package level and read in place;
`setupRowOf` reads a row, and `visibleRowOfGroup` walks it by index; `setupTable` builds a copy for
the tests that want one. `TestTheSettingsTableIsNeverWritten` reads every file of the package for
an assignment through it, a step of it, or its address: its control plants six and finds six, and a
write planted in `setup_tabs.go` failed it by line. The code standards' P10-06 specimen says so.
`make p10` reports no finding on the table.

**The floor (D-89).** `make p10` found `tools/benchpair` at 0.50 over 14 functions, under its 0.54
over 13: D-86's `armArgs`, whose inputs `runPairs` refuses already. D-86's commit was made without
`make p10`. The row is re-ratified at 0.50 over 14 and the mirror regenerated.

**As built (A-69).** gcprobe saw four new escape sites, `castForSave`'s map and `mutedClassKeys`'
slice now inlined into `castApplyCmd`, `setupFinishCmd` and two method wrappers, their own keys
kept: seven rows of the reviewed list under D-82's "moved". A Settings miss allocates 4,631 times
against 4,639 at `e57afeaf`. The union's golden is re-captured, 41 lines. Re-pointed: mMS5, m799
and mAA4, each the same fault on its line.

**The pins that fell (D-28).** `make alloc-budget` holds 50 pins, 4 fallen. Two are this change's:
"Settings 133x44 miss", 4,619 allocations and 998,496 bytes against 4,625 and 999,504, and
"Settings 80x24 miss", 3,029 and 413,792 against 3,035 and 414,800. Two fell at B4.2 and B4's record
did not say so; run at B2's close, B3's, and B4.2, they hold, hold, and fall. "layout navigation
key", 7,136 bytes against 7,392, and "publish no-change frame 133x44", 81,961 against 82,215, each
the same count of allocations: B4.2 took the map's hooks out of the Config, and the Dashboard fell
from 6,584 bytes to 6,472, so a Dashboard on the heap takes Go's 6,528-byte size class where it took
the 6,784, 256 bytes less each.

**The first gate failed** in `race` after 1,373 s (`verify-runs.md`): `TestNoStructuralRuleScansOnlyItsOwnDirectory`
found the guard reading its own directory by `filepath.Glob`; it walks `declset.SourcePaths` and `TestPaths`
from `modes/tty` now, the tree's scope (TG-2).
The second gate, on that fix: `make verify` green, 4,364 s.

**The timing**, before the re-run: `Setup_133x44_Miss` with the table read in place, against
`e57afeaf`, interleaved, n = 24: -23.29 %; `Setup_133x44` and `Setup_80x24` unchanged.

**The re-run**, on `f8d8d093` (D-86's form, `nice -n 19` alone, GOMAXPROCS=4): `make bench-pair` OK,
28 benchmarks paired twice against `e57afeaf`, none slower by 2 % or more in both pairs.
`Setup_133x44_Miss` -22.97 % and -22.18 %. The arm run first reads about 1 % slower in either pair
(pair 1 has the tree ahead on most rows, pair 2 the base), the order D-86's two pairs cancel; the
single-pair moves above 2 % (`Key` +6.97 % then unchanged, `Parse27k` -3.23 % then +3.65 %,
`DisplayWidth_styledRow` +4.42 % then -1.19 %, `TimeToToneStart` unchanged then +4.18 %) each
reverse or vanish in the other. D-87's hunt is closed: B2 to B4 hold the timing on all 28.

## Before B5's move: the run's helpers and the test helpers, in place (D-90, D-91; A-70)

**The run's helpers (design AP-5).** `LockedCopy`, `SavePreference`, `CacheDir`, `UserCacheSubdir`,
`UserAgent` and `RequestStatsOf` cut whole, each with its doc comment, into `app/run_shared.go`
beside `app/every.go`, and the five unexported ones and `EveryTick` exported by `gopls rename`.
`RequestStats`, AP-5's name, read to P10-01 as recursion through `httpx.Client`'s method of the same
name, and is `RequestStatsOf` (D-90). `startSchedule`'s local `run` is `scheduleCtx`, so the package
will not be shadowed there. The export list gains the six until the move takes them out of `app`, and
`app/doc.go`'s file map names `run_shared.go`.

**The test helpers (design AP-9, A-24).** The nine pure helpers cut into `app/apptest_helpers_test.go`
under the names `apptest` will export, and the race pair renamed with them (A-70). `NWSFixtures` read
its fixtures by a path relative to `app`, which a caller in `app/internal/deck` would miss; it finds
them through `ModuleDir`, from the test's directory up to `go.mod`.

**The pin gate's spelling.** `TestEveryRaceSkippedPinIsInTheAllocBudget` found a race-skipped pin by
the literal `raceEnabled`, so `RaceEnabled` would have hidden every `app` pin from it, and from every
gate with it. It reads either spelling; its second planted file, `apptest.RaceEnabled`, was seen
failing on the old match.

**The maps.** `06_docs/perf/renames.tsv` gains the six renames scoped to `app`, and a seventh that
gives `propagationHolder.requestStats` its name back: gcprobe renames a name where it stands whole,
and after a dot it does. The first run of `TestTheTreesKeepWhatTheCompilerDecided` failed on that
method's two inlined calls, read as lost; with the line, none new, none lost.

**Mutants.** None re-pointed: every anchor matches (1,067), m183's on the holder's own method.

**P10.** `app/every.go`'s P10-02 row re-keyed to `EveryTick` (the plan's re-key table). The first
`make p10` reported D-90's finding and, with it applied, `app`'s density at 0.51 over 41 against its
floor of 0.61: the renames' callers count as changed, bodies otherwise unchanged. At `3ea507fe` it
read 0.64 over 11. Re-ratified at 0.51 over 41, re-measured at the move (D-91).

**The changed-line table.**

| File | Line | Kind | Mutants before | After |
|---|---|---|---|---|
| `cmd/watchpost/gates_test.go` | the race-skip match and its second control | assertion | none | none recorded |
| `app/apptest_helpers_test.go` | the nine helpers, cut; `NWSFixtures`' directory by `ModuleDir` | setup | — | — |
| `app/apptest_race_test.go`, `app/apptest_norace_test.go` | renamed, `RaceSlowdown`, `RaceEnabled` | setup | — | — |
| `app/schedule_test.go` | `EveryTick` in its failure messages | message | — | — |
| the helpers' call sites, tests' included | renamed (A-70) | setup | — | — |
| `app/testdata/declset.txt`, `cmd/watchpost/testdata/union-decls.txt` | re-captured: six names, 35 declarations | golden | — | — |

**The inventory's delta.** No test added or removed.

**The first gate failed** in `race` after 1,389 s (`verify-runs.md`), on three of the record's
checks and none of the code's: this section was headed as B5 itself, which holds the as-built page
to drawing B5 before the move has drawn it, so it is headed as B3's and B4's preps were;
`app/testdata/sharedlock/planned.tsv` placed no `run_shared.go`, and places it in `run` beside
`every.go`; A-70 named six files as wholes, now `wholeFileClaims` as A-66's and A-68's are.
The second gate, on those fixes: `make verify` green, 2,355 s.

## B5's move: the run's helpers and the test support in their packages (D-92, D-93; A-71)

**The move (A-71).** Five files `git mv`'d whole: `app/every.go` and `app/run_shared.go` to
`app/internal/run` (`every.go`, `shared.go`), and the shared test helpers and the race pair to
`app/internal/apptest` (`helpers.go`, `race.go`, `norace.go`), each with its package clause; `run`
gains a `doc.go` that maps its two files, and `apptest`'s and `app`'s maps follow. The qualifiers
are the compiler's own list: each name the build reported undefined was qualified at its position,
55 `run.` and 78 `apptest.` sites in 44 of `app`'s files, 15 of them non-test, each gaining the
import; `apptest.OfflineClient` reads `run.UserAgent`. `go vet ./...` is clean, and under
`-tags race` for `app`. `run` imports nothing under `app`; `apptest` imports `run`.

**The comment pass (A-33).** The moved code's four bare citations take their releases: `0.9.0 AI-1`
and `0.9.0 UAT 71`, from the first commit; `0.16.0 F-102`, the release that opened it; and
`0.15.0 FR-1.1`, the single config owner the comment names, read by hand, since the line was last
written in 0.18.0's commit, whose FR-1.1 is the map key.

**The instruments, each seen failing on a partial move.**
- **The union** is unchanged by the move: the same golden. With `UserCacheSubdir`'s body edited it
  fails, one declaration new and one gone; restored by copy, it passes.
- **`gcprobe`** with B5's line in `06_docs/perf/moves.tsv`: without it, 38 failures. With it, three
  remained, all `LockedCopy`'s: a generic's body is compiled in the package that instantiates it, so
  its three escapes and twelve inlined calls are keyed to `app` under the bare name, and none to
  `run`. Three rows of class "moved" in `06_docs/perf/excused-B4.tsv`; then OK, 4,002 escapes in
  1,997 keys and 7,491 inlined calls in 4,783 keys, none new and none lost, 145 keys excused.
- **`make graph`**: OK, 11 figures, none above its baseline; `app`'s unexported crossings under the
  planned map 273 against 283.
- **`make mutant-anchors`**: all 1,067 match; no mutant sits on a moved file.
- **The test inventory**: no test moves, since `EveryTick`'s two stay in `app/schedule_test.go`
  (A-70); B5's close runs it.

**P10.** `every.go`'s P10-02 row re-keys to `app/internal/run/every.go`. The first `make p10` on the
move reported the race pair, `norace.go`'s directive and `race.go` left out of the analysed build,
ratified on the dump pair's precedent (D-92), and the two packages' density: `run` 0.50 across 6,
a row of its own, and `apptest` 0.00 across 10, its row amended to the helpers (D-93). `app` reads
0.59 across 39, above D-91's 0.51.

**The living documents (package map §9).** `docs/architecture.md` gains `run`'s row. 0.19.6's
as-built page draws B0–B5, `run` under `app` and `apptest` importing it; the atlas reads it.
`app/testdata/sharedlock/planned.tsv` places the moved files by their new paths.

**The changed-line table.**

| File | Line | Kind | Mutants before | After |
|---|---|---|---|---|
| `app/internal/apptest/helpers.go:OfflineClient` | `run.UserAgent` | setup | — | — |
| `06_docs/graph/exported-app.txt` | the root's list loses the seven names | golden | — | — |
| `app/testdata/declset.txt` | the root loses the seven | golden | — | — |
| `app/testdata/sharedlock/planned.tsv` | the five files and `run/doc.go` by their paths | assertion | none | none recorded |
| `06_docs/perf/excused-B4.tsv` | `LockedCopy`'s three keys (A-71) | golden | — | — |
| `cmd/watchpost/record_test.go` | D-92's and A-71's whole-file claims | setup | — | — |
| `app/geodata_test.go:TestGeodataLoadsOncePerEntryPoint` | the test support's load left out | assertion | none recorded | none recorded |
| `app`'s tests and code | 133 qualifiers and their imports | setup | — | — |

**The inventory's delta.** No test moved, added or removed.

**The first gate failed** in `race` after 1,440 s (`verify-runs.md`): `TestGeodataLoadsOncePerEntryPoint`
counts the index's loads in every non-test file under `app`, and `apptest.IndexForTest` is one now.
The test support is refused a non-test importer, so its load never reaches the binary: the count
leaves `internal/apptest/` out, and a load planted in `run/shared.go` still fails it.
The second gate, on that fix: `make verify` green, 2,477 s.

## B5's close: the inventory, the plan's tests held, the sweep's inputs (A-72)

**The inventory (D-36).** `make test-inventory INVENTORY_ACCEPT=06_docs/testinv/accept-B3.tsv`
against B0's baseline, on `b6df7e17`: every one of the 2,006 plain, 2,006 property and 2,005 race
tests and subtests kept with its outcome. 25 new in each mode, B4's close's 24 and D-88's
`TestTheSettingsTableIsNeverWritten`. B5 moved no test between packages, so it adds no accept file.
No test removed.

**The plan's tests held (A-37).** B5 joins `landedBatches`; every test its section names is declared.

**The sweep's inputs (A-72).** `BATCH_BASE=31bca85f`, B4's closed commit, which takes in the work
before B5 too (D-86 to D-89). `SCOPED_PATHS` is `06_docs/mutants/scoped-paths-B5.tsv`, `every.go` and
the race pair, the files moved whole; `SCOPED_FUNCS` is `06_docs/perf/renames.tsv`, with the prep's
seven `app` lines. No report is expected: no mutant sits on a moved file, and the three D-87 and D-88
re-pointed keep their functions and their killers (A-69).

**B5 in commits.** 3, the plan's 2: the close took one of its own, as B4's did (A-68); the batch map
says so. B5 closes on this commit's `make verify-full` and the scoped sweep.

## B5's sweep: 35 of 35 CAUGHT, its one report (D-94)

**The close's gate.** `make verify-full` on the closing tree, committed as `826b681a`: every gate
green, the whole corpus judged, 6,355 s. `make p10` on it: 0 live, 0 unmatched, 0 unratified.

**The sweep.** `make mutant-scoped BATCH_BASE=31bca85f SCOPED_PATHS=06_docs/mutants/scoped-paths-B5.tsv
SCOPED_FUNCS=06_docs/perf/renames.tsv` on `826b681a`, 2,258 s: its baseline green; 35 of 35 CAUGHT,
none SURVIVED, none NO EVIDENCE. One report, against A-72's expectation of none:
- **The compiler's baselines, 1:** mAA4, one of A-3's kept equivalents, "was SURVIVED, now CAUGHT",
  caught only against `./...` by `TestTheTreesKeepWhatTheCompilerDecided` (`tools/gcprobe`). A-69
  re-pointed it, so the sweep derived it again. The whole suite run on mAA4 in a scratch worktree
  fails exactly two tests, the union, which the sweep leaves out (D-84), and that one: "FAIL inlining
  modes/tty | Dashboard.firstRowOfTab | Dashboard.shownOnSurface: 0, against 1 at baseline", the
  call the mutant deletes. mAA3's shape under D-85.

**The compiler's baselines catch it (D-94).** mAA4 is CAUGHT by gcprobe's tree test, no longer a kept
equivalent that survives; five do. Its header, the comment on `TestTheKeyboardNeverFocusesAHiddenRow`,
the `Makefile`'s note on the scoped sweep and the tooling backlog say so. The note's edit derives the
`Makefile`'s mutants, so the sweep runs again on the fix.

**The fix's gate.** `make verify` green, 5,316 s; committed as `8455434c`. `make p10` on it: 0 live,
0 unmatched, 0 unratified.

**The sweep again, on the fix: its baseline red (A-73).** On `8455434c` it judged nothing: its
baseline `./...` failed `TestAPanickingExecutorDoesNotKillThePump` (`app`) in 0.00 s. Run alone at
`GOMAXPROCS=4`, it fails 1 in 3,000 on `8455434c` and 8 in 9,000 on `e57afeaf`, none at
`GOMAXPROCS=1`; neither the pump nor its test changed on the branch. The test took the log when
`release(burst:a1)` arrived and asked it for `build(burst:b1)`, which runs off the lane and reaches
the executor before the release or after it. It now waits for each by name. 0 in 9,000 on the fix;
mB4 and mB7, its recorded kills, still fail it, each in 5.00 s.

**The fix's gate.** `make verify` green, 3,029 s; committed as `decd1f70`. `make p10` on it: 0 live,
0 unmatched, 0 unratified.

## B5 closed: the sweep on the flake's fix, its one report ruled (D-94, A-73)

**The sweep.** `make mutant-scoped BATCH_BASE=31bca85f SCOPED_PATHS=06_docs/mutants/scoped-paths-B5.tsv
SCOPED_FUNCS=06_docs/perf/renames.tsv` on `decd1f70`, 2,416 s: its baseline green; 37 of 37 CAUGHT,
none SURVIVED, none NO EVIDENCE. The two more than on `826b681a` are mB4 and mB7, derived because
A-73 edited their killer; each is caught by it, as recorded. One report, mAA4, "was SURVIVED, now
CAUGHT", by `TestTheTreesKeepWhatTheCompilerDecided`, as D-94 rules; D-94 is that report's row.

**B5 closed, 2026-11-28.** `make verify-full` on the closing tree, committed as `826b681a`: every gate
green, the whole corpus judged, 6,355 s. D-94's change, `8455434c`, on `make verify` (5,316 s); A-73's,
`decd1f70`, on `make verify` (3,029 s), and the scoped sweep on it as above. `make p10` on `decd1f70`:
0 live, 0 unmatched, 0 unratified, the mirror unchanged at 179 rows. B5 in commits: 5, the plan's 2:
the close took one of its own (A-68), and the sweep's report and its baseline one each.

## Before B6's move: the deck's type and its entry point, in place (D-95 to D-98; A-74)

**The re-check (step 1).** The plan's facts held against the code: 29 deck files and 35 of
`livePipelines`' methods placed in the deck by `app/testdata/sharedlock/planned.tsv`; the 35 methods
reach outside the deck only through the shared lock, the program, the station, the pool, the
watchlist and the priority assembler's warn, the design's seams (AP-2.2).

**The root's wiring, pinned (D-95, D-96).** A-32 asked a root test to read the re-fence through the
deck's surface. It cannot: the re-fence reaches the Director only through MasterControl's carry,
which the running schedule wires, and the re-resolve needs the player `Dress` builds, which opens the
audio output. `TestTheRootTellsTheDeckWhenTheStationMovesAndAttaches` reads the root instead: each of
`StationMoved` and `Attach` must be a statement of its function's own body, `StationMoved` after
`setStation`. Seen failing on mRW1 and mRW2, which delete each call, and on a plant that calls
`StationMoved` first. `TestTheDecksLockIsTheRoots` holds A-32's lock by what the deck does: with the
root's lock held, the deck's `StopProducer` waits. Seen failing with the deck given a lock of its own.

**The deck's type (design AP-2).** `Deck` takes the 17 fields and the 35 methods, receiver `dk`, its
player field `player` (A-32); `livePipelines` keeps 20 and holds `deck *Deck`. The bodies read the
root's lock by pointer and the station, the pool and the watchlist through `Config`'s three funcs;
`testLocation` reads the watchlist without its lock section, and `StopProducer` adds one, so the
shared lock's sections stay at 25 (AP-3). The deck's methods that sat in root files moved, each with
its doc comment, into `hooks.go` and `cards.go` (A-74 (1)).

**The entry point (design AP-1).** `New`, `FillConfig`, `Dress`, `Attach`, `StartVoice`,
`StartDirector`, `SetLocations`, `StationMoved`, `StopProducer`, `StopDirector` and `SynthSource`,
carved from `giveItAStation`, `ttyConfig`, `stationConfig`, `attachRadio`, `attachDeck`,
`startPipelines`, `restationTo`, `stopAll` and `diagSources`, `RunDashboard`'s order kept step for
step: the deck is readied after the station and before the console's configuration, its rows filled
while the player is nil, the program built at the root's one `NewProgram`, the severe index built in
`Attach` before `startPipelines`, the voice, the history and the Director in today's order, and the
schedule stopped last. `stationConfig` keeps the root's five rows. The cast block is the deck's
`CastBlock`; the root's `RenderCast` forwards to it. `VoiceDir` is exported for the diagnostics.

**The instruments.**
- **The trace** (design AP-7.2): its acts read `FillConfig`'s rows and the player as `tty.Radio`, its
  station and pool the deck's seams (A-74 (5)); the golden is unchanged, byte for byte.
- **The deadlock test** is split (D-97). The root's bed path drives the console's two rows on the deck
  `New` builds over `&lp.mu`; `TestTheBedAndTheStationMoveFinishUnderTheSharedLock` runs the seeded
  bed's four acts with `StationMoved` and `StopProducer`. Seen failing on mDL2, `StopProducer` called
  in `commit`'s section, which also fails the static check; and the deck's half on a second lock planted
  in the bed's step.
- **The deck's surface** gains tier 1 (design AP-1.5): the deck's files, as the planned map places
  them, export the 19 names and nothing else. Seen failing on a planted name.
- **The graph's crossings** (A-29), on a trial copy of the tree with the deck's 32 files and the 63
  test files of its reach moved into `app/internal/deck`: both packages build and vet, 13 root sites
  qualified, no unexported name crossing either way. The first trial found the eight tests design
  AP-9 names, each served above.
- **gcprobe**: the 35 methods' rename lines and 70 reviewed rows (A-74 (8)); then OK.
- **The goldens**: the declaration set, the union and the exported list (the deck's 15 names) re-captured.
- **dupes**: the ratified pair's site re-keyed to `Deck.bedRelays` (D-98).

**Mutants.** Nine re-pointed, the anchor text `lp` to `dk` and the player's field, five to the file
their code now sits in; each applied and seen caught by its recorded killer. mDL2, mRW1 and mRW2 are
new. 1,070 anchors match.

**P10.** `make p10`: 0 live, 0 unmatched, 0 unratified. `WatchStalls`' loop, test code until it moved
into `apptest`, takes the run's step total as its bound. `app` reads 0.63 over 107 changed functions,
above its floor of 0.51; `apptest` 0.00 over 11, at its floor of 0.00.

**The changed-line table.** "Moved" is a test function that changed file, whole; its lines are
unchanged unless the row says so.

| File | Test or helper | Kind | Mutants before | After |
|---|---|---|---|---|
| `app/deck_trace_test.go` | the trace's build and acts (A-74 (5)) | setup | the trace's | the same; the golden unchanged |
| `app/bedrelay_test.go`, `app/bedrelay_kept_test.go` | `bedDeck`, a `Deck` at Bonsall; `bonsallAt`, `stationSeam`, `bonsallPool` | setup | mAK1, mY1, mY2, mY4 | the same, each seen caught |
| `app/bedrelay_test.go` | `TestAMovedStationReResolvesItsRelays` drives `StationMoved` | setup | mAK4 | mAK4, re-pointed, caught |
| `app/deck_test.go` (from `pool_test.go`) | `TestMovingTheStationsRegionTellsTheDirectorTheNewFence` drives `StationMoved` | moved, setup | mRF3 | mRF3, re-pointed, caught |
| `app/attachdeck_test.go` | `TestARunWithNoDeckStarts`: `Attach` with no player; the severe index for the release watch | assertion | m450 | m450, re-pointed, caught |
| `app/dashboard_test.go` | `TestARunWithNoPlayerStillWatchesForReleases`, the root's half | new | — | none recorded |
| `app/air_test.go`, `app/airscope_test.go` | `Deck` literals; the station seams | setup | mZ3 | mZ3, caught |
| `app/request_compose_test.go`, `app/inject*_test.go`, `app/severe_read_test.go`, `app/radio_kept_test.go`, `app/director_pins_test.go` | `Deck` literals; the pool and watch seams | setup | mG0, mJ2, mJ4, mM5 | the same; mJ2 and mM5 re-pointed, caught |
| `app/schedule_test.go` (from `pool_test.go`) | the pool and the cut-over tests over `bonsallPool` | moved, setup | none | none |
| `app/hooks_test.go` (from `dashboard_test.go`) | `TestNarrateEventDecidesAtThePress` on a `Deck` | moved, setup | none | none |
| `app/hooks_test.go` | `TestTheDeckIsNilSafeBeforeWiring`, the deck's half of the nil-safety test | new | — | none recorded |
| `app/pipelines_test.go` | `wireDeckWarnings` asked of the root as `priorityWarn` | assertion | none | none |
| `app/pipelines_test.go` (from `severe_test.go`) | `TestDropSupersededKeepsOnlyTheReplacement`; `TestRecentPublishPokesTheDeck` counts the publish hook | moved; setup | none | none |
| `app/dashboard_test.go` (from `ticker_test.go`) | `TestCurrentWatchIsALiveStableSnapshot` | moved | none | none |
| `app/radio_test.go` (from `logic_test.go`), `app/voices_test.go` (from `diag_sources_test.go`) | the label and the preview tests | moved | m724 | m724, caught |
| `app/radio_test.go` | `TestTheRelayDirectorysClientIsHardened`, from `TestTheStationsClientsAreHardened` | split | none | none |
| `app/radio_kept_test.go` | `TestTheRadiosSourceSurvivesARestart`, from `TestTheOtherKeptSettingsSurviveARestart` | split | none | none |
| `app/settings_kept_test.go` | the alert radius written through the deck's `SetAlertRadius` row | setup | none | none |
| `app/severe_test.go` | `TestDeckSeesTheSnapshotBeingPublished` hands the index its snapshot directly | setup | none | none |
| `app/pool_publish_test.go`, `app/pool_once_test.go` | `stationPipelines`; `apptest.Oceanside` | setup | none | none |
| the map tests calling `ttyConfig` | two arguments fewer | setup | — | — |
| `app/sharedlock_deadlock_test.go` | D-97's root half; `apptest`'s watch | setup | mDL1 | mDL1; mDL2 new |
| `app/deck_test.go` | `TestTheBedAndTheStationMoveFinishUnderTheSharedLock` | new | — | none recorded |
| `app/wiring_test.go` | D-95's and D-96's structural test; the lock test | new | — | mRW1, mRW2 |
| `app/deck_surface_test.go` | tier 1 | assertion | none | none |

**The inventory's delta.** Seven tests added, none removed; the deck's tests change file within
`app`, and change package at the move.

**The first gate failed** in `lint` after 1,587 s (`verify-runs.md`): errcheck on the tier-1 check's
unchecked `Close` of the planned map. It reads the file whole instead.
The second gate failed in `lint-authoring` after 1,418 s: two of `app/deck.go`'s new comments cited
D-16 bare (AP-CITE-01). Each names its release, 0.19.6.
The third gate, on that fix: `make verify` green, 2,388 s.

## B6's move: the deck in its package (D-99; A-75)

**The move (A-75).** The deck's 32 files, the prep's `deck.go`, `hooks.go` and `cards.go` among
them, 64 test files and the trace's golden `git mv`'d whole to `app/internal/deck`, each with its
package clause; the deck gains a `doc.go` that maps the 32, and `app`'s map keeps the root's files.
The qualifiers are the compiler's own list, 13 `deck.` sites in the root. The test files are the
deck's reach: a probe over each file's references, then a trial copy of the tree compiled with them
moved; two that name no deck symbol, `segments_completeness_test.go` and `deck_surface_test.go`,
were found by their failures and moved too. `go vet ./...` is clean, and under `-tags race`.

**D-24.** The platform `TestMain` moves with the GOOS seam it steers; the root keeps a `TestMain`
of its own, `apptest.Main` alone. `make test-platforms` already runs `./app/...`.

**The tests a move touches (A-75 (3), (4)).** `segments_completeness_test.go` reads `report.go`
through `apptest.ModuleDir`; the band's single owner is the deck's `mastercontrol.go`; the graph's
deck-only list names the cutback test's path. The deck's surface test keeps its three tiers, and the
root's exported methods on its unexported types are held by a root test of their own, seen failing on
a planted method.

**The instruments, each seen failing on a partial move.**
- **The union** is unchanged by the move: the same golden. With `StopDirector`'s body edited it fails,
  one declaration new and one gone; restored by copy, it passes.
- **gcprobe** with B6's line in `06_docs/perf/moves.tsv`: without it, 2,312 failures. With it, A-74's
  rows took the deck's package and their callees the `deck.` prefix, and 17 rows of class "moved"
  account for names both packages have and generics compiled in both (A-75 (5)); then OK.
- **The graph**: `app`'s unexported crossings under the planned map fall from 273 to 111, the deck's
  share gone; the cutback test reaches the deck alone.
- **The shared lock**: 25 sections, the planned map's paths re-keyed.
- **The test inventory**, `make test-inventory INVENTORY_ACCEPT=06_docs/testinv/accept-B6.tsv`
  against B0's baseline: with the deck's 364 tests mapped and not their subtests, 76 subtests read as
  gone; with all 440 keys, every one of the 2,006 plain, 2,006 property and 2,005 race tests and
  subtests kept with its outcome, 33 new in each mode, the seven of B6's prep among them.

**The comment pass (A-33).** The moved code carries 535 bare citations. The 513 that cite a release's
row take the release that wrote them, by B3's method: the first commit, following renames, whose
diff adds the ID to the file its line came from, and the first release tag containing it; lines the
prep cut into new files were traced to the root files they came from. 479 releases are written, one
naming every ID after it in its sentence. 473 resolve to a release whose record has the row; the 40
others were read one by one:
- a director requirement (DR-) is 0.14.0's, whatever release last wrote its line (B3's reading);
- a follow-up takes the release that opened it, and F-91, F-150 and F-111 are 0.16.0's;
- 0.16.0's air, fence and bed rulings (D-74 to D-78, D-139, D-154) and its untabled D-144 take 0.16.0
  where the prep rewrote or moved their lines, as the same rulings do elsewhere in the deck;
- 0.13.0's NFR-13 and its red team's A-08 take 0.13.0; 0.15.0's FR-4.2 and FR-4.3, stated in its
  discover report and never tabled, take 0.15.0; 0.18.0's D-270 and D-276 take 0.18.0;
- the 22 that cite a defect class (D-1, D-2, D-5, D-8) stay bare: the classes are the project's, no
  release's (`06_docs/ids.md`).

**Mutants.** 118 re-pointed by path, and mQ0's anchor by the comment pass's citation; 1,070 anchors
match.

**P10 (D-99).** The ledger's GOOS-seam row re-keyed to `app/internal/deck/cast.go` (the re-key
table). The deck's own density row, FLOOR 0.66 over 77 changed functions, with MasterControl's file
floor moved into it from the root's row; the root reads 0.53 over 30, above its 0.51. `make p10`:
0 live, 0 unmatched, 0 unratified; every density row at or over its floor.

**The record.** The living documents' paths follow the code (package map §9): `docs/`, the
follow-ups, 0.16.0's air-and-deck as-built page and required reading, 0.19.6's plan's two code
citations, and 113 paths in Go comments; the release records keep the paths they were written with.
`docs/architecture.md` gains the deck's row, the as-built map draws it, and the atlas is re-rendered.

**The changed-line table.**

| File | Test or helper | Kind | Mutants before | After |
|---|---|---|---|---|
| the deck's 64 test files | package clause, `apptest` and `deck` imports | setup | the deck's | the same, re-pointed |
| `app/main_test.go` | the root's `TestMain`, `apptest.Main` alone (D-24) | new | — | — |
| `app/internal/deck/segments_completeness_test.go` | `report.go` through `ModuleDir` | setup | none | none |
| `modes/tty/one_band_writer_test.go` | the band's owner by its new path | setup | none | none |
| `app/surface_test.go` | `TestTheRootsUnexportedTypesExportOnlyWhatIsListed`, from the surface test | split | none | none |
| the root's tests reaching the deck's exported names | `deck.` qualifiers | setup | — | — |
| the deck's test files' comments | the citations' releases | comment | — | — |

**The first gate failed** in `lint` after 1,722 s (`verify-runs.md`): the lint baseline keys a
finding by its file, and two baselined findings moved with their files, `executors_test.go`'s
`reflect.Ptr` and `emergency_order_test.go`'s explicit `category.Category`, which staticcheck files
as ST1023 in the deck's package where it filed QF1011 in `app`'s. Neither line changed. `make
lint-update` re-records the baseline: the same six entries, the two at the deck's paths (A-75 (9)).


The second gate, on that fix: `make verify` green, 6,316 s.

## B6's close: the inventory, the platforms, the plan's tests held, the sweep's inputs (A-76)

**The inventory (D-36)** held on the move, with `06_docs/testinv/accept-B6.tsv` (above): every test
and subtest kept with its outcome in each mode, 33 new, none removed.

**The platforms (D-24).** `make test-platforms` on `ee9279dd`, 277 s: `app` and
`app/internal/deck` green as linux and as darwin. The deck's own `TestMain` applies
`WATCHPOST_TEST_GOOS`; the root keeps no GOOS seam.

**The plan's tests held (A-37).** B6 joins `landedBatches`; every test its section names is declared.
`deck.New` calls no other `New`, so D-32 adds no P10 row; the deck's density row is D-99's.

**The sweep's inputs (A-76).** `BATCH_BASE=90f1660d`, B5's closed commit; `derive` lists 140
mutants. `SCOPED_PATHS` is `06_docs/mutants/scoped-paths-B6.tsv`, the 90 files the move took whole
that stood at that base; `SCOPED_FUNCS` is `06_docs/perf/renames.tsv`. Seven reports on six mutants
are expected, each a prep re-point out of a root file that stays (A-55 (4), D-69): the anchors of
m450, mAK4, mJ2, mM5 and mRF3, and the killers of m724 and mRF3. A dry compare of the record's
verdicts through the two maps names exactly these. The four mutants the record lacks, mDL2, mRW1,
mRW2 and mF158, must be CAUGHT.

**B6 in commits.** 3, the plan's 2: the close took one of its own, as B4's and B5's did (A-68); the
batch map says so. B6 closes on this commit's `make verify-full` and the scoped sweep.

## B6's sweep: 139 of 140 CAUGHT, A-76's seven reports and one more (D-100)

**The close's gate.** `make verify-full` on the closing tree, committed as `5ed123e4`: every gate
green, the whole corpus judged, 7,095 s. `make p10` on it: 0 live, 0 unmatched, 0 unratified.

**The sweep.** `make mutant-scoped BATCH_BASE=90f1660d SCOPED_PATHS=06_docs/mutants/scoped-paths-B6.tsv
SCOPED_FUNCS=06_docs/perf/renames.tsv` on `5ed123e4`, 2,420 s: its baseline green; 139 of 140 CAUGHT,
1 SURVIVED, none NO EVIDENCE. The survivor is m16, one of A-3's kept equivalents, as recorded; mDL2,
mRW1, mRW2 and mF158, which the record lacks, are each CAUGHT. Eight reports:
- **A-76's seven**, the prep's re-points out of root files that stay: the anchors of m450, mAK4, mJ2,
  mM5 and mRF3, and the killers of m724 and mRF3, each where A-74 put it.
- **mK3's killer, 1:** "was TestConcurrentPressesNeverMarkARowThatIsNotReading, now
  TestTwoPressesCannotRaceTheSameReader", both in `severe_read_test.go`, in the order they had at the
  base. The record's killer is a 60-round stress test; under mK3 without -race, as the sweep runs, it
  fails 22 of 40 runs in a scratch worktree. The test after it drives the press gate at a controlled
  interleaving and fails 20 of 20.

**The deterministic test first (D-100).** `TestTwoPressesCannotRaceTheSameReader` is declared ahead
of the stress test, its comment saying why; the stress test's comment gives the measured rate and the
deck's package. Under mK3 in a scratch worktree the first failure is the deterministic test in 10 of
10 runs; without it both pass. The edit derives mK3 again, so the sweep runs again on the fix.

**The fix's gate.** `make verify` green, 2,736 s.

## B6 closed: the sweep on mK3's fix, its eight reports ruled (A-76, D-100)

**The sweep.** `make mutant-scoped BATCH_BASE=90f1660d SCOPED_PATHS=06_docs/mutants/scoped-paths-B6.tsv
SCOPED_FUNCS=06_docs/perf/renames.tsv` on `b9064c96`, 2,119 s: its baseline green; 139 of 140 CAUGHT,
1 SURVIVED, m16, a kept equivalent as recorded, none NO EVIDENCE. Eight reports, each ruled: A-76's
seven, the prep's re-points out of root files that stay, and mK3's killer, now
`TestTwoPressesCannotRaceTheSameReader`, as D-100 rules.

**B6 closed, 2026-11-30.** `make verify-full` on the closing tree, committed as `5ed123e4`: every gate
green, the whole corpus judged, 7,095 s; `make test-platforms` green as linux and as darwin (D-24).
D-100's change, `b9064c96`, on `make verify` (2,736 s), and the scoped sweep on it as above. `make p10`
on `b9064c96`: 0 live, 0 unmatched, 0 unratified. B6 in commits: 4, the plan's 2: the close took one
of its own (A-68), and the sweep's report one.

## B5 and B6's paired wall time (D-28)

**The run.** `make bench-pair` on `0493be71` against `e57afeaf`, D-86's form (`nice -n 19` alone,
GOMAXPROCS=4), 2,046 s: OK, 28 benchmarks paired twice, none significantly slower by 2 % in both
pairs. The deck's two, `BenchmarkTimeToToneStart` and `BenchmarkSevereDeckTrigger`, moved with it
into `app/internal/deck` and found their pairs by name: unchanged in pair 1 (p = 0.36 and 0.14), 2.71 %
and 0.95 % faster in pair 2; their allocations unchanged, the tone's at 185. The geomean of the 28 is
1.75 % and 1.94 % faster.

## Before B7's move: the map data's type and its entry point, in place (D-101, D-102; A-77)

**The re-check.** The plan's facts held against the code: 24 files and 40 of `livePipelines`' methods
placed in the map data by `app/testdata/sharedlock/planned.tsv`; the 40 methods reach outside the map
data only through the shared lock, the station, the watchlist, the index, the context and the
weather, tides, fire and marine providers and the fire rules, the design's seams (AP-2.2). The
constructors `New` takes from `newLivePipelines` do no I/O, the design's one UNVERIFIED read.

**The map data's type (design AP-2).** `Feeds` takes 20 fields, the design's 19 and the hooks A-31
put on the root after it, and the 40 methods, receiver `fd`; `livePipelines` keeps 20 and holds
`maps *Feeds`. The bodies read the root's lock by pointer and the station and the watchlist through
`Config`'s two funcs; the shared lock's sections stay at 25 (AP-3).

**The entry point (design AP-4.1).** `New`, `Attach`, `WireUVCities`, `FillConfig`, `StartHistory`,
`RecordFragment`, `SettlePropagation`, `Note`, `FillStats`, `PropagationWireBytes`, `HistoryStore`
and `TimingRecords`, carved from `newLivePipelines`, `attachMaps`, `wireUVCities`, `ttyConfig`,
`startPipelines`, `stopAll` and `ttyStats`, `RunDashboard`'s order kept step for step. Two of the
design's names change under D-32, since a method never shares a bare name with one it calls (A-77
(2)). `New` calls `zones.New` and `airquality.New`, which P10-01's name graph reads as recursion; its
row is ratified (D-101). The dump reads its wire bytes and timings through D-22's interface, which
costs `dumper.record` five inlined calls, now inlined in the two methods it calls (D-102).

**A-32's root pins.** `TestTheStatusWindowCarriesTheMapsRows`: a problem the map data is told is in
the root's `ttyStats`. Its equivalent at `0aabb4e0` is green, and fails with the map's problems line
removed; on the prep it is mRW3's killer, the root's `FillStats` call deleted. `TestTheMapDatasLockIsTheRoots`:
through `newLivePipelines`, with the root's lock held, the map data's `HistoryStore` waits. Seen failing
on a plant giving the map data a lock of its own.

**The instruments.**
- **The planned map**: the 40 method rows re-keyed to `Feeds`, `feeds.go` placed in the map data.
- **gcprobe**: 81 rename lines and 31 reviewed rows, the Station seam's type row raised to 2 (A-77
  (7)); then OK.
- **The goldens**: the declaration set, the union and the exported list re-captured; the exported
  list gains the design's 15 names.
- **dupes**: unchanged. A nil guard in `HistoryStore` made it a third copy of a ratified group; the
  root's `sources()` guards instead (A-77 (4)).

**Mutants.** m183 re-pointed into `FillStats`, m497 and m498 onto the dump's interface member, m575's
anchor `lp` to `fd`; each applied and seen caught by its recorded killer, and m520 and mDL1, whose
tests changed setup, too. mRW3 is new. 1,071 anchors match.

**P10.** `make p10`: 0 live, 0 unmatched, 0 unratified, D-101's row added.

**The changed-line table.** "Moved" is a test function that changed file, whole; its lines are
unchanged unless the row says so.

| File | Test or helper | Kind | Mutants before | After |
|---|---|---|---|---|
| the map tests, 27 files | `Feeds` literals with their `mu`, `providerFamilies` unwrapped, the local `fd` | setup | the map's | the same |
| `app/maps_test.go`, `app/mapfeed_test.go`, `app/maplayers_test.go`, `app/mapnames_test.go`, `app/mapproblems_test.go` | the map's rows through `filledBy`, the map data's own filler | setup | none | none |
| `app/mapproblems_test.go`, `app/maptiles_test.go` | the map's rows through `FillStats` | setup | none | none |
| `app/mapprop_test.go` | `TestThePropagationClientsAsksReachTheStatusWindow` reads `FillStats` | setup | m183 | m183, re-pointed, caught |
| `app/mapprop_test.go` | `TestTheAppsEndStopsAnUpdateAndKeepsItsState`: `twoUpdates` on a `Feeds` | setup | m575 | m575, re-pointed, caught |
| `app/dump_test.go` (from `mapprop_test.go`) | `TestThePropagationClientsWireBytesReachTheCounters`, the dump's half, over `plainWire` | split | m497, m498 | the same, re-pointed, caught |
| `app/mapprop_test.go` | `TestTheMapDataCountsWhatThePropagationClientRead`, the map data's half | split | — | none recorded |
| `app/dump_test.go` (from `timing_test.go`) | `TestTheTimingsReachTheCounters`, the counters' half, through `FillConfig`'s hook | split | none | none |
| `app/timing_test.go` | `TestTheTimingLogKeepsTheNewestInOrder`, the log's half | split | none | none |
| `app/dump_test.go` | `TestTheHistoryStoresCachesAreGauged` reads a `diagSources` over a store of its own | setup | m520 | m520, caught |
| `app/history_test.go`, `app/m5_measure_test.go` | `Feeds` literals; the station as a seam; `provider` dropped, used only as `weather` | setup | the history's | the same |
| `app/settings_kept_test.go` | the map data over the root's lock; the history's row through `FillConfig` | setup | none | none |
| `app/sharedlock_deadlock_test.go`, `app/stopall_test.go` | the fragment hook through the map data over `&lp.mu` | setup | mDL1, mDL2 | the same, mDL1 seen caught |
| `app/feeds_test.go` | `TestTheMapDataIsNilSafeBeforeWiring`, the map data's half of the nil-safety test | new | — | none recorded |
| `app/stats_test.go` | `TestTheStatusWindowCarriesTheMapsRows` | new | — | mRW3 |
| `app/wiring_test.go` | `TestTheMapDatasLockIsTheRoots` | new | — | none recorded |

**The inventory's delta.** Five tests added, none removed: the three new and the two split halves under
new names. The map's tests change package at the move.

**The first gate failed** in `race` after 1,483 s (`verify-runs.md`), on two instruments. The
declaration set was captured before D-32's two names; re-captured. The map hooks' guard in
`modes/tty` named `ttyConfig` the hooks' owner, and `Feeds.FillConfig` now fills them: it names that
method in `ttyConfig`'s place, keyed by its receiver so the deck's `FillConfig` is not an owner, and is
seen failing on a read of `Config.Map` planted in `ttyConfig` (A-77 (8)).

The second gate, on that fix: `make verify` green, 4,358 s.

## Before B7's move: the shared lock's check follows a call across `app`'s packages (A-78)

**The finding, on B6.** Reading the shared lock's check for B7's move, which deletes its planned map,
showed its walk stopping at a call on another package's type. Since B6's move that is the deck:
`lp.deck.StopProducer()`, which takes the root's mutex through the deck's pointer, planted under the
root's lock in `app/dashboard.go:livePipelines.startPipelines` passed the check, while the same plant on
`Feeds.HistoryStore`, the map data still in `app`, failed it on both rules. Design AP-3.5 has the check
follow each section's calls through the `app` tree; B7's move would have hidden the map data's lock the
same way. The deadlock test ran the paths throughout (AP-3.6), and no section of today's tree reaches
the deck's lock.

**The fix.** The walk keys each function and type by its package clause's name, and a call into another
of the tree's packages resolves there; the function-value allowance is keyed as it was. The tree's
sections stay at 25, none reported; the deck plant fails on both rules. The fixture gains a second
package, reached under the lock through a method and through a package function, and is seen failing
with the walk held to the caller's own package.

| File | What changed | Kind | Inventory | Mutants |
|---|---|---|---|---|
| `app/sharedlock_test.go` | the walk keyed by package, resolving into the tree's other packages; three named asks of the fixture | assertion | none | none recorded |
| `app/testdata/sharedlock/fixture/x.go` | two sections reaching the fixture's second package | fixture | none | none recorded |
| `app/testdata/sharedlock/fixture/deck/deck.go` | the fixture's second package | fixture | none | none recorded |
| `app/testdata/sharedlock/fixture.tsv` | the second package's file placed | fixture | none | none recorded |
| `06_docs/testinv/goldens-B7.txt` | B7's golden list, the fixture's second package its first entry (A-33) | record | none | none recorded |
| `cmd/watchpost/record_test.go` | A-78's whole-file claim on the fixture's second package | record | none | none recorded |

The gate: `make verify` green, 2,313 s.

## Before B7's move: `overClient`'s parameter renamed (D-104)

**The rename (D-104).** `overClient`'s function parameter, `build`, is `sources`: what it builds is
the layer's sources (`radarSourcesOver`, `tempSourcesOver`). P10-01's call graph, keyed by bare name,
read the call to it as a call to `mapBuilder.build`, which calls `tuimaps.New`, read as the map data's
`New`, which calls `overClient`: a loop by name alone, reported once B7's move brought `build` and
`overClient` into the check's scope. D-32's rule of names: a function never calls another by its own
bare name. A move commit changes no declaration (`TestTheTwoTreesDeclarationsAreConserved`), so the
rename is a commit of its own before the move, the union re-captured: `overClient`'s one hash. `make
p10` on it: 0 live, 0 unmatched, 0 unratified.

| File | What changed | Kind | Inventory | Mutants |
|---|---|---|---|---|
| `app/mapradar.go` | `overClient`'s parameter `build` named `sources` | rename | none | none recorded |
| `cmd/watchpost/testdata/union-decls.txt` | `overClient`'s hash | record | none | none |

The gate: `make verify` green, 2,143 s.

## B7's move: the map data in its package (D-103, D-104; A-79)

**The move (A-79).** The map data's 25 files, `feeds.go` among them, 54 test files and the map's
fixtures (`testdata/maps`, 38 files) `git mv`'d whole to `app/internal/mapdata`, each with its package
clause; the package gains a `doc.go` that maps its 25 files and a `TestMain`, `apptest.Main` alone
(D-24). The plan counted 22 files: B7's prep placed `feeds.go` with the map data, and A-23
`lazymemo.go` and `timing.go`. The qualifiers are the compiler's own list, 19 `mapdata.` sites in the
root. `go vet ./...` is clean.

**The tests that reached both packages (A-79 (2)).** Five files, read by hand against the design's
`tests-AP.tsv`. The two Settings tests of `maps_test.go` and the detail test of `mapnames_test.go`
split into the window's half, the map data's, and the file's half, the root's (`settings_kept_test.go`);
the lane test into the map's half and a lookup's (`wiring_test.go`). No mutant is recorded against any
of them, so each half is named for what it holds; the detail test's name fits its half and stays. The
close-on-exit test moves whole to `dashboard_test.go`, the retired alert scope's to
`settings_kept_test.go`, and the credits tests read the map's sources through `FillConfig`. Each of the
twelve halves and moved tests passes. Test files that read the tree by relative path read three
directories up.

**The planned map, deleted (A-79 (3)).** Every file of `app` is now in its planned package, so the
map that placed them is gone, and so is its fixture's. The shared lock's check reads a function's
package from its own clause; the deck's surface test reads its own directory; the graph tool plans by
the tree's packages unless `-planned` names a map, which keeps the e57afeaf baseline's 283 crossings
reproducible. After the move, `lp.maps.HistoryStore()` and `lp.deck.StopProducer()` planted under the
root's lock in `startPipelines` each fail the lock check, the map data's on both rules; restored, it
finds its 25 sections and nothing.

**The instruments.**
- **The surfaces**: the root's exported list loses the map data's 15 names, which
  `06_docs/graph/exported-mapdata.txt` holds; the map data's three exported methods on unexported
  types are held by a test of their own beside the root's. The root's declaration set is re-captured,
  480 declarations gone; the union is unchanged.
- **gcprobe** with B7's line in `06_docs/perf/moves.tsv`: without the rows, 96 reports. B7's prep rows
  took the map data's package and the `mapdata.` prefix on their callees, B6's three settled rows went
  and two of its counts rose, and 48 rows of class "moved" account for what the move compiles twice or
  names anew (A-79 (5)): each of the 28 inlined calls under a renamed shape is the same count in both
  packages, matched key by key against the tree's record. Then OK: none new, none lost.
- **The graph**: 0 crossings under the tree's packages; the cutback test reaches the deck alone.
- **Lint**: no new findings; the baseline unchanged.
- **The test inventory**'s moved tests are `06_docs/testinv/accept-B7.tsv`, 228 keys over 216 tests,
  subtests included; B7's close runs it.

**The comment pass (A-33).** The moved code carries 812 bare citations. 807 resolve to a release whose
record has the row, by B3's method: 0.18.0 763, 0.19.0 40, 0.16.0 4. Five were read by hand: F-183, a
follow-up, takes 0.18.0, which opened it; PF-5 is observer-maps' review report's, 0.18.0; D-354 is
0.19.0's ruling, written into the code in 0.19.1. 643 releases are written, every one inside a
comment; every mutant's anchor still matches.

**Mutants.** 13 re-pointed by path; 1,071 anchors match.

**P10 (D-103, D-104).** The `New` row re-keyed to `app/internal/mapdata/feeds.go` (the re-key table).
The map data's density row, ratified at 0.53 over 55 (D-103); the comment pass then brought
`mapBuilder.build` and `overClient` into scope, where the name graph closed a loop through
`tuimaps.New`, the map data's `New` and `overClient`'s parameter `build`. The parameter is now `sources`
(D-32's rule of names), clearing both findings, and the row is FLOOR 0.52 over 56 (D-104). The root
reads 0.52 over 25, above its 0.51. `make p10`: 0 live, 0 unmatched, 0 unratified.

**The record.** The living documents' 42 paths follow the code, and three Go comments; the release
records keep the paths they were written with. `docs/architecture.md` gains the map data's row, the
packages page and the observer-maps as-built map draw it, and the atlas is re-rendered. The pre-push
hook runs the as-built map's test in the map data's package.

**The changed-line table.**

| File | Test or helper | Kind | Mutants before | After |
|---|---|---|---|---|
| the map data's 54 test files | package clause, paths three directories up | setup | the map data's | the same, re-pointed |
| `app/internal/mapdata/main_test.go` | the map data's `TestMain`, `apptest.Main` alone (D-24) | new | — | — |
| `app/internal/mapdata/maps_test.go` | `TestTheMapSettingsReachTheWindow`, `TestTheMapsTabReachesTheWindow`, the window's halves | split | none | none |
| `app/settings_kept_test.go` | `TestTheWindowsMapSettingsReachTheFile`, `TestTheMapsTabsAnswerReachesTheFile`, `TestTheWindowsMapDetailReachesTheFile`, the file's halves; `TestTheRetiredAlertScopeLeavesTheFile`, moved whole | split | none | none |
| `app/internal/mapdata/mapnames_test.go` | `TestTheDetailAndTheNamerReachTheWindow`, the window's half | split | none | none |
| `app/internal/mapdata/mapinview_test.go` | `TestTheMapAsksOnTheListenersLane`, the map's half | split | none | none |
| `app/wiring_test.go` | `TestALookupAsksOnTheListenersLane`, a lookup's half | split | none | none |
| `app/dashboard_test.go` | `TestTheMapIsClosedWhenTheProgramEnds`, moved whole beside `closeOnExit` | setup | none | none |
| `app/credits_test.go`, `app/credits_sources_test.go` | the map's sources through `FillConfig` (`statusMapSources`) | setup | m187 | the same |
| `app/surface_test.go` | `TestTheMapDatasUnexportedTypesExportOnlyWhatIsListed` beside the root's | new | — | — |
| `cmd/watchpost/surfaces_test.go` | the map data's exported list, a third | assertion | none | none |
| `app/sharedlock_test.go` | a function's package from its clause; the planned map gone | assertion | none | none |
| `app/internal/deck/deck_surface_test.go` | the deck's files from its own directory | setup | none | none |
| `tools/graph/main_test.go` | the planted plan handed in; the tree's own plans no crossing | assertion | none | none |
| `cmd/watchpost/journey_test.go` | the moved fixture's path | setup | none | none |
| `cmd/watchpost/record_test.go` | A-79's and D-101's whole-file claims | record | none | none |
| the map data's test files' comments | the citations' releases | comment | — | — |

**The first gate failed** in `race` after 1,550 s (`verify-runs.md`): the two trees' declarations
changed, `overClient`'s hash, the D-104 rename made in the move's tree. A move commit changes no
declaration, so the rename went first, as a commit of its own on the move's base (above), the union
re-captured there; the move's tree carries the same hash.

The second gate, on that fix: `make verify` green, 5,028 s.

## B7's close: the inventory, the platforms, the plan's tests held, the sweep's inputs (A-80)

**The inventory (D-36)** held on the move, with `06_docs/testinv/accept-B7.tsv` (above): every test
and subtest kept with its outcome in each mode, 43 new, none removed.

**The platforms (D-24).** `make test-platforms` on `47a67765`, 248 s: `app`, `app/internal/deck`
and `app/internal/mapdata` green as linux and as darwin. The map data's `TestMain` is
`apptest.Main` alone; it has no GOOS seam.

**The plan's tests held (A-37).** B7 joins `landedBatches`; every test its section names is declared.
The map data's density row is D-103's, at D-104's floor; `New`'s row is D-101's (D-32).

**The sweep's inputs (A-80).** `BATCH_BASE=0493be71`, B6's closed commit; `derive` lists 19
mutants. `SCOPED_PATHS` is `06_docs/mutants/scoped-paths-B7.tsv`, the 77 files the move took whole
that stood at that base; `SCOPED_FUNCS` is `06_docs/perf/renames.tsv`. One report is expected, A-77's
re-point of m183's anchor out of `app/stats.go`, a root file that stays (A-55 (4), D-69). A dry compare
of the record's verdicts through the two maps names exactly this one. mRW3, which the record lacks,
must be CAUGHT.

**B7 in commits.** 5, the plan's 2: the close took one of its own, as B4's to B6's did (A-68), the
shared lock's finding on B6 one (A-78), and D-104's rename one, so the move changed no declaration;
the batch map says so. B7 closes on this commit's `make verify-full` and the scoped sweep.

The close's gate: `make verify-full` green, 7,506 s.

## B7 closed: the sweep 19 of 19 CAUGHT, its one report ruled (A-80)

**The sweep.** `make mutant-scoped BATCH_BASE=0493be71 SCOPED_PATHS=06_docs/mutants/scoped-paths-B7.tsv
SCOPED_FUNCS=06_docs/perf/renames.tsv` on `59849ce8`, 1,026 s: its baseline green; 19 of 19 CAUGHT,
none SURVIVED, none NO EVIDENCE; mRW3, which the record lacks, caught by
`TestTheStatusWindowCarriesTheMapsRows`. One report, as A-80 expected: m183's anchor, A-77's re-point
out of `app/stats.go`, a root file that stays; m183 is caught by its recorded killer,
`TestThePropagationClientsAsksReachTheStatusWindow`.

**B7 closed, 2026-11-30.** `make verify-full` on the closing tree, committed as `59849ce8`: every gate
green, the whole corpus judged, 7,506 s; `make test-platforms` green as linux and as darwin (D-24).
`make p10` on `59849ce8`: 0 live, 0 unmatched, 0 unratified. B7 in commits: 5, the plan's 2, as the
batch map says.

## B8's prep: the seam's production side, in place (D-105 to D-108; A-81)

**What it holds.** On this tree the root reaches the map only through exported entry points, and the
map names nothing of the root's: a type-aware probe over `modes/tty`, the map's files as one package
and the controls and the kit as theirs, reads 0 unexported uses each way, where `d72e0723` read 151
from the map into the root and 227 from the root into the map. The move then changes where the
files live and how they are qualified, and nothing else.

**The seam's names (D-105).** The seam's types are exported `Map`-prefixed in place (`MapModel`,
`MapEnv`, `MapWant`, `MapModal`, `MapStep`, `MapStation`, `MapSettingsView`, `MapSettingsWant`,
their values with them); a commit after the move renames them to design MS-6's. The methods the root
calls take their final names: the nine arms and `Answer`, `Press`, `Continue`, `Opened`, `WordsPlace`,
`FollowReader`, `WindowLines`, and the Settings' (`SettingArrow`, `StepLayer`, `CycleDesc`,
`ClearData`, `RefreshCost`, `SettingLines`, `LayerLines`, `DetailLines`, `PartlyCleared`).

**What the root called into, carved onto the map (design MS-6).** The model's construction and its
words in and out (`NewMapModel`, `MapWords`, `Saved`; the root keeps `mapWordsOf`); the moments the
Dashboard has one for it (`Resized`, `SnapshotLanded`, `Resumed`, `Redrawn`, `Closed`, `Tick`,
`Blinking`, `ClearMarks`, `MotionChanged`, `StationMoved`, `SwitchMaps`); its memo key (`MapKey`,
`MemoKey`, the 40 fields `modalKey` held, one field there now); its notices (`MapNotice`, `Notices`,
`LayersNotice`); Help's keys and notes (`Keys`, `KeysInto`, `HelpNotes`, `MapHelpRows`,
`MapActions`); its windows' bodies (`Lines`, `Title`, `BadgeWords`, `MapWindowWidth`); the router's
reply set (`MapAnswers`); and what Status and the cursor read (`TilesHeld`, `AppendStatusNotes`,
`AlertsShown`). Two keep the shape the root batched by: `SnapshotLanded` hands back its three
commands apart, and `Notices` a fixed array, so the root builds its one slice as before.

**The Settings seam (D-25).** The map names its 28 rows (`MapRow`, `map_rows.go`, the root's order);
the row table gains one column, `mapRow`, and `rowOfMap` reads it back. The two history rows, which
the map's row helper drew, are `controls.Row`.

**The controls and the kit.** The D-147 controls are `modes/tty/internal/controls`, created here
rather than at the move; `MarkEnds` keeps the model's clock and reads it through the kit's
`ClockOf`, so the map's `flashMapKey` inlines into its key handler as at `d72e0723` (cost 73), and
the controls import the kit for it. The kit gains what both surfaces and the map draw with (design
MS-3): the floating window's chrome, a source's chip, the selection (`Pick`, one owner, design MS-2),
`Surface` (`tty` names it for the app by an alias), `ClockOf`, `TickAfter`, `EraseRune`, `RefOf` and
`SameLocation`. `Timing` is the map's; `actMap` and `Router.CloseMap` are the root's.

**Two names a bare-name loop would have read as recursion (D-32).** The model's `closeMap` is
`Release`, beside the library's `Close` it calls, and the kit's chip test is `HasChip`, beside the
map's `ChipKnown` (D-26's, kept) that asks it.

**The compiler (gcprobe).** `renames.tsv` gains B8's lines and `moves.tsv` the controls' package;
`excused-B4.tsv`'s 129 fields re-keyed to the new names, `route`'s tuple row gone (its escape is
`Resized`'s) and `WrapModalRows`' two rows keyed to the kit, and 58 rows more, each a call or escape
carved with its code onto the map, the same count where it now stands (each checked against a record
of the tree and of `d72e0723`), or a key the move map rewrites: go-tuimaps' `Feature` field `Label`
in a shape key read as `controls.Label`, and `tty.Surface` read as the kit's. Two losses were real and
are gone: `mapRow` fell out of the Settings rows' inlining when its helper drew through
`controls.Row`, and `flashMapKey` out of the key handler's when the kit's clock read and `MarkEnds`
both inlined into it; each is back at its `d72e0723` cost. `gcprobe` is OK: no new escape, no lost
inlining, 364 keys excused.

**P10.** The root's density, 0.39 across 619, is D-106's floor; the controls' row, 0.13 across 15,
D-107's; the kit's, 0.60 across 52, D-108's. D-108 found `p10floor` took the first "FLOOR" in a
row's reason, which held the kit to the root's 0.42 since D-64; it now reads the row's own "FLOOR
x.xx over n", seen failing first on a planted row that mentions another floor before its own.

**The changed-line table.**

| Kind | Lines | What |
|---|---|---|
| production, `modes/tty` | 73 files, +1,834 −1,874; `map_api.go`, `map_choices.go`, `map_rows.go`, `map_memo.go` new, `textfield.go` gone | the entry points carved onto the map, the root re-pointed onto them, the exports and renames, the row column, the memo key |
| production, the kit and the controls | 13 files, +606 −4; `controls` new, `frame`'s `window.go`, `chips.go`, `pick.go`, `surface.go` new | the declarations moved, unchanged in body, under their exported names |
| tests, `modes/tty` | 46 files, +159 −141 | identifiers only, the renames' (D-14); the post-update order list's names (MS-5) and its planted control's; the memo positions check reads `map_memo.go`'s `MapKey` |
| instruments | `tools/p10floor`, `renames.tsv`, `moves.tsv`, `excused-B4.tsv`, `union-decls.txt`, `exported-tty.txt` | D-108's fix and its planted row; gcprobe's lines and rows; the union re-captured; 113 entry points listed |
| mutants | 50 files | re-pointed (A-81 (8)) |
| docs | `docs/extending.md`, `docs/where-things-happen.md`, `docs/architecture.md`, the three package maps, `as-built-packages.md` | a map Setting's recipe through the map's own words and rows; the map's open; the controls' row |

**The first gate failed** in `race` after 1,633 s (`verify-runs.md`), on the documents alone: the
packages page said "B0–B7, and B8's prep", which the as-built check reads as batch 7, and the atlas had
not been rendered again. The page reads "B0–B8, B8 at its prep", and the atlas is rendered.

**The second gate failed** in `race` after 1,398 s, on one ruling row: D-109 named
`modes/tty/observer_map.go` without a line or a symbol, which `TestEveryRulingNamingCodeCitesItsLine`
refuses. The row cites `modes/tty/observer_map.go:Dashboard.applyMapWant`.

**The third gate failed** in `mutant-check` after 5,453 s: four mutants, m155, m196, m206 and
m392, wrote `mapWant{}` into their replacement, a name the prep made `MapWant`; their anchors
matched, so the tree failed to compile only once each was applied. The four write `MapWant{}`.

The fourth gate, on that fix: `make verify` green, 6,216 s.

## B8's straddling tests rewired in place (D-83, D-109; A-82)

The map's tests run on the test host (D-109) and the root's on a `Dashboard` through the map's exported
seam, D-83's tests each by its class, before any file moves (A-82 (1), (2)). `modes/tty`'s tests stay
in `modes/tty`: 60 change file, 34 are new, none is gone, so the inventory needs no accept row here.

**What the kill check found.** The 200 mutants whose recorded killer moved or changed, each applied to
a scratch copy with its first killer run: 194 caught, 6 survived. Each of the six had a killer that
drove the root through the map's tests, which now drive the host instead, so the Dashboard's code the
mutant breaks was no longer under it. A run of the whole package with each applied named what still
catches it: m133, m267 and mMS2 a root test already there; mMS3, mMS4 and m729 only the router's
property test, or nothing (m729). Three root tests are new, each seen failing under its mutant:
`TestTheDashboardSavesFirstWhereTheMapAsks` (mMS3), `TestTheDashboardTakesTheMapsStepAfterItsAsks`
(mMS4), `TestTheDashboardKeepsTheReadersPlace` (m729). The last needed a 14-row terminal: at 20 rows
the words fit but for a few lines, the scroll sat at the words' end before and after, and the check
passed under the mutant. The six and m262 re-pointed (A-82 (5)); each caught by its new killer.

**The instruments.** The union of declarations re-captured: `modalOfMap` for the method it was, and
`applyMapAsks`, which calls it. The probe over the tests: one crossing left, `updateGolden`, the
move's (A-82 (6)).

**The first gate failed** in `lint` after 1,771 s, on two findings in the tests: `between`, the age
test's helper, left behind in the map's file when its one user moved to the root's, and a negated
condition in `TestTheDashboardKeepsTheReadersPlace` that staticcheck writes by De Morgan's law. The
helper moved with its user, whose message is its original again; the condition is rewritten. `make
p10` then read the test support: `MsgsOf`'s recursion over nested batches (P10-01), now a loop over a
stack with a bound of 4,096 commands, the same order; and the package's density, 0.10 across 39
functions, under D-73's floor of 0.11 over 27, which D-110 amends.

**The second gate**, on those fixes: `make verify` green, 4,934 s.

**The changed-line table.** "Identifiers only" is a test or helper whose lines changed in names alone:
the host's types for the Dashboard's, the test support's helpers for the root's own, the kit's
surface. A row's mutants "after" were each applied with the row's test run.

| File | Test or helper | Kind | Mutants before | After |
|---|---|---|---|---|
| `alerts_test.go` | 9 tests or helpers: `TestAKeyOpensAlertDetailsModal`, `TestAlertAreaHeightIsFixed`, `TestAlertBodyLivesBehindDetails`, `TestAlertModalBodyTextIsWhite`, `TestAlertModalPagesWithTonedTiles`, `TestAlertPagingKeys`, `TestAlertsSortMostSevereFirst`, `TestModalAlertTonesAndBoldTitles`, `TestPagingChipsMuteWhenInert` | setup, identifiers only | none | none |
| `arrow_rows_test.go` | 1 test or helper: `unflashedSettings` | setup, identifiers only | none | none |
| `bench_test.go` | 1 test or helper: `benchDash` | setup, identifiers only | none | none |
| `bench_test.go` | `benchDashWith` | helper, new | — | none |
| `body_test.go` | 2 tests or helpers: `TestEmptyStatesStandWhereTheTablesWill`, `TestHeaderIsATitledBox` | setup, identifiers only | none | none |
| `config_reach_test.go` | 1 test or helper: `everySettingChanged` | setup, identifiers only | none | none |
| `cursor_test.go` | `TestEveryFocusPointPlacesTheCursor` | setup | m636, m637, m638 | m636, m637, m638, caught |
| `cursor_test.go` | `TestTheMapPlacesTheCursorOnItsWords` | setup, identifiers only | m639, m640 | m639, m640, caught |
| `dashboard_test.go` | 3 tests or helpers: `SetMode`, `dash`, `dashWithHooks` | setup, identifiers only | none | none |
| `detail_fire_test.go` | 1 test or helper: `TestDetailFireSectionAlwaysPresent` | setup, identifiers only | none | none |
| `detail_marine_test.go` | 1 test or helper: `TestDetailMaritimeSectionForCoastalOnly` | setup, identifiers only | none | none |
| `detail_seismic_test.go` | 3 tests or helpers: `TestDetailSeismicASCIIGlyphs`, `TestDetailSeismicTsunamiReadsWarning`, `detailWithSeismic` | setup, identifiers only | none | none |
| `detail_test.go` | 5 tests or helpers: `TestDetailDividerEndsBeforeRail`, `TestDetailGridAlignsCurrentlyWithForecast`, `TestDetailHiLoColumnAlignsAndPads`, `TestDetailShowsStationAndDistance`, `TestDetailsOnRecentRowHydratesHourly` | setup, identifiers only | none | none |
| `erase_test.go` | `TestBackspaceErasesALetterInEveryField` | setup | m655, m659, m660 | m655, m659, m660, caught |
| `golden_test.go` | 2 tests or helpers: `goldenDash`, `setupGolden` | setup, identifiers only | none | none |
| `golden_test.go` | `goldenDashWith`, `setupGoldenWith` | helper, new | — | none |
| `held_clock_test.go` | 1 test or helper: `TestAnAgeIsReadAgainstAHeldClock` | setup, identifiers only | none | none |
| `help_about_test.go` | 1 test or helper: `aboutFrame` | setup, identifiers only | none | none |
| `help_about_test.go` | `TestTheMapHelpSaysThePictureIsBraille` | assertion | m608 | m608, caught |
| `internal/ttytest/fixtures.go` | `EmbeddedMap`, `PlacedSnap`, `PropShaped`, `PropSnapAt`, `Snap`, `StationsSnap` | helper, new | — | none |
| `internal/ttytest/helpers.go` | `CmdName`, `HeldTicks`, `IsBraille`, `IsTimer`, `MsgsOf`, `cmdMsg` | helper, new | — | none |
| `m2_test.go` | 1 test or helper: `TestM2TheKeypressesToAssignACorrespondent` | setup, identifiers only | none | none |
| `m6_measure_test.go` | `TestMeasureM6InProcess` | setup | none | none |
| `map_badges_test.go` | 2 tests or helpers: `badgeMap`, `underTheMap` | setup, identifiers only | none | none |
| `map_blend_golden_test.go` | `TestRadarOverAnAlertAtEachDepth` | setup | none | none |
| `map_bound_test.go` | 2 tests or helpers: `TestNoFrameIsWiderThanTheRegion`, `driveEverywhere` | setup, identifiers only | none | none |
| `map_bound_test.go` | `TestAPlaceInNoRegionIsAStatedState` | setup | none | none |
| `map_clear_test.go` | 1 test or helper: `diskMapDash` | setup, identifiers only | none | none |
| `map_clear_test.go` | `TestClearingLeavesTheDiskToTheAppsCommand` | setup | none | none |
| `map_clear_test.go` | `TestClearingSaysACountAndWhereTheDetailIs` | setup | none | none |
| `map_depth_test.go` | `TestTheColourDepthIsASetting` | setup, identifiers only | m436, m437, m438 | m436, m437, m438, caught |
| `map_depth_test.go` | `TestTheMonochromeThemeDrawsTheMapWithoutColour` | setup, identifiers only | m607 | m607, caught |
| `map_describe_test.go` | 2 tests or helpers: `TestAPlacesTimeIsReadThroughTheZoneCache`, `describedIn` | setup, identifiers only | none | none |
| `map_describe_test.go` | `TestAUnitChangeRedrawsTheDescription` | assertion | none | none |
| `map_detail_test.go` | 3 tests or helpers: `TestADetailLevelChangesThePicture`, `TestTheLevelIsAPresetAndTheSwitchesAreTheTruth`, `TestTheMenusDetailRowStepsTheLevel` | setup, identifiers only | none | none |
| `map_detail_test.go` | `TestAnOldDetailWordReadsAsItsLevel` | new | — | none |
| `map_events_test.go` | 3 tests or helpers: `TestEveryEventThatChangesTheFrameDrawsIt`, `assertFresh`, `openSettledMap` | setup, identifiers only | none | none |
| `map_feed_test.go` | 1 test or helper: `feedAndSettle` | setup, identifiers only | none | none |
| `map_feed_test.go` | `TestAStaleFeedIsDropped` | setup | none | none |
| `map_feed_test.go` | `TestTheFeedFollowsTheData` | setup | none | none |
| `map_feed_test.go` | `TestTheWindowDrawsTheFeed` | setup | none | none |
| `map_feedflight_test.go` | 7 tests or helpers: `TestAFeedAskIsOneAtATime`, `TestAMoveAsksTheFeedOnceWhenItSettles`, `TestAStaleFeedAskIsCancelled`, `TestAnAnswerForAViewLeftIsNotDrawn`, `TestAnAnswerIsDrawnWhenOnlyTheMapsSizeChanged`, `TestTheAskSaysWhatIsSwitchedOff`, `feedAsks` | setup, identifiers only | none | none |
| `map_feedflight_test.go` | `TestClosingTheMapTellsTheApp` | assertion | none | none |
| `map_feels_test.go` | 3 tests or helpers: `TestTheAskSaysWhetherTheSeasStationsAreOn`, `chooseFeels`, `givenOf` | setup, identifiers only | none | none |
| `map_flicker_test.go` | 3 tests or helpers: `TestAChangedAlertIsHandedInAgain`, `TestTheSameAlertAgainNeverDropsFromTheFrame`, `hasArea` | setup, identifiers only | none | none |
| `map_floor_test.go` | 2 tests or helpers: `TestAMapNotDrawnIsReportedToTheInstrument`, `sizedMap` | setup, identifiers only | none | none |
| `map_floor_test.go` | `TestTheMapFitsInsetToInset` | new | — | none |
| `map_floor_test.go` | `TestTheMapKeepsItsFloorWhenTheTerminalCanHoldIt` | assertion | none | none |
| `map_floor_test.go` | `TestTheNotesYieldWhereTheWindowCannot` | assertion | none | none |
| `map_follows_test.go` | 4 tests or helpers: `TestAFullBoxSaysHowManyMore`, `TestTheBoxFollowsTheViewAwayFromThePlace`, `TestTheBoxListsTheAlertsInViewMostSevereFirst`, `boxText` | setup, identifiers only | none | none |
| `map_golden_test.go` | `mapGolden` | helper, new | — | none |
| `map_hooks_test.go` | 2 tests or helpers: `TestTheHookGuardSeesEachMisuse`, `ownHooks` | setup, identifiers only | none | none |
| `map_host_test.go` | `Update`, `applyMapAsks`, `applyMapWant`, `close`, `handleMapKey`, `handleModalNav`, `handleNav`, `hostKeys`, `mapEnv`, `mapKey`, `mapShown`, `modalLines`, `modalMax`, `newHost`, `open`, `opts`, `pick`, `resume`, `route`, `saveCmd`, `selectedLocation`, `tellMapClosed`, `toggleMap`, `withMap`, `words` | helper, new | — | none |
| `map_host_test.go` (from `map_model_test.go`) | `envOf` | moved, setup, identifiers only | none | none |
| `map_host_test.go` (from `map_window_test.go`) | `pressKey` | moved, setup, identifiers only | none | none |
| `map_host_test.go` (from `map_model_test.go`) | `withModel` | moved, setup, identifiers only | none | none |
| `map_inview_test.go` | 2 tests or helpers: `TestTheAskCarriesTheView`, `TestTheFeedIsAskedOnceThePanningStops` | setup, identifiers only | none | none |
| `map_keys_test.go` | 2 tests or helpers: `pressCode`, `twoPlaceSnap` | setup, identifiers only | none | none |
| `map_keys_test.go` | `TestTheMapFollowsTheSelection` | assertion | none | none |
| `map_keys_test.go` | `TestTheMapKeysAreActionsHelpShows` | assertion | none | none |
| `map_keys_test.go` | `TestTheMapWindowOwnsItsKeys` | assertion | none | none |
| `map_legend_test.go` | 2 tests or helpers: `TestTheLegendBoxIsRetired`, `legendDash` | setup, identifiers only | none | none |
| `map_legend_test.go` | `TestClearMapDataEmptiesTheLiveMapAndAsksTheApp` | assertion | none | none |
| `map_loading_test.go` | 2 tests or helpers: `TestTheAlertsAndTheLayersLandApart`, `unlandedDash` | setup, identifiers only | none | none |
| `map_loops_test.go` | 4 tests or helpers: `TestAPanicInALibraryCallMarksTheMapFailed`, `TestAPanicInAMapCommandMarksTheMapFailed`, `assertMapFailed`, `pendingMap` | setup, identifiers only | none | none |
| `map_menu_test.go` | 3 tests or helpers: `at`, `menuKey`, `menuMap` | setup, identifiers only | none | none |
| `map_menu_test.go` | `TestSettingsKeepsOneTintToo` | setup | none | none |
| `map_menu_test.go` | `TestTheMenuBlinkKeepsATickUntilItEnds` | assertion | none | none |
| `map_menu_test.go` | `TestTheMenusPickersAreTheAppsPickers` | assertion | none | none |
| `map_names_test.go` | 1 test or helper: `TestTheDescriptionHasOneName` | setup, identifiers only | none | none |
| `map_names_test.go` | `TestEveryMapControlSaysItsState` | setup, identifiers only | m609, m610 | m609, m610, caught |
| `map_names_test.go` | `TestTheOutlineDigitsAreKeyed` | assertion | m612 | m612, caught |
| `map_names_test.go` | `TestTheOverflowLineNamesItsRemedy` | setup, identifiers only | m611 | m611, caught |
| `map_names_test.go` (from `view_width_test.go`) | `TestTheTitleAndTheDescriptionNameOneArea` | moved, setup, identifiers only | m772 | m772, caught |
| `map_night_test.go` | `TestALayerAddsItsSentence` | setup, identifiers only | m366, m367, m368 | m366, m367, m368, caught |
| `map_night_test.go` | `TestDayNightIsAMapDetailOption` | setup | m199, m299, m300, m301, m302, m303, m306, m307 | m199, m299, m300, m301, m302, m303, m306, m307, caught |
| `map_night_test.go` | `TestTheTerminatorIsDrawnForTheFieldsTime` | setup | m364, m485 | m364, m485, caught |
| `map_nopicture_test.go` | 2 tests or helpers: `screenAfter`, `screenDash` | setup, identifiers only | none | none |
| `map_nopicture_test.go` | `TestEveryMapKeyChangesTheScreen` | assertion | none | none |
| `map_nopicture_test.go` | `TestTheMenusFocusStaysOnScreenWithoutAPicture` | assertion | none | none |
| `map_nopicture_words_test.go` | `TestWithoutThePictureTheEdgeIsSaid` | setup, identifiers only | m633 | m633, caught |
| `map_nopicture_words_test.go` | `TestWithoutThePictureTheStatusAndTimelineAreText` | setup, identifiers only | m632, m634 | m632, m634, caught |
| `map_notes_test.go` | 1 test or helper: `TestALayersNotesShowWhileItIsOn` | setup, identifiers only | none | none |
| `map_playback_test.go` | `TestForecastStepsAtThePlaybackSpeed` | setup, identifiers only | m624 | m624, caught |
| `map_playback_test.go` | `TestPlaybackSpeedIsASettingOf500ByDefault` | assertion | none | none |
| `map_playback_test.go` (from `motion_test.go`) | `TestReduceMotionStillsTheMap` | moved, setup | m613, m614 | m613, m614, caught |
| `map_playback_test.go` | `reduced` | helper, new | — | none |
| `map_prefs_test.go` | 3 tests or helpers: `TestALayerSwitchedOffIsNotDrawn`, `TestTheAlertLayersNotesGoWithIt`, `TestTheDefaultScaleOpensTheMapAsChosen` | setup, identifiers only | none | none |
| `map_prefs_test.go` | `TestAnAlertInViewIsDescribedInFull` | setup | none | none |
| `map_prefs_test.go` | `TestNearbyReadsInTheStationsUnits` | setup | none | none |
| `map_prefs_test.go` | `TestTheCostWarningShowsBesideTheLayersAndOnTheMap` | assertion | none | none |
| `map_prefs_test.go` | `TestTheEstimateIsAskedWhereItCanChange` | assertion | none | none |
| `map_prefs_test.go` | `TestTheNearbySettingReachesTheDescription` | assertion | none | none |
| `map_prop_ack_test.go` | 2 tests or helpers: `ackDash`, `ackPress` | setup, identifiers only | none | none |
| `map_prop_ack_test.go` | `TestAChangedAcknowledgementShowsAgain` | setup, identifiers only | m132 | m132, caught |
| `map_prop_ack_test.go` | `TestClosingTheAcknowledgementRecordsItSeen` | setup, identifiers only | m131 | m131, caught |
| `map_prop_ack_test.go` | `TestOnlyEnterOrEscCloseIt` | setup, identifiers only | m130 | m130, caught |
| `map_prop_ack_test.go` | `TestTheAcknowledgementReadsWithoutThePicture` | setup | none | none |
| `map_prop_ack_test.go` | `TestTheAcknowledgementShowsBeforeTheFirstFetch` | assertion | m129 | m129, caught |
| `map_prop_ack_test.go` | `TestTheCursorIsPlacedOnTheAcknowledgement` | assertion | none | none |
| `map_prop_ahead_test.go` | 2 tests or helpers: `TestAnHourStepNeverWaitsForAnUpdate`, `stepAhead` | setup, identifiers only | none | none |
| `map_prop_ahead_test.go` | `TestANewSnapshotMissesTheAnswerMemo` | setup, identifiers only | m213 | m213, caught |
| `map_prop_ahead_test.go` | `TestARebuildAndBackIsAnsweredAgain` | setup, identifiers only | m430, m547 | m430, m547, caught |
| `map_prop_ahead_test.go` | `TestAnHourAheadIsLabelledByTheHourShown` | setup, identifiers only | m455 | m455, caught |
| `map_prop_ahead_test.go` | `TestAnHourAheadOfARebuiltSnapshotIsDropped` | setup, identifiers only | m524 | m524, caught |
| `map_prop_alloc_test.go` | 2 tests or helpers: `propBench`, `settleWork` | setup, identifiers only | none | none |
| `map_prop_alloc_test.go` | `TestAPropagationFrameAsksNoLibrary` | new | — | none |
| `map_prop_centre_test.go` | 2 tests or helpers: `stationDash`, `workCentre` | setup, identifiers only | none | none |
| `map_prop_centre_test.go` | `TestTheTargetSaysWhatIsUsable` | setup, identifiers only | m243, m244, m245, m275 | m243, m244, m245, m275, caught |
| `map_prop_chart_test.go` | 3 tests or helpers: `chartDash`, `settled`, `workChart` | setup, identifiers only | none | none |
| `map_prop_chart_test.go` | `TestAChartOpenedAsTheViewMovesIsWorkedOut` | setup, identifiers only | m596 | m596, caught |
| `map_prop_chart_test.go` | `TestAPanAsksOnceItSettles` | setup, identifiers only | m434 | m434, caught |
| `map_prop_chart_test.go` | `TestAPanSettledUnderAWindowIsAnsweredOnReturn` | setup, identifiers only | m477 | m477, caught |
| `map_prop_chart_test.go` | `TestARebuiltSnapshotIsAnsweredAgain` | setup, identifiers only | m430 | m430, caught |
| `map_prop_chart_test.go` | `TestARefreshAnsweredTooSoonKeepsItsAnswers` | setup, identifiers only | m454 | m454, caught |
| `map_prop_chart_test.go` | `TestAnswersNeverBlockTheUI` | setup, identifiers only | m191, m192 | m191, m192, caught |
| `map_prop_chart_test.go` | `TestBestBandsNameTheirLimit` | setup, identifiers only | m196, m197, m235 | m196, m197, m235, caught |
| `map_prop_chart_test.go` | `TestEachBandIsFoundByItsName` | setup, identifiers only | m484 | m484, caught |
| `map_prop_chart_test.go` | `TestEveryUIModeHasAMapRole` | assertion | m239 | m239, caught |
| `map_prop_chart_test.go` | `TestTheChartsTargetKeysAreRebindable` | setup, identifiers only | m531 | m531, caught |
| `map_prop_chart_test.go` | `TestTheDaysOpenHoursAreShown` | setup, identifiers only | m194 | m194, caught |
| `map_prop_chart_test.go` | `TestTheNearVerticalRadiusIsASetting` | assertion | m195 | m195, caught |
| `map_prop_draw_test.go` | 2 tests or helpers: `drawnDash`, `propGrid` | setup, identifiers only | none | none |
| `map_prop_draw_test.go` | `TestAPropagationFieldCrossesTheSea` | setup, identifiers only | m145 | m145, caught |
| `map_prop_draw_test.go` (from `cursor_test.go`) | `TestThePropagationModesFocusPointsPlaceTheCursor` | moved, assertion | none | none |
| `map_prop_draw_test.go` | `TestURefreshesNowUnderTheThrottle` | setup, identifiers only | m147 | m147, caught |
| `map_prop_find_test.go` | 2 tests or helpers: `placeIDs`, `typeFind` | setup, identifiers only | none | none |
| `map_prop_find_test.go` | `TestACancelledFindCancelsItsRequest` | setup, identifiers only | m482 | m482, caught |
| `map_prop_find_test.go` | `TestAFoundPlaceIsAnsweredAndNotKept` | assertion | m387, m388, m392, m440, m441, m442, m443 | m387, m388, m392, m440, m441, m442, m443, caught |
| `map_prop_find_test.go` | `TestBackspaceErasesALetterInTheMapsFields` | new | — | none |
| `map_prop_find_test.go` | `TestEscCancelsAFindInFlight` | setup, identifiers only | m420 | m420, caught |
| `map_prop_find_test.go` | `TestFocusReturnsAfterAFind` | setup, identifiers only | m385, m390, m391 | m385, m390, m391, caught |
| `map_prop_find_test.go` | `TestLeavingTheModeDropsAFindInFlight` | setup, identifiers only | m541 | m541, caught |
| `map_prop_find_test.go` | `TestTheCentreIsNamedWhereverItIs` | setup, identifiers only | m400, m401 | m400, m401, caught |
| `map_prop_freq_test.go` | 1 test or helper: `enterFreq` | setup, identifiers only | none | none |
| `map_prop_freq_test.go` | `TestABadFrequencyIsSaidNotGuessed` | setup, identifiers only | m201, m205 | m201, m205, caught |
| `map_prop_freq_test.go` | `TestHourStepsAskOneReachAtATime` | setup, identifiers only | m491, m492 | m491, m492, caught |
| `map_prop_freq_test.go` | `TestYourFrequencyDrawsItsReach` | setup, identifiers only | m202, m206, m435 | m202, m206, m435, caught |
| `map_prop_honesty_test.go` | 2 tests or helpers: `ageSnap`, `offsetSnap` | setup, identifiers only | none | none |
| `map_prop_honesty_test.go` | `TestNoStationsIsASetting` | setup, identifiers only | m394, m395 | m394, m395, caught |
| `map_prop_honesty_test.go` | `TestStatusShowsTheLiveAndTypicalOffset` | setup | m283, m284 | m283, m284, caught |
| `map_prop_honesty_test.go` | `TestTheAgeIsTheOldestInputs` | setup, identifiers only | m321, m322, m327 | m321, m322, m327, caught |
| `map_prop_honesty_test.go` | `TestTheBestFrequencyIsNamed` | setup, identifiers only | m271, m272, m273, m274 | m271, m272, m273, m274, caught |
| `map_prop_honesty_test.go` | `TestTheConsoleAsksAsTheSharedSettingsSay` | new | — | none |
| `map_prop_honesty_test.go` | `TestTheNoReadingsCorrectionIsASetting` | setup, identifiers only | m288, m289, m290 | m288, m289, m290, caught |
| `map_prop_honesty_test.go` | `TestTheRefreshSettingStatesItsCost` | setup, identifiers only | m291, m292, m293, m294, m590 | m291, m292, m293, m294, m590, caught |
| `map_prop_lower_test.go` | `TestTheChartIsAskedAnewForANewNoise` | setup, identifiers only | m231, m232 | m231, m232, caught |
| `map_prop_lower_test.go` | `TestTheNoiseSettingIsTheUpdates` | setup, identifiers only | m229, m230, m234 | m229, m230, m234, caught |
| `map_prop_menu_test.go` | 1 test or helper: `menuOn` | setup, identifiers only | none | none |
| `map_prop_quality_test.go` | `TestAReleasedMapDropsTheOldSessionsTick` | setup, identifiers only | m169 | m169, caught |
| `map_prop_quality_test.go` | `TestOnlyTheLatestRefreshTickAsks` | setup, identifiers only | m168 | m168, caught |
| `map_prop_quality_test.go` | `TestTheSourcesBadgesSayWhatFedTheSnapshot` | setup, identifiers only | m180, m181, m422 | m180, m181, m422, caught |
| `map_prop_rows_test.go` | `TestRoundFourMarksStandOut` | setup, identifiers only | m161, m162, m163, m165 | m161, m162, m163, m165, caught |
| `map_prop_rows_test.go` | `TestThePropagationRowsFollowTheMock` | setup, identifiers only | m151, m157, m159, m160, m250 | m151, m157, m159, m160, m250, caught |
| `map_prop_scales_test.go` | 2 tests or helpers: `chartText`, `scaled` | setup, identifiers only | none | none |
| `map_prop_states_test.go` | `TestEveryRefusedReadingIsNoted` | setup | m560, m561, m564 | m560, m561, m564, caught |
| `map_prop_states_test.go` | `TestTheLibrarysRealStatesAreSaid` | setup | m532, m533, m534, m535, m536 | m532, m533, m534, m535, m536, caught |
| `map_prop_stations_test.go` | `TestEverySnapshotsStateIsSaid` | setup, identifiers only | m473, m474, m475, m511, m512 | m473, m474, m475, m511, m512, caught |
| `map_prop_stations_test.go` | `TestStationsNextAsksAgainAtOnce` | setup, identifiers only | m218, m219, m717 | m218, m219, m717, caught |
| `map_prop_stations_test.go` | `TestTheStationsAreCreditedWhenTheyFedIt` | setup, identifiers only | m220 | m220, caught |
| `map_prop_stations_test.go` | `TestThinOrStaleStationsAreSaid` | setup, identifiers only | m578, m579, m580, m581 | m578, m579, m580, m581, caught |
| `map_prop_test.go` | 3 tests or helpers: `TestNoRegionIsNamedInThePropagationMode`, `londonDash`, `pressMap` | setup, identifiers only | none | none |
| `map_prop_test.go` | `TestEachModeDrawsOnlyItsLayers` | setup, identifiers only | m121, m127 | m121, m127, caught |
| `map_prop_test.go` | `TestEachModeKeepsItsOwnBound` | setup, identifiers only | m123 | m123, caught |
| `map_prop_test.go` | `TestTheModeIsNamedInEveryPath` | setup | none | none |
| `map_prop_test.go` | `TestThePropagationModeIsAKeymapAction` | assertion | m122, m128 | m122, m128, caught |
| `map_prop_test.go` | `TestThePropagationModePansAndZooms` | setup, identifiers only | m124 | m124, caught |
| `map_prop_update_test.go` | 3 tests or helpers: `keyCmd`, `propMsgs`, `runProp` | setup, identifiers only | none | none |
| `map_prop_update_test.go` | `TestNothingIsFetchedBeforeTheAcknowledgement` | setup, identifiers only | m140 | m140, caught |
| `map_prop_update_test.go` | `TestTheModeRefreshesUnderAWindow` | setup, identifiers only | m598 | m598, caught |
| `map_prop_update_test.go` | `TestTheModeRefreshesWhileOpen` | setup, identifiers only | m142 | m142, caught |
| `map_prop_words_test.go` | 3 tests or helpers: `heldDash`, `propWordsFrom`, `refreshed` | setup, identifiers only | none | none |
| `map_prop_words_test.go` | `TestAFailedAnswerSaysHowToAskAgain` | setup, identifiers only | m417, m418 | m417, m418, caught |
| `map_prop_words_test.go` | `TestAKeptPlaceLaysOutNoWordsWhileNothingChanges` | setup | m480 | m480, caught |
| `map_prop_words_test.go` | `TestARefreshIsSaidOnce` | setup, identifiers only | m331, m332, m333, m335 | m331, m332, m333, m335, caught |
| `map_prop_words_test.go` | `TestARefreshKeepsTheReadersPlace` | setup, identifiers only | m410, m411 | m410, m411, caught |
| `map_prop_words_test.go` | `TestTheWordsAndTheNightShareAMoment` | setup, identifiers only | m549 | m549, caught |
| `map_property_test.go` | 3 tests or helpers: `TestThePrintedMapIsAFreshRender`, `secondMapLines`, `typeName` | setup, identifiers only | none | none |
| `map_quake_test.go` | 6 tests or helpers: `TestABoundTheLibraryRefusesGoesToTheDiagnostics`, `TestAFramesWarningsReachTheDiagnostics`, `TestARefusedAlertUpdateKeepsTheAreaDrawn`, `TestAnUndrawnAreaIsTheDiagnosticsAlone`, `TestRefusalsGoToTheDiagnostics`, `TestTheUndrawnWordsFollowTheAlertLayer` | setup, identifiers only | none | none |
| `map_quake_test.go` | `TestTheQuakesReachTheAsk` | new | — | none |
| `map_radar_swap_test.go` | 1 test or helper: `budgetForOne` | setup, identifiers only | none | none |
| `map_radar_test.go` | 16 tests or helpers: `TestALaterAskWaitsForTheLoop`, `TestALoopStillPreparingSaysLoadingWithItsSource`, `TestARegionLeftCancelsItsLoop`, `TestEveryPlaybackEventDrawsTheFrame`, `TestTheFrameRecorderTellsEachFrame`, `TestTheFrameRecordersTextIsKeptOnlyWhenAsked`, `TestTheLoopSaysWhenItIsAhead`, `TestTheNewestIsTheNewestObservedFrame`, `TestThePlaybackKeysDriveTheLoop`, `TestTheRadarIsAskedAgainForTheHoursAhead`, `TestTheRowsUnderTheMapAreTheMocks`, `TestTheScrubbersNowIsWhereNowIs`, `TestTheTimelineNeverMakesTheWindowScroll`, `openRadarMap`, `settleRadar`, `shiftKey` | setup, identifiers only | none | none |
| `map_radar_test.go` | `TestTheHoursAheadReachTheAsk` | new | — | none |
| `map_radar_test.go` | `TestTheLibrarysStampIsTheBadges` | new | — | none |
| `map_radar_test.go` | `TestTheNewestFramesAgeIsAlwaysSaid` | assertion | none | none |
| `map_radar_test.go` | `TestTheRadarSourceReachesTheAsk` | new | — | none |
| `map_rain_test.go` | 5 tests or helpers: `TestTheHoursAheadNameOpenMeteo`, `menuHas`, `openRainMap`, `rainGiven`, `switchLayer` | setup, identifiers only | none | none |
| `map_regions_test.go` | 8 tests or helpers: `TestAChipCrossesOnlyTheWayItPoints`, `TestPanningPastAnEdgeMovesToTheNeighbour`, `TestTheEdgeShowsItsNeighbourBeforeCrossing`, `TestTheRegionKeysAreShownWithTheControls`, `TestTheRegionKeysSnapToEachRegion`, `panUntilRegion`, `regionShown`, `untilChip` | setup, identifiers only | none | none |
| `map_release_test.go` | 3 tests or helpers: `TestAMapClosedAWhileIsLetGo`, `TestAMapReopenedInTimeIsKept`, `findRelease` | setup, identifiers only | none | none |
| `map_replies_test.go` | `TestEveryMapReplyIsTheMapWindows` | new | — | none |
| `map_replies_test.go` | `mapMsgType` | helper, new | — | none |
| `map_settings_test.go` | 4 tests or helpers: `TestBelowTheFloorTheNoticeCarriesTheDescription`, `TestTheConfigWordsOpenTheWindowAsChosen`, `TestTheDescriptionComesFirstWithThePicture`, `TestTheMapDrawsAtTheDocumentedFloor` | setup, identifiers only | none | none |
| `map_settings_test.go` (from `setup_history_test.go`) | `TestEveryJoinedErrorIsCountedOnce` | moved | none | none |
| `map_settings_test.go` | `TestEverySizeShowsAStatedStateAndNeverOverflows` | assertion | none | none |
| `map_settings_test.go` | `TestMapsOffSaysSoAndBuildsNothing` | setup | none | none |
| `map_split_sites_test.go` | 6 tests or helpers: `TestAFoundPlaceIsDrawnOnceTheFinderHasClosed`, `TestAPlaceKeptNeverScrollsPastTheWords`, `TestPgDnStopsAtTheWindowsLastPage`, `TestTheFrequencyEntryClosesBeforeTheMapIsDrawn`, `TestTheMenusScrollStopsAtTheTextsEnd`, `savedFirst` | setup, identifiers only | none | none |
| `map_split_sites_test.go` | `TestAMenuSwitchIsSavedFirst` | setup | none | none |
| `map_split_sites_test.go` | `TestAWeatherTintChosenInThePropagationModeIsSavedLast` | assertion | none | none |
| `map_split_sites_test.go` | `TestPgDnKeepsTheMenusFocusInView` | setup, identifiers only | mMS6, mMS7 | mMS6, mMS7, caught |
| `map_split_sites_test.go` | `TestTheAcknowledgementAndTheChartScrollAtTheFloor` | setup | none | none |
| `map_split_sites_test.go` | `TestTheModeSwitchIsSavedFirst` | setup | none | none |
| `map_station_test.go` | 3 tests or helpers: `near`, `serviceArea`, `stationMap` | setup, identifiers only | none | none |
| `map_station_test.go` (from `map_prop_honesty_test.go`) | `TestInsteadOfTheMapIsShared` | moved, assertion | none | none |
| `map_station_test.go` | `TestTheBroadcastersMapOffersNoPlaceKeys` | assertion | m263, m264, m265, m266 | m263, m264, m265, m266, caught |
| `map_station_test.go` | `TestTheServiceAreaIsAlwaysDrawn` | setup | m257, m258, m259, m260, m261 | m257, m258, m259, m260, m261, caught |
| `map_station_test.go` | `TestTheServiceAreaIsSaid` | setup, identifiers only | m268, m423 | m268, m423, caught |
| `map_station_test.go` | `TestTheStationIsTheWatchlistsOwnRecord` | setup, identifiers only | m256 | m256, caught |
| `map_status_test.go` | 5 tests or helpers: `TestTheOfflineNoteClearsWhenTheSourceReturns`, `TestTheWindowSaysWhatThePictureIs`, `answeredMap`, `offlineMap`, `statusLine` | setup, identifiers only | none | none |
| `map_temp_test.go` | 8 tests or helpers: `TestForecastPlaybackStepsAndHoldsTheLastDay`, `TestMovingThroughTheMenuAsksNothing`, `TestTheTemperatureKeyReads`, `TestWindSharesTheMapWithTemperature`, `openFieldsMap`, `openTempMap`, `openTempMapWith`, `switchTemp` | setup, identifiers only | none | none |
| `map_temp_test.go` | `TestTheRainDensityReachesTheAsk` | new | — | none |
| `map_temp_test.go` | `TestTheTemperatureSourceReachesTheAsk` | new | — | none |
| `map_temp_test.go` | `TestUVsCityCountReachesTheAsk` | new | — | none |
| `map_timing_test.go` (from `timing_test.go`) | `TestAMoveIsNotSettledBeforeItsViewIsAsked` | moved, setup, identifiers only | none | none |
| `map_timing_test.go` (from `timing_test.go`) | `TestASwitchIsTimedFromItsPress` | moved | none | none |
| `map_timing_test.go` (from `timing_test.go`) | `TestAWarmReopenReachesM5` | moved, setup, identifiers only | none | none |
| `map_timing_test.go` (from `timing_test.go`) | `TestAnAskStopsListeningOnceSettled` | moved | none | none |
| `map_timing_test.go` (from `timing_test.go`) | `TestM5IsReachedUnderAStreamOfData` | moved, setup, identifiers only | none | none |
| `map_timing_test.go` (from `timing_test.go`) | `TestTheInstrumentChangesNothingItMeasures` | moved, assertion | **narrowed**: it compared the whole frame and compares the map's window lines (red team RR F2; this row read "none"); the whole frame is held again by `modes/tty/timing_test.go:TestTheMapsInstrumentChangesNothingInTheFrame` (A-118) | none |
| `map_timing_test.go` (from `timing_test.go`) | `TestTheMapClockSaysHowLateATickLanded` | moved | none | none |
| `map_timing_test.go` (from `timing_test.go`) | `TestTheMapTimesItsAsks` | moved | none | none |
| `map_timing_test.go` (from `timing_test.go`) | `countOf` | moved | none | none |
| `map_timing_test.go` (from `timing_test.go`) | `openTimedMap` | moved, setup, identifiers only | none | none |
| `map_timing_test.go` (from `m6_measure_test.go`) | `record` | moved, setup, identifiers only | none | none |
| `map_timing_test.go` (from `timing_test.go`) | `ticking` | moved | none | none |
| `map_uat1_test.go` | 4 tests or helpers: `TestTheDescriptionBoxWaitsForA`, `TestTheTitleNamesWhatIsInView`, `bodyText`, `openMap` | setup, identifiers only | none | none |
| `map_uat1_test.go` | `TestADetailSwitchChangesThePictureAndIsSaved` | assertion | none | none |
| `map_uat1_test.go` | `TestTheControlsBoxBlinksThePressedKey` | assertion | none | none |
| `map_uat1_test.go` | `TestTheMapKeepsItsRoomAtEighty` | new | — | none |
| `map_uat1_test.go` | `TestTheOverlaysMenuSwitchesLayersAndDetail` | assertion | none | none |
| `map_uat1b_test.go` | 2 tests or helpers: `TestTheBoxesLeaveTheFurnitureRowsAlone`, `TestThePicturesWindowNeverScrolls` | setup, identifiers only | none | none |
| `map_uat1b_test.go` | `TestTheMapIsTheWindowLessItsBorders` | new | — | none |
| `map_uat1c_test.go` | `TestEachDetailLayerIsAnEnabledRow` | assertion | none | none |
| `map_uat1c_test.go` | `TestTheAlertCategoriesSwitchTheirAlerts` | assertion | none | none |
| `map_viewbox_test.go` | 1 test or helper: `TestTheViewBoxIsTheLibrarysView` | setup, identifiers only | none | none |
| `map_vision_test.go` | 2 tests or helpers: `TestEveryRampTheMapDrawsPassesTheVisionCheck`, `paintedGround` | setup, identifiers only | none | none |
| `map_window_test.go` | 3 tests or helpers: `TestTheMapIsCentredOnTheSelection`, `TestTheMapReleasesOnClose`, `settleMap` | setup, identifiers only | none | none |
| `map_window_test.go` | `TestNoSelectionIsAStatedState` | setup | none | none |
| `map_window_test.go` | `TestTheMapIsDrawnInUpdate` | assertion | **narrowed**: it ran `View()` under the recorder and runs 5 of the frame's 16 map methods (red team RR F1; this row read "none"); all 16 again from BUILD's exit (A-118) | none |
| `map_work_test.go` | 3 tests or helpers: `TestClosingTheMapJoinsItsWorkers`, `TestEveryCallButWorkIsOnTheUpdateGoroutine`, `TestTheMapAsksToBeDrawnWhenItSaysSo` | setup, identifiers only | none | none |
| `memo_completeness_test.go` | 1 test or helper: `fixtureFor` | setup, identifiers only | none | none |
| `modal_location_test.go` | 5 tests or helpers: `TestALookupDrawsAShimmeringRowBeforeItsDataLands`, `TestAPlaceWithoutAZipCanBeFavorited`, `TestFavoriteMutesAtTheWatchlistCap`, `TestLookupOpensDetailsOnTheLookedUpLocationFromTheFirstFrame`, `TestLookupWithEmptyRecentSurvivesAPriorityPublish` | setup, identifiers only | none | none |
| `nav_test.go` | 1 test or helper: `TestNavigationMovesSelection` | setup, identifiers only | none | none |
| `never_resolves_test.go` | 1 test or helper: `TestALocationTheFeedCannotServeStopsShimmering` | setup, identifiers only | none | none |
| `observer_map_rows_test.go` (from `map_uat1c_test.go`) | `TestABlankRowSetsTheTabsOffThePage` | moved | none | none |
| `observer_map_rows_test.go` (from `map_prefs_test.go`) | `TestALayersRowIsAPickerAndTheArrowsWalkThem` | moved, assertion | none | none |
| `observer_map_rows_test.go` | `TestEachDetailRowIsAnEnabledPicker` | new | — | none |
| `observer_map_rows_test.go` (from `map_settings_test.go`) | `TestEachSurfaceHasItsTabs` | moved | none | none |
| `observer_map_rows_test.go` (from `map_legend_test.go`) | `TestSettingsStatesTheRetention` | moved | none | none |
| `observer_map_rows_test.go` (from `map_settings_test.go`) | `TestTheArrowsSwitchTabsUnlessTheRowTakesThem` | moved, setup | none | none |
| `observer_map_rows_test.go` (from `map_prop_honesty_test.go`) | `TestTheConsolePropagationModeHonoursTheSharedSettings` | moved, assertion | m297 | m297, caught |
| `observer_map_rows_test.go` (from `map_settings_test.go`) | `TestTheDescriptionPickerGoesBothWays` | moved, assertion | none | none |
| `observer_map_rows_test.go` (from `map_detail_test.go`) | `TestTheDetailLevelIsASettingAndReachesTheMap` | moved, assertion | none | none |
| `observer_map_rows_test.go` (from `map_badges_test.go`) | `TestTheDisclosureNamesEveryHostSentTheView` | moved | none | none |
| `observer_map_rows_test.go` (from `map_radar_test.go`) | `TestTheHoursAheadAreASetting` | moved, assertion | none | none |
| `observer_map_rows_test.go` (from `map_prefs_test.go`) | `TestTheLayersRowTogglesAndSaves` | moved, assertion | mMS5 | mMS5, caught |
| `observer_map_rows_test.go` (from `map_radar_test.go`) | `TestTheLower48sRadarSourceIsASetting` | moved, assertion | none | none |
| `observer_map_rows_test.go` (from `map_settings_test.go`) | `TestTheMapRowsSaveWithTheDisplayPreferences` | moved, assertion | none | none |
| `observer_map_rows_test.go` (from `map_model_test.go`) | `TestTheMapsRowsFitTheSettingsView` | moved | none | none |
| `observer_map_rows_test.go` (from `map_inview_test.go`) | `TestTheMapsTabHasNoAlertScope` | moved | none | none |
| `observer_map_rows_test.go` (from `map_prefs_test.go`) | `TestThePickersGoBackToo` | moved, assertion | none | none |
| `observer_map_rows_test.go` (from `map_quake_test.go`) | `TestTheQuakesAreASetting` | moved, assertion | none | none |
| `observer_map_rows_test.go` | `TestTheRadiusRowIsTheObserversPicker` | new | — | none |
| `observer_map_rows_test.go` (from `map_temp_test.go`) | `TestTheRainDensityIsASetting` | moved, assertion | none | none |
| `observer_map_rows_test.go` (from `map_prefs_test.go`) | `TestTheScaleAndNearbyRowsSave` | moved, assertion | none | none |
| `observer_map_rows_test.go` (from `map_temp_test.go`) | `TestTheTemperatureSourceIsASetting` | moved, assertion | none | none |
| `observer_map_rows_test.go` (from `map_temp_test.go`) | `TestUVsCityCountIsASetting` | moved, assertion | none | none |
| `observer_map_settings_test.go` | `TestASavedRadiusReachesTheOpenMap` | new | — | m262, caught |
| `observer_map_settings_test.go` | `TestClearMapDataIsSettingsAndSaysWhatWent` | new | — | none |
| `observer_map_settings_test.go` | `TestHelpKeysTheOutlineDigits` | new | — | none |
| `observer_map_settings_test.go` | `TestHelpListsTheMapsKeys` | new | — | none |
| `observer_map_settings_test.go` (from `map_badges_test.go`) | `TestMapStatusSaysWhetherTheMapWorks` | moved | none | none |
| `observer_map_settings_test.go` | `TestOpeningSettingsAsksTheEstimate` | new | — | none |
| `observer_map_settings_test.go` (from `map_uat1c_test.go`) | `TestSettingsIsNoWiderThanFourFifths` | moved | none | none |
| `observer_map_settings_test.go` | `TestSettingsWarnsOfTheLayersCost` | new | — | none |
| `observer_map_settings_test.go` | `TestTheBroadcastersHelpListsNoPlaceKeys` | new | — | m267, caught |
| `observer_map_settings_test.go` (from `map_station_test.go`) | `TestTheConsoleKeysDoNotClash` | moved, setup | none | none |
| `observer_map_settings_test.go` | `TestTheDashboardSavesFirstWhereTheMapAsks` | new | — | mMS3, caught |
| `observer_map_settings_test.go` (from `map_prop_honesty_test.go`) | `TestTheSharedDeviceIsSaid` | moved | m295, m296 | m295, m296, caught |
| `observer_map_settings_test.go` | `TestTheStatusWindowCarriesTheMapsNotes` | new | — | none |
| `observer_map_settings_test.go` (from `map_uat1b_test.go`) | `TestWhatTheMapContactsIsInTheStatusWindow` | moved, assertion | none | none |
| `observer_map_test.go` (from `map_model_test.go`) | `TestTheMapsWindowsTranslateBothWays` | moved, setup, identifiers only | mMS1 | mMS1, caught |
| `observer_map_test.go` | `alertFeed`, `dashCode`, `dashKey`, `dashProp`, `dashRadarFeed`, `dashRadarMap`, `layerShown`, `openDashMap`, `propDashBench`, `rainFull`, `settleDash`, `tempNDFD` | helper, new | — | none |
| `observer_map_test.go` (from `map_hooks_test.go`) | `configHooks` | moved | none | none |
| `observer_map_test.go` (from `map_alloc_test.go`) | `mapBench` | moved, setup, identifiers only | none | none |
| `observer_map_test.go` (from `map_window_test.go`) | `mapDash` | moved, setup, identifiers only | none | none |
| `observer_map_test.go` (from `map_prop_update_test.go`) | `update` | moved, setup, identifiers only | none | none |
| `observer_map_window_test.go` (from `map_prop_alloc_test.go`) | `BenchmarkFrame_133x44_MapPropagation` | moved, setup | none | none |
| `observer_map_window_test.go` (from `map_alloc_test.go`) | `BenchmarkFrame_133x44_Map` | moved | none | none |
| `observer_map_window_test.go` (from `map_window_test.go`) | `TestAKeysOverrideRebindsTheMap` | moved, setup, identifiers only | none | none |
| `observer_map_window_test.go` (from `map_radar_test.go`) | `TestALongTitleGivesWayToTheTab` | moved, setup | none | none |
| `observer_map_window_test.go` (from `map_feed_test.go`) | `TestARecentPlacesAlertsReachTheMap` | moved, assertion | none | none |
| `observer_map_window_test.go` (from `map_prop_draw_test.go`) | `TestHelpFitsWithThePropagationKeys` | moved | m415 | m415, caught |
| `observer_map_window_test.go` (from `map_window_test.go`) | `TestHelpListsTheMapKey` | moved | none | none |
| `observer_map_window_test.go` (from `map_alloc_test.go`) | `TestMapFrameAllocBudget` | moved, assertion | **narrowed**: its two checks that a memo hit and a miss call no library left with the recorder, which the root cannot reach (red team RR F1; this row read "none"); held from BUILD's exit by the recorder over every method the frame calls (A-118) | none |
| `observer_map_window_test.go` (from `map_golden_test.go`) | `TestMapWindowGoldens` | moved, setup | none | none |
| `observer_map_window_test.go` (from `map_prop_alloc_test.go`) | `TestPropagationFrameAllocBudget` | moved, assertion | none | none |
| `observer_map_window_test.go` (from `map_station_test.go`) | `TestTheConsoleOpensTheMapOnTheStation` | moved, assertion | m253, m254, m255 | m253, m254, m255, caught |
| `observer_map_window_test.go` | `TestTheCursorStandsOnTheAcknowledgement` | new | — | m133, mMS2, caught |
| `observer_map_window_test.go` | `TestTheDashboardKeepsTheReadersPlace` | new | — | m729, caught |
| `observer_map_window_test.go` | `TestTheDashboardTakesTheMapsStepAfterItsAsks` | new | — | mMS4, caught |
| `observer_map_window_test.go` | `TestTheDescriptionSettingIsOnTheConsole` | new | — | none |
| `observer_map_window_test.go` | `TestTheFrameDrawsTheSettledMap` | new | — | none |
| `observer_map_window_test.go` | `TestTheFrameReachesTheMapOnlyThroughItsDrawing` | new | — | none |
| `observer_map_window_test.go` | `TestTheMapFrameNeverOverflows` | new | — | none |
| `observer_map_window_test.go` (from `map_window_test.go`) | `TestTheMapKeyOpensAndClosesTheWindow` | moved, setup, identifiers only | none | none |
| `observer_map_window_test.go` (from `map_uat1b_test.go`) | `TestTheMapRunsBorderToBorder` | moved, assertion | none | none |
| `observer_map_window_test.go` (from `map_uat1_test.go`) | `TestTheMapWindowLeavesTheDashboardInSight` | moved, assertion | m248 | m248, caught |
| `observer_map_window_test.go` (from `map_floor_test.go`) | `TestTheMapWindowRunsInsetToInset` | moved, assertion | m246, m247 | m246, m247, caught |
| `observer_map_window_test.go` | `TestTheMapsBlinkKeepsATick` | new | — | none |
| `observer_map_window_test.go` (from `map_prop_quality_test.go`) | `TestThePropagationAgeMovesWithTheClock` | moved, setup | m172 | m172, caught |
| `observer_map_window_test.go` (from `map_prop_quality_test.go`) | `between` | helper, moved | none | none |
| `observer_map_window_test.go` (from `map_radar_test.go`) | `TestTheRadarBadgeIsATab` | moved, assertion | none | none |
| `observer_map_window_test.go` (from `map_work_test.go`) | `TestTheRouterClosesObserversMap` | moved, assertion | none | none |
| `observer_map_window_test.go` (from `map_radar_test.go`) | `TestTheSourcesChipIsInTheUpperRight` | moved, setup | none | none |
| `observer_map_window_test.go` (from `map_golden_test.go`) | `TestTheWidthInvariantCatchesAShear` | moved | none | none |
| `observer_map_window_test.go` (from `map_golden_test.go`) | `cellOf` | moved | none | none |
| `observer_map_window_test.go` (from `map_golden_test.go`) | `checkWidthGolden` | moved | none | none |
| `observer_map_window_test.go` | `frameMapCalls`, `recvName` | helper, new | — | none |
| `observer_map_window_test.go` (from `map_golden_test.go`) | `padCells` | moved | none | none |
| `observer_map_window_test.go` (from `map_golden_test.go`) | `widthProblem` | moved | none | none |
| `post_update_test.go` | `TestANonMapMessageStillReasksAStaleSnapshot` | setup | none | none |
| `radio_kept_test.go` | 2 tests or helpers: `TestAKeptRepeatReachesTheRadioAtLaunch`, `TestTheRadioPanelsChoicesAreKept` | setup, identifiers only | none | none |
| `radio_panel_test.go` | 7 tests or helpers: `TestMarqueeFollowsTheVoiceAndRepeatWiresThrough`, `TestMaxPlayerMarqueeFillsTheRowAfterTheLocation`, `TestRadioModeChipTogglesSynthAndNearestRelay`, `TestRadioSpaceTunesFocusedLocationAndStatusDrivesLabels`, `TestRepeatCyclesOffOneWatchlistAndTheRowFollowsTheDeck`, `TestSpaceRetunesToTheFocusedLocationNotStop`, `TestVisualizerAnimatesWhilePlayingAndSettlesAfter` | setup, identifiers only | none | none |
| `relayfault_test.go` | 1 test or helper: `TestTheFocusedWayOutIsAlwaysOnScreen` | setup, identifiers only | none | none |
| `router_lookup_test.go` | 1 test or helper: `typeOfMsg` | setup, identifiers only | none | none |
| `router_lookup_test.go` | `TestEveryWindowReplyIsRoutedBackToTheWindow` | assertion | none | none |
| `router_trace_test.go` | 2 tests or helpers: `traceDash`, `traceReplyName` | setup, identifiers only | none | none |
| `settings_kept_test.go` | 2 tests or helpers: `TestTheUnitsKeysKeepTheirChoice`, `keptPrefs` | setup, identifiers only | none | none |
| `setup_ascii_test.go` | 1 test or helper: `TestSetupSuggestionsCarryNoNonASCIIUnderASCII` | setup, identifiers only | none | none |
| `setup_history_test.go` | `TestClearingTheHistoryAsksFirst` | setup | none | none |
| `setup_notices_test.go` | `TestASettingsNoticeSitsAtTheBottom` | assertion | none | none |
| `setup_notices_test.go` | `TestTheWindowKeepsOneHeightAsNoticesComeAndGo` | setup | none | none |
| `setup_test.go` | 3 tests or helpers: `TestReopeningSetupShowsTheCastThatWasSaved`, `TestSetupFormNoKeyIsTheDefaultDataSet`, `TestSetupFormShowsAStoredFIRMSKeyAndItsHealth` | setup, identifiers only | none | none |
| `setup_tick_test.go` | 1 test or helper: `TestEnterOnATextFieldMovesOnRatherThanSaving` | setup, identifiers only | none | none |
| `status_sources_test.go` | 1 test or helper: `groupedStatus` | setup, identifiers only | none | none |
| `status_test.go` | 5 tests or helpers: `TestAnUnmeasuredHostReadsNeutralNotFailed`, `TestStatusIsOneColumnAndFitsItsTerminal`, `TestStatusModalShowsRequestAndDumpRows`, `TestStatusModalWrapsNeverTruncates`, `statusWithMap` | setup, identifiers only | none | none |
| `tick_test.go` | 3 tests or helpers: `TestStatusAgesAndDetailsLabelsMoveWithTheClock`, `TestTickArmedOnlyWhileAnimating`, `TestTickRearmsOnTheTransitionAndNeverTwice` | setup, identifiers only | none | none |
| `timing_test.go` | `TestAKeyIsTimedToItsFrame` | setup | none | none |
| `timing_test.go` | `TestTheFrameRateIsMeasured` | setup | none | none |
| `uat_0827_test.go` | 4 tests or helpers: `TestBandsCollapseLastOnShortTerminals`, `TestFavoriteChipEnabledOnRecentRowsOnly`, `TestRecentRailTopRidesTheBandsBottomRow`, `TestUpdatedStampCarriesItsAgeAndColour` | setup, identifiers only | none | none |
| `view_test.go` | 1 test or helper: `TestTheFloorFrameAt80x24` | setup, identifiers only | none | none |
| `watchlist_scope_test.go` | 1 test or helper: `TestAnEmptyWatchlistTabExplainsItsScopeEvenWithLocationsSet` | setup, identifiers only | none | none |
| `window_keys_test.go` | 1 test or helper: `TestAFormTakesEveryKey` | setup, identifiers only | none | none |
| `window_keys_test.go` | `TestEveryWindowCanBeLeft` | setup, identifiers only | mMS2 | mMS2, caught |
| `window_keys_test.go` | `TestTheWindowShownTakesItsKeysFirst` | assertion | none | none |
| `window_stack_test.go` | 2 tests or helpers: `TestASearchWindowIsNeverReturnedTo`, `TestAWindowInTheStackIsReturnedToNotDoubled` | setup, identifiers only | none | none |
| `window_stack_test.go` | `TestDetailsFromTheMapReturnsToTheMap` | setup | none | none |
| `window_stack_test.go` | `TestTheWindowReturnedToResumes` | assertion | none | none |
| the files they left | `cmdName` (map_uat1_test.go), `embeddedMap` (map_window_test.go), `heldTicks` (map_prop_update_test.go), `isBraille` (cursor_test.go), `isTimer` (map_uat1_test.go), `msgsOf` (map_uat1_test.go), `placedSnap` (map_window_test.go), `propShaped` (map_prop_alloc_test.go), `propSnapAt` (map_prop_draw_test.go), `snap` (dashboard_test.go), `stationsSnap` (map_prop_stations_test.go) | helper, gone to `ttytest` | none | none |

## Before B8's move: gcprobe carries a moved name's import path (D-111; A-83)

**The finding, on B8's move.** Run on the moved tree, gcprobe called 15 inlined calls lost that the
compiler still makes. Each key held a moved type inside a generic's shape, which the compiler writes
under its full import path: app's agememo over the map's temperature, `slices.IndexFunc` over the
map's help rows, `controls.Itself` over three of the map's choices. The probe's qualifier steps read
`tty.MapTemperature` as text, so the baseline's key read `.../modes/mapview.MapTemperature` where the
compiler writes `.../modes/tty/mapview.MapTemperature`. B7's move named no moved type in a shape.

**The fix.** `repathed` carries a moved name under the old package's import path to the new one's, on
a baseline's keys, before the qualifier steps; a name that did not move keeps its path. Its planted
test holds a third package's shape, the old package's own and a moved function's key, and was seen
failing with the step left out. On this tree the probe reads as before. The row's density is D-111's.

| File | What changed | Kind | Inventory | Mutants |
|---|---|---|---|---|
| `tools/gcprobe/main.go` | `repathed`, called by `movedKey` on a baseline's keys | instrument | none | none recorded |
| `tools/gcprobe/main_test.go` | `TestAMovedNameInAShapeReadsUnderItsNewPath` | new | one test | none recorded |

The gate: `make verify` green, 1,952 s.

## B8's move: the map in its package (D-112 to D-114; A-84)

**The move (A-84).** The map's 116 files, 38 of code and 78 of tests, and its four radar-over-alert
goldens `git mv`'d whole to `modes/tty/mapview`, each with its package clause. The package gains a
`doc.go` (the legend rows by mode, the Overlays menu's sections, the file map) and a `TestMain`,
`ttytest.Main` alone (D-24); the root's `doc.go` names it in a paragraph where its rows were. The
qualifiers are the compiler's own list: 202 `mapview.` sites in 30 of the root's files, 475 in 49 of
the map data's, five in three of app's tests, each import block in HEAD's groups. `go vet ./...` is
clean and the union test passes on its golden, unchanged.

**The tests.** None reaches both packages to split: B8's test migration rewired them in place (A-82).
The moved tests change in their package clause, the comment pass and three paths: the colour, hooks
and vision guards read the two trees from the map's directory, and the radar tests the IEM fixture
three directories up. The golden test goes with the map with its own `-update-golden` flag (A-33),
and `TestTheLegendRowGolden` is the legend-row golden A-33 owed here. The straddle re-measure (plan
item 2): 4 tests in C4 and none in C3, from 105 and 297 before the migration; each reaches
`Dashboard.toggleMap`, which the design lists as the map's and which is built as the root's adapter
of the same role (`modes/tty/observer_map.go:toggleMap`), so none reaches past the seam.

**The instruments.**
- **The surfaces**: the root's exported list loses the map's 157 names, which
  `06_docs/graph/exported-mapview.txt` holds, a fourth root; the D-26 test reads the names files
  outside `modes/tty` select from the map, app's code naming 37 of them.
- **gcprobe** with B8's line in `06_docs/perf/moves.tsv`: without it, 1,787 reports (438 escapes,
  1,186 inlining keys, 16 types, 147 excuse rows matching nothing). 163 excuse rows take the map's
  package and its `mapview.` callees, and one type row is new, `mapReleaseMsg`'s, which
  `MapModel.Closed` compiles. Then OK: 4,070 escapes in 2,027 keys, none new; 8,204 inlined calls in
  4,975 keys, none lost; 365 keys excused. It reads so on D-111's fix (A-83).
- **The graph**: the map reach reads the map's package and carries `mapview.Hooks`. M3 on the moved
  tree: map reach 17 (target at most 23), Dashboard methods 374 (374) in 37 files (38), Settings
  reach 82 (83), console reach 0, the map's reach by type 0 (40). Hub fan-in is 41 against 40 (D-41); B9
  reports it.
- **The test inventory**'s moved tests are `06_docs/testinv/accept-B8.tsv`, B7's 864 keys and the
  map's 368, subtests included; B8's close runs it.

**The comment pass (A-33).** The moved code carries 1,749 bare citations, tests included. By B3's
method 1,599 resolve to a release whose record has the row, and each was checked against
`git blame -M -C` on its line: where the two disagree and both releases define the ID, or a later
release rewrote the line (0.19.3's O2, 0.19.5's quality pass, 0.19.6's preps), it was read by hand,
115 in all; 21 follow-ups take the release that opened them, and 14 that name another project's row
(go-tuiMaps', go-ionomaps') are left as they read. The readings by hand:
- the history method takes the first commit that adds the ID to the file, so a later release's row of
  the same number reads as the earlier's: the GIRO stations' D-214 in `map_choices.go` and
  `map_hooks.go` is 0.19.0's, not 0.18.0's Settings ruling;
- the other way, 0.19.0's code cites 0.18.0's rows bare: D-124's "ours to fix, never the
  listener's", in 16 lines, as 0.19.0 itself writes "0.18.0 D-124" elsewhere, and D-77, D-142,
  D-143 and FR-8.3;
- O2's lines (D-360 to D-365, A-107, FR-7.1 to FR-7.4) are 0.19.0's, last written in 0.19.3 (B3's
  reading); the Settings block 0.19.5 rewrote is read row by row, by subject;
- the lines B8's prep and B4 cut into new files (`map_api.go`, `map_choices.go`, `map_model.go`,
  `map_hooks.go`, the host's tests) were traced to the root's files at e57afeaf;
- `markFound`'s D-147 ("the map's own marks") is neither 0.18.0's chip picker nor 0.19.0's MUF ramp:
  it keeps 0.19.0, the release that wrote it.

1,263 releases are written (0.18.0 for 967 IDs, 0.19.0 for 765, 0.14.0 for 3), one naming every ID
after it in its sentence, a UAT round's label after its release. No paragraph is re-wrapped, as in
B7's pass: a line keeps its place.

**Mutants.** 298 re-pointed by path; mMS1's and mMS4's anchors take `mapview.`; 18 anchors take the
releases the comment pass wrote. All 1,071 apply.

**P10 (D-112 to D-114).** The map's own row, FLOOR 0.44 over 448 (D-112); the root's, measured again
with the map gone, FLOOR 0.27 over 177 (D-113); the map data's, its qualifiers bringing 62 functions
into the measured set, FLOOR 0.50 over 118 (D-114). D-114's question said 29 of the map data's files;
it is 49, 17 of code and 32 of tests, and its figures, measured rather than counted from files, stand. The
comment pass then qualified a comment in the bodies of four functions the move otherwise left
alone, which P10 counts as changed: the map's row reads 0.43 over 452 at the same 197 checks, and
D-115 rules it FLOOR 0.43 over 452.

**The record.** The living documents follow the code (`docs/where-things-happen.md`,
`docs/extending.md`, whose Walkthrough 6 gains the map Setting that is also an Overlays row, A-33's
owed item); the architecture's citation, the packages page and the observer-maps as-built map draw
the package; the atlas is re-rendered; the release records keep the paths they were written with.
D-105's interim names keep their prefix through the move; their rename is the next commit.

**The changed-line table.**

| File | Test or helper | Kind | Mutants before | After |
|---|---|---|---|---|
| the map's 77 moved test files | package clause; the comment pass's releases | setup, comment | the map's | the same, re-pointed |
| `modes/tty/mapview/main_test.go` | the map's `TestMain`, `ttytest.Main` alone (D-24) | new | — | — |
| `modes/tty/mapview/map_golden_test.go` | its own `-update-golden` flag and `mapGolden` (A-33), the radar-over-alert goldens' helper with them | setup | none | none |
| `modes/tty/mapview/map_golden_test.go` | `TestTheLegendRowGolden`, the legend row's golden | new | — | — |
| `map_colour_guard_test.go`, `map_hooks_test.go`, `map_vision_test.go` | the two trees read from the map's directory | setup | none | none |
| `map_radar_test.go` | the IEM fixture three directories up | setup | the radar tests' | the same |
| the root's 17 other test files | `mapview.` qualifiers | setup, identifiers only | theirs | the same |
| `modes/tty/memo_positions_test.go` | the map's memo file by its path | setup | none | none |
| app's two tests, the deck's one, the map data's 32 | `mapview.` qualifiers | setup, identifiers only | theirs | the same |
| `cmd/watchpost/surfaces_test.go` | the map's exported list, a fourth root; the D-26 test's directory and premise | assertion | none | none |

**The first gate failed** in `race` after 1,376 s: A-84 named `doc.go` and `memo_positions_test.go` without
a line or a symbol (`TestEveryRulingNamingCodeCitesItsLine`). The row names the package comments as
such and the memo test by its symbol. The second gate, on that fix: `make verify` green, 4,664 s.

## Before D-105's rename: gcprobe reads a struct shape's field name as a field (A-85)

**The finding, on the rename.** D-105 makes the map's `MapKey` its `Key`. Run on the renamed tree,
gcprobe called two inlined calls lost that the compiler still makes: the severe tab's bucket shape,
`struct { Key string; Tab ...}`, in the baseline's keys of the root, read with `Key` qualified as
`mapview.Key`. The qualifier step takes each moved name that stands alone as the moved type, and a
field's name in a shape stands alone. The same fault was already excused: B8's prep wrote two rows
for go-tuimaps' `Feature` field `Label` read as `controls.Label`.

**The fix.** A name after `{ ` or `; ` and before a space and its type is a field's, and is left as
written; an embedded field, `{ Name;`, is its type and is qualified. The planted test holds both and
was seen failing with the condition left out. The two `controls.Label` rows go. The condition is
written in `qualified` itself, so gcprobe's density row is D-111's, unchanged. The probe reads OK on
this tree, 363 keys excused, and on the renamed one.

| File | What changed | Kind | Inventory | Mutants |
|---|---|---|---|---|
| `tools/gcprobe/main.go` | `qualified` leaves a struct shape's field name as written | instrument | none | none recorded |
| `tools/gcprobe/main_test.go` | `TestAFieldNamedAsAMovedTypeStaysAField` | new | one test | none recorded |
| `06_docs/perf/excused-B4.tsv` | the two `controls.Label` rows, matching nothing | instrument | none | none |

The gate: `make verify` green, 2,499 s.

## D-105's rename: the map's names in its package (A-86)

**What changed.** The map's interim `Map`-prefixed names take design MS-6's in `mapview`: 13 types,
four functions, one variable and 42 values, 60 names in all, whole words only. Read through the
package they say what MS-6 says: `mapview.Model`, `mapview.Env`, `mapview.Window`, `mapview.New`.
Three are beyond MS-6's list, `Notice`, `Actions` and `HelpRows` (MS-6 wrote it as a method), and the
values follow their types (`WindowMap`, `StepRender`, `RowOn`). The rulings, this log and
observer-maps' log keep the interim names as written, and so does `render`'s declaration set.

**What held.** Every change is a name. The union golden is re-captured, 519 lines, each a name; the
map's exported list is rewritten by its test's flag; vet is clean. Three string literals change, two
failure messages and the memo test's lookup of `Key` by name. gofmt re-aligned the comment m156
anchors on, and m156 is re-anchored; all 1,071 mutants apply, and m156 is still killed. gcprobe reads
OK, none new, none lost, 363 keys excused. P10's density rows are all at or over their floors.

| File | What changed | Kind | Inventory | Mutants |
|---|---|---|---|---|
| `modes/tty/mapview`, 37 code files; the root, 10 | the 60 names | production, identifiers only | none | 24 mutant files carry the names; m156 re-anchored |
| `modes/tty/mapview`, 24 test files; the root, 9 | 140 lines: 65 setup or act, 60 assertions, 10 signatures, 5 comments; each the same value by its new name | setup and assertion, identifiers only | theirs | the same; all 1,071 apply |
| `modes/tty/mapview/map_replies_test.go`, `modes/tty/router_lookup_test.go` | a failure message names `Answers` | assertion message | none | none |
| `modes/tty/memo_positions_test.go` | `TestEveryPositionFieldHasAReason` looks `Key` up by name | setup | none | none |
| `cmd/watchpost/testdata/union-decls.txt` | re-captured | golden | none | none |
| `06_docs/graph/exported-mapview.txt` | rewritten by `-update-exported` | golden | none | none |
| `06_docs/perf/renames.tsv`, `06_docs/perf/excused-B4.tsv` | the new names | instrument | none | none |
| `docs/extending.md`, `as-built-packages.md` | the new names | document | none | none |

The gate's first start was stopped in its first minute, in `vet`: a stray copy of `map_prop.go`,
left by the check that m156 is still killed, was staged as `.keep`. It is removed, and the gate
started again; the stopped start wrote no row. The gate: `make verify` green, 5,107 s.

## B8's close: the inventory, the platforms, the plan's tests held, the sweep's inputs (A-87)

**The inventory (D-36).** `make test-inventory INVENTORY_ACCEPT=06_docs/testinv/accept-B8.tsv` on
`5ef4006c` with this close's tool change, 1,570 s: in each mode every baseline test and subtest kept
with its outcome (2,006 plain, 2,006 property, 2,005 race), 78 new, none removed.

**The platforms (D-24).** `make test-platforms`, 272 s: `app`, `app/internal/deck` and
`app/internal/mapdata` green as linux and as darwin.

**The plan's tests held (A-37).** B8 joins `landedBatches`; its section names no test. Its doc items
landed with the move (A-84): the map's package comment, Walkthrough 6, `TestTheLegendRowGolden`.

**The sweep's inputs (A-87).** `BATCH_BASE=d72e0723`, B7's closed commit; `derive` lists 375
mutants, 368 in the record and mMS1 to mMS7, B8's own, which must be CAUGHT. `SCOPED_PATHS` is
`06_docs/mutants/scoped-paths-B8.tsv`, the 109 files the move took whole that stood at that base;
`SCOPED_FUNCS` is `06_docs/perf/renames.tsv`.

**A finding, on the dry compare.** The first dry compare named 249 reports. 228 were anchors in the
methods of `mapModel`, `mapEnv` and `mapWant`: the map carries the type's rename, `mapModel` to
`Model`, as one line, which gcprobe applies wherever the name stands whole, and mutantmap looked a
function up by its exact name. The two read one file two ways. mutantmap now reads it as gcprobe
does, every line in order where its name stands whole, so a type's line renames its methods and a
later line renames what an earlier one made; `TestATypesRenameCarriesItsMethods` was seen failing
with the exact-name reading. Its identifier test is written in `fn`, not a function of its own, so
mutantmap stays over P10's density without a row.

**21 reports are expected**, each a move out of a root file that stays, which no file map carries:
12 anchors (four re-pointed to the map's entry points by A-81, three functions moved to the map's
files, five to the kit) and 9 killers D-110 moved into the map's tests. A dry compare of the record's
verdicts through the two maps names exactly these, and the seven new mutants as not judged.

| File | What changed | Kind | Inventory | Mutants |
|---|---|---|---|---|
| `tools/mutantmap/judge.go` | `fn` applies the map in order where a name stands whole; `readLines` reads both maps in order | instrument | none | none recorded |
| `tools/mutantmap/main_test.go:171` | the map built as the ordered lines it now is, `F` to `H` | setup | none | none recorded |
| `tools/mutantmap/main_test.go:206-211` | `TestTheMapsReadAsGcprobesDo` reads through `readLines`; the one line read is `F` to `H`, as before | setup and assertion, the same claim | none | none recorded |
| `tools/mutantmap/main_test.go` | `TestATypesRenameCarriesItsMethods` | new | one test | none recorded |
| `06_docs/mutants/scoped-paths-B8.tsv` | the sweep's file map | instrument | none | none |
| `cmd/watchpost/plan_tests_test.go` | B8 in `landedBatches` | setup | none | none |

**B8 in commits.** 10, the plan's 3: the prep's record one (A-81), gcprobe's two findings one each,
the first with a commit for its mirror (D-111, A-85), D-105's rename one after the move, as ruled, and the close
one of its own (A-68); the batch map says so. B8 closes on this commit's `make verify-full`, the
scoped sweep and B7 and B8's paired wall time (D-28).

**The first gate failed** in `race` after 1,744 s: it was started without the module cache's go1.27.4
toolchain first on the path, and gcprobe refused the other go's standard library, as it is written to
(`TestTheProbeHoldsEscapesAndInlining`, `TestTheTreesKeepWhatTheCompilerDecided`). The launch, not the
tree; the gate started again with that toolchain first.

The close's gate: `make verify-full` green, the whole corpus judged, 6,564 s.

## B8 closed: the sweep 375 of 375 CAUGHT, its 27 reports read (A-88)

**The sweep.** `make mutant-scoped BATCH_BASE=d72e0723 SCOPED_PATHS=06_docs/mutants/scoped-paths-B8.tsv
SCOPED_FUNCS=06_docs/perf/renames.tsv` on `93d78d73`, 5,262 s: its baseline green; 375 of 375
CAUGHT, none SURVIVED, none NO EVIDENCE; B8's own seven, mMS1 to mMS7, each caught. 27 reports:
- **A-87's 21**, each a move out of a root file that stays.
- **mAA3**, "was SURVIVED, now CAUGHT", D-85's row, as at B4's close; A-87 should have named it.
- **Five killers changed**, which the dry compare could not show, since it reads the record's own
  verdicts. m262, m639 and m729 sit in root files, and their recorded killers moved into the map's
  package, which cannot reach the root; each is caught by A-82's re-point. m127 and m251 sit in the
  map, and D-110 split their recorded killer, `TestPropagationFrameAllocBudget`: the root kept the
  budget and the map the check that a frame asks no library. In a scratch worktree the root's half
  passes under each, and each fails a map test on that test's own assertion: m127
  `TestEachModeDrawsOnlyItsLayers`, as A-82's table records; m251 `TestAPropagationFrameAsksNoLibrary`,
  the half the check went to, which A-82's table lists with no mutant.

**B7 and B8's paired wall time (D-28).** `make bench-pair` on `93d78d73` against `e57afeaf`, D-86's
form (`nice -n 19` alone, GOMAXPROCS=4), 2,070 s: OK, 28 benchmarks paired twice, none significantly
slower by 2 % in both pairs. The map's `BenchmarkPropRenderMap` moved into `modes/tty/mapview` and found
its pair by name: 3.32 % and 2.63 % faster. The geomean of the 28 is 0.80 % and 1.58 % faster, against
1.75 % and 1.94 % on B5 and B6's run. **Under the gate's line, the root's frames read slower in both
pairs:** `Frame_133x70` 1.61 % and 3.15 %, `OverlayOnly` 3.05 % and 1.96 %, `Frame_200x60` 1.48 % and
1.87 %, `Frame_133x44_Help` 2.48 % and 1.34 %, `Setup_133x44` 1.24 % and 1.33 %, `Frame_133x44_Miss`
1.05 % and 1.03 %, the kit's `KitDisplayWidth_styledRow` 1.83 % and 1.23 %; their allocations unchanged.
No single one crosses D-28's line in both pairs, and together they lean one way, which D-1 does not
allow to stand unread: B9's M-figures measure the root's frame against `e57afeaf` and say whether
B8's seam costs it.

**B8 closed, 2026-12-02.** `make verify-full` on the closing tree, committed as `93d78d73`: every gate
green, the whole corpus judged, 6,564 s; `make test-platforms` green as linux and as darwin (D-24).
`make p10` on `93d78d73`: 0 live, 0 unmatched, 0 unratified. B8 in commits: 10, the plan's 3, as the
batch map says. B9 next.

## Before B9: hosted CI red since B0, and every released platform in CI (D-116; A-89, A-90)

**The miss.** CI on this branch has been red since `8fee8f28`, B0.6's commit on 2026-11-17. Every
batch closed on the local gates, and nobody read the hosted runs: plan item 9 and M7 say to, and
0.15.0's F-63 recorded the same gap, an exit that never reads the branch's CI. `make race` failed on
both legs, so the gates after it, among them lint, the allocation pins, the graph, the property runs
and the mutant check, have not run on a runner since. Pushes were also made while a run was in
progress, which item 9 forbids; one run was cancelled so. Found at B9, by reading the runs.

**Two causes.** The router trace hashes every frame, and the map draws at the depth the terminal
says: its golden was recorded under COLORTERM=truecolor, and a runner draws frame 1.134 at another
depth (A-89; reproduced here with a bare environment, CI's hash exactly). And gcprobe's tree tests:
A-63 refuses a go outside the module cache, which setup-go's is, and beneath that the baselines are
darwin/arm64's, which no other platform's compiler matches.

**D-116.** Every platform the release publishes is verified in CI, and 0.19.6 does not ship until all
five are green. As built (A-90):
- gcprobe records and compares for the compiler's target. `e57afeaf`'s baselines are recorded for
  the four other platforms by cross-compiling here; darwin/arm64's, re-recorded the same way, are
  byte-identical to B0.7's. On this tree each platform reads OK against its own: none new, none lost.
  Three of B4's excuse lines hold on arm64 alone and now say so.
- Windows builds production and tests; two tools used Unix's flock, and now share
  `tools/internal/filelock`, flock on Unix and LockFileEx on Windows.
- CI has five legs, each on the module cache's go1.27.4. The three new ones have never run the
  suite; what they find is this batch's to fix.

| File | What changed | Kind | Inventory | Mutants |
|---|---|---|---|---|
| `modes/tty/router_trace_test.go` | `TestRouterUpdateIsTheSameUnderRandomMessages` sets NO_COLOR, COLORTERM and TERM as its golden was recorded | setup | none | none |
| `tools/gcprobe/main.go` | `platform` is the compiler's target; another platform's baselines fail; `readExcused` reads an excuse's platforms | instrument | none | none recorded |
| `tools/gcprobe/main_test.go` | `TestTheTreesKeepWhatTheCompilerDecided` compares against its platform's baselines and fails without them | assertion, the same claim per platform | none | none recorded |
| `tools/gcprobe/main_test.go` | `TestAnExcuseHoldsOnItsPlatformsAlone` | new | one test | none recorded |
| `06_docs/perf/escapes-e57afeaf-*.tsv`, `inlining-e57afeaf-*.tsv` | darwin/arm64's renamed; four platforms recorded | instrument | none | none |
| `06_docs/perf/excused-B4.tsv` | three lines name arm64 | instrument | none | none |
| `tools/internal/filelock` | the tools' lock, Unix and Windows; `TestASecondOpenWaitsForTheFirst` | new | one test | none recorded |
| `tools/treelock/main.go`, `tools/gateoracle/record.go` | take `filelock` | instrument | none | none |
| `.github/workflows/ci.yml` | five legs; the module cache's toolchain; Windows' checkout, make and shell | instrument | none | none |
| `go.mod` | `golang.org/x/sys` direct | instrument | none | none |

**P10 (D-117, A-91).** The lock package's three rows are ratified, two on the dump trigger's Unix and
Windows precedent and its density at a floor of 0.00 over 9, each function one OS call; treelock's
row, which predates floors, takes FLOOR 1.00 over its 2 changed functions. `make p10`: 0 live,
0 unmatched, 0 unratified; the mirror carries the four rows.

**The first gate failed** in `race` after 1,836 s: D-117 named the dump trigger's two files without a
line or a symbol (`TestEveryRulingNamingCodeCitesItsLine`). The row names `startDumpTrigger` in each.

**The second gate**, on that fix: `make verify` green, 6,642 s.

**The first five-leg run** (run 46828237196, `be19bf4b`) failed on every verify leg, on two findings
in CI's setup, not the code (A-92). The four Unix legs could not run `vet`: a downloaded toolchain
module has no execute bits, which the go command sets only when it switches toolchains itself; the
toolchain step now sets them, as reproduced here. Windows reached `lint`, which read the baseline's
six findings as new because golangci-lint names files with backslashes there; the lint script
writes them with forward slashes, as the baseline is.

| File | What changed | Kind | Inventory | Mutants |
|---|---|---|---|---|
| `.github/workflows/ci.yml` | the toolchain step sets the module's execute bits | instrument | none | none |
| `scripts/lint.sh` | a finding's file is written with forward slashes | instrument | none | none |

The gate on these two: `make verify` green, 2,389 s.

## F-63 closed: an exit reads the hosted run (D-118, A-93)

**D-118.** No exit read the branch's hosted CI, so this branch sat red from B0 to B9 with every local
gate green (D-116), as 0.15.0's F-63 recorded and left open. `make ci-state` now runs under `make
quality` at BUILD and REVIEW exit and at each batch's close: it fails unless the newest ci.yml run on
HEAD completed with every leg green, and names the run and each leg. The pre-push hook refuses a push
to a branch with a run in progress, the plan's item 9, and lets a push through with a note when
GitHub cannot be asked.

**Windows' lint, a second time.** Run 46901418281 read the baseline's six findings as new again, the
paths now the same: Python on Windows ends a printed line with CRLF. The lint script writes LF.

| File | What changed | Kind | Inventory | Mutants |
|---|---|---|---|---|
| `tools/internal/hostedci` | reads a commit's run and a branch's runs in progress through gh; `TestTheRepositoryIsTheModulesPath`, `TestARunIsGreenWhenEveryLegIs`, `TestTheRunsAreReadFromGh` | new | three tests | none recorded |
| `tools/cistate/main.go` | the exit gate and its offline self-test | new | none | none recorded |
| `tools/prepush/main.go` | refuses a push while a run is in progress | instrument | none | none recorded |
| `tools/prepush/main_test.go` | `TestAPushWaitsForTheRunInProgress` | new | one test | none recorded |
| `Makefile` | `ci-state`, under `quality`; its self-test under `gate-controls` | instrument | none | none |
| `06_docs/required-gates.txt` | ci-state, PHASE-EXIT | instrument | none | none |
| `cmd/watchpost/gates_test.go` | `phaseExit` says why ci-state is not in verify or CI | setup | none | none |
| `scripts/lint.sh` | its Python writes LF | instrument | none | none |
| `platform/sched/sched_test.go:341` | `TestFailedLocationsRetryBeforeCadence` waits for the retry to be armed before it advances the clock (A-94) | setup | none | none recorded |

**darwin/amd64's race** (A-94). The same run: linux/amd64, linux/arm64 and darwin/arm64 green on every
gate, the first legs green since B0, linux/amd64 with the whole mutant corpus; darwin/amd64 failed one scheduler test under race, which advanced its fake
clock before the retry it waits for was armed. A pause put in before the retry, and taken out,
showed it every time; the test now waits for the armed retry, as the file's other tests do.

**The first gate failed** in `fmt` at once: `phaseExit`'s new row left the map unaligned. gofmt aligned it.

**The second gate failed** in `lint-authoring` after 1,612 s: `tools/cistate/main.go` cited D-116 without its release. It names 0.19.6, as the Makefile's comment now does.

**The third gate**: `make verify` green, 2,017 s.

**P10 after the commit** (`33614297`): 2 live, both D-118's new files under the density floor,
`tools/cistate/main.go` at 0.00 over 3 and `tools/internal/hostedci/hostedci.go` at 1.83 over 6;
`make p10` was run after the gate, not before it. Neither takes a ledger row. cistate's checks printed
and returned an exit code, which the meter does not read as a guard; `run` and `selfTest` now return
an error that `main` prints, as the other tools do, and the self-test's three verdicts are judged one
by one. `hostedci.Repo` refuses a module path with no owner or no name, which it took as `/r`.

**A finding, from the gate itself (A-95).** The first `ci-state` on `33614297` said no run, and 20
minutes on gh's branch and commit filters still had none, where its plain list had run 46929684740 in
progress from the push. The exit gate fails closed on a missed run, but the hook would let a push
through on one, the very push D-118 refuses. `hostedci` now reads the newest 100 runs unfiltered and
picks the commit and the branch itself; the gate then named run 46929684740, in progress. A gate on
the P10 fix was running and was stopped for this change, before it wrote a row.

| File | What changed | Kind | Inventory | Mutants |
|---|---|---|---|---|
| `tools/cistate/main.go` | `run` and `selfTest` return an error; the self-test's verdicts judged one by one | instrument | none | none recorded |
| `tools/internal/hostedci/hostedci.go` | the newest runs read unfiltered, picked by commit and branch; `Repo` refuses an empty owner or name | instrument | none | none recorded |
| `tools/internal/hostedci/hostedci_test.go:19` | `TestTheRepositoryIsTheModulesPath`: two paths with an empty owner or name refused; seen failing without the check | assertion, new claim | none | none recorded |
| `tools/internal/hostedci/hostedci_test.go:67` | `TestTheRunsAreReadFromGh`'s list holds another branch's run in progress and an older run on the asked commit | setup | none | none recorded |
| `tools/internal/hostedci/hostedci_test.go:94-89` | the lists are asked unfiltered; the newest run on the commit is picked; no run on the commit is refused; Busy keeps its branch's run alone; seen failing with each pick broken | assertion, new claim | none | none recorded |

The gate on A-95 and the P10 fix: `make verify` green, 2,016 s.

## Windows' first race run: the product's failures fixed, the harness Unix's (D-119 to D-122; A-96 to A-100)

**Run 46929684740** (`33614297`): linux/amd64, linux/arm64, darwin/arm64 and darwin/amd64 green on every
gate. Windows passed every gate to `race`, the first time it ran there, and about 30 tests failed.

**The harness (D-119).** About half were the developer harness's, which checks the repository and
assumes Unix. Windows now runs the product's gates: the race run is every package outside `tools/`,
`cmd/watchpost`'s repository checks are built for Unix, and the fourteen harness steps skip Windows,
each declared. The four Unix legs run all of it. One consequence: no leg now reads the Windows
compiler's decisions against its baseline (A-98), and a follow-up is proposed.

**The product.** One defect: a host that answered and failed within one clock tick, which Windows'
coarse clock gives one time, read OK in the Status window; a tie now reads FAIL (A-96), which cost
`modes/tty` a hundredth of its density floor (D-122). The private files: on Windows the seen store and
the radio diagnostic get a DACL the user's alone, in `platform/private` (D-120, D-121, A-99). The
rest were tests assuming Unix, or leaving a file open that Windows will not delete (A-97), and two
map tests that read the terminal's depth, as the router trace did: Windows' shell names a TERM, and
the map drew at 256 colours (A-100). Two follow-ups: no leg reads the Windows compiler's decisions
(F-240), and the frame recorder counts radar cells in truecolor alone (F-241).

**A gate stopped.** The first gate on this was stopped in `race` before it wrote a row: A-100's two
test edits were made in the tree while it ran, which the gate's rule forbids, so it judged a tree
that moved under it.

**The gate on this:** `make verify` green, 5028 s; the mutant tier was the commit's, 717 of 1071
mutants from 55 changed files, 2991 s of it.

| File | What changed | Kind | Inventory | Mutants |
|---|---|---|---|---|
| `modes/tty/status_sources.go` | a failure in the answer's clock tick reads FAIL | behaviour, A-96 | none | none recorded |
| `modes/tty/observer_map_settings_test.go:26-28,33-34,40,59-61` | `TestMapStatusSaysWhetherTheMapWorks`: a host with the two times equal reads FAIL; seen failing on the old rule | assertion, new claim | none | none recorded |
| `app/internal/mapdata/maptiles_test.go:54-56` | `TestTheTilesAreCounted`: the failure not before the answer | assertion, the same claim on a coarse clock | none | none recorded |
| `platform/private` | `OwnerOnly`, Windows' DACL and Unix's nothing; `TestAFileIsLeftItsUsersAlone` | new | one test | none recorded |
| `app/internal/deck/seen_store.go`, `radio.go` | call `private.OwnerOnly` after each write | behaviour, D-120 | none | none recorded |
| `app/internal/deck/private_unix_test.go`, `private_windows_test.go` | `ownerOnlyHolds`, the mode on Unix and the DACL on Windows | setup | none | none |
| `app/internal/deck/severe_test.go:151-152,275-276`, `seen_dirty_test.go:31-32`, `radio_debuglog_test.go:36-37,130-134` | the five private-file tests read privacy through `ownerOnlyHolds` | assertion, the same claim per platform | none | none recorded |
| `app/internal/deck/cast_test.go:12,797-801` | the fake Piper binary named as the host names it | setup | none | none |
| `app/internal/mapdata/mapwaves_land_test.go:117` | paths joined, not written with `/` | setup | none | none |
| `app/internal/mapdata/maps_webcache_test.go:63` | LocalAppData set with HOME | setup | none | none |
| `app/internal/mapdata/framelog.go`, `framelog_test.go:21-25` | the recorder keeps its file; the test closes it | setup | none | none |
| `modes/tty/mapview/map_clear_test.go:40-42` | the fixture closes its map | setup | none | none |
| `modes/tty/mapview/map_radar_test.go:608-615`, `map_temp_test.go` (`TestEveryGridIsHandedInUpFrontWithItsSpan`'s first six lines) | NO_COLOR, COLORTERM and TERM set as the router trace's (A-100) | setup | none | none |
| `platform/config/path_test.go:17-18,23` | an absolute base that is absolute on every platform | setup | none | none |
| `platform/httpx/httpx_test.go:103-106` | the refusal in Unix's words or Windows' | assertion, the same claim per platform | none | none |
| `cmd/watchpost/*_test.go`, 21 files | `//go:build !windows`: the repository's checks | setup | none | none |
| `cmd/watchpost/gates_test.go` | fourteen `conditionalStep` rows; install-test's reason | setup | none | none |
| `cmd/watchpost/testdata/union-decls.txt` | re-captured: `endpointRow.count`, `seenStore.save`, `writeRadioDebug`, `frameLog`, `newFrameLog` edited | instrument | none | none |
| `Makefile` | `RACE_PKGS`, `RACE_GRAPH` | instrument | none | none |
| `.github/workflows/ci.yml` | fourteen harness steps skip Windows | instrument | none | none |

## Windows' lint, a rule picked at random (A-101)

**Run 47004285612** (`1d01f26b`): linux/amd64, linux/arm64, darwin/arm64 and darwin/amd64 green on
every gate. Windows stopped at `make lint`, which it had passed the run before on the same line: one
declaration breaks two staticcheck rules, and the linter keeps one finding a line, not always the same
one. The declaration is written without its redundant type, and the linter reports every rule a line
breaks, so the ratchet no longer depends on which it keeps.

**The gate on this:** `make verify` green, 2870 s; the commit's mutant tier, 153 of 1071 from 6 files.

| File | What changed | Kind | Inventory | Mutants |
|---|---|---|---|---|
| `app/internal/deck/emergency_order_test.go:46` | `TestAnEvacuationOrderLeadsTheReadAndIsSpokenAloud`: `evac := category.Forecasts`, the same type inferred | setup | none | none |
| `scripts/lint-baseline.txt` | the declaration's ST1023 row out | instrument | none | none |
| `.golangci.yml` | `issues.uniq-by-line: false` | instrument | none | none |

## Windows past lint: three tests' assumptions (A-102)

**Run 47021526895** (`adcdf99f`): linux/amd64, linux/arm64 and darwin/arm64 green. Windows passed
`lint` and every race package but two: the M1 description scenarios left a map open on a folder
Windows would not remove, and the bare-`watchpost` test drew the dashboard on the runner's console and
waited there for the race run's 30 minutes. darwin/amd64 failed the journey's pan, a step it passed the
run before; the likeliest reading is a reference screen caught half drawn, not reproduced. Each is a
test's assumption, not the product's behaviour, and each now holds on every platform.

**The gate on this:** `make verify` green, 2177 s; the commit's mutant tier, 48 of 1071 from 8 files.

| File | What changed | Kind | Inventory | Mutants |
|---|---|---|---|---|
| `app/internal/mapdata/mapfeed_test.go:379-397` | `describedAlerts` closes the maps it builds before their folder is removed | setup | none | none |
| `cmd/watchpost/console_windows_test.go`, `console_unix_test.go` | `headless`: Windows leaves its console for the test; Unix does nothing | setup | none | none |
| `cmd/watchpost/main_test.go:20,23` | `TestRunWithoutArgsStartsTheDashboard` runs headless; LocalAppData a temporary folder | setup | none | none |
| `cmd/watchpost/journey_test.go:442-446,456,465,469-472` | `step` returns a screen read the same twice, and says when one never holds still | setup | none | none |

## Windows past race; Windows' pins diagnosed; timing guards told from speed (D-123, D-124)

**Run 47036987161** (`d83c646c`): linux/amd64, linux/arm64 and darwin/arm64 green. Windows passed
`make race`, the first time, and stopped at `alloc-budget`: three pins a fixed 10 or 20 allocations
over darwin's, the others the same to the allocation (D-123). darwin/amd64 failed `race` on two timing
guards, the third run on which a guard that holds everywhere else tripped there (D-124).

**D-123.** A temporary pair of Windows steps runs the three pins at this commit and at e57afeaf with
allocation profiles and uploads them; nothing is decided until they are read, and the steps come out
after. Run here the same way, darwin's are 291, 377 and 183 at this commit, and 291 and 377 at
e57afeaf.

**D-124.** `propMsgs`' hang guard waits 60 s. TypeAhead's wall-clock budget skips under race and is
measured in `make speed-budget`, a new gate in `verify`, on every leg and in the required list, with
`TestTheSpeedBudgetGatesTestsExist` holding its named test to its tree as `property`'s are. Its race
budget of 60 ms was the only race-scaled speed budget; the tree's other wall-clock checks tell
waiting from not waiting with wide margins.

| File | What changed | Kind | Inventory | Mutants |
|---|---|---|---|---|
| `domains/locations/resolver_test.go:135-142` | `TestTypeAheadSingleCallBudget` skips under race; 10 ms, a constant | assertion, the same claim outside race | none | none |
| `domains/locations/race_test.go:5-7` | the flag's comment: budgets skip under it | setup | none | none |
| `modes/tty/mapview/map_prop_update_test.go:85-98` | `propMsgs` waits 60 s for a blocked command | setup | none | none |
| `cmd/watchpost/tree_scope_test.go` | `namedTestsExist`; `TestThePropertyGatesTestsExist` through it; `TestTheSpeedBudgetGatesTestsExist` new | instrument, new claim | none | none |
| `Makefile` | `speed-budget`, in `.PHONY` and `verify-gates` | instrument | none | none |
| `06_docs/required-gates.txt` | `speed-budget` | instrument | none | none |
| `.github/workflows/ci.yml` | `make speed-budget`; `alloc-diagnostic` and its upload on Windows, temporary | instrument | none | none |

**The gate on this:** `make verify` green, 4312 s; the commit's mutant tier, 627 of 1071 from 11 files.

## Windows' pins at Windows' cost; A-96's tie rule in two more tests (D-125, A-103)

**Run 47138720597** (`7ad27793`): linux/amd64, linux/arm64, darwin/arm64 and darwin/amd64 green, the
Intel leg for the first time in four runs: D-124's guards and A-102's settled step held there. Windows
failed `make race` on one test that passed the run before (A-103), and D-123's diagnostic ran after it
and uploaded its profiles; the race failure skipped `alloc-budget`.

**D-123's reading.** Diffed against darwin's profiles of the same tests, every allocation Windows adds
is `syscall.Getenv`'s UTF-16 copies: Unix's os.Getenv allocates nothing. The console's frame and beat
pay 20 through `third_party/go-studs/rendering/formatter.go:DetectTerminalCapabilities`, which reads
TERM and COLORTERM for every go-studs table row built; a takeover's tone pays 12 through
`app/internal/deck/radio.go:radioDebugOn` and `radioDebugPath`. e57afeaf on Windows measures 397 and
311, the same as this commit: not a regression. The budgets are darwin's measurement at x1.04 or x1.05,
and the extra spends that margin and one or two more. The diagnostic is out of CI.

**D-125.** Windows holds its own three budgets, each from its own measurement at the margin the pin
already uses, each naming the cause; every other pin holds one budget everywhere. `docs/accepted-costs.md`
carries Windows' console figure. F-242 is the read once per process that folds them back, for 0.19.7.

**A-103.** `TestThePropagationClientCountsItsRequests` asked for a 429 strictly after the answers; on
Windows the two fell in one clock tick. The Status window already reads a failure in the answer's tick
as the latest word (A-96), and the test now asks that, as `TestAHostSaysWhenItLastAnsweredAndFailed`
does of its 502.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `modes/tty/console/broadcaster_alloc_test.go:61-68` | `bcFrameAllocsWindows` 323 | assertion, Windows' budget | none on Unix; Windows' hit holds at 323 | none |
| `modes/tty/console/broadcaster_alloc_test.go:89-97` | the hit's budget chosen by `runtime.GOOS` | assertion | none | none |
| `modes/tty/beat_alloc_test.go:84-91, 104-106` | `beatBudgetWindows`, the console beat at 397 x1.05 on Windows | assertion, Windows' budget | none on Unix | none |
| `app/internal/deck/tone_latency_test.go:175-182` | the tone's budget 195 x1.05 on Windows | assertion, Windows' budget | none on Unix | none |
| `platform/httpx/plain_test.go:162-165` | the 429 not before the answer | assertion, the product's tie rule | a tie now passes, as the product reads it | none |
| `platform/httpx/stats_test.go:183-185` | the 502 not before the answer | assertion, the product's tie rule | a tie now passes, as the product reads it | none |
| `.github/workflows/ci.yml` | D-123's diagnostic and its upload removed | instrument | none | none |

**The gate on this:** `make verify` green, 3941 s; the commit's mutant tier, 493 of 1071 from 11 files.

## The deck's trace injects after the clock moves (A-104)

**Run 47155984489** (`7de1e994`): linux/amd64, linux/arm64, darwin/arm64 and darwin/amd64 green, the
Intel leg a second run running. Windows failed `make race` on the deck's record under random acts: seed
7, step 99, a Tornado Watch numbered #19 where the golden has #20. A fabricated id carries the wall
clock in nanoseconds, the record numbers injections by that stamp, and Windows' clock gave step 98's
burst and step 99's watch one reading. Their ids still differed by scenario, so the product told them
apart. The trace now waits for the clock to move before it injects, as two presses of ctrl+d always
have; on Unix it never waits, and the golden is unchanged.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `app/internal/deck/deck_trace_test.go:92-95` | `deckTrace.injectedAt`, the clock after the last injection | setup | none | none |
| `app/internal/deck/deck_trace_test.go:386` | the alert act injects through `injectAfterTick` | setup | none | none |
| `app/internal/deck/deck_trace_test.go:717-729` | `injectAfterTick`, a second at most | setup | none | none |

**The gate on this:** `make verify` green, 2858 s; the commit's mutant tier, 153 of 1071 from 4 files.

## Windows green; D-124's rule for the budget it missed (A-105)

**Run 47185184476** (`035bd2a3`): **windows/amd64 green on every step**, the first time: race, the
three pins at D-125's budgets, property, speed-budget, release-matrix and install-test. linux/amd64,
linux/arm64 and darwin/arm64 green. darwin/amd64 failed `make race` on geodata's prefix-search budget,
11.0 ms a lookup against 10 ms: a wall-clock budget under the race detector, the class D-124 ruled on,
missed when TypeAhead's moved. It moves to `make speed-budget` the same way. A sweep of every test
that reads the clock found no other absolute budget under race (A-105 names the two relative ones).

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `domains/locations/geodata/index_test.go:60-65` | `TestPrefixSearchLatencyBudget` skips under race | assertion, the same claim outside race | none | none |
| `domains/locations/geodata/race_test.go`, `norace_test.go` | `raceEnabled`, new | setup | none | none |
| `cmd/watchpost/tree_scope_test.go:101` | the speed-budget gate wants two tests | instrument | none | none |
| `Makefile` | `speed-budget` runs the prefix search's budget | instrument | none | none |

**The gate on this:** `make verify` green, 2749 s, after one FAILED run (1845 s) on this row's two file names without their lines; the commit's mutant tier, 178 of 1071 from 9 files.

## D-116 met; B9 opens with D-39's workflow (A-106)

**Run 47219379186** (`033e5843`): **all five released platforms green**, linux/amd64, linux/arm64,
darwin/arm64, darwin/amd64 and windows/amd64, every gate on each. D-116, "We cannot ship or provide
releases where platform functionality is broken or cannot be verified", is met: from run 47004285612,
the first with Windows in CI, it took A-101 to A-105 and D-123 to D-125.

**B9.** The plan's first item is the full sweep judged against A-3's record, which D-39 puts on
GitHub. Its workflow was owed "before B9 needs it" (B0.14) and was not written; it is now.

**What.** `.github/workflows/mutant-sweep.yml`, eight Linux shards and a macOS job, and three
`tools/mutantmap` commands in `sweep.go`: `rejudge`, the mutants macOS judges again; `merge`, the one
record; `close`, that record against the one the release began from. A-106 says each rule.

**Seen failing first.** Each rule broken in turn, each failing its test: a re-judge that ignores
another killer (`TestTheRejudgeListIsWhatLinuxDidNotSettle`, "another killer"), a merge that lets two
shards judge one mutant and one that drops the macOS verdict (`TestTheMergeIsOneRecordOfTheCorpus`), a
red baseline read as a finished sweep (`TestOnlyAFinishedSweepIsRead`), and a close that forgets a
recorded mutant (`TestTheCloseHoldsTheWholeCorpusToTheRecord`). P10 read the package at 1.98 over 43
functions against 2.0; what it found missing was real: a record that parses to nothing would have let
`rejudge` settle every catch with no killer read. Both `rejudge` and `close` now refuse one, each guard
seen failing first in its test. On real data, `close` of A-3's record
against itself keeps 1,058, and `rejudge` names the seven kept equivalents.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `tools/mutantmap/sweep_test.go` | four tests, new | new claim | none | none |
| `tools/mutantmap/sweep.go` | `readSweep`, `rejudge`, `merge`, `render`, `closing` and their commands, new | instrument | none | none |
| `tools/mutantmap/main.go` | the three commands dispatched; the package comment | instrument | none | none |
| `.github/workflows/mutant-sweep.yml` | the full sweep on GitHub, new | instrument | none | none |
| `Makefile` | `mutant-verdicts`' comment names the workflow | instrument | none | none |

**The gates first run** FAILED (2,009 s) on a bare citation, `A-3` with no release, in `sweep.go`'s comment; it reads `0.19.6 A-3`.

**The gate on this:** `make verify` green, 2366 s, after one FAILED run (2009 s); the commit's mutant tier, 0 of 1071 from 9 files.

## B9's wall time; the journey's reference screen settled (A-107)

**B9's paired wall time (D-28).** `make bench-pair` on `e4b7c9b0` against `e57afeaf`, D-86's form
(`nice -n 19` alone, GOMAXPROCS=4), 2,077 s: **OK, 28 benchmarks paired twice, none significantly slower
by 2 % in both pairs.** B8 left the root's frames to B9 (1 to 3 % slower in both of B8's pairs). Here the
two pairs disagree: pair 1 has them faster (`Frame_133x44` -2.18 %, `Frame_133x70` -1.93 %, `Frame_200x60`
-1.73 %, `Frame_133x44_Miss` -4.17 %), pair 2 slower by about the same 9.6 % in every `Frame_` row
(`Frame_133x44` +9.63 %, `Frame_133x70` +9.60 %, `Frame_200x60` +9.69 %), while its `Setup_` rows did not
move and `Setup_133x44_Miss` is 22.93 % faster in it, as 25.28 % in pair 1. A slowdown the code made would
not come and go between two runs of one build; pair 2's new arm ran slow for a stretch. The figure B9
reports is taken again on a quiet machine before REVIEW.

**A-107.** Run 47242944149 (`e4b7c9b0`): four legs green; darwin/amd64 failed the journey's step 5 again.
Its last screen named the cause A-102 missed: the two notes a refused fetch leaves under the map, each a
row the picture gives up, landed after step 4's screen was read. Step 4 now waits for both.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `cmd/watchpost/journey_test.go:90-97` | step 4 waits for the radar's and the basemap's notes | setup, the reference screen | none: step 4 asks two more things | none |

**The first gate on A-107 FAILED** (1,339 s): this section's heading opened the log's B9, and
`app/internal/mapdata/maps_test.go:TestTheAsBuiltMapIsKeptInStep` holds the as-built page to the
newest batch the log names. B9 moves no package; `as-built-packages.md` draws through B9 and says so.

## The sweep's first dispatch: Linux whole, macOS red (A-108)

**Run 47242991377** (`e4b7c9b0`), dispatched after the push run registered the workflow (A-106's
trigger, as built): eight Linux shards, 984 to 2,047 s each, 1,071 mutants between them. `rejudge` left
17 for macOS: four kept equivalents that survive on Linux (m43, mBM1, mBM2, mSC3) and the fifth, m16, which
read SKIPPED, its race step's baseline not green on a loaded shard; m376, whose killer runs only where
`say` is; and eleven caught by a test other than the record's, the killers the batches moved or renamed
(m127, m251, m262, m639 and m729, A-88; mK3, D-100; m744, m745 and m747; mAU2 and mW5). The macOS
re-judge's baseline was red: the gate tests need GNU make, which the job did not install. `merge`
refused its log, and no record was made. A-108 installs it; the sweep is dispatched again on B9's
closing commit.

**The gate on this:** `make verify` green, 2262 s, after one FAILED run (1339 s); the commit's mutant tier, 7 of 1071 from 7 files.

## M4 on the new layout: 1 of 4, its doc findings fixed (A-109)

**The trace and the key.** A fresh blind reviewer traced the four tasks on a `git archive` of `e4b7c9b0`
without this release's folder, with the before's brief word for word (recovered from the record of the
midpoint's launch, its title's revision dropped as the midpoint's was); a fresh key builder did each
task on its own copy and left out each site, 78 `go test` runs one at a time. Filed whole:
`08-reports/m4-b9-trace/`, `08-reports/m4-key-b9/`; the grade, `08-reports/m4-b9.md`.

**1 of 4 pass (T2), from 0 of 4 at the before and the midpoint; on the sites and the routes 2 of 4 (T2,
T4).** T2's legend has a route now, the map package doc. T3 fell back on a route B3's move left in the
root: Walkthrough 8's golden step. T1's gaps are the steps a map Setting takes that a UI Setting does not.
Every task but T2 fails on IDs.

**Fixed (A-109).** The walkthroughs' routes and the stale comments the trace and the key found; the map
rows' bare D-IDs; the multi-voice release's rows given its release, which `tools/ids` reads from the
folder's objectives now; a prefix row and a pointer for 0.19.6's design sections. `0.16.0 D-110` and
`0.15.0 FR-4.5` are not: the record defines the first only in a range and the second as a bold list item,
and an index rule for either is a ruling.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `tools/ids/ids_test.go` | `TestAFoldersReleaseIsTheOneItsRecordStates`, new | new claim | none | none |
| `modes/tty/console/broadcaster_golden_test.go:72` | the premise's message: the stamp is undated | message only | none | none |
| `tools/ids/main.go` | `releases` reads the objectives; `statedRelease`; the preamble's design-section pointer | instrument | none | none |
| `docs/extending.md`, `docs/where-things-happen.md` | Walkthroughs 6 to 8, the golden flags, the prefix row | docs | none | none |
| `modes/tty/setup.go`, `setup_rows.go`, `mapview/map_memo.go`, `app/internal/deck/burst_words.go` | comments: `SettingArrow`, `Key`, `breakingLine`'s, the releases of the map rows' IDs | comments | none | none |
| `06_docs/ids.md` | regenerated: the multi-voice and map-ready geometry rows carry 0.14.0 and 0.17.0 | generated | none | none |

**The gate on this:** `make verify` green, 5811 s; the commit's mutant tier, 703 of 1071 from 23 files.

## Every release-qualified citation resolves (D-126)

**D-126, "A: index + guard (Recommended)".** `TestEveryReleaseQualifiedCitationResolves` reads every Go
comment's "<release> <ID>" and fails one with no row of that release in `06_docs/ids.md`. Seen failing
first: 38 citations, 17 distinct, beside D-126's own, once the multi-voice release had its rows (A-109).

**What `tools/ids` reads now,** each rule a test of its own, each seen failing with the rule broken:
- a bold list item that opens with an ID, alone or with its title, in a requirements, objectives,
  discover-report or plan document (`TestABoldItemDefinesWhereTheRecordDefines`; a build log's is a
  mention, and a ruling, a decision or a follow-up is never defined this way);
- a first cell with a note in words after the ID, in the same documents (`TestARequirementsNoteStillDefines`;
  0.19.0's "FR-6.5 *(first in BUILD)*");
- a range in 0.16.0's record, "D-109..D-114", as a mention of each ruling in it, the narrowest first, at
  most 64 (`TestARangeNamesEachRulingItHolds`);
- a folder's release from its objectives' feature line, "**Target:** `0.13.0`"
  (`TestAFoldersReleaseIsTheOneItsRecordStates`).

The index gains 133 rows: 67 of 0.16.0's requirements, 46 of 0.15.0's discover report, 8 of 0.15.0's
plan, 11 range mentions, and 0.19.0's FR-6.5. Every one read: each a requirement, a finding or a
question defined where it stands, or a ruling named in a range. The severe-alerts window's rows, about
200, carry their release, 0.13.0, from its objectives' feature line.

**Re-cited,** where the record holds the ID under another name or not at all: `0.16.0 FR-2.1a` is
0.15.0's (the rule 0.16.0's survey applies); `0.13.0 A-08` is `R4-A-08`, its round's name; `0.15.0
FR-7.1` is FR-7's first item; `0.18.0 FR-14`, never defined, is the credit rule's UAT finding, `U1-26`;
`0.18.0 PF-5` and `0.19.6 RR-12` name their report; `0.19.1 D-354` is 0.19.0's table's, ruled for 0.19.1;
`idset`'s example of a lettered ID is `0.14.0 F-21b`. `0.16.0 D-116`, `D-144` and `D-160` are in no
document: each comment keeps its rule and its release and drops the ID, as A-47 did for S-F3 and S-F4.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `tools/ids/ids_test.go` | `TestEveryReleaseQualifiedCitationResolves`, `TestABoldItemDefinesWhereTheRecordDefines`, `TestARequirementsNoteStillDefines`, `TestARangeNamesEachRulingItHolds`, new; `TestAFoldersReleaseIsTheOneItsRecordStates` a feature line's case | new claims | none | none |
| `tools/ids/main.go` | `definingItem`, `definingDoc`, `tabledFamily`, `notedCell`, `defines`, `rangeRows`, `statedRelease`'s feature line | instrument | none | none |
| `app/internal/mapdata/whole_test.go:86`, `maptiles_test.go`, `platform/httpx/stats_test.go` | comments re-cited | comments | none | none |
| the product's comments | the re-cites above, in `app/internal/deck`, `modes/tty/console`, `modes/tty/mapview`, `app/internal/mapdata`, `platform/config`, `platform/httpx`, `tools/gcprobe`, `tools/ids/idset` | comments | none | none |


**The gate's first run** FAILED (1,819 s): D-126's row named `tools/ids/main.go` without a symbol; it names `rowsOf`.

**Its second run** FAILED (1,580 s) in `lint`: staticcheck's QF1001 read two negated conditions, in `rowsOf` and in the guard; `rowsOf`'s is the helper `defines`, the guard's a named `resolved`.

**Its third run** FAILED (1,514 s) in `lint-authoring`: eleven citations in `tools/ids`' new comments had no release (AP-CITE-01). Each names its release now, or says the form without an ID.

**The gate on this:** `make verify` green, 5526 s, after three FAILED runs; the commit's mutant tier, 808 of 1071 from 25 files.

## B9's quiet wall time FAILED; the arms spread across the run (D-127, A-110)

**The run.** `make bench-pair` on `c3fa41b3` against `e57afeaf`, D-86's form (`nice -n 19` alone,
GOMAXPROCS=4), on a machine running nothing else (CI and the sweep were on GitHub), 2,047 s: **FAILED,
three benchmarks slower in both pairs**: `Key` +11.93 % (p = 0.000) and +3.52 % (p = 0.029),
`NewTextFormatter` +5.13 % and +4.99 %, `TimeToToneStart` +9.10 % and +10.94 % (all p = 0.000). The
other 25 passed.

**The code does not explain it.** `Key` (`platform/snapshot`) and `NewTextFormatter` (`platform/render`)
are built from test closures with no file changed since `e4b7c9b0`, whose run was OK against the same
base (B9's first figure, above). `TimeToToneStart`'s closure differs by comments and test messages.
In every row the two new arms are slower than both base arms, and the run put them back to back:
base1, new1, new2, base2, each arm whole, about 8.5 minutes each, so the tree's two arms filled the
middle 17 minutes.

**D-86's check.** The two test binaries of each package, built once, run alternately in ABBA order at
`nice` alone, `-count 2` each, n = 24 an arm: `Key` **3.18 % faster** on the tree (p = 0.000),
`NewTextFormatter` **1.34 % faster** (p = 0.000), `TimeToToneStart` unchanged (17.64 against 17.67 µs,
p = 0.33), allocations the same, the tone's at 185.

**D-127, "B: per-package order, re-run (Recommended)".** `tools/benchpair` spreads each arm across
the run, D-86's order kept in every round; a gate, then one `make bench-pair` on a quiet machine, which
is B9's figure. **A-110:** rounds, not packages. A moved benchmark is in another package in each tree,
and `./modes/tty/...` holds most of the run, so `schedule` runs five rounds of base1, new1, new2, base2
at `-count 2`: each arm keeps its 10 samples, each run about two minutes. `TestTheArmsRunInTurnAndAlone`
holds the order, seen failing with each arm's rounds back to back.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `tools/benchpair/main_test.go:TestTheArmsRunInTurnAndAlone` | five rounds of base1 new1 new2 base2; each arm 10 samples | assertion added | none | none: `tools/benchpair` has no mutant |
| `tools/benchpair/main.go` | `schedule`, `armRun`, `perRound`, `appendFile`; `runPairs` runs the schedule | instrument | none | none |
| `Makefile` `bench-pair` note | the rounds | comment | none | none |

**The gate on this:** `make verify` green, 1539 s; the commit's mutant tier, 0 of 1071 from 6 files.

## B9's figures: the wall time, startup and size, the compiler, the graph, the sweep (A-111, A-112)

**The paired wall time (D-28, D-127).** `make bench-pair` on `903717b1` against `e57afeaf`, in
D-127's rounds, `nice -n 19` alone, GOMAXPROCS=4, 2,144 s: **OK, 28 benchmarks paired twice, none
significantly slower by 2 % in both pairs, and none slower in either.** The push of `903717b1` ran the
pre-push hook's tests for a few seconds in the first round. The root's frames are faster in both pairs
(`Frame_133x44` -0.98 % and ~, `Frame_200x60` -0.95 % and ~, `Frame_133x44_Miss` -1.18 % and -1.65 %),
so B8's 1 to 3 % is not there; `Setup_133x44_Miss` -23.22 % and -23.24 %, `Frame_133x44_MapPropagation`
-5.80 % and -6.01 %, `PropRenderMap` -2.51 % and -2.63 %, `ConsoleFrame` -1.95 % and -2.67 %,
`ConsoleFrame_Miss` -1.86 % and -2.20 %; `Key`, `NewTextFormatter` and `TimeToToneStart` unchanged in
both. The geomean of the 28 is 1.74 % and 1.85 % faster.

**Startup and binary size (PB P-10, P-11),** `903717b1` and `e57afeaf` built by `make build` in
worktrees and run alternately, six runs each, the first a warm-up
(`06_docs/perf/startup-903717b1.txt`): **32,902,962 bytes against 32,732,082, +0.52 %** (P-11: at most
+1 %). The inits take 11.36 to 13.34 ms in all, median 11.54, against 11.41 to 12.45, median 11.60.
The split trees' inits are 0.051 ms in six packages, `modes/tty/mapview`'s 0.037 the largest (P-10: at
most 0.1 each), against `modes/tty`'s and `app`'s 0.048; 84,296 bytes at both.

**The compiler (PB-2, PB-3).** `gcprobe compare` against the darwin/arm64 baselines, with
`renames.tsv`, `moves.tsv` and `excused-B4.tsv`: OK, 4,070 escapes in 2,027 keys, none new; 8,207
inlined calls in 4,977 keys, none lost; 363 keys excused. **The models** (`TestTheModelsAreNoLarger`):
`Router` 7,032 bytes (7,136 at DISCOVER), `Dashboard` 6,480 (6,584), `Broadcaster` 472 (472), the
map's 3,440 (3,440). **The pins (M1)** hold at their baselines in `make alloc-budget`, green in every
gate.

**The graph (M3), `make graph`:** OK, 11 figures, none above its baseline. Against D-27's targets:
`Dashboard`'s methods 374 (at most 374) in 37 files (38); the map's reach 17 (23), by type 0 (40);
Settings' reach 82 (83); the console's 0 (0). **Hub fan-in is 41 against at most 40** (D-41; 70 at
`e57afeaf`): the one target missed, as at B8, for REVIEW.

**Gate time (M2).** B9's commit gates ran 1,539 to 5,811 s (`06_docs/verify-runs.md`). The closing
sweep ran on GitHub, run 47384415212: 5,680 s, eight Linux shards of 889 to 2,638 s, then the macOS
re-judge and merge, 3,035 s; A-3's sweep took 3,976 s on this machine.

**Hosted full CI (M7; D-38).** Run 47384044571 on `c3fa41b3`: all five platforms green, the Linux
amd64 leg's `make mutant-check MUTANT_SCOPE=full` over all 1,071 mutants (64 minutes). D-38's full
gate on GitHub.

**The closing sweep, run 47384415212 on `c3fa41b3`:** 1,071 mutants, 1,065 CAUGHT, 5 SURVIVED, 1 NO
EVIDENCE. The five SURVIVED are the kept equivalents m16, m43, mBM1, mBM2 and mSC3. `mutantmap close`
against A-3's record reads 14 changes:
- **Eleven killers moved**, each to the test its batch moved or renamed: m127, m251, m262, m639 and m729
  (A-88); mK3 (D-100); m744, m745 and m747; mAU2 and mW5, the eleven the first dispatch's re-judge listed.
- **mAA3 and mAA4, SURVIVED to CAUGHT** (D-85, D-94).
- **m809, CAUGHT to NO EVIDENCE (A-111):** SURVIVED on Linux, SKIPPED on macOS.
  `tools/ids/main.go:defines` lets a code after an ID define anywhere, a note in words only where the
  document defines, and D-126 made a requirements document read the priority as a note too, so the
  killer's one case, a requirements file, held with m809 applied. Its case of a build log's priority
  catches it again. The sweep is dispatched again on the commit that carries it.

**The slowest package (A-112).** `modes/tty/mapview` is the slowest under `-race` on every hosted leg,
287 to 512 s on four and 889 to 1,071 s on macos-15-intel, over the three green runs. `-timeout 30m`
was 1.7 times the slowest; the race recipe reads 55m. README's inner loop and the Makefile's note
name the package and the figures.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `tools/ids/ids_test.go:TestAPriorityStillDefinesAndAReferenceIsNoSubject` | a build log's `FR-3.8 (P1)` defines one row | assertion added | none | m809 CAUGHT by it |
| `cmd/watchpost/console_windows_test.go:headless` | the comment names the timeout, not 30 minutes | comment | none | none |

**The gate on this:** `make verify` green, 1672 s; the commit's mutant tier, 15 of 1071 from 8 files.

## B9's closing sweep: m809 caught again, the record promoted

**The sweep, run 47414716946 on `2b418111`:** 4,423 s, eight Linux shards of 937 to 2,008 s, then the
macOS re-judge and merge, 2,408 s. **1,071 mutants, 1,066 CAUGHT, 5 SURVIVED, 0 NO EVIDENCE.** The five
SURVIVED are the kept equivalents m16, m43, mBM1, mBM2 and mSC3. macOS re-judged 18: those five, m376
(SURVIVED on Linux, CAUGHT on macOS by `TestSayIsTrackedWhileItRuns`, as in both earlier dispatches),
m809, and the eleven whose killers moved. **m809 is CAUGHT by
`TestAPriorityStillDefinesAndAReferenceIsNoSubject`**, A-111's case.

**`mutantmap close` against A-3's record** (`7c5e5772`) reads 14 changes, each explained:
- **Eleven killers moved**, the same eleven as at `c3fa41b3`, each to the same test.
- **mAA3 and mAA4, SURVIVED to CAUGHT** (D-85, D-94).
- **m809's killer moved**, from `TestTheIndexIsCurrent` to `TestAPriorityStillDefinesAndAReferenceIsNoSubject`
  (A-111).

No verdict is lost: none went from CAUGHT to SURVIVED or NO EVIDENCE. `close` exits 1 on any change,
by design, so a moved killer is read by a person and not passed. `make promote-verdicts` makes this
sweep's record the tracked `06_docs/mutants/verdicts/since-v0.19.5.log`, so the commit tier's killers
are the tests that catch today. The earlier entry's "ten killers moved" named eleven, and reads eleven.

**Hosted CI, run 47414716955 on `2b418111`:** all five platforms green, the full tier over 1,071
mutants on the Linux amd64 leg.

**The gate's first run** FAILED (1,960 s) in `TestPromoteRefusesASweepThatDidNotFinish`: it promotes
the last real record under the commit that last recorded it, `7c5e5772`, which holds 1,058 mutants, and
the promoted record judged 1,071. `promote-verdicts` refused it as it should; the test had allowed for a
new record not yet committed, not a promoted one. A record that differs from HEAD keeps the commit it
judged (A-113), the case seen failing without the change. The plan's B9 item cited "D-128, D-129" for
CI's full tier, numbers no ruling here has; it cites D-38 (A-114).

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `cmd/watchpost/release_paths_test.go:TestPromoteRefusesASweepThatDidNotFinish` | an uncommitted record is promoted under the commit it judged | setup | none | none |

**The gate on this:** `make verify` green, 2368 s; the commit's mutant tier, 7 of 1071 from 7 files.

## B9 closed; BUILD's exit red team, ruled and fixed (D-128 to D-145, A-115 to A-120)

**B9 closed, 2026-12-04,** on `f50d4938`: hosted CI run 47439556856 green on all five platforms, its
Linux amd64 leg the full tier over 1,071 mutants (D-38's full gate on GitHub); `make ci-state` OK.
`make p10` at the close: 0 live, 0 unmatched, 0 unratified (M6). M5's file length (P2-11) was not
measured until the red team: six files over 1,000 lines grew, ruled D-130.

**The red team.** Five blind reviewers on `e57afeaf..f50d4938`, each sent `06_docs/red-team-brief.md`'s
template, the four axes and RR: 2 Critical, 28 Important, 45 Minor
(`08-reports/red-team-build.md`, each report whole in `08-reports/reviewer-notes/build-*.md`). No
behaviour defect. Seventeen forks were put to the HUM LEAD one at a time, D-128 to D-144, and D-145 on
D-129's change; every other finding is fixed, filed or declined with its reason, A-115 to A-120.

**M3 restated (D-128, D-129, D-136),** `make graph` on the fixed tool: the hub's fan-in 40 against
D-41's 40, counted by file (D-27's blind spot: the deck still depends on the hub through
`Deck.Dress`); `Dashboard` 374 methods in 37 files; the map's reach **32 against 23, MISSED**, `Env`
and the hooks counted as A-42 says, the target's projection having left the hooks out; Settings' 82
(83); the console's 0 (0); the map's reach by type 35 (40), through the root's seam file. **M4: B9's
1 of 4 is the first attempt, MISSED (D-131).** M1's "no rise" is darwin/arm64's, the other legs held at
the ×1.05 budgets (D-140); gcprobe's "none lost" is beyond D-82's 41 excused calls (RR F5).

**What the fixes are.**
- **The release path (D-134, PH P-1):** `tools/toolchain` is the one toolchain step of all three
  workflows, `release.yml` included; `make toolchain` prints the export; gcprobe's refusal names it.
- **The exit gate (A-115):** `cistate` holds every leg of `ci.yml`'s matrix and the full tier's step.
- **The gate order (D-137):** the lints run before `vuln` and `race`, in `make verify` and in CI.
- **The graph tool (D-128, D-136):** `Env` joins the map's row; the by-type figure reads the seam.
- **The deck (D-129, A-116, D-145):** `keptRadio` returns the prefs; `withKeptRadio` gives them to the
  model and checks its player.
- **The frame's map guards (A-118):** the recorder runs all 16 methods the frame calls, listed once in
  `modes/tty/mapview/testdata/frame-drawing.txt`, and the whole frame is compared with the timing hook
  on and off.
- **The trace's timers (D-139, A-117):** 230 held ticks carry their duration. Recorded at HEAD and at
  `8fee8f28` with D-67's six walks, the goldens are byte-identical; a planted 601 ms fails.
- **Verifiers that fail closed (A-119):** benchpair, `mutant-verdicts`, `mutant-scoped`, the UAT
  test's skip (F-138 closed), `CycleIn`.
- **The record:** the required reading's layout (D-144); the CHANGELOG (D-132); the newcomer docs'
  rows and vocabulary, held by a new test; the as-built page, the drawings, 0.16.0's reading, the
  citations and counts the red team found; F-243 to F-249 filed, F-240 given 0.19.7, F-108
  re-pointed; M4's key's run log and outputs filed beside it.

The stash `stash@{0}`, "WIP on (no branch): 61d93b7e … before B5", is the agent's work in progress
on the flat layout from 2026-11-27, superseded by B5's moves and kept (PH P-9).

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `cmd/watchpost/gates_test.go:TestEveryWorkflowRunsTheGatesOnTheOneToolchain` | every workflow runs `go run ./tools/toolchain` before a gate; seen failing on the old `release.yml` | new claim | none | none |
| `cmd/watchpost/docs_test.go:TestEveryPackageOfTheTwoTreesHasARow` | every package of the two trees has a row in `docs/architecture.md`; seen failing on three | new claim | none | none |
| `cmd/watchpost/surfaces_test.go:roots` | the comment says the lists' sizes, not the batches | comment | none | none |
| `cmd/watchpost/testdata/union-decls.txt` | re-captured: `keptRadio`, `withKeptRadio`, `Dress`, `CycleIn` | golden | none | none |
| `tools/internal/hostedci/hostedci_test.go:TestARunHoldsEveryLegAndTheFullTier` | a lost leg, a skipped or lost full tier refused; the workflow read | new claim | none | none |
| `tools/internal/hostedci/hostedci_test.go:TestARunIsGreenWhenEveryLegIs` | its `Job` literals keyed, the struct having gained `Steps` | setup | none | none |
| `tools/graph/main_test.go:planted` | a seam file planted; the map's reach 4 with `Env`, by type 1, fan-in 5; seen failing on the old rows | assertion | none | none |
| `tools/benchpair/main_test.go:TestARowIsRead` | a delta or P it cannot read is refused | assertion added | none | none |
| `app/internal/deck/radio_kept_test.go:TestTheKeptRadioReachesTheDeckAndThePanelAtLaunch` | through `withKeptRadio`, the same values; with no player the model as it was | assertion, setup | none | none |
| `app/internal/deck/deck_surface_test.go:deckExports`, `app/sharedlock_test.go:loadLockTree`, `app/surface_test.go:TestTheMapDatasUnexportedTypesExportOnlyWhatIsListed`, `app/internal/deck/platform_sim_test.go` | comments in current state; `./app/...` | comment | none | none |
| `modes/tty/mapview/map_window_test.go:TestTheMapIsDrawnInUpdate` | the recorder over all 16 methods the frame calls, from the list; seen failing on a planted call in `Notices` | assertion | none: widened | none |
| `modes/tty/mapview/testdata/frame-drawing.txt` | the frame's 16 map methods, one list for both tests | testdata | none | none |
| `modes/tty/observer_map_window_test.go:mapDrawing` | the list read from the file | setup | none | none |
| `modes/tty/timing_test.go:TestTheMapsInstrumentChangesNothingInTheFrame` | the whole frame with the timing hook on and off; seen failing on a planted change to `Lines` | new claim | none | none |
| `modes/tty/router_trace_test.go:traceReplyName`, `modes/tty/testdata/router-trace.golden` | a held tick's duration in the trace; the golden re-recorded, byte-identical at `8fee8f28` | assertion, golden | none: widened | none |
| `modes/tty/console_uat_test.go:TestTheConsolesControlsStandAsideForAnOpenWindow` | `t.Fatal` where it skipped | assertion | none: widened | none |
| `modes/tty/internal/controls/cycle_test.go:TestCycleInStepsAndWraps` | the wrap both ways, an unknown value, an empty list | new claim | none | none |

**The gate's first run** FAILED (1,769 s) on four rules the fixes missed: the toolchain step as a
shell script, which the shell ledger refuses without a ruling (`TestEveryShellScriptHasALedgerRow`),
so it is the Go command `tools/toolchain`, held by its own tests and by the workflow guard, which
fails on the old `release.yml`; `frame-drawing.txt` and the re-recorded trace on no batch's golden
list, now `06_docs/testinv/goldens-B9.txt`; the controls' new test without its tree's `TestMain`; and
the atlas not re-rendered.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `tools/toolchain/main_test.go` | the platform's module named; the execute bits set | new claim | none | none |
| `modes/tty/internal/controls/main_test.go:TestMain` | `ttytest.Main`, as every package under `modes/tty` | setup | none | none |

`tools/toolchain`, a new package, read P10-05 density 0.75 over 4 functions against the default 2.0; its
row was put to the HUM LEAD and ratified at 0.75 (D-146), and `make p10` reads 0 live, 0 unmatched, 0
unratified. `toolchain` joins the gate test's `unlisted` table: it fetches and asserts nothing.

**The gate's second run** FAILED in 36 s, the identity lint first under D-137's order: `tools/toolchain/main_test.go` spelled the toolchain module whole, which reads as an address; the test builds it in parts.

**The gate on this:** `make verify` green, 4885 s; the commit's mutant tier, 622 of 1071 from 146 files.

## BUILD's remediation batch (D-147): the work the report had put in REVIEW

**D-147, 2026-12-05.** The BUILD report as presented put code work in REVIEW: D-130's shrinks, D-142's
renames, A-120's items and the baselines. The HUM LEAD: "REVIEW phase in A2DH is not an active build
phase, and code changes are reserved for when reviewers FIND something that needs to be addressed."
BUILD stays open; this batch does that work, a red team reads the batch alone, and the report is
presented again. REVIEW keeps verification only.

**The first commit: CQ-9, CQ-5 and the baselines (A-121).**
- **CQ-9:** `mapview`'s eleven exports with no reader outside it are unexported. `make graph` gains a
  figure, the map's exports no file outside reads, counted with full type information so a method call
  counts, held at 0; `tools/graph` re-ratified at 0.56 over 39 (D-148).
- **CQ-5:** a parity test holds the test host's Want applier to the Dashboard's.
- **The baselines (CQ-4, PH P-6):** `make graph` holds `06_docs/graph/figures-0.19.6.tsv`; the model
  sizes are re-recorded, the same on all five platforms.
- **Declined, with evidence (A-121):** CQ-10's pass-throughs, each one at `e57afeaf`; RR F8's mutex, whose
  fix either breaks `frame`'s floor or loses `Mutex.Unlock`'s inlining in four places.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `modes/tty/observer_map_parity_test.go:TestTheTwoWantAppliersReadTheSameAsksInTheSameOrder` | both appliers read every Want field, the host's listed exceptions apart, the shared asks in one order; seen failing on a planted drop and a planted swap | new claim | none | none |
| `tools/graph/main_test.go:planted`, `TestTheFiguresOnAPlantedTree` | a planted `Step` with one value read from `app`: the new figure reads 1, `StepUnread` alone | new claim | none | none |
| `tools/graph/main_test.go:TestTheRepositoryKeepsItsFigures` | the baseline is `figures-0.19.6.tsv` | assertion | none: narrowed, the gains held | none |
| `modes/tty/model_size_test.go:modelSizes` | 7,032, 6,480, 472, 3,440 bytes, the sizes at BUILD's close; the skip's text | assertion | none: narrowed | none |
| `modes/tty/mapview/map_keys_test.go:TestTheMapKeysAreActionsHelpShows`, `map_feedflight_test.go`, `map_menu_guard_test.go`, `map_uat1c_test.go` | the unexported names | qualifier | none | none |
| `cmd/watchpost/testdata/union-decls.txt` | re-captured: the eleven names | golden | none | none |

**The gate's first run** FAILED in 47 s on the identity lint: a `go build` in `tools/graph` had left the
tool's binary in its directory, staged with the rest; the binary is removed, and the tool is built
with `go run` or `go test` alone.

**The gate's second run** FAILED (2,566 s) on `mutant-anchors`: m131 and m385 named `StepAckAsk` and
`StepFoundRecentre` in their anchors, unexported by CQ-9; both re-pointed, the mutation unchanged.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `06_docs/mutants/m131_closing_the_acknowledgement_records_nothing.py`, `06_docs/mutants/m385_focus_stays_in_the_finder.py` | the anchors name `stepAckAsk` and `stepFoundRecentre` | anchor | none | the same mutation, re-judged by the commit's tier |

**The gate on this:** `make verify` green, 4,862 s; the commit's mutant tier, 618 of 1071 from 34 files.

## The P10 linter leg seen again (D-150, D-151)

`make p10` after the commit above failed with 39 live findings, and on `30ab9416`, which had read
0/0/0, with 40. The golangci-lint and staticcheck builds on the path had analysed nothing under
go1.27.4 while `a2dh p10 check` reported both RAN; the pinned v2.15.0 replaced them on 2026-12-05, and
every 0/0/0 of this release was blind on that leg (D-150). `make lint`, pinned through `go run`, was
never blind. Uncapped, the leg finds 149 findings in the files the release changed; `a2dh` reads a
random subset, since its config keeps golangci-lint's caps (F-251).

D-150 ruled the new fixed and the inherited ledgered. Ten new findings are fixed in code (A-122): gcprobe's
`compare`, `typeOf` and `readExcused` split and an unused parameter dropped, `pins`' `readBaseline` split,
`wires`' TG-6 scenario moved to the edge cases, and four map handlers no longer return a command that is
always nil. `Model.Answer`, first counted new, is the moved `Dashboard.routeMap` at its `e57afeaf`
complexity, and `ttytest`'s `unsafe` and `panic` are D-62's setter; both went to the ledger with the
inherited. The HUM LEAD ratified 84 rows (D-151), dry-run first in a scratch worktree: 21 functions held
at their `e57afeaf` figures (F-250), 5 inherited `reflect` and `panic` uses, 3 test-support rows, and 55
per-file rows for read-only tables. `tools/p10floor` now refuses a report whose linter leg did not run
or read nothing.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `tools/p10floor/main_test.go:TestARowUnderItsFloorFails` | three cases, a blind, a skipped and a missing linter leg; every other case's report carries a leg that read 125 | assertion | none: widened | none |
| `tools/wires/selftest.go:edgeScenarios` | TG-6's exported-sentinel scenario, moved from `enumScenarios` unchanged | test data | none | none |
| `06_docs/mutants/m130_any_key_closes_the_acknowledgement.py`, `m131_closing_the_acknowledgement_records_nothing.py`, `m134_the_acknowledgement_cannot_be_scrolled.py`, `m205_a_bad_frequency_closes_silently.py` | the anchors read `return mm, Want{`, the handlers' new results | anchor | none | the same mutations, re-judged by the commit's tier |
| `cmd/watchpost/testdata/union-decls.txt` | re-captured: the four handlers, `Model.Press` and `Model.overlaysMenuKey`, their callers | golden | none | none |

**The gate on this:** `make verify` green, 4781 s; the commit's mutant tier, 621 of 1071 from 20 files.

## `app/internal/run` becomes `app/internal/runshare` (D-142, D-149)

The package's name read as a verb at its callers (`run.SavePreference`, CQ-11). A move commit: `git mv`
of its three files, the package clause and its importers' path and qualifier, and nothing else in any
body. gcprobe's move row now maps `app` to `app/internal/runshare`, and the two excused inlining rows
for `LockedCopy` are keyed to the new path. The two P10 ledger rows, `EveryTick`'s loop and the
package's density, move with it, reasons and floors unchanged, as the HUM LEAD ratified (D-149). The
current-state maps (`docs/architecture.md`, `docs/where-things-happen.md`, this release's
`architecture.md` and `as-built-packages.md`, the atlas) name `runshare`; the plan, the designs and
the ruled record keep the name they were written under. `LockedCopy`'s comment had named the deck's lock;
it now says each caller passes its own.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `app/internal/apptest/helpers.go`, `app/internal/deck/cutover_latency_test.go`, `app/internal/deck/schedule_test.go`, `app/internal/mapdata/maps_basemap_test.go`, `maps_clear_test.go`, `maps_webcache_test.go`, `app/live_diag_test.go`, `app/live_relay_test.go`, `app/wiring_test.go` | the import path and the `run.` qualifier now read `runshare` | rename | none | none |
| `cmd/watchpost/testdata/union-decls.txt` | re-captured: the 33 declarations whose bodies call into the package, their qualifier | golden | none | none |

**The gate on this:** `make verify` green, 2864 s; the commit's mutant tier, 166 of 1071 from 41 files.

## `Deck.Dress` becomes `Deck.WireRadio`, `SettingsWant.Led` becomes `SavesFirst` (D-142)

Two names the red team read as misleading (CQ-12): `Dress` builds the radio player and wires it into
the model, and `Led`, the commands a save goes ahead of, read as "LED". A move commit: the
declarations, their callers and the comments that name them, nothing else in any body. gcprobe's
rename row for `attachRadio` now names `Deck.WireRadio`; m450's anchor quotes the comment that names
it. The current maps, F-248 and the required reading say the new names; the record keeps the old.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `app/internal/deck/deck_surface_test.go:19`, `:29` | the surface list and its comment name `Deck.WireRadio` | rename | none | none |
| `app/internal/deck/attachdeck_test.go:8`, `app/internal/deck/hooks_test.go:35` | comments name `WireRadio` | comment | none | none |
| `modes/tty/mapview/map_host_test.go:551` | the host's batch reads `SavesFirst` | rename | none | none |
| `06_docs/mutants/m450_a_run_with_no_deck_panics.py` | the anchor's comment names `WireRadio` | anchor | none | the same mutation, re-judged by the commit's tier |
| `cmd/watchpost/testdata/union-decls.txt` | re-captured: the renamed method, the field's struct and their users | golden | none | none |

**The gate on this:** `make verify` green, 5107 s; the commit's mutant tier, 618 of 1071 from 19 files.

## D-130's shrinks and its check (D-152, A-123)

P2-11 says no file over 1,000 lines grows; four production files had, and D-130 brings each back to at
most its `e57afeaf` size before SHIP, held from then by a check. Each sheds a whole section into a file
of its own, chosen so that no function or table a P10 row is keyed to moves (A-123):

| File | `e57afeaf` | Before | After | The section, and where it went |
|---|---|---|---|---|
| `modes/tty/console/broadcaster.go` | 1,646 | 1,762 | 1,348 | the card lane, its box, titles, tone and ground: `broadcaster_card.go` |
| `app/internal/deck/radio.go` | 1,346 | 1,371 | 1,257 | the radio diagnostic, its writer, name, path and rotation: `radio_debuglog.go` |
| `modes/tty/mapview/map_pane.go` | 1,694 | 1,709 | 1,488 | the feed, asked for by lane, merged and drawn: `map_feed.go` |
| `modes/tty/setup.go` | 1,021 | 1,024 | 970 | the cast's save, into the existing `setup_cast.go` |
| `tools/gcprobe/main.go` | none | 1,294 | 936 | reading counts across renames and moves: `moves.go` |
| `cmd/watchpost/gates_test.go` | 853 | 1,029 | 759 | the run-selector check: `runselector_test.go` |

The last two D-130 did not name: both newly passed 1,000 lines in 0.19.6, which the check refuses, so
they are split the same way. Every move is whole declarations, bodies and comments unchanged; the
imports follow. The two package maps (`modes/tty/console/doc.go`, `modes/tty/mapview/doc.go`) gain a
row for each new file, and `docs/where-things-happen.md`'s diagnostic row cites `radio_debuglog.go`.
Thirteen mutants follow their code: eleven on the card lane to `broadcaster_card.go`, m557 and m567 to
`runselector_test.go`, the mutations unchanged.

**The floors (D-152).** P10 counts a function in a file it cannot pair with `origin/main` as changed,
so the moved functions joined the measured sets with no check: the deck read 0.65 over 83 against its
0.66, the map 0.42 over 476 against its 0.43. The HUM LEAD re-ratified both at those figures ("A:
re-ratify both (Recommended)"); the other four packages kept or raised theirs.

**The check.** `cmd/watchpost/file_length_test.go:TestNoGoFileGrowsPastItsLength` reads every Go file
the index holds: one `cmd/watchpost/testdata/long-files.tsv` lists at most its row, any other at most
1,000 lines; a row whose file is gone or back under the line is stale. The rows are the twelve files
over 1,000 at this commit. Seen failing on the tree with `radio.go`'s row lowered by one and an
unlisted `setup.go` padded past the line, both caught, and on its three planted cases.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `cmd/watchpost/file_length_test.go:TestNoGoFileGrowsPastItsLength` | every tracked Go file at most its row, or 1,000 lines; seen failing on the tree and on three plants | new claim | none | none |
| `cmd/watchpost/testdata/long-files.tsv` | the twelve files over 1,000 lines at this commit, with their lengths | golden | none | none |
| `cmd/watchpost/runselector_test.go` | `runSelector` to `TestTheRunSelectorGuardCatchesAnEmptySelection`, moved from `gates_test.go` whole | moved | none | none |
| `06_docs/mutants/m780_the_card_rule_loses_its_badge.py`, `mAD1_a_fabricated_card_loses_its_mark.py`, `mAD2_the_mark_follows_the_headline.py`, `mAL5_the_box_title_is_not_a_modal_title.py`, `mAV2_every_window_wears_its_cards_ground.py`, `mR3_an_alert_card_is_painted_by_its_lead_not_its_worst.py`, `mR4_an_alert_card_stops_matching_the_events_window.py`, `mR5_the_operators_own_cards_look_like_the_stations.py`, `mR6_an_empty_slot_is_painted_as_a_card.py`, `mS1_the_takeover_loses_its_border_title.py`, `mT4_the_card_loses_its_kind.py` | the path reads `modes/tty/console/broadcaster_card.go` | anchor | none | the same mutations, re-judged by the commit's tier |
| `06_docs/mutants/m557_a_tagged_test_counts_without_its_tag.py`, `m567_the_race_flag_builds_nothing.py` | the path reads `cmd/watchpost/runselector_test.go` | anchor | none | the same mutations, re-judged by the commit's tier |

**The gate on this:** `make verify` green, 5232 s; the commit's mutant tier, 695 of 1071 from 35 files. Two runs before it failed at the cache-clean step (`06_docs/verify-runs.md`, 22:09 and 00:08), each because another go process shared the build cache; this run used a cache of its own.

## The remediation's red team, ruled and fixed (D-153 to D-160, A-124)

**The red team.** Five blind reviewers read `git diff --cached 30ab9416`, the batch to the staged D-130
change, while that change's gate ran, each sent `06_docs/red-team-brief.md`'s template on one axis:
0 Critical, 9 Important, 49 Minor (`08-reports/red-team-remediation.md`, each report whole in
`08-reports/reviewer-notes/remediation-*.md`). No behaviour defect: every split a pure move, every
rename a token rename. Eight forks went to the HUM LEAD one at a time, D-153 to D-160; the rest are the
agent's fixes, A-124.

**What changed.**
- **The pass-throughs (D-153, D-160):** `clipToWidth` and the deck's `debugLog` are gone, their callers
  calling what they called; `Mark`, `Label`, `CacheDir` and RR F8's mutex stay, each with its reason.
  gcprobe's seven keys for the two wrappers are excused at 0 under a new class, `unwrapped`: the
  compiler never inlined `radioDebugLog` (cost 128) or `render.TruncateCells`, so each caller makes the
  same call it made through the inlined wrapper.
- **`tools/graph` under P10 (D-154, D-159):** declared a root in `.a2dh.yml`; `interfaceMethods` is a
  function, `index.file` and `check` split, the two worklist loops bounded by their pushes, the six older
  tables ratified by file. It reads M3 against `e57afeaf` again, held by nothing (`make graph-m3`), and
  a baseline names the commit it was recorded on.
- **`make p10` (D-158, A-124):** `tools/p10floor` holds every golangci-lint leg, one per Go root, to
  reading something, the repository's staticcheck leg to its three, a function ratified at its size to
  that size, and the linters to the versions the ledger was ratified against; it runs them again
  uncapped and refuses any finding in the diff no row covers.
- **The parity test (D-155):** a read counts only through the applier's own Want; a stale ignore row
  fails; it says it reads names, not effects.
- **`AfterSave` (D-156)**, and the map's floor's account corrected (D-157).
- **The length check (A-124):** each listed file at exactly its row, `third_party` left out, no row
  minimum; the sweep leaves it out with the union (RR F1).

**`make p10`, recorded.** On `9b110ac5`: 0 live, 0 unmatched, 0 unratified; golangci-lint read 115 raw
findings across nine linters, staticcheck 3, go vet 0, the P10 analyzers 48, and `tools/graph` was
SKIPPED as a nested module. With this commit, the same, and `tools/graph`'s own legs: golangci-lint 6,
staticcheck 0, the analyzers 0; the uncapped leg judged 67 findings in the diff, each covered; 24 density
rows at or over their floors; 21 sized functions at or under their sizes. A blind golangci-lint leg,
planted by stripping its findings from the report, fails `scripts/quality/p10-unmatched.sh` with 270
rows matching nothing, so the leg's floor that mattered was staticcheck's.

**The counts, each with its scope (DQ F8).** Uncapped today, with the harness's linters: 262 findings
in the tree, 193 of them package-level tables; 145 in the files the release changed; 67 in the
declarations its diff touches, which is what P10 judges. D-150's 39 and 40 were the capped leg's live
findings on two trees, a subset by construction; its 149 and 187 were uncapped counts on the tree before
A-122's fixes, and are not re-derivable now.

D-130's table above read 971, 937 and 762 for `setup.go`, gcprobe's `main.go` and `gates_test.go`; each is
970, 936 and 759 on `60fe0e9f`, and the table now says so (DQ F3, PH-7).

**Three verdicts, and how (DQ F10).** The model sizes hold on all five platforms because
`modes/tty/model_size_test.go:TestTheModelsAreNoLarger` runs on every hosted leg; the run on
`53bfd64c` carries `442a5a01`'s sizes. D-151's scratch dry run is replaced by `make p10` above. The four
other splits' packages, measured with this commit: `modes/tty/console` 0.43 over 67 against its 0.41,
`modes/tty` 0.27 over 181 against 0.26, `tools/gcprobe` 1.00 over 53 against 0.98, and the deck 0.66
over 86 against 0.65.

**A correction (RR F2).** This batch's tables say a re-pointed mutant is "re-judged by the commit's
tier". The commit's tier vets that a mutant applies, compiles and is not inert; it runs no killer. The
scoped sweep from `30ab9416` below judges them.

| Line | What | Kind | Assertion weakened | Mutant effect |
|---|---|---|---|---|
| `modes/tty/observer_map_parity_test.go:TestTheTwoWantAppliersReadTheSameAsksInTheSameOrder` | a read counts only through the applier's Want or its Settings local; a stale `hostIgnores` row fails; a planted listed ask and a read off another value, each seen failing | assertion | none: narrowed reads, two plants added | none |
| `modes/tty/observer_map_parity_test.go:wantFields` | fails, not panics, when Want is no struct | assertion | none | none |
| `modes/tty/mapview/map_host_test.go:host.applyMapAsks` | reads `AfterSave`; its comment names the touch out of order and the asks it leaves | rename, comment | none | none |
| `modes/tty/internal/frame/clip_ansi_test.go` | both tests clip through `CenterText`, which takes the clip branch at every width they use | call | none: the same clip, through its one caller | none |
| `app/internal/deck/radio_debuglog_test.go:TestRadioDebugLogCarriesStatusesAndSegments` | calls `radioDebugLog` | call | none | none |
| `modes/tty/model_size_test.go:modelSizes` | the comment's DISCOVER figures deleted | comment | none | none |
| `cmd/watchpost/file_length_test.go:TestNoGoFileGrowsPastItsLength` | each listed file at exactly its row; `third_party` left out; seven plants, the boundaries among them; seen failing on a row one above its file | assertion | `third_party` no longer held (BQ F5, A-124 (4)) | none |
| `cmd/watchpost/testdata/long-files.tsv` | `third_party`'s row dropped; eleven rows | golden | as above | none |
| `cmd/watchpost/artifacts_test.go:trackedFiles` | the index read once for three checks | helper | none | none |
| `cmd/watchpost/identity_test.go:TestThePublishedTreeNamesNoPersonOrMachine` | reads the index through `trackedFiles` | call | none | none |
| `cmd/watchpost/sweep_inputs_test.go:TestTheSweepLeavesTheUnionOut` | the skip list must name the length check too | assertion | none: widened | none |
| `cmd/watchpost/runselector_test.go` | the header's history deleted | comment | none | none |
| `tools/graph/main_test.go:TestCheckFailsARise` | `record -at`; `check -read` reports the rise and exits 0; the header names its commit | assertion | none: widened | none |
| `tools/graph/main_test.go:TestTheFiguresOnAPlantedTree` | `unreadExports` returns an error | call | none | none |
| `tools/p10floor/main_test.go:TestARowUnderItsFloorFails` | a staticcheck leg in every report; a function at and over its size; staticcheck under its floor; a declared root with no leg; `-uncapped` without a ledger | assertion | none: widened | none |
| `tools/gcprobe/main_test.go:TestAnExcuseNamesAClass` | each class reads and another is refused; seen failing without `unwrapped` | new claim | none | none |
| `cmd/watchpost/testdata/union-decls.txt` | re-captured: `AfterSave`, `CenterText`, `radioDebugLog`'s callers | golden | none | none |
| `cmd/watchpost/gates_test.go:unlisted` | `graph-m3` declared on no gate path: it reads M3 against `e57afeaf` and exits 0; the first gate on this change failed on its absence | exemption row | none: `make graph` still holds the release's baseline | none |

**The gate on this:** `make verify` green, 4859 s; the commit's mutant tier, 715 of 1071 from 61 files. The run before it failed in 1,821 s on `TestEveryGateShapedTargetIsListedOrExempt`: `graph-m3` was on no list, and its `unlisted` row is the fix.

## The remediation's mutants, judged (RR F1, RR F2)

**The scoped sweep** (`make mutant-scoped BATCH_BASE=30ab9416` on `cf02edcb`, 1,072 s): its baseline
green; 52 of 52 CAUGHT, 0 SURVIVED, 0 NO EVIDENCE, each by A-3's killer, so no killer moved. The
comparator made 13 reports, every one an anchor whose function moved whole into the file A-123 named,
the function's name and the killer unchanged: m557 and m567 to `cmd/watchpost/runselector_test.go`, and
m780, mAD1, mAD2, mAL5, mAV2, mR3, mR4, mR5, mR6, mS1 and mT4 to
`modes/tty/console/broadcaster_card.go`. `SCOPED_PATHS` maps whole files, and both files the sections
left still hold the rest of their code, so no map names a section's move; read as B4's carve was. This is
the kill verdict the batch's tables owed each re-pointed mutant.

**mSC3 alone** (`MUTANT_ONLY=mSC3_ scripts/quality/mutant-verdicts.sh` with A-3's killers, 1,804 s):
SURVIVED, as its ruling keeps it. Its two lines in `modes/tty/router.go` take the file past its row, so
before A-124 (3) the length check would have caught it at the sweep's `./...` step, as the union did
before D-84.

## BUILD exits (D-161)

The BUILD report went to the HUM LEAD again on 2026-12-06, in full, after hosted CI on `cf02edcb` read
green on all five platforms (run 47604255773, `make ci-state`). The answer: "proceed per plan". BUILD
exits and REVIEW opens, verification only (D-147). The report is filed as presented
(`08-reports/build-report.md`); A-110 to A-124 stand; D-141's delta is applied to the brief and the
plan; the required reading says REVIEW.

**The gate on this:** `make verify-docs` green, 575 s: the docs lane, the change Markdown alone.
