# BUILD red team, CQ: Code Quality (0.19.6 BUILD exit, HEAD `f50d4938`)

Scope: `git diff e57afeaf..f50d4938`. Run read-only, here: `make lint-authoring`, which passed with 0 findings across 1,207 Go files and listed `AP-CAPS-01` warnings; `make p10` (0 live, 0 unmatched, 0 unratified); `make graph` (OK, 11 figures). `make lint` did not complete in this sandbox ("golangci-lint produced nothing"). It failed closed, which is correct, so no lint verdict is reported here. The tree was clean afterwards.

Counts: **Critical 0, Important 8, Minor 15.**

## 1. Understandability

**CQ-1. The required reading still calls B9 "next".** `00-REQUIRED-READING.md:24` says "B9, the closing sweep and the REVIEW inputs, is next". But B9 has run: the closing sweep, five-platform CI, M4's trace (1 of 4) and D-116 to D-127 are all done (`build-log.md:3419-3700`). This is the page CLAUDE.md requires at session start and after compaction, so every new session starts with the wrong state. The Phase cell is also one table cell of about 450 words.
Severity Important · Evidence `00-REQUIRED-READING.md:24` · Simplify/Delete? Y · Action: bring it up to HEAD. Whether the batch history leaves the cell is a layout fork for the HUM LEAD.

**CQ-2. The record gives two different fan-in targets.** D-41 changed the target to "70 to 40, across packages" (`rulings.md:64`). The plan's table still says 69 and 39 (`implementation-plan.md:407`), and so does the B9 entry ("41 against at most 39", `build-log.md:3631`).
Severity Minor · Evidence as cited · Simplify/Delete? N · Action: write one figure, D-41's.

## 2. Maintainability

**CQ-3. The union test fails on every change to the two trees.** `cmd/watchpost/union_decls_test.go:179` hashes every top-level declaration under `app` and `modes/tty` and holds them to a 3,488-line golden. Its job, proving that a move commit changed nothing else (R3), ends with this release. After that it only detects change: every product edit to the two largest trees has to re-capture the golden with `-update-union`. It already fails on every mutant, so every sweep step excludes it (`scripts/quality/mutant-verdicts.sh:323`).
Severity Important · Evidence as cited · Simplify/Delete? **Y** · Action: retire it at SHIP, or run it only for commits marked as moves. HUM LEAD to rule.

**CQ-4. The graph gate keeps the gain only until the next change.** `make graph` holds each figure at or below `figures-e57afeaf.tsv` (`Makefile:654-655`). Hub fan-in is now 41 against that baseline's 70, and Dashboard has 374 methods against 752. So 0.19.7 can give back 29 files of fan-in, or 378 methods, and the gate stays green. The D-27 and D-41 targets are not encoded anywhere; they are compared by hand.
Severity Important · Evidence `Makefile:654-655` · Simplify/Delete? N · Action: re-record the baseline on the closing commit so it ratchets, and encode the targets.

**CQ-5. Two implementations apply a `Want`, and nothing holds them equal.** Production uses `modes/tty/observer_map.go:96` `applyMapAsks`. The map's tests use their own copy, `modes/tty/mapview/map_host_test.go:518`, under D-109. They already differ: the host ignores `LayerAtSet`, `NoteRow`, `NoteTone` and the `Touched`→`settled` step, and it batches `pendingCmd` after close and open. The next change to the seam has to be made twice, and nothing catches a miss.
Severity Important · Evidence as cited · Simplify/Delete? Y · Action: put the one ordering in `mapview` behind a small host interface that both sides implement, or add a parity test that drives both with the same Wants.

**CQ-6. The one missed M3 target comes from the deck taking the UI model.** `Deck.Dress(model tty.Dashboard) (tty.Dashboard, func())` (`app/internal/deck/deck.go:190`) and `keptRadio(…, model tty.Dashboard, …)` (`app/internal/deck/hooks.go:132`) put the deck in the hub's fan-in. The fan-in is 41 against D-41's 40. `keptRadio` needs only `model.WithRadioPrefs`. Moving that one call into `Dress` should take `hooks.go` off the count; confirm with `make graph`.
Severity Important · Evidence `app/internal/deck/hooks.go:132` · Simplify/Delete? Y · Action: make that one signature change before REVIEW measures M3.

## 3. Complexity

**CQ-7. A hand-built type resolver exists to police one shared mutex.** `app/sharedlock_test.go:60-480` re-derives types from the syntax tree (`env`, `exprType`, `resolve`) to follow `livePipelines.mu` into the deck and the map data. Those packages hold the mutex by pointer (`app/internal/deck/deck.go:33`, D-16). Its own comment names a blind spot (`:26-30`). `tools/graph` already loads full `go/types` information.
Severity Important · Evidence `app/sharedlock_test.go:26`, `:339` · Simplify/Delete? Y · Action: rebuild it on `go/types`, which closes the blind spot. A further option for the HUM LEAD: give the deck and the map data locks of their own behind methods. D-16's "no new lock" rules that out today.

