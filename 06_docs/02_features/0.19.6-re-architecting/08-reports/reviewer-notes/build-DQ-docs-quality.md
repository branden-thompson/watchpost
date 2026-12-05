# BUILD red team, DQ: Docs Quality (0.19.6 BUILD exit, HEAD `f50d4938`)

Paths are relative to `06_docs/02_features/0.19.6-re-architecting/` unless marked (root). I ran only read-only commands: `go list`, `grep`, `wc`, and `tools/graph` copied into `<scratch>/rt-build/DQ/`, run once as committed (`fig-orig.tsv`) and once with one line changed (`fig-env.tsv`).

Counts: 1 Critical, 8 Important, 8 Minor.

## 1. Does each document answer the question its title asks?

**DQ-2 (Important). The mandatory read gives the wrong phase.**
- `00-REQUIRED-READING.md:24` still says "B9 … is next", but HEAD has seven B9 commits.
- The row is about 500 words of batch history.
- It leaves out three things: hosted CI was red from B0 to B8 (D-116, `rulings.md:139`), M4 graded 1 of 4, and an M3 target was missed.
- `:30` lists only M4's before, not `m4-mid.md` or `m4-b9.md`.
- Evidence: `build-log.md:3419-3700`. Simplify Y.
- Action: rewrite it as the current state in three lines and leave the history to the build log.

**DQ-11 (Minor). The plan's B9 row was never updated.**
- `implementation-plan.md:125` says B9 is "1, 1"; B9 took seven commits.
- "About 24 full gates" (`:14`, `:127`) still stands, but the rows' own figures add up to about 52.
- Simplify N. Action: restate them as B0 to B8 were restated.

**DQ-4 (Important; also Q3). M5 and M6 go unreported, and M5 fails.**
- The plan promises "M1 to M6's figures" at B9 (`implementation-plan.md:393`).
- B9's entry (`build-log.md:3603-3664`) has no M5 result and no M6 or `make p10` summary for B9's commits (asked for at `implementation-plan.md:66`).
- Under M5's P2-11 (`project-brief.md:73`), no file already over 1,000 lines may grow. Three grew:
  - console `broadcaster.go`: 1,646 to 1,762 lines
  - deck `radio.go`: 1,346 to 1,371
  - mapview `map_pane.go`: 1,694 to 1,708
- `setup.go`, `executors_test.go` and `severe_read_test.go` also grew.
- No ruling excuses this, and no test holds the rule.
- Simplify N. Action: report M5 and M6, take the growth to the HUM LEAD, and hold the rule with a test.

## 2. Does anything contradict the code, or another document?

**DQ-1 (Critical). The map's reach figure leaves out `Env`.**
- The brief (`project-brief.md:71`), A-42(2) (`rulings.md:200`), `tools/graph/main.go:11-12` and `tools/graph/figures.go:15-17` (root) all say `Env` is counted.
- The map's row as built carries only `mapview.Hooks` (`tools/graph/figures.go:33`, root).
- With `mapview.Env` added: map reach 32 against a target of 23; every other figure is unchanged.
- It is reported as met at `build-log.md:3630` and `:2908`.
- Evidence: `<scratch>/rt-build/DQ/fig-env.tsv`. Simplify N.
- Action: add `Env` and restate M3 as missed, or have the HUM LEAD rule the exclusion; then make the documents agree.

**DQ-3 (Important). The fan-in is reported against a superseded target.**
- D-41 (`rulings.md:64`) ruled the fan-in 70 to 40.
- The brief (`:71`) and the plan (`:407`) still say 69 and 39.
- B9 reports "41 against at most 39 (70 at e57afeaf)" (`build-log.md:3631`), which mixes D-41's baseline with D-27's target.
- It is still a miss, by one.
- Simplify N. Action: restate the target as 40 everywhere, citing D-41.

**DQ-6 (Important). The as-built page undercounts what the deck reads from the root.**
- The page says `deck.New` takes "three funcs" (`as-built-packages.md:81-82`).
- `deck.Config` has seven func fields (`app/internal/deck/deck.go:38-44`, root), and `PersistUI` among them saves the user's Settings.
- Simplify N. Action: name all seven.

**DQ-12 (Minor). The CI target says "both systems".**
- `project-brief.md:75` and `implementation-plan.md:395` say "both systems"; D-116 made it five platforms (`build-log.md:3421`).
- Action: say five.

**DQ-13 (Minor). A count the log says it corrected was not corrected.**
- `build-log.md:3485` says "ten" and lists eleven mutants.
- `:3684` says that count was corrected.
- Action: correct line 3485.

