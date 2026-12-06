---
title: "0.19.6 BUILD-exit red team"
date: 2026-12-04
phase: BUILD
sev: SEV-0
status: "Every finding dispositioned: seventeen forks ruled D-128 to D-144, D-145 and D-146 on the fixes; the agent's fixes and dispositions A-113 to A-120, for veto"
---

# 0.19.6 BUILD-exit red team

Five blind, read-only reviewers were each sent `06_docs/red-team-brief.md`'s template, with
`git diff e57afeaf..f50d4938` as the scope. The four standing axes were joined by RR, regression
and performance risk, as at DISCOVER and PLAN. The briefs named the release's purpose (D-1,
verbatim), the record to read first, and that the hosted run on `f50d4938` was still in progress.
Reviewers could run single `go test`s at a low priority and the cheap gates, but never a gate run or
a sweep. Their reports are filed whole in `reviewer-notes/build-*.md`. Each reviewer's harness
refused it a file write, so each report came back as text and was filed as it came.

| Axis | Report | Verdict | Critical | Important | Minor |
|---|---|---|---|---|---|
| CQ, code quality | `build-CQ-code-quality.md` | ship to REVIEW | 0 | 8 | 15 |
| RR, regression and performance risk | `build-RR-regression-performance.md` | ship to REVIEW, CI on `f50d4938` green | 0 | 1 | 10 |
| PH, project hygiene | `build-PH-project-hygiene.md` | do not ship | 1 | 5 | 5 |
| DQ, docs quality | `build-DQ-docs-quality.md` | do not exit BUILD as recorded | 1 | 8 | 8 |
| BQ, business quality | `build-BQ-business-quality.md` | do not ship; go to REVIEW | 0 | 6 | 7 |

**What they agree on.** No reviewer found a behaviour defect. The goldens and the router trace are
byte-identical, the closing sweep lost nothing, and five platforms are green. What the five found is in
the release's scorecard and its release path:
- an M3 figure reported met that is missed;
- M4's and M5's results unreported or unclear;
- a release workflow that could not pass its own gate at the tag;
- an exit gate that could not see a lost platform;
- a required reading three days behind the record.

The hosted run on `f50d4938` finished green on all five platforms after the reviews (run 47439556856).

## The claims the agent checked before ruling

Each of these decides a fork or a disposition. Each was reproduced on the tree, not taken from the
report:

- **DQ-1.** `tools/graph/figures.go:areas` counts `mapview.Hooks` and not `mapview.Env`. Counted with
  `Env`, the map's reach is 32, reproduced in scratch. The 17 it reported are all hook fields, and at
  `e57afeaf` the hooks were `Config` fields in the model's files.
- **DQ-5.** The map's reach by type can only read 0. Counted on the root's seam file it is 35,
  reproduced in scratch.
- **DQ-4, BQ 1.2, PH P-3.** The six files over 1,000 lines grew as the reports say, checked against
  `e57afeaf` through the renames.
- **PH P-1.** `.github/workflows/release.yml` had no toolchain step. `ci.yml` and `mutant-sweep.yml`
  each had their own copy.
- **CQ-18.** `tools/internal/hostedci/hostedci.go:Green` passed any job that succeeded or was skipped,
  and read no step.
- **RR F1.** At `e57afeaf`, `TestTheMapIsDrawnInUpdate` ran `View()` with the recorder on; at
  `f50d4938` it ran 5 of the 16 methods the frame calls.
- **CQ-6.** `app/internal/deck/hooks.go:keptRadio` read the model only to call `WithRadioPrefs`.

## The forks, ruled one at a time

