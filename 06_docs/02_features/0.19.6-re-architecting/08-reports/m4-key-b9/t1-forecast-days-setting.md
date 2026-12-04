# Answer key, T1: a Forecast days map Setting, in Settings and in the Overlays menu

> **0.19.6 M4 answer key, REVIEW's fresh key (D-24's method, JN P2-8), hidden from the blind reviewer.**
> Built on a scratch copy of `e4b7c9b0` (`git archive`, one commit `base`) by doing the task and leaving
> out one site at a time. Every run is in `<scratch>/kb9/runs.log`, its output in
> `<scratch>/kb9/logs/<label>.log`. Toolchain go1.27.4, `GOTOOLCHAIN=local`, no network, every `go test`
> one at a time under `nice -n 19 env GOFLAGS=-p=2 GOMAXPROCS=4`. Lines "in the copy" are the finished
> change's; every other `file:line` is at `e4b7c9b0`.

Scratch copy: `<scratch>/kb9/t1` (base `f04f1b0`; the finished change committed over it as `complete`
`49104e3`, and D3 after the leave-one-out as `complete + D3`). The complete change:
`<scratch>/kb9/t1-complete.diff`; every touched file: `<scratch>/kb9/t1-complete/`. The change's code:
`<scratch>/kb9/bin/t1apply.py` and `t1tests.py`, D3 `t1d3.py`; the omission script, each site's exact
text: `<scratch>/kb9/bin/t1omit.py`, driven by `<scratch>/kb9/bin/t1loo.zsh`.

## The task, as given to the reviewer

> Add a map Setting, *Forecast days*, that chooses which of each day's temperatures Forecast mode draws:
> *Highs* (the default, what the map draws today) or *Lows*. Save it in `config.toml`. Show it as a picker
> on the Settings window's Maps tab and as a picker in the map's Overlays window (`O`); changing it in
> either place changes the same Setting, and the map shows the change at once. The `<` and `>` keys keep
> flipping Forecast mode between highs and lows for the moment without changing the Setting; each time
> the map opens, it starts from the Setting.

## The change that was made

Shaped as Walkthrough 6's map Setting (`docs/extending.md:165-199`), its model the quake feed
(`MapQuakeFeed`, `:180-183`), and as its "map Setting that is also an Overlays row" (`:213-220`), whose
model is the detail level.

- **The file:** `map_forecast_days = "lows"`, omitted for the highs, a word as the map's other Settings
  are (`MapTemperatureSource`, `MapRainDetail`). Through `tty.Config.MapForecastDays`, filled by the map
  data's `mapConfig`, and `UIPrefs.MapForecastDays`, written back by `setUIHook`.
- **The map's model:** `Words.ForecastDays` (the file's word, filled by the root's `mapWordsOf`) and
  `mapChoices.mapForecastLows` (read by `mapChoicesOf`), given back by `Model.Saved`, which `uiForSave`
  copies.
- **Settings:** row `rowMapForecastDays` / `mapview.RowForecastDays`, a two-value picker
  (`kind: rowPicker, picker: true`, `groupMap`, `scopeObserver` as every weather-map row), drawn
  `Forecast days -  ← Highs →` directly under `Temperature -` on the Maps tab, its chips "Days"; its
  arrow case in `SettingArrow` calls `toggleForecastDays(e).wantTouched()`.
- **The map:** `toggleForecastDays` (beside `flipHighLow`) moves the Setting and sets what Forecast mode
  draws (`mapPane.fcLow`) to it, redrawing when the map is built and in Forecast mode. `Opened` sets
  `mapPane.fcLow` from the Setting on every open. `<` and `>` (`flipHighLow`, unchanged) flip
  `mapPane.fcLow` alone.
- **The Overlays menu:** a new `rowKind`, `menuDays`, one row `Forecast days:  [←] Highs [→]` in the
  OVERLAYS section after the tints, in the weather modes (the Propagation mode returns before it,
  `map_boxes.go:577-579`). It is the app's picker (`choice`, `controls.PickerCellW`, 0.18.0 D-147); ←→
  and space move it through `toggleForecastDays(e).wantDirty()`; the pressed chip blinks (`hasChoice`);
  and `overlaysMenuKey`'s change test compares the Setting, so the move reaches `menuApplied`, which
  redraws and saves at once.
- **Docs:** README's Maps-tab MAP list; the map package's doc of the menu's sections (D3); a CHANGELOG
  entry under the existing `[Unreleased]`.

Measured facts the change depends on:
- **What `<` `>` do today.** The map's pane outlives a close (`Opened` builds only when `mapPane.m` is
  nil, `modes/tty/mapview/map_pane.go:313`), and nothing resets `fcLow` on open (`:307-342`;
  `resetPlayback`, `map_temp.go:533-538`, resets the step and play, not `fcLow`), so a flip survives a
  close and reopen. After the change each open starts from the Setting.