**CQ-8. `SaveLast` and `Led [3]tea.Cmd` exist to keep an order inside a concurrent batch.** They are declared at `modes/tty/mapview/map_model.go:223-225` and used at `modes/tty/observer_map.go:132-136`. Bubble Tea runs a `tea.Batch`'s commands concurrently, so only the test runner can see their order; it runs a batch serially (`modes/tty/internal/ttytest/helpers.go:163`).
Severity Minor · Simplify/Delete? Y · Action: a fork for the HUM LEAD. Fold them into a plain batch, unless R1's trace order is ruled observable behaviour.

## 4. Necessity (removable elements)

**CQ-9. Eleven exported names in `mapview` have no reader outside it, not even a test:**
- `AlertCategories` and `AlertCategory` (`modes/tty/mapview/map_prefs.go:45,53`)
- `Model.ChartKeys` (`map_prop_chart.go:50`)
- `Relation` (`map_describe.go:34`)
- `FeedWhole` (`map_prefs.go:711`)
- six `Step*` constants (`map_model.go:181-188`; outside the package, only `StepNone` is read)

They were exported when they shared a package with the root. Now they are the front door that M5 measures. The M5 guard cannot see this class. `outsideUses` skips every file under `modes/tty`, the root's tests included (`cmd/watchpost/surfaces_test.go:210`), and `selectedFrom` sees package-qualified names only, not method calls (`:247-252`).
Severity Important · Simplify/Delete? **Y** · Action: unexport them, re-record `exported-mapview.txt`, and make the guard count the root's files and method selectors.

**CQ-10. Several functions only pass through:** `controls.Mark` and `controls.Label` call render directly (`modes/tty/internal/controls/marks.go:11,13`); `frame.clipToWidth` has one caller (`modes/tty/internal/frame/text.go:59`); `run.CacheDir` wraps `UserCacheSubdir("http")` in one line (`app/internal/run/shared.go`).
Severity Minor · Simplify/Delete? **Y** · Action: inline them.

## 5. Name semanticism (SN-01)

**CQ-11. The package name `run` reads as a verb, and the package is a grab-bag.** Callers read `run.LockedCopy` and `run.UserAgent` (`app/internal/run/doc.go:1-16`). Its doc says `LockedCopy` copies "a slice the deck's lock guards" (`shared.go:53`), but the lock is the root's (`deck.go:33`).
Severity Minor · Simplify/Delete? N · Action: rename it, for example `runscope`, and fix the doc.

**CQ-12. Three names mislead or need a translation.** `SettingsWant.Led` (`map_model.go:225`) reads as "LED". `Deck.Dress` (`deck.go:190`) is a metaphor for wiring the radio. `frame` holds the masthead, the cursor, memo counters, the shimmer tick and text helpers, which is not one concept (`modes/tty/internal/frame/doc.go`).
Severity Minor · Simplify/Delete? N · Action: `Led`→`AfterSave`, `Dress`→`WireRadio`. The name `frame` goes to the vocabulary row.

## 6. Code documentation

**CQ-13. The `Want` comments promise an order the type cannot keep.** They say a Want is applied "in the order the map asked for them" (`modes/tty/mapview/map_model.go:197-198`, `modes/tty/observer_map.go:94`). But `Want.and` merges into flags (`map_model.go:242`), and `applyMapAsks` applies them in a fixed order. A reader adding an ask will trust the comment.
Severity Minor · Simplify/Delete? N · Action: say "in this fixed order", and list the order.

**CQ-14. A gcprobe comment contradicts its code.** `tools/gcprobe/main.go:365` says "A package that does not check is nil". Line 390, `c.pkg, _ = conf.Check(...)`, discards the error, so a package with type errors comes back with partial information, not nil.
Severity Minor · Simplify/Delete? N · Action: return nil on the error, or fail.

**CQ-15. Comments narrate history that the AP-HIST-01 phrase list misses.** Batch markers get through: "since B7 deleted…" (`app/internal/deck/deck_surface_test.go:143`), "since B7 every file…" (`app/sharedlock_test.go:57`), "moved there with it at B7" (`app/surface_test.go:41`), "left … at B7 … at B8" (`cmd/watchpost/surfaces_test.go:27-31`), "Since B7 … B7 deleted" (`tools/graph/crossings.go:12-16`), "since B8's move" (`tools/graph/figures.go:31`). The lint passing does not mean these are clean; its phrase list has no batch pattern.
Severity Minor · Simplify/Delete? Y · Action: rewrite each as current state, and add `\bB[0-9]\b` time phrases to the list.

## 7. Testability