| Ruling | Finding | Answer |
|---|---|---|
| D-128 | M3's map reach, `Env` uncounted (DQ-1) | A: count both; 32 against 23, MISSED |
| D-129 | The hub's fan-in, 41 against D-41's 40 (CQ-6, BQ 1.1, DQ-3) | B: CQ-6's change; the fan-in reads 40, D-27's blind spot beside it |
| D-130 | M5's file length, six files grew (DQ-4, BQ 1.2, PH P-3) | B: the four production files shrink in REVIEW; a check from then on |
| D-131 | M4 at 1 of 4 (BQ 1.3, DQ-9) | A: MISSED at the first attempt; REVIEW traces four tasks and a fresh one |
| D-132 | A-96 against R1 (BQ 1.5, PH P-8) | A: R1's exception, with D-120's; both in the CHANGELOG |
| D-133 | The union test after SHIP (CQ-3) | A: retired at SHIP |
| D-134 | The toolchain on a clean clone (PH P-2, P-1) | A: `make toolchain`, the docs, one script for every workflow |
| D-135 | Windows' privacy step fails in silence (BQ 2.1, RR F11) | A: silent as Unix's; F-243 for 0.19.7 |
| D-136 | The map's reach by type reads 0 (DQ-5) | A: counted through the seam; 35 against 40 |
| D-137 | `race` before the lints (BQ 4.1) | A: the fast gates first |
| D-138 | `SaveLast` and `Led` keep an order no user sees (CQ-8) | A: kept through SHIP; F-244 |
| D-139 | Timer durations unpinned (RR F3) | A: the trace carries them |
| D-140 | M1's "no rise" on darwin/arm64 alone (RR F9) | A: stated as darwin's; F-245 |
| D-141 | The brief and plan before D-116 (BQ 3.2, DQ-12, PH P-5) | A: amended, the delta shown first |
| D-142 | Names (CQ-11, CQ-12) | `runshare`, `WireRadio`, `SavesFirst`; `frame` kept with a vocabulary row |
| D-143 | The shared lock's checker (CQ-7) | A: rebuilt on `go/types` in 0.19.7; F-246 |
| D-144 | The required reading's layout (CQ-1, DQ-2, DQ-10, BQ 3.1, PH P-5) | A: the current state first, the history below |
| D-145 | D-129's new function took the deck's P10 density under its floor | B: a real nil check on the player `keptRadio` dereferences |
| D-146 | D-134's toolchain step as a Go command, a new package under P10-05's default | A: `tools/toolchain` ratified at 0.75 over 4 |

## Every finding, and what became of it

Findings that more than one reviewer raised are grouped under one row, with every source cited.
"REVIEW" means the item rides with REVIEW's move commits (A-120). D-147 then moved every such item, and D-130's shrinks and the baselines, into BUILD's remediation batch: `red-team-remediation.md` is its red team and its dispositions.