- **The open is the map's now.** `toggleMap` is the root's (`modes/tty/observer_map.go:183-195`) and only
  opens the window and calls `mapview`'s `Opened` (`:188`); the open's state lives in `Opened`
  (`map_pane.go:307-342`). The line goes after `resetPlayback` (`:330`), not into it: `resetPlayback` is
  also a mode's start (the midpoint's T1 finding), so a line there would undo a `<` on every `R`.
- **Where the Overlays menu saves.** `uiForSave` is the one save of both windows (`setup_ui.go:145-148`:
  "whichever window saves them (Settings on close, the map's Overlays menu)"). The menu saves through
  `menuApplied` (`map_pane.go:1076-1088`), reached only when `overlaysMenuKey`'s comparison
  (`:1065`: layer choice, detail choice, detail level) sees a change; otherwise the key returns as a
  cursor move. A Setting the menu moves must join that comparison (S12h), or the menu's move is marked
  dirty and not saved.
- **The row renumbers.** `rowMapForecastDays` sits after `rowMapTempSource` in `setupRowID`, because
  the list's order is the focus order (`setup_rows.go:140-141`), and `RowForecastDays` after
  `RowTempSource` in `map_rows.go`, "in the Settings window's focus order" (`map_rows.go:11`). The new
  row is row 39; every later row's number moves by one.
- **The goldens that move** (`t1-before-goldens`: the change with every code and test site and no
  re-recording) are exactly the five Walkthrough 6 step 10 names: `model-from-config`, `prefs-saved`,
  `setup-arrows`, `setup-133x44-maps`, `router-trace`. Nothing else in `modes/tty` failed. Re-recorded
  with `go test ./modes/tty -run '<their five tests>' -update-golden` (`t1-update-golden`). Diffs read:
  `mapForecastLows=false/true` lines; the two prefs lines with `MapForecastDays:` and `:lows`; Maps-tab
  rows' frame hashes from row 29 and the new row 39, later rows renumbered; the Maps tab gains
  `Forecast days -    ←  Highs  →` under Temperature (line 20) and its frame one line; the trace's
  Settings and Overlays-menu frame hashes. No `modes/tty/mapview` golden moves.
- **`setupTable` reaches P10-04's limit.** `06_docs/code-standards.md:349-352` measures its body at 59
  code lines of 60 and says "a few more rows reach the limit"; this row makes 60. UNVERIFIED: `make p10`
  needs the out-of-tree harness and was not run.

## Every site the change needed

"Base guard" is what fails when the site is left out **with the change's own test edits in**; the
leave-one-out table then says which of those guards exist at `e4b7c9b0` (so catch a fresh change) and
which only the change's own new or edited tests, or a golden re-recorded by the change, supply.

