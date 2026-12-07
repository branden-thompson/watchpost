---
title: "0.19.6 BUILD report"
date: 2026-12-06
phase: BUILD
sev: SEV-0
status: "BUILD exit approved (D-161), re-presented after D-147's remediation; REVIEW opens, verification only"
---

# 0.19.6 BUILD report

## Verdict

BUILD is done, its remediation included. `modes/tty` and `app` are now eleven packages. They were
built in ten batches, B0 to B9, then D-147's remediation batch of six commits, `442a5a01` to
`cf02edcb`.

**No behaviour regressed.**
- Every golden and the router trace are byte-identical to `e57afeaf`.
- The closing sweep lost no verdict.
- All five platforms are green on the full gate at every pushed tip since D-116, the last of them
  `cf02edcb` (run `47604255773`).
- Two outputs change, both by ruling: the Status window's FAIL tie (A-96) and the owner-only files on
  Windows (D-120). D-132 lists them as R1's only exceptions.

**Two of the brief's measures are missed:**
- **M3, the map's reach:** 32 against at most 23, MISSED (D-128). Nothing in the remediation changed
  it.
- **M4, the blind trace:** 1 of 4 at the first attempt, MISSED (D-131). REVIEW traces the four tasks
  and a fresh one. That is verification: it changes code only if the trace finds something.

M5 now holds:
- No Go file grows past its length; a test holds each one (D-130).
- `mapview` exports nothing no reader outside it uses (D-148).

REVIEW opens on approval with verification only (D-147). The UAT pair is built from BUILD's close.

## What D-147 reversed since the 2026-12-04 presentation

The report presented on 2026-12-04 put code work in REVIEW:
- D-130's four shrinks and its check;
- D-142's three renames;
- A-120's items: CQ-9's eleven `mapview` exports, CQ-10's pass-throughs, RR F8's mutex, CQ-5's
  parity test, and the graph's and the model sizes' baselines.

The HUM LEAD answered: "REVIEW phase in A2DH is not an active build phase, and code changes are
reserved for when reviewers FIND something that needs to be addressed." D-147 option A kept BUILD
open. Every item above is now done in BUILD, under these steps:
- a red team on that change set alone;
- a full gate on each commit;
- hosted CI on each pushed tip;
- this report, re-presented.

Where D-130, D-133, D-142 and A-120 say REVIEW, D-147 moves the work to BUILD. That presentation was
answered, not approved, so it was never filed. This one replaces it.

## What was done

**B0 to B9**, unchanged since the 2026-12-04 presentation:
- **Ten batches,** each closed on a full gate, each code batch with a scoped sweep judged against
  A-3's record.
  - B0 built the instruments before any code moved.
  - B1 fixed the docs M4's before-trace found wrong.
  - B2 to B8 each moved one seam: the kit and test support, the console, the map's 2a, `app`'s kit,
    the deck (whole), the map data, and the map's 2b with the controls.
  - B9 ran the closing sweep and the figures.
- **D-116:** hosted CI had been red from B0 to B8, and nobody read it. Every platform the release
  publishes now runs in CI, five legs. `make ci-state` reads the hosted run at every exit and holds
  every leg and the full tier (D-118, A-115).
- **The closing sweep (D-39),** run 47414716946 on `2b418111`, judged 1,071 mutants:
  - 1,066 CAUGHT and 5 SURVIVED (the kept equivalents m16, m43, mBM1, mBM2 and mSC3);
  - 14 changes against A-3's record, each explained;
  - the record promoted.
- **BUILD's exit red team:** 2 Critical, 28 Important, 45 Minor (`red-team-build.md`). Ruled as
  D-128 to D-146 and A-113 to A-120.

**D-147's remediation**, one commit each, each on a full gate:

| Commit | What |
|---|---|
| `442a5a01` | `mapview`'s eleven unread exports unexported, held by `make graph` (D-148); the Want appliers' parity test (CQ-5); the graph and model-size baselines |
| `7baf4596` | `make p10`'s linter leg, blind since the toolchain moved to go1.27.4, seen again; its new findings fixed and the inherited ones ratified (D-150, D-151) |
| `53bfd64c` | `app/internal/run` becomes `app/internal/runshare`, a move (D-142); two ledger rows re-keyed (D-149) |
| `9b110ac5` | `Deck.Dress` becomes `Deck.WireRadio`, `SettingsWant.Led` becomes `SavesFirst` (D-142) |
| `60fe0e9f` | D-130: six files each shed a whole section, and the file-length check; D-152's two floors |
| `cf02edcb` | the remediation red team's findings: D-153 to D-160, A-124 |

**The remediation's red team:** five blind reviewers on `git diff --cached 30ab9416`, 0 Critical, 9
Important, 49 Minor (`red-team-remediation.md`).
- None found a behaviour defect. Every split is a pure move, checked line for line, and every rename
  is a token rename.
- What they found was in the instruments and the record:
  - an A-row declining two items D-147 had ruled in (D-153);
  - `make p10` blind to `tools/graph` (D-154), capped (D-158), and pinned to no version (A-124);
  - the new length check able to catch mutants the way the union once did (A-124).
- Eight forks were ruled one at a time, D-153 to D-160. The other findings are the agent's fixes,
  A-124.

## The measures against `e57afeaf`

| Measure | Result | Blind spot |
|---|---|---|
| **M1, performance** | | |
| Paired wall time | `make bench-pair` on `903717b1`: 28 benchmarks, none slower in either pair; the geomean 1.74 % and 1.85 % faster. | One darwin/arm64 machine, before the remediation. The second quiet run is REVIEW's (D-147). |
| Allocation pins | Held at their baselines at every gate, the remediation's included. | "No rise" holds on darwin/arm64; the other four legs hold the ×1.05 budgets (D-140, F-245). |
| Compiler decisions | gcprobe: no new escape. The only inlinings lost are D-82's 41 and D-160's seven, each excused: the two removed wrappers' callers now make the call the inlined wrapper made. | Windows' baseline is compared by no leg (F-240, 0.19.7). |
| Model sizes | `Router` 7,032 bytes (7,136 at `e57afeaf`); `Dashboard` 6,480 (6,584); `Broadcaster` 472 (472); the map's 3,440 (3,440). Held on all five platforms. | — |
| Startup and size | Package inits flat, medians 11.54 ms against 11.60 ms; the binary +0.52 % (P-11 allows at most +1 %). | Inits only; the wiring after `main` is untimed (F-248). |
| **M2, gate time** | Recorded in `06_docs/verify-runs.md`. Through B9: 71 green and 44 failed commit gates. The remediation: six green and three failed. Two failed at the cache-clean step, because another go process shared the build cache. One failed because the new `graph-m3` target was on no gate list. | The sweeps are not like for like, so M2 cannot say what the split saved. |
| **M3, the graph** (`06_docs/graph/figures-0.19.6.tsv`, held by `make graph`) | | |
| Hub fan-in | 40, met (at most 40, D-41). | Counted by file. The deck reaches the hub through `WireRadio` (D-129). |
| `Dashboard` | 374 methods in 37 files, met (374 in 38). | — |
| The map's reach | **32 against 23, MISSED** (D-128). | — |
| The map's reach by type | 35, met (40). | Read through the root's seam file (D-136). |
| Settings' reach | 82, met (83). | — |
| The console's reach | 0, met (0). | — |
| `mapview`'s unread exports | 0 (D-148). | Interface methods are left out by name, and exported fields are not counted. |
| Against `e57afeaf` | `make graph-m3` reads the tree against that baseline and reports any rise; it holds nothing. | — |
| **M4, the blind trace** | Before: 0 of 4. Midpoint: 0 of 4. B9: 1 of 4, T2 passing. **MISSED at the first attempt** (D-131). | A-109's and D-126's fixes are untraced until REVIEW's trace. |
| **M5, understandability** | | |
| File length | Met. Every Go file is at most 1,000 lines, or exactly its row in `long-files.tsv` (eleven rows), held by `TestNoGoFileGrowsPastItsLength` (D-130, A-124). | D-130 was met by splitting, not by removing lines. `broadcaster.go` and `broadcaster_card.go` hold 1,776 lines between them, against 1,762 before (BQ §1). |
| Test-only exports | Held, and `mapview`'s eleven unread exports are gone (D-148). | — |
| Misleading names | `runshare`, `WireRadio`, `AfterSave` (D-142, D-156). | — |
| Pass-throughs | `clipToWidth` and the deck's `debugLog` inlined; `Mark`, `Label` and `CacheDir` kept, each with its reason (D-153). | — |
| Vocabulary rows, docs-to-code checks | Green. | — |
| **M6, house rules** | `make p10` 0/0/0 at every close. Since D-150 its linter leg reads again. Since D-158, `tools/p10floor` also holds: <br>• every golangci-lint leg, one per Go root, `tools/graph` among them (D-154), reading something;<br>• staticcheck's leg at its three findings;<br>• each function ratified at a size, held to that size;<br>• the linters at the versions the ledger was ratified against;<br>• an uncapped run of the linters, with no finding in the diff that a row does not cover (67 judged, all covered).<br>`lint-authoring` and `govulncheck` green. | Before D-150, the golangci-lint and staticcheck builds on the path analysed nothing under go1.27.4 (the ledger's linter rows stop at 2026-09-16), so `make p10`'s 0/0/0 through B9 judged without them. `make lint`'s own pinned linter was never blind. The harness's own caps are F-251, owed to the harness's project. |
| **M7, regression net** | `make verify` green on every commit. Hosted full CI green on five platforms on every pushed tip since D-116. Goldens and the trace byte-identical; the inventory conserved. The remediation's scoped sweep from `30ab9416`: 52 of 52 CAUGHT, each by its recorded killer; its 13 reports are functions moved whole into the files A-123 named. mSC3, a kept equivalent, still SURVIVED, so the length check no longer catches it in the sweep (RR F1). | Keys outside the trace's alphabet and the real `say` path rest on focused tests and macOS alone. W8 is REVIEW's. |

