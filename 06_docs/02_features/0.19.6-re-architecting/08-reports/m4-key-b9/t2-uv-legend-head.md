# Answer key, T2: the UV legend's head says "UV INDEX"

> **0.19.6 M4 answer key, REVIEW's fresh key (D-24's method, JN P2-8), hidden from the blind reviewer.**
> Built on a scratch copy of `e4b7c9b0` (`git archive`, one commit `base`) by doing the task and leaving
> out one site at a time. Every run is in `<scratch>/kb9/runs.log`, its output in
> `<scratch>/kb9/logs/<label>.log`. Toolchain go1.27.4, `GOTOOLCHAIN=local`, no network, every `go test`
> one at a time under `nice -n 19 env GOFLAGS=-p=2 GOMAXPROCS=4`. Lines "in the copy" are the finished
> change's; every other `file:line` is at `e4b7c9b0`.

Scratch copy: `<scratch>/kb9/t2` (base `5a5c96c`). The complete change: `<scratch>/kb9/t2-complete.diff`;
every touched file: `<scratch>/kb9/t2-complete/`.

## The task, as given to the reviewer

> Under the map, in Forecast mode with the UV layer on, the legend row reads `UV │ LOW … EXTREME`.
> Listeners take "UV" for a unit. Make the row's head read `UV INDEX │` instead; nothing else on the row
> changes.

## The change that was made

The head string of the UV case in `tempLegendRow` becomes `"UV INDEX │ "`; the one test that pins the old
head is updated; a CHANGELOG entry is written under the existing `## [Unreleased]`.

Measured facts it depends on:
- **The site moved package.** `tempLegendRow` is in `modes/tty/mapview/map_temp.go:804` (was
  `modes/tty/map_temp.go:802` at `e57afeaf`); its UV case is `:806-807`. `scrubRows`
  (`modes/tty/mapview/map_scrub.go:57`) calls it in Forecast mode with no rain drawn (`:65-66`), after
  Radar mode's row (`:60-61`) and Forecast mode's rain row (`:62-64`). Inside `tempLegendRow` the
  `switch` order is the precedence: UV, air quality, feels-like, wind, temperature (`map_temp.go:805-817`).
- **The row still fits at the map's floor.** `mapMinBody` is 69 columns
  (`modes/tty/mapview/map_settings.go:20`); the text width there is 68 (`mapTextW`,
  `map_pane.go:563`). `presetRow` (`map_temp.go:845-858`) drops the whole row only when
  `room < classes*2`. Probe (a throwaway test in the copy, deleted after; `t2-probe-uv-base`,
  `t2-probe-uv-after`): at 68 columns each of the five classes gets 9 cells instead of 10 and the last
  label reads "11 and a" where it read "11 and ab"; at 40 columns the labels shrink further ("un", "3"
  where they read "und", "3 t"); at 30 columns the row is no longer drawn at all, where before it was.
  30 columns is under the map's floor, so no drawn map reaches it. So "nothing else on the row changes"
  holds for the words and the swatches' order, not for each swatch's width.
- **One golden draws a legend row now, Radar mode's.** `TestTheLegendRowGolden`
  (`modes/tty/mapview/map_golden_test.go:29-37`, 0.19.6 B8) pins `scrubRows` in Radar mode
  (`testdata/map-legend-radar.golden`). No golden draws Forecast mode's row: no file under
  `modes/tty/testdata`, `modes/tty/mapview/testdata` or `modes/tty/console/testdata` holds `UV │` (grep).
  The finished change moved no golden in `modes/tty/mapview` or in `modes/tty` (`t2-complete`,
  `t2-complete-root`).

## Every site the change needed

| # | File | Symbol | What changes | Line in the copy | Old key's site |
|---|---|---|---|---|---|
| S1 | `modes/tty/mapview/map_temp.go` | `Model.tempLegendRow`, the `UVLayer` case | `"UV │ "` → `"UV INDEX │ "` | 807 | S1, moved from `modes/tty/map_temp.go:805` (package `tty` → `mapview`) |
| S2 | `modes/tty/mapview/map_airuv_test.go` | `TestSwitchingUVOnAsksForIt` | its `HasPrefix(row, "UV │")` → `"UV INDEX │"` | 45 | S2, moved from `modes/tty/map_airuv_test.go:43` |
| S3 | `CHANGELOG.md` | a `### Changed` entry under the existing `## [Unreleased]` (`CHANGELOG.md:5`) | the visible change in a sentence | 7-10 | S3; the heading now exists (it did not at `e57afeaf`) |

**Counts: 3 sites, in 2 source files and the CHANGELOG; 0 goldens. NO GUARD: 1 (S3).** 2 sites moved
package (S1, S2: `modes/tty` → `modes/tty/mapview`).

## Leave-one-out

Each row: that one site undone in the finished copy, `go test -count=1 ./modes/tty/mapview` whole, the file
put back from `t2-complete/` and the tree compared with the complete diff (`RESTORED OK` each time). The
first two runs, `t2-omit-S1` and `t2-omit-S2`, are void (the undo named a ref that does not exist and
changed nothing; recorded in `runs.log`); the `-v2` runs are the measurement.