**DQ-14 (Minor). The path rewrite changed history in 0.16.0's required reading.**
- `0.16.0-broadcaster-ui/00-REQUIRED-READING.md:39`, `:73` and `:149` now put dated history (2026-11-07 and 2026-09-09) at `app/internal/deck/…` paths.
- Those paths did not exist until B6, on 2026-11-30.
- Action: restore the old paths and add "(now …, 0.19.6 B6)".

**DQ-15 (Minor). A ruling cited without its release.**
- `as-built-packages.md:46` and `architecture.md:31` cite "D-147" with no release; 0.19.6's rulings stop at D-127.
- Action: name its release.

**DQ-16 (Minor). The import drawings disagree with `go list`.**
- In `architecture.md:29` and `:53`, `app` imports `mapview`; in the code only `app`'s tests do.
- The as-built legend (`:19-20`) says dotted lines are test-only imports, but `:49-56` leaves out the test-only imports of `mapview` by `app` and the deck.
- Action: draw the missing dotted edges, or narrow the legend.

**DQ-17 (Minor). A stale line citation.**
- `implementation-plan.md:393` cites `Makefile:35-41`; the race note is now at `:44-50`.
- Action: cite `Makefile:race`.

## 3. Is a claim made that nothing verifies, in a document that reads as verified?

**DQ-7 (Important). "Kept in step with the code" is checked only against the batch number.**
- The claim is at `as-built-packages.md:12`.
- `TestTheAsBuiltMapIsKeptInStep` (`app/internal/mapdata/maps_test.go:57-84`, root) compares only the page's "B0–Bn" with the log's newest heading. That is how DQ-6 got through.
- The test also sits in the map data's package, where nobody would look for it.
- Action: weaken the sentence, or hold the page's named symbols to the code.

**DQ-9 (Important). M4's status is not stated.**
- The brief (`:72`) says "4 of 4 pass first time; a fail is fixed before SHIP or ruled".
- `m4-b9.md:6` and `:40` grade 1 of 4 and call it "REVIEW's input".
- Nothing says whether this was the gate's first attempt, and so missed, or whether REVIEW runs it again.
- A-109's and D-126's fixes were not traced again.
- Action: put the fork to the HUM LEAD and record the answer in M4's row.

DQ-1, DQ-3 and DQ-4 are also figures the record presents as verified.

## 4. Is the audience order right: designers, then PMs, then engineers?

**DQ-10 (Minor). A fork for the HUM LEAD, not a ruling.**
- The brief puts R1 first ("users notice nothing", `:13`): right.
- The mandatory read opens with D-numbers and the 500-word engineering cell (`00-REQUIRED-READING.md:12-24`), and never states R1.
- A PM has no BUILD scorecard: `07-readiness/` is empty, and the M1 to M7 results are lines 3603-3700 of a 3,700-line log.
- Options: (A) a short BUILD-exit report, ordered R1, then M1 to M7 met or missed, then the evidence; (B) leave it to REVIEW's report.
- I would recommend A.

## 5. Is a number published without its blind spots beside it (INST-5)?

**DQ-5 (Important). "Map reach by type 0 (target 40)" can only be 0.**
- The count reads root types (`tools/graph/figures.go:46`, root), and `mapview` cannot import `modes/tty`.
- The tool's own header warns of exactly this (`tools/graph/main.go:28-30`).
- It is published as a met target (`build-log.md:3630`).
- Simplify Y. Action: retire it by ruling, or count it through `Env`.

**DQ-8 (Important). No instrument and no B9 figure states a blind spot.**
- `tools/graph` and `tools/benchpair` print figures with no blind-spot line (`tools/graph/main.go:186-200`, `tools/benchpair/main.go:143`, root).
- B9's entry (`build-log.md:3605-3627`) says "OK", "none new", "none lost" and "pins hold", with nothing beside them:
  - the wall time is one darwin/arm64 machine, 28 benchmarks, taken on `903717b1` and not HEAD;
  - the live app is never run (R7);
  - the compiler comparison is darwin/arm64 only;
  - startup is five samples a side, with ranges that overlap.
- Action: add a blind-spot line to each figure and each tool's output.

## Verdict

Do not ship (do not exit BUILD) as recorded. The record overstates principle 2:
- one M3 target it calls met is missed (DQ-1);
- another is reported against a superseded target (DQ-3);
- one figure measures nothing (DQ-5);
- M5 goes unreported and fails (DQ-4);
- M4's status is unclear (DQ-9);
- the mandatory read gives the wrong phase (DQ-2).

**Fix first: DQ-1.**