**CQ-16. Two new packages have no tests, and one of their functions panics on an empty list.** `controls` (254 lines) and `run` (129) have no tests of their own; they are covered from other packages. `controls.CycleIn` takes `% len(list)` with no precondition (`modes/tty/internal/controls/cycle.go:19-31`), so an empty list panics.
Severity Minor · Simplify/Delete? N · Action: add a table test and an `invariant.Check(len(list) > 0)` (also P10-05).

Otherwise the seams are testable without heavy scaffolding: `Env`, `Want`, `Opening` and the deck's `Config` are plain values. The exception is CQ-5's 600-line host.

## 8. P10 conformance

`make p10` passes. Read by hand, three rules are not held:
- **CQ-17.** `applyMapWant` drops `more.Then` with only a comment, "a step asks for no step after it" (`modes/tty/observer_map.go:90`). Nothing asserts it (P10-05). Minor · Action: `invariant.Check(more.Then == StepNone, …)`.
- `CycleIn`, as CQ-16 (P10-05).
- Parse errors are ignored (P10-07) in `tools/benchpair/main.go:356,361`; see CQ-19.

## 9. Evidence soundness

**CQ-18. `cistate` says OK without confirming the platforms or the full tier.** `hostedci.Green` passes any run where every job either succeeded or was skipped (`tools/internal/hostedci/hostedci.go:131-157`, `case "skipped"` at `:144`). It checks neither the expected five matrix legs nor the mutant step. The full-tier corpus runs as a step with its own `if:` (`.github/workflows/ci.yml:141-148`), and a skipped step leaves its job "success". So "cistate: OK" confirms neither M7's five platforms nor D-38's full tier, and it is a phase-exit gate.
Severity Important · Simplify/Delete? N · Action: require the five legs by name, and read the `mutant-check` step's conclusion on the Linux amd64 leg.

**CQ-19. benchpair reads an unparseable delta as "not slower".** In `parseRow`, a delta it cannot parse becomes 0 (`tools/benchpair/main.go:361`), so if benchstat's format drifts, every benchmark passes D-28.
Severity Minor · Action: fail on any parse error.

**CQ-20. A failed killer lookup turns into a 19-hour sweep instead of an error.** `MUTANT_KILLERS=$$(go run ./tools/mutantmap killers …)` (`Makefile:497`) loses the tool's exit status. If the lookup fails, the sweep runs with "killers: none", which `mutant-verdicts.sh:80-86` declares an error.
Severity Minor · Action: run the lookup first, check its status, then export the result.

**CQ-21. Three verifiers pass when they find nothing to check:**
- `mutant-scoped` exits 0 when the derived list is empty (`Makefile:528`), so a mistaken `BATCH_BASE=HEAD` reads green.
- The commit tier judges 0 mutants on a clean tree and passes (`06_docs/mutants/scope_test.go:62-64`, `:165-171`).
- `killerMoved` passes a killer it cannot find at the base (`tools/mutantmap/judge.go:255`).

Severity Minor · Action: fail when the list is empty unless `-allow-empty` is given. Report a killer missing at the base.

**CQ-22. A test skips its proof point and still reads green.** `modes/tty/console_uat_test.go:33` skips when its fixture opens no modal, so the console-stands-aside check can go unexercised while the run passes. The skip predates this release and moved with the code.
Severity Minor · Action: `t.Fatal` instead.

## 10. Evasion

No recipe sources a script, re-exports `PATH`, or hops into another makefile to make a count agree. No Go code tests `CI`, `GITHUB_*` or `RUNNER_*`. `-C tools/graph` enters a separate module, not a makefile. What I found:

**CQ-23. On Windows a gate step is replaced by a line that prints and passes.** `RACE_GRAPH := echo "race: tools/graph is the harness's…"` (`Makefile:41`). The CI workflow also has 15 steps behind `if: runner.os != 'Windows'`, and 27 files carry `//go:build !windows`, most of them gate tests in `cmd/watchpost` (26 of them added in this diff). D-119 ratifies all of this. But each is a predicate on the platform that the oracle cannot see, and the Windows leg reports green rather than "skipped".
Severity Minor · Action: a recommendation to the HUM LEAD: have the oracle, or `cistate`, list Windows' exempted gates by name so a skip is never read as a pass.

CQ-20's command substitution is the only recipe written so that a failing sub-step cannot fail it.

## Verdict

**Ship to REVIEW** (BUILD exit). I found no Critical and no behaviour defect. The release's gains are real and measured: fan-in from 70 to 41, `Dashboard` from 752 to 374 methods, and the console's and map's reach into the model down to 0 and 17. The Important items are about keeping those gains and trusting their evidence. Fix or rule them before SHIP.

**Fix first: CQ-18.** `cistate` is the exit gate that claims M7's five platforms and D-38's full tier, and today it would pass a run that skipped the full-tier mutant step or lost a matrix leg.