## The rulings

BUILD ruled D-34 to D-160 and recorded the agent's choices A-34 to A-124
(`../02-analysis/rulings.md`).

**The 2026-12-04 exit's rulings:**

| Ruling | What |
|---|---|
| D-128 | The map's reach counts `Env` and the hooks: 32 against 23, missed. |
| D-129 | `keptRadio` returns the prefs, and the fan-in reads 40. |
| D-130 | The grown files shrink, and a check holds every file (in BUILD, D-147). |
| D-131 | M4 missed at the first attempt; REVIEW traces four tasks and a fresh one. |
| D-132 | R1's two exceptions: A-96's FAIL and D-120's Windows files, both in the CHANGELOG. |
| D-133 | The union test is retired at SHIP. |
| D-134 | One toolchain command, `tools/toolchain`, for every workflow. |
| D-135 | Windows' privacy step stays silent like Unix's; F-243. |
| D-136 | The map's reach by type is counted through the seam. |
| D-137 | The fast gates run first. |
| D-138 | `SaveLast` and `Led` stay through SHIP; F-244 (`Led` is `AfterSave` since D-142 and D-156). |
| D-139 | The trace carries timer durations. |
| D-140 | M1's "no rise" is stated as darwin/arm64's; F-245. |
| D-141 | The brief and the plan amended (the delta below). |
| D-142 | `runshare`, `WireRadio`, and `SavesFirst`, which D-156 renamed `AfterSave`; `frame` kept (in BUILD, D-147). |
| D-143 | The shared lock's checker is rebuilt in 0.19.7; F-246. |
| D-144 | The required reading puts the current state first. |
| D-145 | A real nil check in `withKeptRadio` keeps the deck's P10 floor. |
| D-146 | `tools/toolchain`'s density row ratified at 0.75. |

**The remediation's rulings:**

