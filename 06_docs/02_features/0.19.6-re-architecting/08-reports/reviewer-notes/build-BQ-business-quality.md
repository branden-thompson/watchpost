# BUILD red team, BQ: Business Quality (0.19.6 BUILD exit, HEAD `f50d4938`)

Scope: `git diff e57afeaf..f50d4938`, read against the brief (M1 to M7, R1 to R9), the plan, the rulings, the as-built page and the build log. Run read-only at HEAD: `make tree-free` (free), `make p10` (0 live, 0 unmatched, 0 unratified; 22 density rows at or over their floors), `make graph` (OK, 11 figures, hub fan-in 41), `make lint-authoring` (green). The tree was clean after each run.

## 1. Does the work meet the requirement that was written down, or the one that was remembered?

The structural work meets what was written. The split matches the brief's scope and the plan's layout. The compiler holds every boundary that `as-built-packages.md` claims. `Dashboard` has 374 methods in 37 files, the map's reach is 17 and 0 by type, Settings' reach is 82 and the console's is 0. Five measures the brief wrote down were measured against what was remembered, or not measured at all.

**1.1 M3 is gated against `e57afeaf`, not against D-27's targets. Hub fan-in misses its target with no ruling, and the target's own number differs across the record.** `tools/graph` fails only when a figure rises above its baseline, and that baseline is `e57afeaf`'s. So fan-in at 41 passes, and so would 69. D-41 ruled the target at 40. The build log says "at most 39", and the plan's ratified table still reads 69 to 39. The log's answer to the miss is "for REVIEW". No D-row and no follow-up records it. Because the baseline never ratchets, Settings' reach could return from 82 to 102 and the gate would stay green.
- Severity: Important
- Evidence: `tools/graph/main.go:221`, `02-analysis/rulings.md:64`, `04-development/build-log.md:3631`, `04-development/implementation-plan.md:407`
- Simplify/Delete? N
- Action: put the miss (41 against 40) to the HUM LEAD: accept it with a reason, or cut the one or two files. Correct 39 to 40 in the log and the plan. Re-baseline `make graph` to the close's figures.

**1.2 M5's file-length rule (P2-11) has no instrument, and four files over 1,000 lines grew.** The brief requires that "no file passes 1,000 lines that is under it today, and none over it grows". No plan item, gate or log entry measures it. At HEAD against `e57afeaf`:
- `modes/tty/console/broadcaster.go` has 1,762 lines, up from 1,646.
- `app/internal/deck/radio.go` has 1,371, up from 1,346.
- `modes/tty/mapview/map_pane.go` has 1,708, up from 1,694.
- `modes/tty/setup.go` has 1,024, up from 1,021.

Three of the large files shrank (`dashboard.go`, `router.go` and `map_boxes.go`).
- Severity: Important
- Evidence: `01-objectives/project-brief.md:73`, `modes/tty/console/broadcaster.go:1`
- Simplify/Delete? N
- Action: the HUM LEAD rules on the four files (an exemption, or a split in REVIEW). Add the check to `make graph`.

**1.3 M4's first trace on the new layout scored 1 of 4. The fixes were aimed at those four tasks, and nothing re-checked them.** The target is "4 of 4 pass first time; a fail is fixed before SHIP or ruled". B9's trace, the plan's REVIEW input, scored 1 of 4, with T2 passing. A-109 and D-126 then fixed exactly the routes, comments and IDs that the four tasks met. No trace has confirmed the fixes, and the "first time" half can no longer be met. A REVIEW re-run of the same four tasks would measure the fixes, not traceability in general, which is the gaming M5 exists to prevent.
- Severity: Important
- Evidence: `08-reports/m4-b9.md:5`, `01-objectives/project-brief.md:72`, `04-development/build-log.md:3501`
- Simplify/Delete? N
- Action: record the miss as missed. Ask the HUM LEAD whether REVIEW re-traces the four tasks plus one fresh task the fixes never saw.

