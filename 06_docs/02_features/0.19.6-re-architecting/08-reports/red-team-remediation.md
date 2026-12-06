---
title: "0.19.6 BUILD remediation red team"
date: 2026-12-05
phase: BUILD
sev: SEV-0
status: "Every finding dispositioned: eight forks ruled D-153 to D-160; the agent's fixes A-124, for veto"
---

# 0.19.6 BUILD remediation red team

D-147 kept BUILD open for the work its first report had put in REVIEW, and asked for a red team on that
change set alone. Five blind, read-only reviewers were each sent `06_docs/red-team-brief.md`'s template,
one axis each, the four standing axes and RR. The scope was `git diff --cached 30ab9416`: the four
remediation commits and the staged fifth, D-130's shrinks. The briefs named the release's purpose (D-1,
verbatim), D-147's ruling, and the rulings that govern the batch, and said a gate run was in flight, so
nothing could run in the repository. Their reports are filed whole in `reviewer-notes/remediation-*.md`.

| Axis | Report | Verdict | Critical | Important | Minor |
|---|---|---|---|---|---|
| CQ, code quality | `remediation-CQ-code-quality.md` | ship, after one fix | 0 | 3 | 20 |
| RR, regression and performance risk | `remediation-RR-regression-performance.md` | do not ship until F1 is fixed | 0 | 1 | 3 |
| PH, project hygiene | `remediation-PH-project-hygiene.md` | ship, PH-2 and PH-3 to the HUM LEAD first | 0 | 2 | 8 |
| DQ, docs quality | `remediation-DQ-docs-quality.md` | do not ship until F9 is fixed | 0 | 1 | 14 |
| BQ, business quality | `remediation-BQ-business-quality.md` | ship, once F1 is ruled | 0 | 2 | 4 |

**What they agree on.** No reviewer found a behaviour defect. Every split is a pure move, checked line
for line by four of the five; every rename is a token rename; all 1,071 mutant anchors apply. What they
found is in the instruments and the record:
- an A-row declining two items the HUM LEAD's D-147 had ruled into the batch;
- `make p10`, the batch's own subject, still blind to one module, capped, and not pinned to a version;
- the new file-length check able to catch mutants the way the union did before D-84;
- counts, pointers and comments the batch got wrong.

**For the HUM LEAD, not a finding (BQ §1).** D-130 was met by splitting files, not by removing lines:
`broadcaster.go` and `broadcaster_card.go` hold 1,776 lines between them, against 1,762 before.

## The claims the agent checked before ruling

- **BQ F1.** D-147's option A put CQ-10 and RR F8 in BUILD; A-121 (2) and (3) declined both, with no
  follow-up row. True: D-153.
- **PH-2.** a2dh's report says `nested-modules SKIPPED: tools/graph`, and `tools/p10floor` let it pass.
  Uncapped with the harness's linters, `tools/graph` holds seven tables and one function over the
  complexity limit: D-154, D-159.
- **CQ Q9 (sizes).** 21 ledger rows say a function is "held at" its `e57afeaf` figure, and nothing
  compared the figure: a row matches by symbol. True: A-124 (2).
- **PH-3, CQ Q9 (blind legs).** A leg that reads one finding passes `p10floor`. It does not pass
  `make p10`: `scripts/quality/p10-unmatched.sh`, which runs first, read 270 in-scope rows matching
  nothing on a planted report with the golangci-lint findings stripped. staticcheck's three findings
  are all outside the diff, so nothing held that leg. A-124 (1).
- **F-251.** golangci-lint read 115 findings across nine linters against 187 package-level tables in
  the tree: the caps were hit. D-158.
- **DQ F11, PH-8.** The map's measured set grew by 20, not 12: the split took `map_pane.go` under git's
  50% similarity, so all its functions count as changed. Reproduced by hunk overlap: 15 + 3 + 2. D-157.
- **RR F1.** `scripts/quality/mutant-verdicts.sh` skipped the union alone; mSC3 adds two lines to
  `router.go`, held at its length. A-124 (3).
- **DQ F3, PH-7.** `setup.go` is 970 lines, `tools/gcprobe/main.go` 936, `gates_test.go` 759, measured
  on the index. And gcprobe's `main.go` was 765 at B0, 1,272 at `30ab9416`, 1,294 after A-122 (DQ F4).

## The forks, ruled one at a time

| Ruling | Finding | Answer |
|---|---|---|
| D-153 | CQ-10's pass-throughs and RR F8's mutex, declined by an A-row (BQ F1) | A: `clipToWidth` and the deck's `debugLog` inlined; `Mark`, `Label`, `CacheDir` and F8's mutex kept, each with its reason |
| D-154 | `tools/graph` never read by P10's linter leg (PH-2) | A: declared a root; its new findings fixed; a skipped module not declared a root refused |
| D-155 | CQ-5's parity test reads source, not behaviour (BQ F2, DQ F15) | A: tightened, and what it cannot see recorded |
| D-156 | `SavesFirst` reads as a flag (CQ Q5) | A: `AfterSave` |
| D-157 | D-152's account of the map's floor (DQ F11, PH-8) | A: corrected, the figure unchanged |
| D-158 | The harness's caps hide findings (CQ Q9, PH-3, F-251) | A: an uncapped leg in `make p10` |
| D-159 | Six tables `tools/graph` now shows | A: one per-file row each |
| D-160 | D-153's inlinings fail gcprobe on seven keys | A: a third excuse class, `unwrapped` |

