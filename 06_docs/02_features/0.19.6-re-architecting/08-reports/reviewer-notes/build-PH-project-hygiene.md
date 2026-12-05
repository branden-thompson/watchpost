# BUILD red team, PH: Project Hygiene (0.19.6 BUILD exit, HEAD `f50d4938`)

Scope: `git diff e57afeaf..f50d4938`. Run read-only, one `go test` at a time: `make vet vet-tags`, `make graph`, `make lint-authoring` and `make p10`, all green; one `go test` of the gcprobe tree test under a system Go, which failed (see Q2/Q3). The tree is still clean afterwards.

Counts: **1 Critical, 5 Important, 5 Minor.**

## Q1. Is anything in the tree that should not be?

The tree holds no binaries (`git diff --numstat` lists none), no secrets, no absolute paths and no user names in added lines. The per-batch TSV and TXT files under `06_docs/{graph,perf,testinv,mutants}` are records that the build log cites, not scratch files. The windows/amd64 gcprobe baselines are compared by nothing, but F-240 records that as owed.

**P-9. A stash left from before B5 is in no record.** `stash@{0}` is "WIP on (no branch): 61d93b7e … before B5", dated 2026-11-27. It changes six files in the old flat layout (`modes/tty/dashboard.go`, `map_model.go`, `map_settings.go`, `observer_map.go` and two more). The build log does not mention it, and it no longer applies to the split tree.
- Severity: Minor
- Evidence: `.git/logs/refs/stash:1` (local only, not in a clone)
- Simplify/Delete? Y
- Action: drop it, or note in the build log what it was. Its base predates B5's moves.

## Q2. Does the build work from a clean clone, with the documented commands?

**P-2. `make verify` from a clean clone fails on any Go except the module cache's go1.27.4.** The README asks for "Go 1.26.11 or newer" and says `make verify` "runs from a clean clone". Neither the README nor `docs/extending.md` says that the race run includes gcprobe's tree tests. Those tests refuse a Go whose GOROOT is outside the module cache, and they also refuse any Go version other than the baselines' go1.27.4. I reproduced this here with Homebrew's go1.27.4: the test FAILs with "the go on the path keeps its standard library at …, outside the module cache's toolchain". Someone who installs Go the usual way gets a red `make race` on day one, and the message tells them what to change on the PATH but not why. The working recipe exists only in `ci.yml`'s toolchain step and in a private session memory.
- Severity: Important
- Evidence: `README.md:587-591`, `README.md:600-602`, `docs/extending.md:351-365`, `tools/gcprobe/main.go:681-690`, `tools/gcprobe/main.go:728-731`, `tools/gcprobe/main_test.go:273-292`, `.github/workflows/ci.yml:60-67`
- Simplify/Delete? N
- Action: present the options to the HUM LEAD. (a) Document the step: `go mod download golang.org/toolchain@v0.0.1-go1.27.4.<os>-<arch>`, set its execute bits and put it first on the PATH. (b) Have a Makefile target do that. (c) Have the tree test say NOT RUN outside a matching toolchain, though that weakens a gate. I recommend (a) plus (b).

**P-7. The README describes the commit gate as it was before D-38.** It says `make verify` runs "the mutant corpus" in "40 to 65 minutes … at 1,057 mutants". Since D-38 it judges only the mutants the change touches, and the corpus is 1,071. `make verify-full` is never named in the README. The README also says `make quality` is "today … `p10`", but it now runs `ci-state` too (D-118). It says the pre-push hook "runs the tests reading the record", but the hook now also refuses a push while a hosted run is in progress (D-118).
- Severity: Minor
- Evidence: `README.md:600-605`, `README.md:609-610`, `README.md:618`, `Makefile:366`
- Simplify/Delete? N
- Action: restate these from `docs/extending.md:351-354`, which is current.

Apart from these, the build is clean: `make vet`, `vet-tags`, `graph`, `lint-authoring` and `p10` pass, and the hosted CI run on `2b418111` (a clean checkout) was green on all five legs.

## Q3. Are the gates the project claims to run actually run, on every path that claims to run them?

