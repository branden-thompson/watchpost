---
title: "0.19.6 re-architecting — REQUIRED READING"
date: 2026-11-14
phase: REVIEW
sev: SEV-0
authority: HUM LEAD
status: "MANDATORY for the life of 0.19.6, at session start and after any compaction."
---

# Read this before touching 0.19.6

## What this release is

The re-architecting that 0.19.5 found and ruled out of its own scope (0.19.5 D-40). `modes/tty` and
`app` are split into smaller packages along their seams (D-1). Nothing of D-2, the arbiter's
dissolving into the Director's step, is in 0.19.6: it is 0.19.7 (D-11). Charm is not re-implemented
(D-3).

**R1: users notice nothing.** No output, sound or timing changes; a change that alters one is a
regression, not a ruling candidate. Its two exceptions are ruled (D-132): the Status window reads FAIL
for a map host whose failure and answer share a clock tick (A-96), and Windows makes the seen store
and the radio diagnostic the user's alone (D-120).

## Where the release is

- **REVIEW is open, verification only (D-147); BUILD exited 2026-12-06 (D-161)**, its report
  `08-reports/build-report.md`. REVIEW runs M4's trace on the four tasks and a fresh one (D-131), walks
  W8, runs the second quiet `make bench-pair`, and closes on its red team; it changes code only for
  what those find. The UAT pair is built from BUILD's close, for the HUM LEAD's functional, behavioural
  and performance testing.
- **The ship condition is D-116's:** hosted full CI green on all five platforms the release publishes,
  read by `make ci-state`, which holds every leg and the full tier (A-115). A tag is never the first
  run of a gate.
- **0.19.7 is D-2 proper**, the arbiter's dissolving into the Director's step, and takes this page's
  place when it opens its own.

## BUILD left open

- **M3, the map's reach: 32 against at most 23, MISSED** (D-128): the target's projection left out
  the 17 hooks the map still reads. The hub's fan-in reads 40 against D-41's 40 after D-129's change,
  counted by file, the deck depending on the hub through `Deck.WireRadio` (`Dress` until D-142) as before; the map's reach by
  type 35 against 40 through the root's seam (D-136).
- **M4: B9's blind trace graded 1 of 4, the first attempt, MISSED** (D-131); REVIEW traces the four
  tasks and one fresh one against a fresh key.
- **M5's file length, done (D-130, A-123, A-124):** the four production files are back under their
  `e57afeaf` sizes, and `cmd/watchpost/file_length_test.go` holds every Go file of watchpost's own at
  its length.
- **BUILD's remediation (D-147), done:** `app/internal/run` is `runshare`, `Deck.Dress` `WireRadio`
  and `SettingsWant.Led` `AfterSave` (D-142, D-156); A-120's code items (A-121, D-153, D-155); the
  graph and model-size baselines at BUILD's close. Its red team (`08-reports/red-team-remediation.md`)
  is ruled, D-153 to D-160, and fixed (A-124).
- **P10:** `make p10` was blind on its linter leg until D-150. It now reads `tools/graph` (D-154),
  refuses a leg that reads nothing and staticcheck under its three, holds a function ratified at its
  size to that size (A-124), and runs the linters again without their caps (D-158).
- **Open, REVIEW's:** M4's trace, W8, the second quiet `make bench-pair`, REVIEW's red team; the UAT
  pair with the HUM LEAD.
- **At SHIP:** the union-declarations test is retired (D-133). The brief and the plan carry D-141's
  amendment since BUILD's exit.
- **Filed for 0.19.7:** F-240 (the Windows compiler compared on a Unix leg), F-243 to F-249.

## Where things are

| | |
|---|---|
| Branch | `feature/re-architecting`, cut from `main` at `e57afeaf` (A-1) |
| Phase | where the release is, above; how BUILD went, batch by batch, at the end of this page |
| Rulings | `02-analysis/rulings.md`, every ruling the moment it is made; minor ones as A-n rows for veto |
| Survey | nine lens agents over one computed dependency graph (D-6, A-4, A-5): `02-analysis/lens-*.md`, reconciled by the agent into one package map (D-7): `02-analysis/package-map.md`, the settled document every later finding is judged against |
| Brief | `01-objectives/project-brief.md`, APPROVED (D-13) and amended (D-18, D-141): the cost and end state, the problem, metrics M1 to M7 for the four principles, R1 to R9, the scope |
| Red team | DISCOVER exit, round 1: `08-reports/red-team-review.md`, its five forks ruled D-14 to D-18 |
| Red team, BUILD exit | `08-reports/red-team-build.md`, five reviewers' reports whole in `08-reports/reviewer-notes/build-*.md`; ruled D-128 to D-146, the agent's dispositions A-113 to A-120 |
| Red team, BUILD remediation | `08-reports/red-team-remediation.md`, reports whole in `08-reports/reviewer-notes/remediation-*.md`; ruled D-153 to D-160, the agent's fixes A-124 |
| Report, BUILD exit | `08-reports/build-report.md`, approved (D-161) |
| Plan | `04-development/implementation-plan.md`, APPROVED (D-33), amended at BUILD's exit (D-141), drawn from `03-architecture-design/architecture.md` and its three designs; PLAN's forks ruled D-21 to D-26, the plan red team's (`08-reports/red-team-plan.md`) and the pilot's (`08-reports/pilot-report.md`) D-27 to D-32 |
| M4 | before, `08-reports/m4-before.md`: the blind trace on `e57afeaf`, 0 of 4; the midpoint, `08-reports/m4-mid.md`; B9's, `08-reports/m4-b9.md`, 1 of 4 (D-131). The keys in `08-reports/m4-key/` and `08-reports/m4-key-b9/`, never in a blind reviewer's copy |
| Issue | GitHub #41, "v. 0.19.6 - Re-architecting": the brief as approved and amended |
| Previous release | 0.19.5, shipped; its REFLECT is `../0.19.5-quality-pass/08-reports/reflect-report.md` (0.19.5 D-60) |
| Follow-ups | `06_docs/follow-ups.md` only |