**1.4 The documents a newcomer reads first do not name the new packages.** README's "Start here" sends the reader first to `docs/architecture.md`. That page's package map has no row for `modes/tty/mapview`, which at 11,701 lines is the second-largest package of the two trees. The map still sits under `modes/tty`, described as "the map pane", and the diagram's `app` node still holds the deck (`docs/architecture.md:43`). M5 requires "every new package has a vocabulary row". The vocabulary has none for `mapview`, `mapdata`, `frame`, `controls` or `run`. Its `deck` row still defines the package as "the radio player's controller", though the package now holds the whole shared deck. No test holds the page's table to the package list.
- Severity: Important
- Evidence: `docs/architecture.md:100`, `docs/where-things-happen.md:109`, `README.md:625`
- Simplify/Delete? N
- Action: add the `mapview` row and correct the `modes/tty` row. Add vocabulary rows for the five packages. Add a check that every package under the two trees has a row.

**1.5 R1 has an exception the agent issued to itself, and neither behaviour change is in the changelog.** R1 says a change that alters output "is a regression in 0.19.6, not a ruling candidate". A-96 changes what the Status window shows on every platform: a failure in the same clock tick as an answer now reads FAIL, not OK. The change looks correct, and its test was seen failing first. But it is an A-row recorded "For veto", and D-119 does not reach a change of output on Unix. D-120 (the owner-only DACL on Windows) is ratified. Neither change is in the changelog's `[Unreleased]` section, which carries only the Go floor.
- Severity: Important
- Evidence: `modes/tty/status_sources.go:189`, `02-analysis/rulings.md:254`, `CHANGELOG.md:5`, `app/internal/deck/seen_store.go:149`
- Simplify/Delete? N
- Action: put A-96 to the HUM LEAD as a D-row, an R1 exception with its reason. Add both changes to `CHANGELOG.md`.

**1.6 M6's summary at the batch's close is missing for B9.** The brief requires a `make p10` summary in each batch's log. B9 changed three tools, and its entries carry no `make p10` line. My run at HEAD is clean.
- Severity: Minor
- Evidence: `01-objectives/project-brief.md:74`, `04-development/build-log.md:3666`
- Simplify/Delete? N
- Action: record B9's `make p10`, M5's figures and M6's figures in a "B9 closed" entry, as B1 to B8 did.

## 2. What does the user lose if this ships as it stands?

On Unix, I found nothing. The goldens and the traces hold, and their changes are ruled (D-67, D-77 to D-82). The paired wall time is OK in both pairs, with a geomean about 1.7 % faster (`build-log.md:3605-3611`). Startup is flat. The binary is 0.52 % larger, which is recorded and inside P-11. The pins hold. Windows' higher allocation budgets match `e57afeaf` on Windows and are recorded (D-125, F-242).

**2.1 On Windows, a failure to protect a private file is discarded in silence.** Both call sites throw `OwnerOnly`'s error away. D-120's own strongest counter is a shared folder. A volume that refuses the DACL leaves the files readable to others, with no warning and no test of the failure path.
- Severity: Minor
- Evidence: `app/internal/deck/seen_store.go:149`, `app/internal/deck/radio.go:1278`
- Simplify/Delete? N
- Action: report the failure once through the existing diagnostics, or have the HUM LEAD ratify the silence.

**2.2 D-116's text is partly unmet: no CI leg compares the Windows compiler's decisions.** D-116 says gcprobe holds each platform to its own baseline, and "a platform with none fails". As built, the baseline for windows/amd64 is compared by nothing. That is a consequence of D-119, written down only as A-98 and as F-240, and F-240 names no release in which it becomes due.
- Severity: Minor
- Evidence: `02-analysis/rulings.md:139`, `06_docs/follow-ups.md:109`
- Simplify/Delete? N
- Action: present it to the HUM LEAD at REVIEW as part of D-116 left unmet. Give F-240 a release.

## 3. What was cut, and is the cut recorded where the next reader will find it?

