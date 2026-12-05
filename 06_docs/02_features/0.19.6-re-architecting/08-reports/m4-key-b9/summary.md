# M4's fresh key on `e4b7c9b0`: summary

Built by KB9 for 0.19.6 REVIEW, one key per task beside this file (`t1-…` to `t4-…`), each task done on a
`git archive` of `e4b7c9b0` and every site left out once. Every run: `runs.log` beside this file; outputs:
`logs/` (filed from the builder's scratch at BUILD's exit, red team PH P-11). 78 `go test` runs, one at a time (two of them void and re-run, as `runs.log` says). The task statements are `tasks.md`'s, unchanged.

| Task | Sites | NO GUARD (finished change's tests) | No guard at `e4b7c9b0` (fresh change) | Sites with no doc route | Wrong routes met | Moved package since `e57afeaf` |
|---|---|---|---|---|---|---|
| T1, a Forecast days map Setting | 49: 32 code, 9 test (1 optional), 5 goldens, 3 docs | 8: S1b, S5c, S10ii, Th, Ti, D1, D2, D3 | 16: those 8 and S10i, S11, S12b, S12c, S12d, S12f, S12h, Ta (the menu's seen only by the router-trace golden the change re-records, or by the change's own test) | S10i, S10ii (moving what is drawn), S12h (the menu's change test), D3 (the package doc), Ti; S11 in no walkthrough (the flow map names `Opened`); S12c, S12d by code from a named symbol; Tf, Tg by their own failure | none false; step 9's "ends with `d.uiTouched()`" (`docs/extending.md:198`) is the UI's form, the map's is `wantTouched` | 21: S3a (`app` → `app/internal/mapdata`); S4c, S4d, S8, S9, S10a, S10b, S10i, S10ii, S11, S12a-S12h, Tf, Tg, Th (`modes/tty` → `modes/tty/mapview`). New with the seam: S4a, S4b, S5a, S6c, Ti; and D3 |
| T2, the UV legend head | 3 | 1: S3 (CHANGELOG) | 1 | none (S2 by its own failure) | none | 2: S1, S2 (`modes/tty` → `modes/tty/mapview`) |
| T3, the DATA PULL line | 7: 5 source and test, 2 goldens | 3: S2, S3, S5 | 3; S1 is seen at `e4b7c9b0` only because the 0.19.6 DATA PULL golden's premise pins the dated form (S4) | none missing; S4, G1, G2 routed **wrong** | 1: Walkthrough 8 step 4 (`docs/extending.md:257`) names `TestConsoleGoldens` in `modes/tty/golden_surfaces_test.go`, 12 goldens, `go test ./modes/tty -args -update-golden`; it is in `modes/tty/console/broadcaster_golden_test.go:47`, the console has 14, and that command re-records the root's | 3: S1, S2, S3 (`modes/tty` → `modes/tty/console`); S4, G1, G2 new (0.19.6 A-33) |
| T4, "yesterday at" | 5 | 4: S2, S3, S4, S5 | 5 (S1 is unguarded without the new test) | S4 (no doc names a test for the takeover's Go-worded phrases) | none | 4: S1-S4 (`app` → `app/internal/deck`) |

## What changed since the old keys (`e57afeaf`)

- **Routes that now exist:** T2's legend (`modes/tty/mapview/doc.go:17-22`; the stale `map_boxes.go:7-8` is
  fixed); T1's Overlays-menu row (`docs/extending.md:213-220`), README's MAP list (step 10), `mapConfig`
  (step 3); T3's and T4's date choosers (`docs/where-things-happen.md:67`); every CHANGELOG site
  (`docs/extending.md:32-33`; `## [Unreleased]` exists).
- **Guards that now exist:** `TestOnlyADetailRowReachesSwitchRowsFallThrough` catches T1's S12e (the old
  key's silent fall-through); a console golden draws a stamped DATA PULL line, so T3 moves two goldens and
  must edit their premise; a Radar-mode legend golden (not Forecast's, so T2 still moves none).
- **New sites the split creates:** T1's seam (`Words`, `mapWordsOf`, `Saved`, `map_rows.go`'s `Row`), the
  map's test host and the map package doc; T3's golden premise.

## IDs met that do not resolve through `06_docs/ids.md`

T1: the bare D-IDs in `setupRowID`'s map rows (`modes/tty/setup_rows.go:135-151`, two to five releases
each; a `git archive` copy has no history to choose by); the design family MS- (CK- and AP- in T3's and
T4's package docs) has no row and no entry in `where-things-happen.md`'s prefix table. T3: `0.14.0 PD-3`
(no 0.14.0 row), `0.16.0 D-110` (no 0.16.0 row). T4: `0.15.0 FR-4.5` (no such row; 0.15.0 has FR-4),
`0.14.0 S-7` (its rows carry no release).

## Not checked

`make p10` (T1's `setupTable` reaches 60 of P10-04's 60 code lines), `make lint-authoring` (every comment
site), `--ascii` for the legend's `│`, and `cmd/watchpost` beyond its two doc-symbol tests. T3's raw-zone
variant was reasoned, not run.