## The rules that cost something

1. **D-1's four principles bind every change:** performance stays the same or improves; the
   architecture becomes more maintainable, traceable and understandable; best practice holds, P10
   included; no behaviour or function regresses.
2. **Charm, Bubble Tea and Lip Gloss are used through their interfaces, never re-implemented**, so
   either can be upgraded as released (D-3). Their composite's cost stands (0.19.0 D-327) unless an
   improvement by orders of magnitude is shown to the HUM LEAD.
3. **The shared deck is not split.** One deck, the Director arbitrating in both modes, MasterControl
   gating the air (`../0.16.0-broadcaster-ui/00-REQUIRED-READING.md`). A package split moves the deck
   whole. When 0.19.7 takes D-2, its work follows the role model and the disposition sheet, item by
   item.
4. **Every move keeps its mutants.** Before code moves, `06_docs/mutants/` is searched for its anchors;
   a moved anchor is re-pointed and re-vetted, and the closing sweep is judged against A-3's.
5. **The live app is not run for measurement** (the Open-Meteo quota). Performance is measured from
   benchmarks, allocation pins and profiles of tests.
6. **Rulings one at a time**, with evidence (`file:line`), options, a recommendation and the strongest
   counter-argument, recorded verbatim.

## How BUILD went

**BUILD**, opened 2026-11-16 when PLAN exited (D-33). **B0, the instruments, closed 2026-11-20** on `d33fc847`, its `make verify-full` green over the whole mutant corpus (7,877 s). **B1, the doc errors and M4's midpoint, closed 2026-11-21** on `da224fc8`, its `make verify-full` green (7,654 s), its scoped sweep 10 of 10 CAUGHT (D-51), M4's midpoint graded 0 of 4 and 2 of 4 on sites and routes (`08-reports/m4-mid.md`). **B2, the kit and the test support, closed 2026-11-23** on `9a3baba4`, its `make verify-full` green (6,837 s), its scoped sweep 232 of 232 CAUGHT, its 11 reports the move's re-points and D-58's split (D-69, D-70). **B3, the console, closed 2026-11-24** on `ceee5635`, its `make verify-full` green (6,693 s), its scoped sweep 136 of 136 CAUGHT, its 7 reports D-52's and D-58's splits, the console's move and prep 1's cut (D-75). **B4, the map's 2a, closed 2026-11-26** on `2e451991`, its `make verify-full` green (5,904 s), and the sweep's fix `54473be3` (the union left out of every step, D-84), its scoped sweep 319 of 319 CAUGHT, its 3 reports the split's carve and mAA3 caught by the compiler's baselines (D-85). **B5, the run's helpers and the test support, closed 2026-11-28** on `826b681a`, its `make verify-full` green (6,355 s), and the fixes `8455434c` (mAA4 caught by the compiler's baselines, D-94) and `decd1f70` (a flake the sweep's baseline found, A-73), its scoped sweep 37 of 37 CAUGHT, its 1 report mAA4 (D-94). **B6, the deck, closed 2026-11-30** on `5ed123e4`, its `make verify-full` green (7,095 s), and the fix `b9064c96` (mK3's deterministic killer declared first, D-100), its scoped sweep 139 of 140 CAUGHT, m16 surviving as a kept equivalent, its 8 reports the prep's seven re-points (A-76) and mK3's killer (D-100). **B7, the map data, closed 2026-11-30** on `59849ce8`, its `make verify-full` green (7,506 s), with the shared lock's finding on B6 `2707b26e` (A-78) and D-104's rename `11a0c81c` before the move, its scoped sweep 19 of 19 CAUGHT, its 1 report the prep's re-point of m183 (A-80); **B8, the map's 2b and the controls, closed 2026-12-02** on `93d78d73`, its `make verify-full` green (6,564 s), with gcprobe's two findings (D-111, A-85) and D-105's rename `5ef4006c` after the move, its scoped sweep 375 of 375 CAUGHT, its 27 reports read (A-87, A-88), B7 and B8's paired wall time OK, none slower by 2 % in both pairs, the root's frames 1 to 3 % slower in both, below the line, for B9 to measure; B9, the closing sweep and the REVIEW inputs, is next; PLAN opened 2026-11-15 when DISCOVER exited (D-19, `08-reports/discover-report.md`); DISCOVER opened 2026-11-14. LEVEL-1, SEV-0, HUMAN LEAD, the full directive set (D-4). The baseline sweep ran on `e57afeaf` before any code moved: 1,051 of 1,058 caught, the 7 survivors the kept equivalents (A-3) **B9, the closing sweep and the REVIEW inputs, closed 2026-12-04** on `f50d4938`: the closing sweep on `2b418111` 1,066 of 1,071 CAUGHT, the 5 SURVIVED the kept equivalents, none with no evidence, its 14 reports against A-3's record each explained and the record promoted; hosted CI green on all five platforms (D-116) on every pushed tip since, the full tier on run 47439556856. **BUILD's remediation (D-147) closed 2026-12-06** on `cf02edcb`, six commits from `442a5a01`, each on a full gate: the shrinks and the length check, the renames, A-120's code items, the baselines, `make p10`'s legs read again and uncapped, its red team ruled D-153 to D-160; its scoped sweep 52 of 52 CAUGHT; hosted CI green on all five platforms, run 47604255773. **BUILD exited 2026-12-06** (D-161); REVIEW opened, verification only.