## Every finding, and what became of it

Findings more than one reviewer raised share a row, with every source cited.

| Finding | Reviewers | Severity | Disposition |
|---|---|---|---|
| Two ruled items declined by an A-row | BQ F1 | Important | D-153 |
| `tools/graph` unread by P10 | PH-2 | Important | D-154, D-159 |
| The parity test reads names, not effects | BQ F2, DQ F15, CQ Q7 | Important | D-155 |
| "Held at" sizes nothing compares | CQ Q9 | Important | Fixed: `p10floor` holds them (A-124 (2)) |
| staticcheck's leg unheld | CQ Q9, BQ F3, DQ F13 | Important | Fixed: held to its three (A-124 (1)) |
| A partly blind or capped leg passes; no version pin | PH-3, CQ Q9 | Important | D-158; the versions pinned (A-124 (1)) |
| The length check catches mutants as the union did | RR F1 | Important | Fixed: left out of every sweep step, held by a test (A-124 (3)) |
| No `make p10` recorded on the batch | DQ F9, PH-9 | Important | Recorded in the build log, with every leg's raw count |
| Re-pointed mutants "re-judged" with no kill verdict | RR F2 | Minor | The scoped sweep from `30ab9416` judges them; the log's word corrected |
| `SavesFirst` reads as a flag | CQ Q5 | Minor | D-156 |
| The map floor's arithmetic | DQ F11, PH-8 | Minor | D-157 |
| Line counts off by one to three | DQ F3, PH-7, CQ Q6 | Minor | Corrected in A-123 and the log |
| gcprobe "new in B0 at 1,294" | DQ F4 | Minor | Corrected in A-123 |
| A row stays above a shrunken file | BQ F6, PH-5 | Minor | Fixed: each file at exactly its row (A-124 (4)) |
| `third_party` under the length check | BQ F5 | Minor | Fixed: left out, as the other checks leave it (A-124 (4)) |
| The five-row minimum contradicts the stale rule | CQ Q4 | Minor | Fixed: removed |
| The parser's contorted line; the boundary untested | CQ Q3, CQ Q7 | Minor | Fixed; two boundary plants added |
| `git ls-files` copied a third time | CQ Q3 | Minor | Fixed: `trackedFiles`, shared by the three |
| M3 has no instrument against `e57afeaf` | PH-4, CQ Q2 | Minor | Fixed: `make graph-m3`, read and not held |
| A baseline does not name its commit | DQ F2, CQ Q1, PH-4 | Minor | Fixed: both headers, and `record -at` |
| The graph loader refuses a tree with no map | CQ Q2 | Minor | Fixed: the one figure refuses it |
| `interfaceMethods` said "by type", is "by name" | DQ F7, CQ Q5 | Minor | Fixed: `interfaceName`, its comment, A-121 |
| The graph figure's blind spots unstated | DQ F14 | Minor | Fixed: in the Makefile and A-121 |
| `make p10`'s "refuses a blind leg" overclaims | DQ F13 | Minor | The claim now names what each check holds |
| CI's comment names the old baseline | CQ Q1, RR F3 | Minor | Fixed |
| `extending.md` points at `broadcaster.go` | BQ F4, RR F4 | Minor | Fixed |
| F-242 cites the diagnostic's old file | DQ F5 | Minor | Fixed |
| `red-team-build.md` still says REVIEW | DQ F6 | Minor | Fixed: a line naming D-147 |
| D-150's totals unreconciled | DQ F8 | Minor | The log states today's counts, each with its scope |
| Three verdicts with no method | DQ F10 | Minor | The log names each: the model sizes are tested on every hosted leg; `make p10` replaces D-151's dry run; the four splits' figures given |
| The required reading's done and open mixed | DQ F1, DQ F12 | Minor | Fixed: D-144's three-line cell; done and open apart |
| "Hosted CI on every commit since" | PH-9 | Minor | Fixed: on every pushed tip |
| "Moved from" history in five headers | CQ Q4, CQ Q6 | Minor | Fixed: deleted |
| The model-size comment's history | CQ Q6 | Minor | Fixed: deleted |
| `debugAddr` "one file down" | CQ Q1 | Minor | Fixed |
| The host applier's comment | CQ Q1 | Minor | Fixed |
| The parity test's stale ignore list; its type assertion | CQ Q2, CQ Q8 | Minor | D-155 |
| The deck's `debugLog` pass-through | CQ Q4 | Minor | D-153 |
| TG-6 moved for a count (A-122 (3)) | CQ Q3 | Minor | Open for the HUM LEAD's veto, as A-122 is |
| A tool's in-directory binary unignored | PH-1 | Minor | Fixed: `.gitignore` (A-124 (6)) |
| A stale stash and a scratch worktree | PH-1 | Minor | The worktree removed at the batch's close; the stash is A-120's, kept and noted |
| F-251's delivery unrecorded | PH-6 | Minor | Owed: the HUM LEAD takes it to the harness's project; F-251 says so |
| The BUILD report D-147 answered is not filed | PH-10 | Minor | The re-presented report says what D-147 reversed |
