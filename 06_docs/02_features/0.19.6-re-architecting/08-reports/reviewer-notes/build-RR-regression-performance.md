# BUILD red team, RR: Regression and performance risk (0.19.6 BUILD exit, HEAD `f50d4938`)

Scope: `git diff e57afeaf..f50d4938`. Work done read-only. A `git archive` copy of `f50d4938` sits in `<scratch>/rt-build/RR/tree`, where four mutants were applied one at a time. `gcprobe` was cross-compiled for two platforms from that copy. One `go test` ran at a time, at `nice -n 19`.

## 1. Proof of no regression, by kind of behaviour

| Kind | What fails if the move changed it | Gap |
|---|---|---|
| A frame drawn | Every golden, byte-identical. The Router trace hashes every frame of 1,800 steps. | Narrowed library-call guard (F1); narrowed instrument guard (F2) |
| A key handled | Router trace, but only for keys in its alphabet | `M`, `/`, shift+arrows and the other keys outside the alphabet are held by focused tests alone (`04-development/build-log.md:938`) |
| A message routed | R8's pinned message set, the trace | none found |
| A command run | Trace runs each command and names its reply | **A timer's duration is not pinned.** The trace records `tick`, `every` and `HeldTick` by name alone (`modes/tty/router_trace_test.go:157`, `:192-196`). I diffed every duration literal in the two trees: the same set, renames only. So nothing changed, but no gate would fail if one had (F3). |
| A file written | The split `…ReachesTheFile` tests (`app/settings_kept_test.go:99-135`) | none found |
| A sound started | The deck trace, m376's killer | The real `say` path is held only on macOS (F3) |
| Startup wiring | D-95/D-96's structural test (call text and order) | The deck trace performs `StationMoved`'s steps inline rather than calling it (`02-analysis/rulings.md` A-74 (5)). Startup time after `main` is not measured (F7). |

**F3. Three kinds rest on focused tests or on one platform.** These are timer durations, the keys outside the trace's alphabet, and sound. m376 SURVIVES on Linux and is CAUGHT only on macOS (`06_docs/mutants/verdicts/since-v0.19.5.log:8`, `:303`). `make test-say` is NOT RUN on the hosted macOS runner (`.github/workflows/ci.yml:86-88`).
- Severity: Minor
- Evidence: as cited
- Simplify/Delete? N
- Action: Record the trace's `HeldTick.After` (the duration) in the trace's line, a golden change ruled by the HUM LEAD. Record the other two kinds as unpinned in REVIEW's inputs.

## 2. Test changes

I reproduced the inventory myself. Of 3,185 test, benchmark and fuzz names at `e57afeaf`, three are gone. All three are split and logged (`build-log.md:2326-2330`). Allocation budgets are unchanged apart from the three Windows budgets D-125 added. `geodata_test.go` got stronger. I read 11 "assertion" rows against their diffs. Two are weaker than the log says:

**F1. The map's "View calls no library" guard was narrowed, and the log says it was not.**
- At `e57afeaf`, `TestTheMapIsDrawnInUpdate` called `Dashboard.View()` with a call recorder on. Now it calls 5 drawing methods on a test host (`modes/tty/mapview/map_window_test.go:74`): `Lines`, `Title`, `BadgeWords`, `WindowLines` and `MemoKey`.
- The frame calls 16 (`modes/tty/observer_map_window_test.go:95`, `mapDrawing`). That list's comment says `TestTheMapIsDrawnInUpdate` holds them, but 11 are never run with the recorder on, among them `Notices`, `AppendStatusNotes`, `HelpNotes`, `KeysInto` and `LayerLines`.
- `TestMapFrameAllocBudget` also lost its two checks, "a memo hit called the library" and "a memo miss re-rendered the map in View".
- Both rows read "Assertion weakened: none" (`build-log.md:2745`, `:2801`).
- A tile render put into any of the 11 methods would pass every test.
- Severity: **Important**
- Evidence: as cited
- Simplify/Delete? N
- Action: In the map's test, run every `mapDrawing` method under the recorder, so a method added to the list must be called too. Correct the two log rows.

