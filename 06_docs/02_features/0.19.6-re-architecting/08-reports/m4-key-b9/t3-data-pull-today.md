# Answer key, T3: the UP NEXT card's DATA PULL stamp leaves out today's date

> **0.19.6 M4 answer key, REVIEW's fresh key (D-24's method, JN P2-8), hidden from the blind reviewer.**
> Built on a scratch copy of `e4b7c9b0` (`git archive`, one commit `base`) by doing the task and leaving
> out one site at a time. Every run is in `<scratch>/kb9/runs.log`, its output in
> `<scratch>/kb9/logs/<label>.log`. Toolchain go1.27.4, `GOTOOLCHAIN=local`, no network, every `go test`
> one at a time under `nice -n 19 env GOFLAGS=-p=2 GOMAXPROCS=4`. Lines "in the copy" are the finished
> change's; every other `file:line` is at `e4b7c9b0`.

Scratch copy: `<scratch>/kb9/t3` (base `8ebf48b`, the finished change committed over it as `complete`
`6f2e3ac` so each omission is undone with `git checkout`). The complete change:
`<scratch>/kb9/t3-complete.diff`; every touched file: `<scratch>/kb9/t3-complete/`; each omission's exact
text: `<scratch>/kb9/bin/t3/S*.py`, driven by `<scratch>/kb9/bin/loo.sh`.

## The task, as given to the reviewer

> On the Broadcaster console, the UP NEXT card's DATA PULL line shows the date and the time of the pull,
> for example `DATA PULL: 09/12/26  16:02:45  (2 MIN AGO)`. When the pull was made today, show only the
> time and the age (`DATA PULL: 16:02:45  (2 MIN AGO)`); keep the date when it was made on an earlier
> day. The DATA PULLED line in the card's detail window is not part of this change.

## The change that was made

`cardPulledShort` writes the date only when the console's clock says the pull was made on an earlier
calendar day; with no clock (`now == nil`) it writes the date as before. "Today" is the pull's own
calendar day, read in the pull's zone (`now().In(c.BuiltAt.Location())`), because the stamp is written
in that zone. Its doc comment says the two forms and the rule. A new test pins same day, next day, same
day read in another zone, and no clock. **The 0.19.6 DATA PULL golden moves, and its premise check has to
be edited**: it asserts the dated form. A CHANGELOG entry under the existing `[Unreleased]`.

Measured facts the change depends on:
- **One caller.** `cardPulledShort` (`modes/tty/console/broadcaster_manifest.go:130`) is called only from
  `readBody` (`broadcaster_slots.go:158`), which `upNextBox` calls (`broadcaster_upnext.go:107`); the
  detail window uses the long form, `cardPulled` (`broadcaster_detail.go:138`). So only the UP NEXT card
  changes (grep).
- **A golden now holds a dated stamp.** 0.19.6 A-33 added `TestTheConsoleGoldenDrawsADataPull`
  (`modes/tty/console/broadcaster_golden_test.go:63-79`), two goldens of a composed card at 160x74:
  `console-160x74-standby-datapull-plain.golden:19` reads `DATA PULL: 09/11/26  5:45:00 PM  (2 MIN AGO)`.
  Its clock is the pull plus two minutes, the same day, so the change moves both goldens by one line
  each, the date gone (`t3-before-goldens`, then `t3-update-golden`: re-recorded with
  `go test ./modes/tty/console -run '^TestTheConsoleGoldenDrawsADataPull$' -update-golden`; the diff
  read: line 19 of each, `09/11/26  ` removed and the row re-padded, nothing else). The twelve other
  console goldens still draw `DATA PULL: —` and do not move.
- **That golden's premise fails before its golden is read.** It asserts
  `strings.Contains(…, "DATA PULL: 09/11/26")` (`broadcaster_golden_test.go:71`) and stops with
  `the UP NEXT box draws no stamped DATA PULL line; this golden would pin the empty one again`
  (`:72`). With the change in, `-update-golden` cannot re-record it: the `t.Fatal` comes first. The
  premise must be edited to the new form (S4) before the goldens can move.
- **The other pins stay green.** `TestTheCardStampsFollowTheClock`
  (`broadcaster_manifest_test.go:218-237`) calls with no clock, so its date stays;
  `TestTheCardPaintsTheAgeWithItsRung` (`broadcaster_dataage_test.go:98-113`) checks only the age.
- **No clock is test-only.** The console's `clock()` falls back to `time.Now()`
  (`broadcaster.go:393-398`), and `readBody` passes `b.clock` (`broadcaster_slots.go:158`), so in the
  program `now` is never nil.
- **The width only shrinks.** The today form is 10 cells shorter (`09/12/26  `), so nothing new is cut at
  the console's floor (`bcMinCols`, 100 columns, `broadcaster.go:761`).
- **The card is not memoised.** The console memo covers the two tables only
  (`broadcaster_memo.go:3-17`); the UP NEXT box is drawn every frame, so the date drops and returns with
  the frames that already move the age. No memo key changes.

## Every site the change needed