| Site left out | What fails (package `modes/tty/mapview`) | Run |
|---|---|---|
| S1 | `TestSwitchingUVOnAsksForIt`: `the key row is "UV │ LOW under 3 … 11 and above EXTREME"; want UV's, low to extreme` | `t2-omit-S1-v2` |
| S2 | `TestSwitchingUVOnAsksForIt`: `the key row is "UV INDEX │ LOW under 3 … EXTREME"; want UV's, low to extreme` (the old pin fails against the new head) | `t2-omit-S2-v2` |
| S3 | **NO GUARD**: no test reads `CHANGELOG.md` (grep of every `.go` file for `CHANGELOG` and `Unreleased`: one comment, `platform/config/config.go:452`; of `Makefile`, `scripts/`, `tools/`: none) | by grep, no run |

The complete change: `go test -count=1 ./modes/tty/mapview` **ok** (`t2-complete`), `./modes/tty` **ok**
(`t2-complete-root`). The baseline at `e4b7c9b0`: `./modes/tty/mapview` **ok** (`t2-base-mapview`).

**The guard is a single behaviour test, and its message still misleads.** It says "want UV's, low to
extreme" whichever head it got (`map_airuv_test.go:46`); the failure does not say the head is pinned at
`:45`.

## The docs that route a junior to each site on `e4b7c9b0`

| Site | Route | Gap |
|---|---|---|
| S1 | **Routed, two ways.** (a) `modes/tty/doc.go:38-39` says the map window is its own package, `modes/tty/mapview`; its `doc.go:17-22` names the row: "Under the map, one row is the legend, by mode, and map_scrub.go's scrubRows picks it: … Forecast's, tempLegendRow (map_temp.go), which keys UV, air quality, feels-like and wind as well as temperature … A key is added to the legend in its mode's row", and its file table names `map_temp.go` for "the temperature and Forecast mode's fields, and their legend" (`:41`). (b) `docs/where-things-happen.md:24` ("The map opens") names `modes/tty/mapview/map_pane.go:mapBodyLines`, which appends `scrubRows` (`map_pane.go:615`). Walkthrough 5 step 1 (`docs/extending.md:154`) names `modes/tty/mapview/map_temp.go` for a layer's key. `tempLegendRow`'s own comment says it is "the temperature's colours under the map in Forecast mode" (`map_temp.go:801-803`) | none; was NONE at `e57afeaf` |
| S2 | none; the failing test names itself and its file | NONE (the guard routes) |
| S3 | `docs/extending.md:32-33`: "Every change a user can see gets an entry in `CHANGELOG.md`, under `[Unreleased]`, whichever walkthrough it follows. Nothing fails without one" | routed |

IDs met on the route, through `06_docs/ids.md`: `0.18.0 W10.10`, `0.18.0 D-137`, `0.18.0 D-140`,
`0.18.0 U2-18`, `0.18.0 D-103`, `0.18.0 D-117`, `0.18.0 D-184`, `0.19.6 D-25` each resolve to one row of
their release. `modes/tty/mapview/doc.go:4` cites "design MS-1 to MS-7" and `map_choices.go:4`
"design MS-4, MS-6": the MS family has no row in `ids.md` (grep `| MS-`: none).

## Found along the way (at `e4b7c9b0`)

1. **The stale route is gone.** `modes/tty/mapview/map_boxes.go:7-8` now reads "The legend is the colour
   row under the map, drawn by map_scrub.go's scrubRows (0.18.0 D-103)" (it said "The legend over the
   upper right is map_pane.go's" at `e57afeaf`).
2. **The as-built map still says there is no legend.**
   `06_docs/02_features/observer-maps/03-architecture-design/as-built-map.md:34`: "the colour row … no
   legend (retired, D-103)". The package doc now calls the same row "the legend"
   (`modes/tty/mapview/doc.go:17`), and the functions say legend (`radarLegendRow`, `tempLegendRow`,
   `propLegendRows`). A junior who reads the as-built for "legend" is told there is none.
3. **The menu already says "UV Index".** The Overlays menu's tint row is labelled `UV Index`
   (`modes/tty/mapview/map_boxes.go:569`); only the legend said `UV`. The change makes the two agree.
4. **No golden draws a Forecast legend row.** B8's legend golden is Radar mode's alone
   (`map_golden_test.go:26-37`). The temperature head, `"TEMPERATURE │ "` (`map_temp.go:817`), is pinned
   by no test and no golden (grep of `_test.go` and `testdata`); UV, air quality, feels-like and wind
   each have one prefix or contains check (`map_airuv_test.go:45`, `:62`, `map_feels_test.go:103`,
   `map_temp_test.go:640`).
5. **The precedence is said in the code alone.** That rain wins over every Forecast tint, and UV over the
   rest, lives in the order of `map_scrub.go:59-67` and `map_temp.go:805-817`; `doc.go:17-22` lists
   the rows by mode, not their order.
6. **The width cost is real at narrow widths.** The longer head narrows every swatch (`presetRow`'s
   `room`, `map_temp.go:847`); at 30 columns the row vanishes. Unreachable today (floor 68), but a
   future narrower floor would show it.
7. UNVERIFIED: whether the literal `│` in every head (`map_temp.go:807-817`, `map_radar.go`'s
   `radarLegendRow`) is right under `--ascii`; Walkthrough 8 says a literal `…` breaks `--ascii`
   (`docs/extending.md:256`). No ascii run was made.