The planned cuts are recorded where they belong: F-228 to F-231 (D-2), F-236, F-237, F-241 and F-242. The cuts BUILD made without a plan (1.1 to 1.3) are recorded nowhere a reader would find them.

**3.1 The required reading is stale at BUILD's exit.** Its Phase row says "B9 … is next", but B9's sweep has run and its record is promoted. "The rules that cost something" has no word of D-116's ship condition (all five platforms green). It also says nothing of the Windows work, the two behaviour changes, M4 at 1 of 4, or the fan-in miss. This is the document REVIEW, and every session after a compaction, reads first.
- Severity: Important
- Evidence: `00-REQUIRED-READING.md:24`, `00-REQUIRED-READING.md:37`
- Simplify/Delete? N
- Action: close B9 in the Phase row. Add D-116 to the rules. Add a "BUILD left open" list: 1.1 to 1.5 and F-240.

**3.2 The scope grew, but the brief and the plan were not amended.** The plan says it touches no package outside `modes/tty` and `app`, and M7 asks for CI "on both systems". D-116 to D-125 then added three platforms and a new package, `platform/private`, and D-126 and D-127 added tool work. All of it is ruled, but it appears only in the rulings and the log.
- Severity: Minor
- Evidence: `04-development/implementation-plan.md:451`, `01-objectives/project-brief.md:75`, `platform/private/private.go:1`
- Simplify/Delete? N
- Action: amend the brief (as D-18 did) with D-116's scope and M7's five platforms.

**3.3 M2's closing figure is not comparable.** The closing sweep ran on GitHub's runners, 4,423 s on the final dispatch, while A-3's 3,976 s was taken on the local machine. So M2 cannot say what the split saved, and the log does not say why.
- Severity: Minor
- Evidence: `04-development/build-log.md:3636`
- Simplify/Delete? N
- Action: state that the two figures are not like for like, or record the comparison as not measured.

## 4. Is there a cheaper way to get the same outcome for the user?

**4.1 `verify` runs `race` before `lint` and `lint-authoring`, so a fault found in seconds costs a full gate.** In B9 alone, four gate runs failed this way, at 2,009 s, 1,819 s, 1,580 s and 1,514 s. The causes were a bare citation, a ruling row with no symbol, staticcheck's QF1001, and eleven citations without their release. Across the branch, `06_docs/verify-runs.md` records 44 failed `make verify` runs, 20.6 hours of machine time.
- Severity: Minor
- Evidence: `Makefile:340`, `04-development/build-log.md:3451`, `:3560`, `:3562`, `:3564`
- Simplify/Delete? Y
- Action: recommend to the HUM LEAD that `lint`, `lint-authoring` and the record tests run before `race`. That is a reorder, not a new gate.

**4.2 The release's real cost is not recorded against its estimate.** The brief priced the gate at about 12 hours and the plan at about 16. `06_docs/verify-runs.md` on this branch shows:
- 71 green and 44 failed `verify` runs, about 94 hours;
- 13 `verify-full` runs, about 22 hours.

That is roughly seven times the estimate, before the sweeps and hosted CI. Neither the log nor the required reading states it, and 0.19.7 will be priced from this record.
- Severity: Minor
- Evidence: `01-objectives/project-brief.md:22`
- Simplify/Delete? N
- Action: state the actual cost against the estimate in REVIEW's inputs, broken down by cause, for REFLECT.

## Verdict

**Do not ship as it stands. Go to REVIEW.** The code is sound. I found no user-facing regression on Unix, and the instruments behind that claim are strong. What the release cannot yet defend is its own scorecard:
- three measures the brief wrote down are missed or unmeasured, and none is ruled (M3's fan-in, M4's first-time pass, M5's file length);
- one behaviour change rests on an A-row against R1's explicit bar;
- the documents a newcomer opens first do not show the new layout, which was the point of principle 2.

Each item is a ruling or a short edit, not a rebuild. **Fix first: 1.1.** Re-baseline `make graph` to the close's figures and put the fan-in miss to the HUM LEAD.