| Ruling | What |
|---|---|
| D-147 | All of REVIEW's planned code work done in BUILD; REVIEW is verification only. |
| D-148 | `mapview`'s unread exports counted by `make graph`; `tools/graph`'s density ratified at 0.56 over 39. |
| D-149 | The two `run` ledger rows re-keyed to `runshare`. |
| D-150 | The blind linter leg's new findings fixed, the inherited ones ledgered. |
| D-151 | The 84 inherited rows ratified. |
| D-152 | Two density floors re-ratified after the shrinks. |
| D-153 | `clipToWidth` and the deck's `debugLog` inlined; `Mark`, `Label`, `CacheDir` and F8's mutex kept. |
| D-154 | `tools/graph` declared a P10 root. |
| D-155 | The parity test tightened, and what it cannot see recorded. |
| D-156 | `SavesFirst` becomes `AfterSave`. |
| D-157 | The map floor's account corrected; the figure unchanged. |
| D-158 | An uncapped leg in `make p10`. |
| D-159 | `tools/graph`'s six tables ratified, one row per file. |
| D-160 | gcprobe's third excuse class, `unwrapped`. |

**Open for the HUM LEAD's veto: A-110 to A-124** (standing, no veto, D-161). Two were flagged:
- A-122 (3) moved TG-6's scenario into another function to keep a density floor (CQ Q3).
- A-124 replaces A-122 (5)'s blind-leg check with the leg floors above.

**Owed outside watchpost: F-251.** The li-A2DH harness generates its golangci-lint config with the caps
on. Until its project sets both caps to 0, watchpost's uncapped leg covers watchpost alone.

## D-141's delta to the brief and the plan

Applied and committed with this report, on D-161's approval.

**The brief** (`01-objectives/project-brief.md`):
- Status: "amended (D-18, D-141)".
- "users notice nothing … (R1)" gains "but for the two exceptions D-132 rules". R1 names them: the
  Status window's FAIL for a map host whose failure and answer share a clock tick (A-96), and Windows'
  owner-only seen store and radio diagnostic (D-120).
- M7 reads "hosted full CI green on all five platforms the release publishes before SHIP (D-116),
  read by `make ci-state`", in place of "on both systems".
- In scope, added by D-116 to D-127:
  - every platform in CI, with the gates on the four Unix legs;
  - `platform/private`;
  - the exit gate that reads hosted CI;
  - the full sweep as a GitHub workflow;
  - the index reading release-qualified citations;
  - the paired wall time in rounds.

**The plan** (`04-development/implementation-plan.md`):
- Status: "amended at BUILD's exit (D-141)".
- The gate count reads as built: 13 local full gates, 11 green; from D-116, hosted full CI on every
  pushed tip; 71 green and 44 failed commit gates from DISCOVER to B9's close, and D-147's remediation six
  commits more, each on its own gate.
- B9's row names its seven commits and the full gate on GitHub.
- The scope line allows R1's two exceptions and `platform/private`.

## REVIEW, verification only

1. **D-131:** a fresh key by leave-one-out for the four tasks and one new task, then the blind
   trace.
2. **W8,** walked. REVIEW's inputs name the kinds the trace leaves unpinned: keys outside its
   alphabet, and `say`.
3. **A second quiet `make bench-pair`** on the closing commit (RR F6).
4. **REVIEW's red team.**

Code changes in REVIEW only where one of these finds something.

## UAT

On D-161's approval, the UAT pair is built from BUILD's close: watchpost 0.19.6 and `e57afeaf`, side by side,
with the before/after view, for functional, behavioural and performance testing.

## Lessons recorded

- **A figure's tool must count what the ruling says it counts.** A-42 said `Env` and the hooks; the
  tool counted the hooks alone, and B9 reported a missed target as met.
- **A projection and a count must share a definition** (D-27's 23 against the tool's count).
- **An unmeasured target is a missed one.** P2-11 had no instrument, and the files grew unseen.
- **A workflow that runs only at a tag needs a test that reads it** (`release.yml`, D-75).
- **A gate that reads 0 must show it read something.** `make p10` read 0/0/0 from B0 to B9 with a
  linter that analysed nothing. Each leg is now held to a floor of findings it must read.
- **REVIEW is not a build phase.** Work a report schedules for REVIEW is BUILD's unfinished work
  (D-147).
- **An A-row cannot undo a ruling.** A-121 declined two items D-147 had ruled in, and only the red
  team saw it (D-153). A ruled item that turns out costly goes back to the HUM LEAD as a D-row, with
  its gate effects checked first. D-153 went out without its gcprobe effect, which then needed D-160.