**P-1. The release workflow cannot pass its own gate.** D-116 fixed hosted CI by putting the module cache's go1.27.4 first on the PATH. `mutant-sweep.yml` copies that step twice. `release.yml` does not have it: it runs `make verify-full` on setup-go's toolchain, whose GOROOT is in the hosted tool cache. On a `v0.19.6` tag, `make race` reaches `tools/gcprobe`'s tree tests. They refuse that GOROOT, as reproduced above, so the release job fails and nothing publishes. `ci.yml:1-4` warns about exactly this case: "a tag must never be the first time they run". The build log claims the new gates run "in CI and so in the release job" (`build-log.md:235`), but no run of `release.yml` since D-116 shows it, and none can until a tag is pushed.
- Severity: Critical
- Evidence: `.github/workflows/release.yml:21-26`, `.github/workflows/ci.yml:53-67`, `.github/workflows/mutant-sweep.yml:40-46`, `tools/gcprobe/main.go:681-690`, `06_docs/02_features/0.19.6-re-architecting/04-development/build-log.md:235`
- Simplify/Delete? N
- Action: add the same toolchain step to `release.yml` before `make verify-full`. Also add a check that holds the toolchain step in all three workflows, the way `TestTheThreeGateListsAgree` holds the gate lists.

**P-6. Three ratchets are still anchored to `e57afeaf` after the release met them, so they now leave a lot of room.** `make graph` holds M3's figures to `figures-e57afeaf.tsv`: hub fan-in 70, against 41 today. Until someone re-records the baseline, a later change can put back most of the coupling 0.19.6 removed and the CI gate stays green. `TestTheModelsAreNoLarger` holds `Router` at 7,136 against 7,032 today. Its skip text still says "the gates run on two", but there are five legs.
- Severity: Minor
- Evidence: `Makefile:654-655`, `06_docs/graph/figures-e57afeaf.tsv:3`, `modes/tty/model_size_test.go:15`, `modes/tty/model_size_test.go:22`
- Simplify/Delete? N
- Action: recommend to the HUM LEAD that the baselines be re-recorded at SHIP on the merged commit, or that a follow-up row records it as owed. F-233 covers only the pins.

The Windows leg's skipped harness steps (D-119) and the gcprobe compare that Windows does not run (F-240) are ratified and recorded, so they are not findings. The Makefile, `ci.yml` and `required-gates.txt` agree.

## Q4. Is anything named as owed that has quietly stopped being true?

**P-4. F-138, an open verifier gap, now points at a file that does not contain it.** The follow-up row says `modes/tty/console/broadcaster_uat_test.go` skips when its fixture opens no modal. That file does not. B3's test split (`5060ceb2`) moved the skip to `modes/tty/console_uat_test.go:33`. The row was then re-pointed by path, following the file's rename rather than the test. `TestFollowUpsCiteTestsThatExist` cannot catch this, because the cited file exists. Whoever picks up F-138 will look in the wrong place, while the gap stays live: the test passes today, but it skips silently if the fixture stops opening a modal. F-108 drifted the same way: it cites `modes/tty/card_window.go:82`, and the sentence it quotes is at `:84`.
- Severity: Important
- Evidence: `06_docs/follow-ups.md:224`, `modes/tty/console_uat_test.go:31-34`, `modes/tty/card_window.go:84`
- Simplify/Delete? N
- Action: re-point F-138 to `modes/tty/console_uat_test.go:TestTheConsolesControlsStandAsideForAnOpenWindow` and F-108 to `:84`. Then check every follow-up row that 0.19.6 re-pointed by path against its symbol, not just its file.

**P-3. One of M5's targets has no gate and is broken.** The brief's M5 includes P2-11: "no file passes 1,000 lines that is under it today, and none over it grows". No ruling, plan item, build-log entry or test mentions P2-11. Six files that were over 1,000 lines grew:

| File | Lines at `e57afeaf` | Lines now |
|---|---|---|
| `modes/tty/console/broadcaster.go` | 1,646 | 1,762 |
| `app/internal/deck/radio.go` | 1,346 | 1,371 |
| `modes/tty/mapview/map_pane.go` | 1,694 | 1,708 |
| `modes/tty/setup.go` | 1,021 | 1,024 |
| `app/internal/deck/severe_read_test.go` | 1,198 | 1,206 |
| `app/internal/deck/executors_test.go` | 1,465 | 1,466 |

Before each comparison I checked with git rename detection that the file is the same one. The plan's B9 item asks for "M1 to M6's figures against the baseline". B9's figures entry reports M1, M2, M3 and M7, and leaves out M5 and M6.
- Severity: Important
- Evidence: `06_docs/02_features/0.19.6-re-architecting/01-objectives/project-brief.md:73`, `06_docs/02_features/0.19.6-re-architecting/04-development/implementation-plan.md:393`, `06_docs/02_features/0.19.6-re-architecting/04-development/build-log.md:3603`, `modes/tty/console/broadcaster.go:1`
- Simplify/Delete? N
- Action: report M5 and M6 for B9. Take the six growths to the HUM LEAD as a quality-floor fork: shrink the files, or rule the target. An agent row is not enough here.