| # | File | Symbol | What changes | Line in the copy | Old key's site |
|---|---|---|---|---|---|
| S1 | `modes/tty/console/broadcaster_manifest.go` | `cardPulledShort` | after the `now == nil` return: when `now()` in the pull's zone is the pull's calendar day, the stamp is `o.Clock.TimeSec(c.BuiltAt)` alone; the age from the same `now()` | 141-145 | S1, moved from `modes/tty/broadcaster_manifest.go` (package `tty` → `console`) |
| S2 | same | `cardPulledShort`'s doc comment | the two forms, the zone rule, the no-clock case | 118-123 | S2, moved likewise |
| S3 | `modes/tty/console/broadcaster_manifest_test.go` | `TestTheCardsStampLeavesOutTodaysDate` (new), and the `ttytest` import | same day, next day, same day read in another zone, no clock | 243-262 (import 17) | S3, moved likewise |
| S4 | `modes/tty/console/broadcaster_golden_test.go` | `TestTheConsoleGoldenDrawsADataPull`'s premise | `"DATA PULL: 09/11/26"` → `"DATA PULL: 5:45:00 PM  (2 MIN AGO)"`, its comment with it | 70-72 | **new** (the test is 0.19.6 A-33's, after `e57afeaf`) |
| G1 | `modes/tty/console/testdata/console-160x74-standby-datapull-plain.golden` | | re-recorded: line 19 | 19 | **new** |
| G2 | `modes/tty/console/testdata/console-160x74-standby-datapull-colour.golden` | | re-recorded: line 19 | 19 | **new** |
| S5 | `CHANGELOG.md` | a `### Changed` entry under the existing `## [Unreleased]` | the visible change | 7-10 | S4 |

**Counts: 7 sites (5 in source and test files, 2 goldens), in 3 source files, 2 goldens and the
CHANGELOG. NO GUARD: 3 (S2, S3, S5).** S1, S2 and S3 moved package (`modes/tty` → `modes/tty/console`);
S4, G1 and G2 are new since `e57afeaf`.

## Leave-one-out

Each row: that one site undone in the finished copy, `go test -count=1 ./modes/tty/console` whole, the tree
checked out back to `complete` and compared (`RESTORED OK` each time).

| Site left out | What fails (package `modes/tty/console`) | Base guard at `e4b7c9b0`? | Run |
|---|---|---|---|
| S1 | `TestTheCardsStampLeavesOutTodaysDate` (`the same day: the card's stamp is "09/12/26  16:02:45  (7 MIN AGO)"; want it to start "16:02:45  (7 MIN AGO)"`, and the other-zone case) and `TestTheConsoleGoldenDrawsADataPull` (`the UP NEXT box draws no stamped DATA PULL line; this golden would pin the empty one again`) | the golden test exists at `e4b7c9b0`, but it fails here only because S4 edited its premise; unedited, it pins the dated form, so a fresh change that never makes S1 passes it | `t3-omit-S1` |
| S2 | **NO GUARD**: a comment; no test reads it (`make lint-authoring` judges comments and was not run) | **NO** | `t3-omit-S2` |
| S3 | **NO GUARD**: the whole package passes with S1 in and the new test out (S4 and the goldens hold the form at one moment, 2 minutes after, same day, but not the earlier-day or zone cases) | **NO** | `t3-omit-S3` |
| S4 | `TestTheConsoleGoldenDrawsADataPull`: `the UP NEXT box draws no stamped DATA PULL line; this golden would pin the empty one again` (`broadcaster_golden_test.go:72`) | **yes**: this is the base guard that fires on a fresh change. Measured with S1 and S2 in and every test and golden as at `e4b7c9b0`: this test alone fails (`t3-code-only-base-tests`) | `t3-omit-S4` |
| G1 | `TestTheConsoleGoldenDrawsADataPull`: `console-160x74-standby-datapull-plain.golden differs from its golden at line 19` (want `09/11/26  5:45:00 PM`, got `5:45:00 PM`) | yes, once S4 is in | `t3-omit-G1` |
| G2 | the same test, the `-colour` golden, line 19 | yes, once S4 is in | `t3-omit-G2` |
| S5 | **NO GUARD**: no test reads `CHANGELOG.md` (grep; the package also passes with it out) | **NO** | `t3-omit-S5` |

Variant, by reasoning, not run here (the old key ran it on `e57afeaf`, `t3-variant-rawzone`): comparing
`now().Date()` without `In(c.BuiltAt.Location())` would fail only the new test's "another zone" case.

The complete change: `go test -count=1 ./modes/tty/console` **ok** (`t3-complete`), `./modes/tty` **ok**
(`t3-complete-root`: nothing in the root draws the stamp). The baseline at `e4b7c9b0`:
`./modes/tty/console` **ok** (`t3-base-console`).

## The docs that route a junior to each site on `e4b7c9b0`