**F2. `TestTheInstrumentChangesNothingItMeasures` now compares less than the whole frame.**
- It compared the whole frame (`View().Content`). It now compares the map's window lines alone (`modes/tty/mapview/map_timing_test.go:141`).
- No root test compares the full frame with the timings hook on and off.
- The log row reads "moved, assertion; weakened: none" (`build-log.md:2725`).
- Severity: Minor
- Evidence: as cited
- Simplify/Delete? N
- Action: Add a root half that compares `Dashboard.View()` with the hook on and off, and correct the row.

## 3. The mutant net

**The closing record is consistent.** It shows 1,071 mutants: 1,066 CAUGHT, 5 SURVIVED (the kept equivalents) and 0 NO EVIDENCE. `close` lists 14 changes, each explained (`build-log.md:3666-3700`). The sweep ran on `2b418111`; `f50d4938` changes one test and the record.

**F4. Two kinds of CAUGHT do not show the behaviour is held.**
- **mAA3 and mAA4.** Both are equivalent in behaviour (the mutant's own header says so: `06_docs/mutants/mAA3_the_window_opens_on_a_row_nobody_can_see.py:5-8`). Both are CAUGHT only by gcprobe's compiler test (`since-v0.19.5.log:793-794`). The record's "SURVIVED to CAUGHT" therefore reads as an improvement to the net, which it is not. D-85 and D-94 ratified the verdict.
- **Behaviour mutants whose recorded killer is an allocation pin.** These are m121, m159, m708, m742, mAR1 and mAJ1 (`since-v0.19.5.log:45`, `:82`, `:650`, `:688`, `:831`, `:853`).
  - Each header names a behaviour test. Because the sweep runs the last killer first, it never runs that behaviour test again.
  - I applied m121, mAR1, mAJ1 and m742 to the copy. Each is still caught by behaviour tests: `TestEachModeDrawsOnlyItsLayers`, `TestThePointerWalksAndTheWindowFollows`, `TestTheRunningOrderCarriesEachBeatsWeather` and `TestTheTapeKeyCoversEverythingTheTapeShows`.
  - The record itself does not show this.
- Severity: Minor
- Evidence: as cited
- Simplify/Delete? N
- Action: Report a CAUGHT made only by a non-behaviour instrument (gcprobe, allocation pins, file map) as its own count. For each such behaviour mutant, check the header's killer once per release.

## 4. Performance

**F5. "None lost" for inlining leaves out the excused losses.** B9 reports "8,207 inlined calls … none lost" (`build-log.md:3623`).
- In `06_docs/perf/excused-B4.tsv`, 51 inlining rows allow a count below the baseline's key. The 110 seam-class rows give up 41 inlined calls. For example, `Dashboard.routeMap` goes from 10 to 0 (`excused-B4.tsv:27`).
- D-82 ruled these losses, so they are allowed. But the summary line hides them, and M1 says any fewer needs a ruling.
- Severity: Minor
- Evidence: as cited
- Simplify/Delete? N
- Action: Say "none lost beyond D-82's 41" wherever the figure is reported.

**F6. The passing wall-time figure comes from one run of a method changed after it failed.**
- The quiet run FAILED (D-127). The tool was then changed and run once (`build-log.md:3568-3608`).
- That run's first round overlapped the pre-push hook's tests (`build-log.md:3607-3608`).
- The noise is about the size of the gate: one earlier pair showed +9.6 % on every `Frame_` row (`build-log.md:3462`), and linker alignment alone moved a benchmark by 2 % (D-88).
- The new schedule was seen failing on order alone (`tools/benchpair/main_test.go:100`). It was never seen failing on a planted slowdown.
- The ABBA check (D-86) supports the result. But "none slower in either" stands on n = 1.
- Severity: Minor
- Evidence: as cited
- Simplify/Delete? N
- Action: Run a second quiet `make bench-pair` before REVIEW closes. Run one round with a planted 3 % slowdown to show the rounds still fail it.

**F7. "Startup" means package inits only.**
- There are 5 samples a side, with no test and no threshold on the total (`06_docs/perf/startup-903717b1.txt:6-7`).
- The wiring that moved runs after `main` and is not measured: `deck.New`, `Dress`, `Attach`, `StartVoice`, `StartDirector` and `mapdata.New`.
- The binary is +0.52 % (P-11 allows at most +1 %). Larger is not "the same", but the margin is ratified.
- Severity: Minor
- Evidence: as cited
- Simplify/Delete? N
- Action: Benchmark `deck.New` through `StartDirector` offline at both commits, or record the wiring as unmeasured.

**Sound:** the model sizes are smaller or equal (`TestTheModelsAreNoLarger`), and the escape figures are clean.

## 5. Concurrency and order

**No production goroutine, lock or channel was added.**
- `go dk.rebed` (`app/internal/deck/deck.go:259`, `:343`) and the schedule's goroutines were moved, not added.
- The new goroutines (`modes/tty/internal/ttytest/helpers.go:187`, `app/internal/apptest/deadlock.go:31`) are test support, which `lint-imports` keeps out of the binary.
- The severe index is now built in `Attach` (`deck.go:234`) rather than in `startPipelines`. That is earlier and still before any publish, so it is harmless.

**F8. `MemoStats` now embeds and exports its mutex.** `modes/tty/internal/frame/memo.go:16` puts `Lock` and `Unlock` in the API of every memo slot that embeds it, and in `go vet` copylocks' reach. At `e57afeaf` the field was `mu`, unexported.
- Severity: Minor
- Evidence: as cited
- Simplify/Delete? Y
- Action: Keep a named, unexported field and expose `Hit` and `Miss` under the lock.

**Order, a residual risk with no defect found.** `applyMapAsks` applies the map's requests in one fixed order (`modes/tty/observer_map.go:97-140`). Before, each call site had its own order. The design rates the list of split sites as complete with medium confidence, and its graph sees method calls but not func values (`03-architecture-design/design-MS-map-seam.md`, §"The split sites"). Ten site tests hold it (`modes/tty/mapview/map_split_sites_test.go:52-291`).

## 6. Platforms

**F9. The allocation comparator's "any rise fails" holds on darwin/arm64 alone.**
- On the other four legs the comparator only notes the difference (`tools/pins/main.go:290-291`), and only the ×1.05 budgets fail a pin.
- So a 4 % rise in allocations passes Linux CI.
- Severity: Minor
- Evidence: as cited
- Simplify/Delete? N
- Action: Record a baseline per platform, as D-116 did for gcprobe, or state M1 as darwin/arm64's.

**F10. gcprobe never runs on the Windows leg.**
- D-116 says each platform is held to its own baseline (`02-analysis/rulings.md:139`). But the Windows race run leaves out `tools/` (`Makefile:40`), so the tree test does not run there.
- I ran it at HEAD, cross-compiled:
  - windows/amd64: OK, 4,068 escapes with none new, 8,288 inlined calls with none lost.
  - linux/amd64: OK as well.
- So the claim holds today, but by my run, not by CI.
- Severity: Minor
- Evidence: as cited
- Simplify/Delete? N
- Action: Run `TestTheTreesKeepWhatTheCompilerDecided` on a Unix leg with GOOS=windows set.

**F11. Windows gained a behaviour: an owner-only access list (DACL) on the files it writes.**
- This is D-120, ratified, but R1 says no behaviour changes.
- Its errors are discarded (`app/internal/deck/seen_store.go:149`, `app/internal/deck/radio.go:1278`). A DACL that fails to apply leaves the file readable, with no sign.
- `platform/private/private_windows.go` has no mutant, and the sweep cannot judge Windows code.
- Severity: Minor
- Evidence: as cited
- Simplify/Delete? N
- Action: Name it in the release notes as a Windows change. Count a failed DACL, for example on the `[S]` status screen.

**The five-platform claim** rests on `2b418111`. The hosted run on `f50d4938` had not finished when this review was written.

## Verdict

**Ship to REVIEW**, provided the hosted run on `f50d4938` is green.

The net is unusually strong: byte-identical goldens and trace, a closing sweep with nothing lost, five platforms green. The figures hold, though some rest on thin methods.

**Fix first: F1.** Two "weakened: none" rows hide a narrowed guard on the frame path's purity, and 11 of the map's 16 drawing methods have no recorder on them.

Counts: Critical 0, Important 1, Minor 10.