**P-10. A comment on the platform seam names a command that no longer exercises it.** `platform_sim_test.go` says `WATCHPOST_TEST_GOOS=linux go test ./app`. The seam's tests now live in `app/internal/deck`, so `./app` runs none of them. `make test-platforms` correctly uses `./app/...`.
- Severity: Minor
- Evidence: `app/internal/deck/platform_sim_test.go:19`
- Simplify/Delete? N
- Action: change `./app` to `./app/...`.

`make p10` passes with 189 ratified rows, 0 live and 0 unmatched. The other follow-ups 0.19.6 opened (F-228 to F-242) still hold, as far as I could check.

## Q5. Does the record say what happened, or what somebody intended to happen?

**P-5. The mandatory reading is three days behind the record.** `00-REQUIRED-READING.md` is required at every session start and after every compaction. Its Phase row still says "B9, the closing sweep and the REVIEW inputs, is next", and the file was last changed on 2026-12-01. It says nothing of:
- D-116: hosted CI was red from B0 to B8 while every batch "closed";
- D-118's `ci-state` exit gate;
- D-119's Windows scope;
- B9's closing sweep: 1,066 of 1,071 CAUGHT, 5 kept equivalents, record promoted;
- M4 at 1 of 4;
- the hub fan-in target missed (41 against 39).

Every batch-close line it gives describes a local gate, and none says that hosted CI was not read. The brief's M7 and the plan's B9 item still say hosted CI on "both systems", which D-116 changed to five. A session that starts REVIEW from this file will rebuild the wrong picture of BUILD. This is the failure the reading exists to prevent.
- Severity: Important
- Evidence: `06_docs/02_features/0.19.6-re-architecting/00-REQUIRED-READING.md:24`, `06_docs/02_features/0.19.6-re-architecting/01-objectives/project-brief.md:75`, `06_docs/02_features/0.19.6-re-architecting/04-development/implementation-plan.md:395`, `06_docs/02_features/0.19.6-re-architecting/02-analysis/rulings.md:139`
- Simplify/Delete? N
- Action: bring the Phase row up to date through B9, with D-116's fact stated in it. Changing the brief's M7 wording is the HUM LEAD's call, so present it rather than edit it.

**P-8. The CHANGELOG leaves out two user-visible changes, one of them a security change.** The `[Unreleased]` entry lists only the Go floor. It does not mention:
- D-120's owner-only DACL on Windows for the seen store and the radio diagnostic;
- A-96: a host whose failure and answer share a clock tick now reads FAIL in the Status window. That changes output on every platform.

The brief still says "users notice nothing".
- Severity: Important
- Evidence: `CHANGELOG.md:5-12`, `app/internal/deck/seen_store.go:149`, `app/internal/deck/radio.go:1278`, `modes/tty/status_sources.go:174`, `06_docs/02_features/0.19.6-re-architecting/01-objectives/project-brief.md:13`
- Simplify/Delete? N
- Action: add both entries, D-120 under Security and A-96 under Fixed. Present the brief's "users notice nothing" sentence to the HUM LEAD.

**P-11. The record's figures that M4 grades depend on run logs that were never filed, and one workflow comment is stale.**
- The B9 key's summary cites `<scratch>/kb9/runs.log` and `<scratch>/kb9/logs/` for its 78 runs, and those disappear with the session. The CK design's reproductions also cite `<scratch>/ts`.
- `mutant-sweep.yml` says "seven kept equivalents survive". After B9 there are five (m16, m43, mBM1, mBM2, mSC3), as `Makefile:514` says.
- Severity: Minor
- Evidence: `06_docs/02_features/0.19.6-re-architecting/08-reports/m4-key-b9/summary.md:4-5`, `06_docs/02_features/0.19.6-re-architecting/03-architecture-design/design-CK-console-kit.md:56`, `.github/workflows/mutant-sweep.yml:48`
- Simplify/Delete? N
- Action: file `runs.log` next to the key, or say in the summary that it is not kept. Correct "seven" to "five".

Where the record and the facts can be compared, they agree. For B0 to B8, each verify-full that verify-runs records was run on the working tree the closing commit then recorded. The last `make verify` ran on tree `428d7cea7e2a`, which differs from HEAD only by the two build-log lines that report it.

## Verdict

**Do not ship as it stands.** The code split looks well instrumented, and the local and hosted gates are green. But the release path (P-1) fails at the tag, and the documented clean-clone path (P-2) fails on any normally installed Go. Neither shows up in any green run, because CI has the one step that both are missing.

**Fix first: P-1.** Add `ci.yml`'s toolchain step to `release.yml`, and have a check hold the three workflows' toolchain steps together.