| Site | Route | Gap |
|---|---|---|
| S1 | `docs/where-things-happen.md:67` ("A time is written or spoken"): "Two places choose a date themselves and take only the time from it: `modes/tty/console/broadcaster_manifest.go:cardPulledShort`, the card's DATA PULL stamp". `:75` ("The UP NEXT card is drawn"): `upNextBox` → `readBody`, "its rows: the data pull and the rest". Walkthrough 8 step 2 (`docs/extending.md:255`) names `modes/tty/console/broadcaster_manifest.go` and `cardPulledShort`. `modes/tty/console/doc.go:21`: `broadcaster_manifest.go`, "a card as a manifest: what it is doing, how fresh, what is in it" | routed |
| S2 | the comment over S1 | NONE needed |
| S3 | Walkthrough 8 step 5 (`docs/extending.md:258`): a line's own tests in `modes/tty/console/broadcaster_upnext_test.go`, "Without them only the goldens fail". The key put its test beside `TestTheCardStampsFollowTheClock`, in `broadcaster_manifest_test.go`; either file serves | routed (to a neighbouring file) |
| S4 | **Wrong route.** Walkthrough 8 step 4 (`docs/extending.md:257`) says the console's frames are `TestConsoleGoldens` in `modes/tty/golden_surfaces_test.go`, 12 goldens, re-recorded with `go test ./modes/tty -args -update-golden`. At `e4b7c9b0` `TestConsoleGoldens` is in `modes/tty/console/broadcaster_golden_test.go:47`; `modes/tty/golden_surfaces_test.go` holds Observer's window goldens; the console has 14 goldens (`modes/tty/console/testdata`); `./modes/tty -update-golden` re-records the root's goldens, not the console's. The test that moves, `TestTheConsoleGoldenDrawsADataPull`, is named by no doc. The failure names itself and its file | route wrong; the guard routes |
| G1, G2 | the same step 4, wrong as above. The failure prints "re-run with -update-golden"; `docs/extending.md:275-280` lists the packages with that flag as `modes/tty`, `modes/report`, `domains/radio/synth`, not `modes/tty/console` (whose flag is `modes/tty/console/main_test.go:19`) | route wrong; the flag found by the failure's own words |
| S5 | `docs/extending.md:32-33` (every visible change, under `[Unreleased]`) and Walkthrough 8 step 7 (`:260`); `CHANGELOG.md:5` has `## [Unreleased]` | routed |

IDs met on the route, through `06_docs/ids.md`: `0.19.5 D-29` (`broadcaster_manifest.go:119-120`) and
`0.19.6 A-33` (`broadcaster_golden_test.go:61`) resolve to one row each. `0.14.0 PD-3`
(`broadcaster_manifest.go:92`) has no row with release 0.14.0: its rows are 0.15.0's and five with no
release (`multi-voice-support/…` and `watchpost-cli/…`), so the release cited cannot be matched in the
index. `0.16.0 D-110` (`broadcaster_manifest_test.go:201`, the comment beside where a junior adds S3)
has no 0.16.0 row: D-110's rows are 0.19.6's, 0.18.0's and 0.19.0's. `modes/tty/console/doc.go:3`, `:5`
cite "design CK-2, CK-9": the CK family has no row.

## Found along the way (at `e4b7c9b0`)

1. **Walkthrough 8 step 4 names the wrong file, count and command** (`docs/extending.md:257`): see S4.
   `TestExtendingNamesRealSymbols` passes because the file and the symbol each exist somewhere
   (`ref-doc-tests`); it does not check that the symbol is in the file named.
2. **The golden's premise message misleads.** With the date dropped, the line is drawn and stamped, but
   the failure says "draws no stamped DATA PULL line; this golden would pin the empty one again"
   (`broadcaster_golden_test.go:72`). A junior is sent looking for a missing line.
3. **`extending.md`'s golden-flag list is short of the split's packages.** `docs/extending.md:277-278`
   lists `-update-golden` for `modes/tty`, `modes/report`, `domains/radio/synth`; `modes/tty/console`
   and `modes/tty/mapview` own one too (`modes/tty/console/main_test.go:19`,
   `modes/tty/mapview/map_golden_test.go:17`).
4. **The reference draws the date.** `cardPulledShort`'s comment says its form is "from the reference"
   (`broadcaster_manifest.go:118-120`); the v3 mock draws `DATA PULL: mm/dd/yy  23:59:59  (10m ago)`
   (`06_docs/02_features/0.16.0-broadcaster-ui/01-objectives/mock-broadcaster-v3.txt:40`). Dropping the
   date departs from the reference: a choice to ask about, which Walkthrough 8's closing paragraph
   (`docs/extending.md:262-265`) points at in general terms only.
5. **A wall-clock fixture.** `broadcaster_upnext_test.go:66` sets `BuiltAt` from `time.Now()`; after the
   change that card's stamp drops its date except in the ten minutes after midnight. The test finds the
   row by its label and checks only the long form's absence and "AGO)" (`:98-100`), so it stays green.
6. **"Today" has two readings.** `render.Clock.Since` (`platform/render/clock.go:124-131`) compares
   `t.Date()` with `now.Date()` each in its own zone; the task needs one. The key reads both in the
   pull's zone and says so in the comment. `where-things-happen.md:67` names the two places that choose a
   date but not the rule either uses.
7. **The stale test comment is fixed.** `broadcaster_upnext_test.go:97-98` now says 36 cells (the midpoint
   found "about sixty").