| Finding | Reviewers | Severity | Disposition |
|---|---|---|---|
| Release workflow cannot pass its gate | PH P-1 | Critical | Fixed: `tools/toolchain` in every workflow; `TestEveryWorkflowRunsTheGatesOnTheOneToolchain`, seen failing on the old `release.yml` (D-134) |
| Map reach leaves out `Env` | DQ-1 | Critical | D-128; the tool counts both; 32, MISSED |
| `cistate` blind to legs and the full tier | CQ-18 | Important | Fixed (A-115) |
| Frame library guard narrowed, logged as not | RR F1 | Important | Fixed; the two log rows corrected (A-118) |
| Fan-in target three ways; 41 against 40 | CQ-2, CQ-6, BQ 1.1, DQ-3 | Important | D-129; 40 written everywhere |
| `make graph` never ratchets | CQ-4, PH P-6, BQ 1.1 | Important | Baselines re-recorded at REVIEW's close (A-120) |
| M5 file length unmeasured, broken | DQ-4, BQ 1.2, PH P-3 | Important | D-130 |
| M4's status unclear | BQ 1.3, DQ-9 | Important | D-131 |
| Newcomer docs miss the new packages | BQ 1.4 | Important | Rows and vocabulary added; `TestEveryPackageOfTheTwoTreesHasARow`, seen failing on three |
| A-96 an A-row against R1; CHANGELOG | BQ 1.5, PH P-8 | Important | D-132; CHANGELOG under Security and Fixed |
| Required reading stale | CQ-1, DQ-2, BQ 3.1, PH P-5 | Important | D-144 |
| Clean clone fails on a system Go | PH P-2 | Important | D-134 |
| F-138 and F-108 point at the wrong place | PH P-4 | Important | F-108 to `:84`; F-138 closed by CQ-22's fix |
| Union test after SHIP | CQ-3 | Important | D-133 |
| Two Want appliers, nothing holds them equal | CQ-5 | Important | A parity test in REVIEW (A-120) |
| Shared-lock checker hand-built | CQ-7 | Important | D-143 |
| Eleven `mapview` exports with no reader | CQ-9 | Important | Unexported in REVIEW, the guard widened (A-120) |
| As-built undercounts the deck's funcs | DQ-6 | Important | Seven named |
| "Kept in step" claims more than its test | DQ-7 | Important | The sentence says what the test holds |
| No blind spots beside B9's figures | DQ-8 | Important | Stated in the build report's figures |
| Reach by type can only be 0 | DQ-5 | Important | D-136 |
| SaveLast / Led | CQ-8 | Minor | D-138 |
| Pass-throughs | CQ-10 | Minor | REVIEW (A-120) |
| `run`, `Dress`, `Led`, `frame` | CQ-11, CQ-12 | Minor | D-142 |
| Want comments promise an order | CQ-13 | Minor | Fixed: "one fixed order", listed |
| gcprobe comment contradicts its code | CQ-14 | Minor | Fixed: the comment says what `check` returns |
| Batch history in comments | CQ-15 | Minor | Six rewritten; the lint pattern joins F-137 (A-119) |
| `CycleIn` panics on an empty list | CQ-16 | Minor | Fixed, tested (A-119) |
| `applyMapWant`'s second step unasserted | CQ-17 | Minor | Declined: a check whose recovery is the code's own raises density only (A-119) |
| benchpair reads a bad delta as 0 | CQ-19 | Minor | Fixed (A-119) |
| Killer lookup loses its status | CQ-20 | Minor | Fixed (A-119) |
| Verifiers pass on nothing | CQ-21 | Minor | `mutant-scoped` fixed; the commit tier's empty run is D-38's; `killerMoved` declined (A-119) |
| A UAT test skips its proof point | CQ-22 | Minor | Fixed: `t.Fatal`; F-138 closed |
| Windows' leg green over skipped gates | CQ-23 | Minor | F-249 |
| Timers, keys outside the alphabet, `say` | RR F3 | Minor | D-139 for timers; the other two named in REVIEW's inputs |
| Instrument-only CAUGHTs | RR F4 | Minor | F-247 |
| "None lost" hides D-82's 41 | RR F5 | Minor | The figure says "none lost beyond D-82's" |
| Wall time on n = 1 | RR F6 | Minor | A second quiet run at REVIEW's close (A-120) |
| "Startup" is inits | RR F7 | Minor | Said so; F-248 |
| `MemoStats` exports its mutex | RR F8 | Minor | REVIEW (A-120) |
| M1 darwin-only | RR F9 | Minor | D-140 |
| gcprobe never runs on Windows | RR F10, BQ 2.2 | Minor | F-240 given 0.19.7 |
| Windows DACL errors discarded | RR F11, BQ 2.1 | Minor | D-135 |
| A stash before B5 | PH P-9 | Minor | Kept, noted in the build log (A-120) |
| README's gate paragraph before D-38 | PH P-7 | Minor | Restated |
| `./app` in the platform seam's comment | PH P-10 | Minor | `./app/...` |
| Unfiled run logs; "seven" equivalents | PH P-11 | Minor | "five"; the key's run log and outputs filed beside it |
| M6 / `make p10` missing for B9 | BQ 1.6 | Minor | In B9's closing entry |
| Scope grew, brief not amended | BQ 3.2, DQ-12 | Minor | D-141 |
| M2 not like for like | BQ 3.3 | Minor | Stated in the build report |
| `race` before the lints | BQ 4.1 | Minor | D-137 |
| Real cost against the estimate | BQ 4.2 | Minor | In the build report, for REFLECT |
| Plan's B9 row and gate count | DQ-11 | Minor | D-141 |
| "ten" for eleven | DQ-13 | Minor | Corrected |
| 0.16.0's reading rewritten | DQ-14 | Minor | Old paths restored, the new beside them |
| Bare D-147 | DQ-15 | Minor | "0.18.0 D-147" |
| Drawings against `go list` | DQ-16 | Minor | Dotted test-only edges drawn |
| `Makefile:35-41` | DQ-17 | Minor | `Makefile:race`'s note |