| # | File | Symbol | What changes | Line in the copy | Old key's site (at `e57afeaf`) |
|---|---|---|---|---|---|
| S1 | `platform/config/config.go` | `Config.MapForecastDays` | `string` with `toml:"map_forecast_days,omitempty"` | 305 | S1 (a `bool` there) |
| S1b | same | the field's comment | what "lows" and empty mean, the default, and `<` `>` | 302-304 | S1b |
| S2a | `modes/tty/dashboard.go` | `Config.MapForecastDays` and its comment | the field the model is built with | 91-93 | S2a |
| S2b | same | `UIPrefs.MapForecastDays` | the field the save writes | 418 | S2b |
| S3a | `app/internal/mapdata/feeds.go` | `(*Feeds).mapConfig` | `c.MapForecastDays = cfg.MapForecastDays` | 168 | S3a, **moved**: `app/dashboard.go`'s `ttyConfig` (package `app`) → the map data's `mapConfig`, which `Feeds.FillConfig` calls (`app/internal/mapdata`) |
| S3b | `app/themes.go` | `setUIHook` | `cfg.MapForecastDays = p.MapForecastDays` inside `config.Mutate` | 96 | S3b |
| S4a | `modes/tty/mapview/map_choices.go` | `Words.ForecastDays` | the file's word on the map's side of the seam | 28 | **new** (the seam, 0.19.6 D-25) |
| S4b | `modes/tty/dashboard_choices.go` | `mapWordsOf` | `ForecastDays: cfg.MapForecastDays,` | 27 | **new** (the seam) |
| S4c | `modes/tty/mapview/map_choices.go` | `mapChoices.mapForecastLows` | `bool` | 54 | S4a, **moved** from `modes/tty/dashboard_choices.go` (`tty` → `mapview`) |
| S4d | same | `mapChoicesOf` | `mapForecastLows: w.ForecastDays == forecastDaysLows,` | 81 | S4b, **moved** likewise |
| S5a | `modes/tty/mapview/map_api.go` | `Model.Saved` | `ForecastDays: forecastDaysKey(mm.mapForecastLows),` | 50 | **new** (the seam) |
| S5b | `modes/tty/setup_ui.go` | `uiForSave` | `MapForecastDays: w.ForecastDays,` | 162 | S5a |
| S5c | same | `applyUISaved` | the mirror into `d.cfg` | 208 | S5b |
| S6a | `modes/tty/setup_rows.go` | `setupRowID` | `rowMapForecastDays` right after `rowMapTempSource` (the drawn order) | 146 | S6a |
| S6b | same | `setupTable` | `{group: groupMap, scope: scopeObserver, kind: rowPicker, picker: true, mapRow: mapview.RowForecastDays}`; the `mapRow` column is new with the split | 271 | S6b |
| S6c | `modes/tty/mapview/map_rows.go` | `RowForecastDays` | the map's name of the row, after `RowTempSource` | 24 | **new** (the seam) |
| S7 | `modes/tty/setup_layout.go` | `pickerChipWords` | `rowMapForecastDays: "Days",` | 380 | S7 |
| S8 | `modes/tty/mapview/map_settings.go` | `Model.SettingLines` | `mapRow(… RowForecastDays, "Forecast days -", mapPicker(… forecastDaysLabel(…)))` under Temperature; `gofmt` re-aligns the comments of the rows around it | 152 (148-159 re-aligned) | S8, **moved and renamed**: `modes/tty/map_settings.go:mapSettingLines` → `mapview`'s `SettingLines` |
| S9 | `modes/tty/mapview/map_prefs.go` | `Model.SettingArrow` | `case RowForecastDays: mm, w = mm.toggleForecastDays(e).wantTouched()` | 625-626 | S9 and S10iii, **moved and renamed**: `modes/tty/map_prefs.go:mapPrefArrow` → `SettingArrow`; the save mark is `wantTouched` on the map's side, which the root turns into `uiTouched` (`observer_map.go:124-125`) |
| S10a | `modes/tty/mapview/map_temp.go` | `forecastDaysLows`, `forecastDaysKey`, `forecastDaysLabel` (new) | the file's word, and "Highs" / "Lows" | 540-558 | S10a, **moved** (`tty` → `mapview`) |
| S10b | same | `toggleForecastDays` (new), beside `flipHighLow` | moves the Setting, and: | 560-572 | S10b, **moved** |
| S10i | | | sets `mapPane.fcLow` to it, so what is drawn follows at once | 567 | S10i |
| S10ii | | | `setTemp(e).renderMap(e)` when the map is built and in Forecast mode | 568-570 | S10ii |
| S11 | `modes/tty/mapview/map_pane.go` | `Model.Opened` | `mm.mapPane.fcLow = mm.mapForecastLows` after `resetPlayback`, on every open | 331 | S11, **moved**: the root's `toggleMap` (`modes/tty/map_pane.go`) → `mapview`'s `Opened` |
| S12a | `modes/tty/mapview/map_boxes.go` | `rowKind` | `menuDays` | 535 | S12a, **moved** (`tty` → `mapview`) |
| S12b | same | `overlayRows` | the row, after the tints and past the Propagation mode's early return | 581 | S12b, moved |
| S12c | same | `menuRowLine` | `case menuDays`: `menuLine(… r.label+":", choice(forecastDaysLabel(…)))`, the app's picker | 754-755 | S12c, moved |
| S12d | same | `hasChoice` | `|| r.kind == menuDays` (the pressed chip blinks, 0.18.0 D-147) | 853 | S12d, moved |
| S12e | same | `switchRow` (space) | `case menuDays: return mm.toggleForecastDays(e).wantDirty()` | 953-954 | S12e, moved |
| S12f | same | `chooseOnRow` (←→) | the same case | 985-986 | S12f, moved |
| S12g | same | `forecastDaysKeyRow` (new const) | the row's key, `"forecast-days"` | 856-857 | S12g, moved |
| S12h | `modes/tty/mapview/map_pane.go` | `overlaysMenuKey` | `&& nd.mapForecastLows == mm.mapForecastLows` in the change test, so a menu move reaches `menuApplied` and is saved | 1066 | S12h, moved |
| Ta | `modes/tty/config_reach_test.go` | `everySettingChanged` | `MapForecastDays: "lows"` | 17 | Ta |
| Tb | `modes/tty/settings_kept_test.go` | `keptPrefs` | `MapForecastDays: "lows"` | 30 | Tb |
| Tc | same | the `Config` literal of `TestASettingIsSavedAsItIsWhateverSavesIt` | `MapForecastDays: want.MapForecastDays` | 61 | Tc |
| Td | `app/settings_kept_test.go` | `want` in `TestASavedSettingIsTheSettingAfterARestart` | `MapForecastDays: "lows"` | 27 | Td |
| Te | same | its `back` map | `"MapForecastDays": got.MapForecastDays` | 52 | Te |
| Tf | `modes/tty/mapview/map_menu_test.go` | `TestTheMenuIsTheHUMLEADsLayout` | `forecast-days` in its hand-written row list | 63 | Tf, **moved** (`tty` → `mapview`) |
| Tg | same | `TestEveryBoxIsDrawnOnce` | `menuDays` joins the kinds that take a line of their own | 153 | Tg, moved |
| Th | `modes/tty/mapview/map_forecast_days_test.go` (new) | `TestForecastDaysIsASetting`, `TestTheMapOpensItsDaysByTheSetting`, `TestTheOverlaysMenuMovesForecastDays` | the Settings row, its save mark and its word; the open and `<`; the menu row, its picker, ←→, space and its saves | 15, 38, 59 | Th, moved |
| Ti | `modes/tty/mapview/map_host_test.go` | `hostConfig`, `words` | `MapForecastDays`, mirrored into `Words` (the map's test host, which mirrors the root's `Config`) | 57, 75 | **new** (the split's test host, 0.19.6 D-109). Optional: Th does not use it |
| G1-G5 | `modes/tty/testdata/` | `model-from-config`, `prefs-saved`, `setup-arrows`, `setup-133x44-maps`, `router-trace` | re-recorded with `-update-golden` | | G1-G5 |
| D1 | `README.md` | the Maps tab's **MAP** list | the Setting, also in the Overlays menu | 246-247 | D1 |
| D2 | `CHANGELOG.md` | an `### Added` entry under the existing `## [Unreleased]` | | 7-12 | D2 |
| D3 | `modes/tty/mapview/doc.go` | the package doc's Overlays-menu paragraph | it lists the OVERLAYS section's rows; the new row joins them. **Added after the leave-one-out**, not run by it; `./modes/tty/mapview` and the doc-symbol tests green with it (`t1-complete-D3-mapview`, `t1-complete-D3-docs`) | 26-30 | **new** (the package doc is 0.19.6's) |

**Counts: 49 rows: 32 code sites (in 16 source files across `platform/config`, `app`,
`app/internal/mapdata`, `modes/tty` and `modes/tty/mapview`), 9 test sites (one optional), 5 goldens, 3
docs. NO GUARD with the finished change's tests: 8 (S1b, S5c, S10ii, Th, Ti, D1, D2, D3). Without a guard
at `e4b7c9b0` (only the change's new or edited tests, or a golden it re-records, see it): 8 more (S10i,
S11, S12b, S12c, S12d, S12f, S12h, Ta), so 16 for a fresh change.** 5 sites are new with the seam (S4a,
S4b, S5a, S6c, Ti) and D3 with the package doc; 21 moved package (S3a; S4c, S4d; S8, S9, S10a, S10b, S10i,
S10ii, S11; S12a to S12h; Tf, Tg, Th). One guard is new since `e57afeaf` and catches a site
the old key had unguarded: `TestOnlyADetailRowReachesSwitchRowsFallThrough` (S12e).

## Leave-one-out

Each row: that one site undone in the finished copy (`bin/t1omit.py <site>`), then, in one `go test`
run, `./modes/tty ./modes/tty/mapview` for a site in either (a `mapview` site can be caught by a root
test, and was: S8, S12b), or `./app ./app/internal/mapdata ./platform/config` for S1, S1b, S3a, S3b,
Td, Te; a compile error shows as `[build failed]` with its first lines. The tree is checked out back to
`complete` and compared ("RESTORED OK" after every row in `runs.log`: 39 of 39).

| Site | What fails, by name and package | Base guard at `e4b7c9b0`? | Run |
|---|---|---|---|
| S1 | compiler: `app/internal/mapdata/feeds.go:168: cfg.MapForecastDays undefined` (`app`, `app/internal/mapdata`) | yes | `t1-omit-S1` |
| S1b | NO GUARD (a comment; `make lint-authoring` not run) | **NO** | `t1-omit-S1b` |
| S2a | compiler: `modes/tty/dashboard_choices.go:27`, `setup_ui.go:208` (`modes/tty`) | yes | `t1-omit-S2a` |
| S2b | compiler: `setup_ui.go:162: unknown field MapForecastDays in struct literal of type UIPrefs` (`modes/tty`) | yes | `t1-omit-S2b` |
| S3a | `TestASavedSettingIsTheSettingAfterARestart` (`app`): `MapForecastDays came back as ; it was saved as lows` | yes (with Td, Te) | `t1-omit-S3a` |
| S3b | the same test, the same message | yes | `t1-omit-S3b` |
| S4a | compiler: `mapview/map_api.go:50`, `map_choices.go:80` (`modes/tty`, `modes/tty/mapview`) | yes | `t1-omit-S4a` |
| S4b | `TestASettingIsSavedAsItIsWhateverSavesIt` (`MapForecastDays was saved as ; on file it is lows`), `TestEveryConfigFieldReachesTheModel` (G1), `TestThePrefsSavedAreTheSettingsInEffect` (G2), all `modes/tty` | yes (with Tb, Tc) | `t1-omit-S4b` |
| S4c | compiler: `map_api.go:50`, `map_boxes.go:755`, `map_choices.go:80` | yes | `t1-omit-S4c` |
| S4d | as S4b, and the new `TestForecastDaysIsASetting` (`mapview`: `the saved word does not read back as the lows`) | yes | `t1-omit-S4d` |
| S5a | `TestASettingIsSavedAsItIsWhateverSavesIt`, G2 (`modes/tty`); new `TestForecastDaysIsASetting` (`saved as ""; want lows`) and `TestTheOverlaysMenuMovesForecastDays` (`mapview`) | yes | `t1-omit-S5a` |
| S5b | `TestASettingIsSavedAsItIsWhateverSavesIt`, G2 (`modes/tty`) | yes | `t1-omit-S5b` |
| S5c | nothing | **NO** (as Walkthrough 6 step 5 says, `docs/extending.md:194`) | `t1-omit-S5c` |
| S6a | compiler: `setup_layout.go:380`, `setup_rows.go:270: undefined: rowMapForecastDays` | yes | `t1-omit-S6a` |
| S6b | `TestEverySettingsRowIsRuledForItsSurface` (`row 39 is in the Settings window and nobody has ruled which surface it belongs to`), `TestEveryChipWordIsRead` (`"Days" for row 39, which is not a picker`), `TestSettingsFocusLineFollowsTheBalancedLayout`; G3, G5 (`modes/tty`) | yes | `t1-omit-S6b` |
| S6b's `mapRow` column alone | `TestEveryArrowRowChangesSomething` (`row 39 (3) does not change on left`), `TestAnArrowOnASavedSettingMarksItForSaving`, `TestDownWalksAGroupAsItIsDrawn` (`↓ from row 38 (line 13) went to row 39, drawn above it (line 4)`), `TestSettingsFocusLineFollowsTheBalancedLayout`; G3 (`modes/tty`) | yes | `t1-omit-S6d` |
| S6c | compiler: `mapview/map_prefs.go:625`, `map_settings.go:152: undefined: RowForecastDays` | yes | `t1-omit-S6c` |
| S7 | `TestEveryPickerNamesWhatItsArrowsChange` (`picker row 39 (group 7) has no words in pickerChipWords: its chips would offer a voice`); G3 (`modes/tty`) | yes | `t1-omit-S7` |
| S8 | `TestEveryArrowRowChangesSomething`, `TestDownWalksAGroupAsItIsDrawn`, `TestSettingsFocusLineFollowsTheBalancedLayout`, `TestSetupGoldenEveryTab` (G4); G3, G5 — all in `modes/tty`, none in `mapview` | yes | `t1-omit-S8` |
| S9 | `TestEveryArrowRowChangesSomething`, `TestAnArrowOnASavedSettingMarksItForSaving`; G3 (`modes/tty`); new `TestForecastDaysIsASetting`, `TestTheMapOpensItsDaysByTheSetting` (`mapview`). Without the case, `SettingArrow` falls to `toggleDetailRow` (`map_prefs.go:647-648`), which answers false for this row | yes | `t1-omit-S9` |
| S9's `.wantTouched()` alone | `TestAnArrowOnASavedSettingMarksItForSaving` (`row 39 moved on left and is not marked for saving: closing Settings would lose it`), `TestEveryArrowRowChangesSomething`; G3 (`modes/tty`); new `TestForecastDaysIsASetting` (`mapview`) | yes | `t1-omit-S9w` |
| S10a, S10b, S12a, S12g | compiler: each is referenced by a later site (`map_api.go:50`, `map_settings.go:152`, `map_prefs.go:626`, `map_boxes.go:581`, `:755`) | yes | by reading, not run |
| S10i | new `TestForecastDaysIsASetting` (`after the row's arrow: the Setting lows true, drawn lows false; want both`) and `TestTheOverlaysMenuMovesForecastDays` only (`mapview`): the Setting moves, what is drawn waits for the next open | **NO** | `t1-omit-S10i` |
| S10ii | nothing: no test looks at the map redrawn after the Settings row's move in Forecast mode (the menu's move redraws anyway, through `menuApplied`, `map_pane.go:1078-1083`) | **NO** | `t1-omit-S10ii` |
| S11 | new `TestTheMapOpensItsDaysByTheSetting` only (`a < flip outlived a close: the map opened on the highs with lows chosen`) | **NO** | `t1-omit-S11` |
| S12b | `TestRouterUpdateIsTheSameUnderRandomMessages` (G5, `modes/tty`: the trace's Overlays-menu frames); `TestTheMenuIsTheHUMLEADsLayout` as edited by Tf; new `TestTheOverlaysMenuMovesForecastDays` (`no row "forecast-days"`). With the tests as at `e4b7c9b0` a missing row passes `TestTheMenuIsTheHUMLEADsLayout` and `TestEveryRegistryTheMenuIsBuiltFromHasItsRow` (the row is in no registry), and G5 holds whatever it was re-recorded with | **NO** (golden only) | `t1-omit-S12b` |
| S12c | G5 (`modes/tty`); new `TestTheOverlaysMenuMovesForecastDays` (`the menu has no Forecast days picker`). `TestEveryBoxIsDrawnOnce` as edited by Tg does not fire: the row, drawn as a box by `menuCellPair`, is a kind Tg skips | **NO** (golden only) | `t1-omit-S12c` |
| S12d | G5 only (`modes/tty`: `router-trace.golden differs … at line 342`): ←→ still move the row; only the pressed chip's blink is lost | **NO** (golden only) | `t1-omit-S12d` |
| S12e | **`TestOnlyADetailRowReachesSwitchRowsFallThrough`** (`mapview`, `map_menu_guard_test.go:70`: `the kinds switchRow's fall-through takes are [menuDetail menuDays]; want only menuDetail`), and new `TestTheOverlaysMenuMovesForecastDays` (space wrote `forecast-days:false` into the saved detail word) | **yes**, new since `e57afeaf` (0.19.6 A-33) | `t1-omit-S12e` |
| S12f | G5 (`modes/tty`); new `TestTheOverlaysMenuMovesForecastDays` (`after →: the Setting lows false, drawn lows false`) | **NO** (golden only) | `t1-omit-S12f` |
| S12h | G5 (`modes/tty`); new `TestTheOverlaysMenuMovesForecastDays` (`the menu saved []; want one save with the lows`) | **NO** (golden only) | `t1-omit-S12h` |
| Ta | `TestEveryConfigFieldReachesTheModel` (G1), `TestThePrefsSavedAreTheSettingsInEffect` (G2): golden only | **NO** for a fresh change | `t1-omit-Ta` |
| Tb | `TestASettingIsSavedAsItIsWhateverSavesIt`: `UIPrefs.MapForecastDays has no value other than its default here` (the derived check) | yes | `t1-omit-Tb` |
| Tc | `TestASettingIsSavedAsItIsWhateverSavesIt`: `MapForecastDays was saved as ; on file it is lows` | yes | `t1-omit-Tc` |
| Td | `TestASavedSettingIsTheSettingAfterARestart` (`app`), the derived check | yes | `t1-omit-Td` |
| Te | the same (`app`): `UIPrefs.MapForecastDays is not handed back to the window here` | yes | `t1-omit-Te` |
| Tf | `TestTheMenuIsTheHUMLEADsLayout` (`mapview`): the hand-listed rows, against the added row | yes | `t1-omit-Tf` |
| Tg | `TestEveryBoxIsDrawnOnce` (`mapview`): `the box "Forecast days" is drawn 0 times` | yes | `t1-omit-Tg` |
| Th | nothing: both packages pass with every production site and no new test | **NO** | `t1-omit-Th` |
| Ti | nothing: no test builds the map from `hostConfig.MapForecastDays` | **NO** (optional) | `t1-omit-Ti` |
| G1-G5 | each its own test: `TestEveryConfigFieldReachesTheModel`, `TestThePrefsSavedAreTheSettingsInEffect`, `TestEveryArrowRowsOutcomeIsPinned`, `TestSetupGoldenEveryTab`, `TestRouterUpdateIsTheSameUnderRandomMessages` (the change before re-recording; nothing else failed) | yes, but a golden re-recorded without its site records the wrong frame | `t1-before-goldens` |
| D1 | nothing reads README's list (grep of `_test.go` for `README`: none reads the MAP list) | **NO** | by grep |
| D2 | nothing reads `CHANGELOG.md` | **NO** | by grep |
| D3 | nothing reads the package doc's prose (`TestEveryFileIsInItsPackagesMap` reads its file table) | **NO** | by reading, not run |

The complete change: `modes/tty` **ok** (`t1-complete-tty`), `modes/tty/mapview` **ok**
(`t1-complete-mapview`), `app`, `app/internal/mapdata` and `platform/config` **ok** (`t1-complete-app`);
with D3, `modes/tty/mapview` **ok** and the doc-symbol tests of `cmd/watchpost`,
`TestExtendingNamesRealSymbols` and `TestWhereThingsHappenNamesRealSymbols`, **ok**. `cmd/watchpost` as
a whole was not run (its journey tests run the program).

## The docs that route a junior to each site on `e4b7c9b0`

| Sites | Route | Gap |
|---|---|---|
| S1, S1b | Walkthrough 6 step 1 (`docs/extending.md:190`) | routed |
| S2a, S2b | step 2 (`:191`) | routed |
| S3a, S3b | step 3 (`:192`): `app/internal/mapdata/feeds.go`, "a map Setting's line is in the map data's `mapConfig`, which `Feeds.FillConfig` calls", and `setUIHook` | routed (the midpoint's `:191`, which named `ttyConfig`, is fixed) |
| S4a-S4d | step 4 (`:193`): `Words`, `mapWordsOf`, `mapChoices`, `mapChoicesOf`, files `modes/tty/dashboard_choices.go` and `modes/tty/mapview/map_choices.go` | routed |
| S5a-S5c | step 5 (`:194`): `Saved` in `modes/tty/mapview/map_api.go`, `uiForSave`, the mirror in `applyUISaved` ("nothing" fails) | routed |
| S6a-S6c | step 6 (`:195`), `modes/tty/mapview/map_rows.go` "in the same order"; the scope "is ruled, not chosen" (`:204-206`) | routed; the scope needs a ruling |
| S7 | step 7 (`:196`) | routed |
| S8 | step 8 (`:197`): "a map Setting is a `mapRow` in `modes/tty/mapview/map_settings.go`, on its `Row`, in the order the tab shows it" | routed |
| S9 | step 9 (`:198`): "a case in `SettingArrow` (`modes/tty/mapview/map_prefs.go`), on its `Row`, calling its own `cycle…`" | routed; but "**The `cycle…` ends with `d.uiTouched()`**" is the UI Setting's form: a map cycle has no Dashboard and ends with `mm.wantTouched()` (`cycleQuakeFeed`, `map_prefs.go:379-382`), which the root applies (`observer_map.go:124-125`) |
| S10a, S10b | step 9's "its own `cycle…`" for a map Setting; where it goes is not said (the quake feed's is in `map_prefs.go:379`, the temperature source's toggle in `map_temp.go:202`) | partly |
| S10i, S10ii | none: nothing says a Setting the map draws by must also move what is drawn | **NONE** |
| S11 | `docs/where-things-happen.md:24` ("The map opens"): `modes/tty/observer_map.go:toggleMap` and `modes/tty/mapview/map_pane.go:Opened`. Walkthrough 6 never covers a Setting applied when the map opens | the flow map names the function; **NONE** in a walkthrough |
| S12a, S12b, S12e, S12f | Walkthrough 6's "A map Setting that is also an Overlays row" (`docs/extending.md:213-220`): `menuPreset` "in `overlayRows`, `modes/tty/mapview/map_boxes.go`", "a `rowKind` with a case in `chooseOnRow` for ←→ and one in `switchRow` for space", the Setting's own function shared with the Settings row, `wantTouched` and `wantDirty`. `where-things-happen.md:25`, `:29` name `handleOverlaysKey` and `overlayRows`; `mapview/doc.go:26-29` the menu's sections | routed (was NONE at `e57afeaf`) |
| S12c, S12d | not named. `menuRowLine` and `hasChoice` are found by reading `menuPreset`'s other cases in the same file (`map_boxes.go:750-751`, `:849`). The rule that the row is the app's picker: `mapview/doc.go:14-15`, `modes/tty/doc.go:45-46`, `docs/architecture.md:103` (the D-147 controls, `0.18.0 D-147` resolves) | partly, by code from a named symbol |
| S12g | the compiler | — |
| S12h | **NONE.** The paragraph says the menu's `wantDirty` is what "`menuApplied` saves at once" (`:217`); `menuApplied` runs only past `overlaysMenuKey`'s comparison of three fields (`map_pane.go:1065`), which no doc names. The detail level, the paragraph's model, is already one of the three, so following the model never shows the step | **NONE**; the new test or G5 guards it |
| Ta-Te | step 10 (`:199`), each fixture named | routed |
| Tf, Tg | none; the failing tests name themselves (`map_menu_test.go` is in no doc) | NONE (the guard routes) |
| Th | step 10 asks for the fixtures; the paragraph (`:219-220`) names `TestTheMenusDetailRowStepsTheLevel` and `TestTheDetailLevelIsASettingAndReachesTheMap` as what holds the two rows to one value: the models for the menu's test. Nothing for the open | partly |
| Ti | none | NONE (optional) |
| G1-G5 | step 10 (`:199`): `model-from-config`, `prefs-saved`, `setup-arrows`, "`setup-133x44-maps` for a map row", `router-trace` (measured: exactly these five) | routed |
| D1 | step 10: "A map Setting also joins README's **MAP** list … in the order the tab draws it. … README's list: nothing" | routed (was NONE at the midpoint) |
| D2 | `docs/extending.md:32-33` | routed |
| D3 | none: no step says the package doc lists the menu's rows | **NONE** |

IDs met on the route, through `06_docs/ids.md` (`<scratch>/kb9/bin/idsin.py`): Walkthrough 6's
`0.19.6 D-25`, `0.19.5 D-33`; the map files' `0.18.0` citations (`D-147`, `D-141` to `D-146`, `U2-39`,
`D-94`, `D-97`, `D-122`) each resolve to one row. Unresolved: **the bare D-IDs in `setupRowID`'s map rows**
(`modes/tty/setup_rows.go:135-151`, where S6a is inserted): `D-83`, `D-93`, `D-100`, `D-114`, `D-120`,
`D-122` resolve to four or five releases each, `D-187`, `D-190`, `D-192`, `D-202`, `D-207` to two; the
rule is to take the release from `git log` (`where-things-happen.md:147-150`), which a `git archive`
copy has none of. "design MS-1", "MS-4", "MS-6" (`map_choices.go:4`, `map_rows.go:3`,
`observer_map.go:181`, `mapview/doc.go:4`): the MS family has no row in `ids.md` and no row in
`where-things-happen.md`'s prefix table (`:154-162`). `P10-04` (`docs/extending.md:195`) resolves through
that prefix table to `06_docs/code-standards.md`, not through `ids.md`.

## Found along the way (at `e4b7c9b0`)

1. **Walkthrough 6 step 9's save mark is the UI's.** "The `cycle…` ends with `d.uiTouched()`"
   (`docs/extending.md:198`) cannot be written in `mapview`; the map's form is `wantTouched`
   (`map_model.go:230-232`). The guard (`TestAnArrowOnASavedSettingMarksItForSaving`) names the omission
   correctly (`t1-omit-S9w`).
2. **The menu's save step is undocumented.** `overlaysMenuKey`'s change test (`map_pane.go:1065`) lists
   the fields a menu move can change; a new menu-moved Setting must join it (S12h). Only the router
   trace golden and the change's own test see it missing.
3. **A name already taken.** `forecastDays` is a constant, the seven days Forecast mode steps through
   (`modes/tty/mapview/map_temp.go:162-164`). The Setting's helpers must avoid it; a junior naming them
   after the task ("Forecast days") meets a compile error or, worse, a misleading neighbour.
4. **The Overlays menu's layout test still hand-lists its rows** (`map_menu_test.go:54-63`), so an added
   row fails it until edited (Tf) and a missing one passes it. 0.19.6 A-33 added two derived guards
   (`map_menu_guard_test.go`): one per registry row (`:19`), which a row in no registry escapes, and the
   fall-through guard (`:54`), which now catches S12e (the old key's finding 3, fixed).
5. **The menu row's layout is the HUM LEAD's.** 0.18.0 D-141 and U2-39 rule the menu's order
   (`map_boxes.go:525`, `:550`); a new row is a ruling to ask for, which no doc says. Shown in Radar mode
   as well as Forecast mode, the row moves a Setting with nothing visible changing there (0.18.0 U1-42's
   "a switch that seems to do nothing reads as broken"); Forecast mode alone is a choice to ask about.
6. **`setupTable` reaches P10-04's limit** with this row (60 code lines of 60,
   `06_docs/code-standards.md:349-352`); the next row needs the route that section names. UNVERIFIED
   (`make p10` not run).
7. **README's Overlays screenshot goes stale.** Its alt text lists the menu's groups (`README.md:210`);
   the PNG is not regenerated by any test.
8. **The map package doc and the as-built map list the menu's sections** (`mapview/doc.go:26-29`;
   `06_docs/02_features/observer-maps/03-architecture-design/as-built-map.md:31`): D3 updates the first;
   the as-built is a record and was left.
