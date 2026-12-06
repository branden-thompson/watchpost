# watchpost — build & quality gates (architecture.md §7/§10; C-4: binaries to ./dist)
.PHONY: verify-full toolchain hooks lint-plan-code test-say quality promote-verdicts mutant-scoped test-inventory wires wires-selftest dupes dupes-selftest mutant-anchors mutant-verdicts cache-clean build lint lint-update mutant-policy test race verify verify-gates verify-docs verify-docs-gates treelock-selftest tree-free fmt vet tidy vuln vuln-floor lint-imports lint-watermark lint-authoring gate-controls mutant-check release-matrix clean alloc-budget pins-selftest graph graph-m3 property speed-budget quality-bench bench-pair p10 ci-state hygiene test-platforms vet-tags lint-identity install-test pty-severe journey

BINARY := watchpost
DIST   := dist
PLATFORMS := darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64

# VERSION is stamped into the binary (cmd/watchpost main.version): the version
# tag on a tagged commit, else the nearest version tag + commit (and -dirty).
# Only v* tags count, so no other tag names a build (D-259). A work branch cut
# before a release's squash merge finds that release's tag on main, not here.
# Override: make VERSION=0.9.0
VERSION ?= $(shell git describe --tags --match 'v*' --always --dirty 2>/dev/null | sed 's/^v//')
# LAST_TAG is the newest release tag the tree builds on, without its "v": the
# release the next one is measured against, and the name of this cycle's sweep
# record (0.19.5 D-16). Empty in a clone without tags.
# Override: make LAST_TAG=0.19.3
LAST_TAG ?= $(shell git describe --tags --match 'v*' --abbrev=0 2>/dev/null | sed 's/^v//')
# -trimpath: the build path is not shipped (FR-7.5, HUM LEAD 2026-09-08).
# Without it every binary embeds the absolute directory it was compiled from —
# 473 occurrences in watchpost-darwin-arm64, 485 in linux-amd64 — which names
# the person who built it. It also makes the build reproducible from any
# checkout location, which is the same property said the other way round.
TRIMPATH := -trimpath
LDFLAGS := -s -w -X main.version=$(VERSION)

build:
	@mkdir -p $(DIST)
	go build $(TRIMPATH) -ldflags '$(LDFLAGS)' -o $(DIST)/$(BINARY) ./cmd/watchpost

test:
	go test ./...

# THE HARNESS IS UNIX'S (0.19.6 D-119). tools/ checks the repository, not the
# binary, and assumes Unix (a shell, make, / paths, mode bits); the four Unix
# legs run it, and on Windows the race run is every package outside it.
RACE_PKGS := ./...
RACE_GRAPH := go -C tools/graph test -race -count=1 ./...
ifeq ($(OS),Windows_NT)
RACE_PKGS := $(shell go list ./... | grep -v /tools/)
RACE_GRAPH := echo "race: tools/graph is the harness's, not run on Windows (0.19.6 D-119)"
endif

race:
# -timeout, measured, as mutant-check's below: under -race the slowest
# package is modes/tty/mapview, 287 to 512 s on four of the hosted legs and
# 889 to 1,071 s on macos-15-intel, over three green runs (2026-12-03 and 04,
# 0.19.6 B9). 55m is three times the slowest finished run, so the clock
# reports a hang, not a slow runner (0.19.6 A-112). When the package nears it,
# raise it and re-record the measurement here.
#
# THE GRAPH TOOL IS A MODULE OF ITS OWN (0.19.6 D-30), so ./... never reaches
# it: it is named in this recipe, in vet, tidy, vuln and lint, and in the
# licence script, by its directory.
	go test -race -count=1 -timeout 55m $(RACE_PKGS)
	$(RACE_GRAPH)

fmt:
# GOFMT'S OWN STATUS IS READ. `test -z "$$(gofmt -l …)"` is true when gofmt prints
# nothing — and a gofmt that failed to RUN prints nothing, so the gate passed with
# the tool broken. The oracle found it: every checker stubbed red, `make fmt`
# exited 0. Could-not-run is a verdict, never a pass (FR-11.3).
	@out=$$(gofmt -l . 2>&1); rc=$$?; \
	  test $$rc -eq 0 || { echo "fmt: gofmt failed ($$rc): $$out"; exit 1; }; \
	  bad=$$(printf '%s\n' "$$out" | grep -v '^06_docs/' | grep -v '^$$' || true); \
	  test -z "$$bad" || { printf '%s\n' "$$bad"; exit 1; }

vet:
	go vet ./...
	go -C tools/graph vet ./...

# THE BUILD-TAGGED SOURCE IS SOURCE, and `go vet ./...` never sees it. The
# property tests live behind `property`; a tag with no gate is a tag that rots
# (I-3). The injector itself is untagged (0.18.0 D-152), and its tests run with
# every other.
# THE TREES, NOT THE PACKAGES (0.19.6 TG-2): code 0.19.6 moves below modes/tty
# keeps its property-tagged files under vet.
vet-tags:
	go vet -tags property ./modes/tty/... ./platform/history/...

# Dependency hygiene (quality pass Q0, red-team PH-1/IS-9): go.mod must be tidy,
# the module cache must match go.sum, and no known vulnerability may be reachable.
tidy:
	go mod tidy -diff
	go mod verify
	go -C tools/graph mod tidy -diff
	go -C tools/graph mod verify

# govulncheck is PINNED (IS-M10): @latest ran whatever the module proxy served
# that day, code no one had reviewed, inside the gate. v1.8.0 is the newest
# release and the one the local ~/go/bin/govulncheck was built from; moving
# it is a reviewed change to this line. The vulnerability database it reads
# is fetched fresh on every run either way.
GOVULNCHECK_VERSION := v1.8.0

vuln:
	go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...
	go -C tools/graph run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

# THE SAME SCAN AT THE FLOOR (0.19.6 D-12). `vuln` runs under the toolchain the
# gates are proven on, so it judges the standard library a release is built
# with. This runs under the Go release go.mod's go directive names, the oldest
# a user may build from source with, so a floor below a standard-library fix
# fails here rather than shipping. Seen failing at go 1.26.10 on GO-2026-6859.
# An empty GO_FLOOR names no toolchain, and the go command refuses it.
GO_FLOOR := $(shell sed -n 's/^go //p' go.mod)
vuln-floor:
	GOTOOLCHAIN=go$(GO_FLOOR) go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

# Import-direction gate: modes/* may import platform/* but NEVER domains/* (architecture §1).
lint-imports:
	@./scripts/lint-imports.sh

# The A2DH code-authoring rules a syntax tree can decide, over the WHOLE TREE:
# every Go file, and AP-HIST-01 over the `#` comments of the Makefile, the
# shell scripts and .gitignore.
#
# SCOPED TO THE ARTEFACT, NEVER TO THE SESSION (HUM LEAD, 2026-09-16). An
# anti-pattern is not excused by predating the change that finds it: a
# contributor leaves the place better than they found it, so this asks whether
# the repository contains one, not whether this branch wrote it. A check scoped
# to authorship is a check that can be silenced by narrowing it.
lint-authoring:
	@go run ./tools/authoring -self-test
	@go run ./tools/authoring -base auto

# Human-Accountability Attribution gate: no AI watermarks in tracked files or commit messages.
lint-watermark:
	@./scripts/lint-watermark.sh

# NO IMPLEMENTATION CODE IN A PLAN (observer-maps D-13, D-14, FR-8.1). A plan
# names signatures, shapes and tests; a function body written into one is
# neither compiled nor tested and quietly becomes the design. The parser decides
# "has a body", and the self-test proves it can refuse one.
lint-plan-code:
	@go run ./tools/plancode -self-test
	@go run ./tools/plancode

# THE SPEECH SAFETY TEST RUNS ALONE (F-176, observer-maps D-58). It drives the
# real macOS `say`, which a loaded box starves until the test's bound kills it;
# the parallel suite skips it and this step runs it with nothing else. It must
# pass with the listener's own watchpost open — the HUM LEAD's condition. It is
# macOS-only: on another OS the test skips, so CI runs this step on macOS alone,
# and there a missing `say` fails it. Its 11 minutes hold its renders: at most
# three and one retry, two minutes each, eight in all, the rest the build's
# margin (D-276).
test-say:
	@out="$$(WATCHPOST_SAY_LEG=1 go test -count=1 -v -timeout 11m -run '^TestSayVoiceOnDarwinNarratesHostileTextSafely$$' ./domains/radio/synth 2>&1)"; rc=$$?; \
	printf '%s\n' "$$out" | grep -E -- '^(--- |ok |FAIL|\s+synth_test)' ; \
	[ $$rc -eq 0 ] || exit $$rc; \
	if printf '%s\n' "$$out" | grep -q -- 'NOT RUN: '; then echo "test-say: NOT RUN - this host's say renders no audio (declared mute: $$WATCHPOST_SAY_MUTE_HOST, D-254)"; fi

# THE PUBLISHED TREE NAMES NO PERSON AND NO MACHINE. A home directory, an
# agent-harness scratchpad path, an internal project tree or an email address
# reaching a PUBLIC repository cannot be taken back once someone clones it.
#
# THE RULE EXISTED AND WAS SCOPED TO ONE FILE: lint-ledger.sh refuses these
# patterns in the P10 ledger mirror alone, and printed "no machine paths" while
# the class was live in 21 other tracked files across two pushed branches.
lint-identity:
	@go test ./cmd/watchpost/ -run 'PublishedTreeNames|OneTreeRule' -count=1

# Positive controls: prove the custom gates still fire on known-bad input (calibration:
# "Guard Tests Require Positive Controls"). Runs the linters against embedded bad fixtures.
gate-controls:
	@./scripts/lint-imports.sh --self-test
	@./scripts/lint-watermark.sh --self-test
	@./scripts/sync-go-studs.sh --self-test
	@./scripts/quality/p10-unmatched_test.sh
	@./scripts/quality/ledger-ratified.sh --self-test
	@./scripts/quality/lint-ledger.sh --self-test
	@go run ./tools/dupes -self-test
	@go run ./tools/p10floor --self-test
	@go run ./tools/cistate --self-test
	@./scripts/quality/mutant-anchors.sh --self-test

# THE CHEAP HALF OF `mutant-check`, RUNNABLE BEFORE A COMMIT. It asks only
# whether every mutant still FINDS its line, in seconds; the full gate also
# compiles each mutation (its timing is under `mutant-check`), which is why that
# one cannot be run casually.
#
# IT SITS BEFORE `mutant-check` IN `verify` so the corpus's cheapest failure is
# also its fastest: a drifted anchor is found in a moment rather than minutes
# in. It does not replace it — compiling every mutation is the other half
# of the question and only the slow gate answers it.
mutant-anchors:
	@./scripts/quality/mutant-anchors.sh

# The mutation corpus and the harness that reads it (06_docs/mutants, Go, behind
# the `mutants` build tag so its minutes do not land in `go test ./...` and thus
# in `make race`). Every mutant still applies to the tip, still compiles with its
# tests, and is not inert; the harness still reports each verdict with the right
# exit code, still refuses a red baseline and a dirty tree, and still calls a
# crash CAUGHT. It is Go, as AP-SHELL-01 asks.
# THE TWO TIERS (0.19.6 D-38). MUTANT_SCOPE is `commit` for `make verify`, the
# commit gate: the mutants whose package, or a package it or its tests import,
# the change touches. It is `full` for `make verify-full`, CI and the release
# job: the whole corpus, required at each batch's close and before any merge.
MUTANT_SCOPE ?= commit
mutant-check:
	@mkdir -p $(DIST)
# -v ON PURPOSE. Without it the durable record is one line — "ok ... 241s" — which
# proves the gate ran and nothing else, and a verify step that accepts that is a
# verify step in name only. With it the log names every property of the mutation
# harness that held, which IS this gate's result. (The per-mutant CAUGHT/SURVIVED
# verdicts come from `make mutant-verdicts`, which judges every mutant and
# promotes its log to 06_docs/mutants/verdicts/ (0.19.5 D-16); this gate
# guards the harness, not the corpus.)
# THIS GATE'S LOG IS TRANSIENT, AND SAYING SO IS THE POINT. It is printed to
# stdout in the same breath it is written, and it is promoted into the feature's
# 07-readiness folder deliberately at release time — so it is evidence for one
# run, not a kept record. It calls cache-clean, NOT hygiene: hygiene certifies a
# durable record before deleting, and a gate that runs on every verify has no
# durable record to certify: certifying here would either skip a clean-up
# inside a long log while verify reports green, or rewrite a durable file on
# every verify.
# -timeout IS NOT DECORATION HERE, and the numbers are the argument. go test
# defaults to 10 minutes, and the corpus's time on one commit and one platform
# spreads by a third or more. A gate whose failure mode is the clock is not
# reporting on the code, and it fails at random, which is the worst way for it
# to be wrong. Locally the margin is invisible, because the developer's machine
# has more cores than a hosted runner.
#
# 240m: at 835 mutants the corpus ran 93 minutes on a hosted ubuntu-24.04
# runner (run 40908367003, 2026-10-29) and did not finish in 120 minutes on the
# same platform two hours later (run 40927225939). At 1,057 mutants it ran 131
# minutes there (run 42700377465, 2026-11-09) and 1,907 to 3,512 s on the
# developer's 18 cores. The corpus grows every release; when it approaches the cap, raise it
# and re-record the measurement here rather than trimming the corpus to fit
# the clock.
	@MUTANT_SCOPE=$(MUTANT_SCOPE) go test -tags mutants -v -count=1 -timeout 240m ./06_docs/mutants > $(DIST)/mutant-check.log 2>&1; rc=$$?; \
	  cat $(DIST)/mutant-check.log; \
	  $(MAKE) --no-print-directory cache-clean || exit 1; \
	  exit $$rc

# THE SUITE AS ANOTHER PLATFORM. The first Linux run of 0.14.0 was its release
# PR, and it panicked: app/voices.go branched on runtime.GOOS behind the seam's
# back, so two tests that had pinned darwin walked the Piper install path anyway.
# On a Mac the seam and the real OS agree, so nothing could see it.
#
# This flips the seam for the whole app package (WATCHPOST_TEST_GOOS, honoured by
# a test-only TestMain) and runs the suite as the other platform. It simulates
# the SEAM, not the operating system: real syscalls, paths and audio are still
# the host's, so green here is evidence about platform BRANCHING and never a
# substitute for running on Linux.
# -count=1 IS LOAD-BEARING. Without it `go test` can answer from the cache, and a
# cached "ok" is not a run — the whole point here is to execute the suite in a
# configuration it has not been executed in.
# THE app TREE (0.19.6 D-24): the GOOS seam's readers move with the deck, below app.
test-platforms:
	@echo "--- app suite as linux ---"   && WATCHPOST_TEST_GOOS=linux  go test -count=1 ./app/...
	@echo "--- app suite as darwin ---"  && WATCHPOST_TEST_GOOS=darwin go test -count=1 ./app/...

# --- hygiene: clean up after ourselves, every time, without doing arithmetic ---
#
# A MUTATION RUN FILLS THE DISK if nothing trims it. It compiles the tree once
# per mutant, and every variant is a cache entry that will never be reused, so
# the Go build cache grows without bound: one sweep's has reached hundreds of
# gigabytes. This is not untidiness. On a full disk the gates go flaky, journey
# steps that need the network fail, and a timing measures the disk. A FULL DISK
# IS A VECTOR FOR BAD RESULTS, not only for no space.
#
# The protocol is deterministic and consults the size of nothing, because a
# threshold means the cleanup only runs once the damage is already done:
#
#   do the thing -> collect the results -> put them somewhere durable ->
#   VERIFY they are there -> delete the build variants
#
# The verify step is the whole point. Without it this target is `rm` with a
# comment, and the first time a run dies early it would delete the artefacts
# and the evidence together.
#
# WHAT IS KEPT is the stated exception: a small number of real binaries for UAT
# and for comparing versions. dist/watchpost is what `make journey` drives and
# what the HUM LEAD runs for UAT, and the previous release is what the M3 ear
# test and perf-protocol §4 measure against — so the pinned comparator moves up
# with each release, and the one before it goes (its assets stay on the tag). Everything else in dist that is
# executable is a build variant and goes. The comparator is the newest release
# tag's binary, derived from git, so nothing moves by hand (0.19.5 D-16).
#
# RECORDS are not deleted here, but dist is NOT durable: it is the directory
# this target empties. A run's record belongs in the feature's 06_docs tree, on
# a TRACKED path — filed is not the same as committed. `*.log` is ignored, so
# `.gitignore` re-includes `06_docs/**/*.log`, and the check below proves a
# record is tracked for any path passed to it. hygiene also names any record still sitting
# in dist, so it gets promoted rather than lost on the next run.
# AND THE SWEEP'S TIMINGS. `mutant-verdicts.timings` is NOT a record — it is
# the stopwatch the NEXT sweep reads to print a MEASURED eta instead of a
# guessed one. It is regenerable from any run, so it does not belong in the
# repository's history; it is also the one thing in dist whose deletion costs
# something, so it is named here rather than left to luck.
HYGIENE_KEEP := watchpost watchpost-$(LAST_TAG) mutant-verdicts.timings

hygiene:
	@test -n "$(RESULTS)" || { echo "hygiene: RESULTS must name the run's record; refusing to delete"; exit 1; }
	@test -s "$(RESULTS)" || { echo "hygiene: $(RESULTS) is missing or empty — the run left no record, so NOTHING is deleted"; exit 1; }
	@case "$(RESULTS)" in $(DIST)/*) echo "hygiene: $(RESULTS) is in $(DIST), which this target empties — promote it to the feature's 06_docs tree first"; exit 1;; esac
	@! git check-ignore -q "$(RESULTS)" || { echo "hygiene: $(RESULTS) is git-ignored, so it is filed but not committed — put the record on a tracked path under 06_docs"; exit 1; }
	@echo "hygiene: results durable in $(RESULTS) ($$(wc -l < $(RESULTS) | tr -d ' ') lines, tracked path)"
	@for f in $(DIST)/*; do \
	  b=$$(basename "$$f"); \
	  case " $(HYGIENE_KEEP) " in *" $$b "*) continue;; esac; \
	  if [ -f "$$f" ] && [ -x "$$f" ]; then rm -f "$$f" && echo "hygiene: removed build variant $$b"; fi; \
	done
	@for f in $(DIST)/*; do \
	  b=$$(basename "$$f"); \
	  case " $(HYGIENE_KEEP) " in *" $$b "*) continue;; esac; \
	  if [ -e "$$f" ] && [ ! -x "$$f" ]; then echo "hygiene: RECORD still in $(DIST): $$b — promote it to 06_docs or it dies with the next run"; fi; \
	done
	@$(MAKE) --no-print-directory cache-clean
	@echo "hygiene: kept $(HYGIENE_KEEP)"

# cache-clean is the cleaning half on its own, for callers that have nothing to
# certify. `go clean -cache` is machine-wide, not repo-scoped — that is the
# blast radius and it is deliberate, since the cache it clears is the one this
# repo filled.
cache-clean:
	@go clean -cache -testcache
	@echo "cache-clean: build and test caches cleared"

# THE GATES RUN UNDER THE TREE LOCK, and that is a correctness requirement
# rather than a courtesy. `verify` cleans the build cache and then measures; a
# `go test` started beside it races that clean and the run reports exit 0 over a
# cache it no longer owns (HUM LEAD: read the LOG, never the notification). A
# mutant sweep is worse — it edits, gates, and reverts, so an edit made beside it
# is reverted with it and lost with no error anywhere.
#
# `treelock` REFUSES; IT DOES NOT QUEUE. Two overlapping gate runs are not slow,
# they are wrong, and a caller that waited would hide that from whoever started
# the second one.
verify:
	@go run ./tools/treelock -name verify -- go run ./tools/runlog -lane verify -- $(MAKE) --no-print-directory verify-gates

# THE FULL GATE (0.19.6 D-38): every gate `verify` runs, with the whole mutant
# corpus. Its runs are recorded under their own lane, so 06_docs/verify-runs.md
# says which tier a green row is.
verify-full:
	@go run ./tools/treelock -name verify-full -- go run ./tools/runlog -lane verify-full -- $(MAKE) --no-print-directory verify-gates MUTANT_SCOPE=full

# THE FAST GATES FIRST (0.19.6 D-137): the lints take seconds and race tens of
# minutes, so a finding a lint makes costs seconds, not a gate run.
verify-gates: fmt vet vet-tags tidy lint lint-imports lint-watermark lint-plan-code lint-authoring lint-identity vuln vuln-floor race test-say treelock-selftest gate-controls alloc-budget pins-selftest graph property speed-budget dupes dupes-selftest wires wires-selftest mutant-anchors mutant-check
	@echo "verify: ALL GATES GREEN"

# THE DOCS LANE (go-tuiMaps v0.2.0 D-15; watchpost 0.18.0 D-38). A change that
# is Markdown and nothing else runs what reads documents - every test, without
# the cache, and the authoring and watermark lints - instead of the whole of
# verify. tools/docslane decides from the change itself and refuses any other
# file, tracked or not, so the rule is held here rather than remembered. It
# refuses an unchanged tree too: run it before committing. It is local only:
# CI and every other change run verify. A lane refused ran no leg, so it is
# refused before runlog: the record holds runs, never refusals (RD-12).
verify-docs:
	@go run ./tools/docslane
	@go run ./tools/treelock -name verify-docs -- go run ./tools/runlog -lane verify-docs -- $(MAKE) --no-print-directory verify-docs-gates

verify-docs-gates:
	@go run ./tools/docslane
	@go test -count=1 ./...
	@$(MAKE) --no-print-directory test-say lint-authoring lint-watermark lint-plan-code
	@echo "verify-docs: DOCS LANE GREEN - every other gate NOT RUN; a change with any file that is not Markdown needs make verify"

# quality is the PHASE-EXIT set: gates a release runs at BUILD and REVIEW exit,
# by the HUM LEAD, and records in the roster — not on every verify and not in
# CI. p10 lives here because its checker and its ledger are outside the public
# tree: it fails loud without `a2dh`, which is right for a gate and wrong for a
# release runner, which is a clean clone (REVIEW red team, 2026-09-17).
# ci-state lives here because it asks GitHub: CI cannot read its own run's
# conclusion before the run has one, and a clean clone has no credentials.
quality: p10 ci-state
	@echo "quality: PHASE-EXIT GATES GREEN"

# THE GO THE GATES ARE PROVEN ON (0.19.6 D-134). gcprobe's tree tests, in
# `make race`, refuse any go but go1.27.4 run from the module cache (0.19.6
# D-75), a system go1.27.4 included. This fetches it, as every workflow does,
# and prints the line to export before `make verify`.
toolchain:
	@root=$$(go run ./tools/toolchain) && echo "export PATH=\"$$root/bin:\$$PATH\" GOROOT=\"$$root\""

# THE HOSTED RUN ON THIS COMMIT, READ (0.19.6 D-118, 0.15.0 F-63). Every other
# exit gate runs on this machine, so a platform it is not can be red unread:
# this branch's was from B0 to B9 (0.19.6 D-116). It fails unless the newest ci.yml
# run on HEAD completed with every leg green, and names the run and each leg.
# A batch's close reads it as a phase's exit does.
ci-state:
	@go run ./tools/cistate

# The lock is a gate like any other: a lock that never locks passes every
# optimistic test while two sweeps edit one tree. The self-test takes a lock of
# its OWN — pointed elsewhere by WATCHPOST_TREELOCK_PATH — so it can run here,
# inside a verify that is already holding the real one.
treelock-selftest:
	@go run ./tools/treelock -self-test

# tree-free answers "is it safe to edit right now" in one command.
#
# IT EXISTS BECAUSE `pgrep` DOES NOT ANSWER IT. Killing a sweep's parent leaves
# its `go test` child running under the next edit, and a name-matched search for
# the parent does not see the child. The lock is held by a PROCESS, so a child
# outliving its parent still holds it.
tree-free:
	@go run ./tools/treelock -check

# pty-severe machine-verifies the Severe Weather / Disaster Events window on a real pty (0.13.0).
pty-severe: build
	expect scripts/quality/severe-modal.expect

# The VALIDATE core journey on the real binary, real feeds, a FRESH HOME (a
# first run). Its exit code is the count of FAILs, and the M2 step measures the
# keypresses from the dashboard to "role X speaks in voice Y".
#
# IT IS A TARGET, NOT A COMMAND IN A DOCUMENT. A journey typed by hand from a
# page goes red the first time a label it waits for is renamed, and stays red
# with nothing to notice it (F-D3). A gate nothing runs is not a gate.
#
# Not in `verify`: it needs the network and a few minutes. Local, before SHIP.
journey: build
	@d=$$(mktemp -d) && HOME=$$d expect scripts/quality/validate-journey.expect dist/journey.log; \
		rc=$$?; rm -rf $$d; \
		echo "--- dist/journey.log ---"; grep -E "FAIL|M2:" dist/journey.log || true; \
		test $$rc -eq 0 || { echo "journey: $$rc step(s) FAILED"; exit 1; }; \
		echo "journey: every step PASSED"

# THE FULL VERDICT SWEEP, owed at BUILD exit and before SHIP.
#
# `mutant-anchors` proves each mutant still finds its line; `mutant-check` proves
# each still compiles. NEITHER ASKS WHETHER ANYTHING STILL FAILS WHEN IT IS
# APPLIED. Only this sweep sees a rule pinned by a tautology, or a mutant
# guarding a rule the product has retired.
#
# NOT IN `verify`: it runs every mutant's tests. Same standing as `journey`: a
# standing obligation (HUM LEAD, 2026-09-13). It judges HEAD in worktrees of
# its own, MUTANT_JOBS at a time, so the working tree stays free to edit; each
# mutant runs the test that caught it in the record first (0.19.5 D-39).
# VERDICTS_RECORD is where the sweep's record lives once it is durable: one
# file for the tree since the newest release tag, named from LAST_TAG (0.19.5
# D-16). A sweep is evidence about the corpus as it stood for one release, so a
# cycle's newest sweep replaces that cycle's last, and a shipped release's
# record is never written again: the next tag names the next file.
VERDICTS_RECORD := 06_docs/mutants/verdicts/since-v$(LAST_TAG).log

# promote-verdicts is the protocol's THIRD AND FOURTH STEPS for this target —
# put the results somewhere durable, then VERIFY they are there — and it runs
# before the cleanup, never after (HUM LEAD, 2026-09-15).
#
# THE ORDER IS THE WHOLE POINT, and `hygiene`'s own comment says why: without
# the verify step "this target is `rm` with a comment, and the first time a run
# dies early it would delete the artefacts and the evidence together".
#
# IT REFUSES RATHER THAN OVERWRITES A GOOD RECORD WITH A BAD ONE. Copying a
# bad log over the last real one would destroy the evidence this step exists
# to keep, and the next sweep reads its killers from the record. So the log
# must:
# - exist and not be empty;
# - name the commit it judged on its first line, which is the record's
#   commit rather than HEAD now, since the working tree, and HEAD with it, can
#   move while a sweep runs;
# - end in the sweep's summary, which an interrupted run or a red baseline
#   never writes;
# - have judged every mutant at that commit, which a MUTANT_ONLY run has not.
# TestPromoteRefusesASweepThatDidNotFinish holds all four, and promotes the
# last real sweep's log as the script wrote it.
#
# DO NOT `make -n` THIS TARGET OR `mutant-verdicts`. GNU make EXECUTES a
# recipe line containing $(MAKE) even under -n, so a "dry run" of
# `mutant-verdicts` runs the sweep script — which opens its log with `: >` and
# truncates the record of the last real run. To see what a target would do,
# read it.
promote-verdicts:
	@test -n "$(LAST_TAG)" || { echo "promote-verdicts: this clone has no release tag, so the record has no name; fetch the tags (git fetch --tags) and promote again"; exit 1; }
	@test -s "$(DIST)/mutant-verdicts.log" || { echo "promote-verdicts: $(DIST)/mutant-verdicts.log is missing or empty — the sweep left no record, so NOTHING is promoted"; exit 1; }
	@mkdir -p $(dir $(VERDICTS_RECORD))
	@c=$$(sed -n '1s/.*, commit \([0-9a-f]*\),.*/\1/p' "$(DIST)/mutant-verdicts.log"); \
	  test -n "$$c" || { echo "promote-verdicts: the log does not name the commit it judged, so NOTHING is promoted"; exit 1; }; \
	  n=$$(sed -n 's/^mutant-verdicts: \([0-9]*\) mutant(s) .* CAUGHT, .*/\1/p' "$(DIST)/mutant-verdicts.log" | tail -1); \
	  test -n "$$n" || { echo "promote-verdicts: the log has no summary, so the sweep did not finish (an interrupt, or a red baseline); NOTHING is promoted"; exit 1; }; \
	  all=$$(git ls-tree --name-only "$$c" 06_docs/mutants/ | grep -c '/m[^/]*\.py$$'); \
	  test "$$n" = "$$all" || { echo "promote-verdicts: the sweep judged $$n of the $$all mutants at $$c (a MUTANT_ONLY run?), so NOTHING is promoted"; exit 1; }; \
	  { echo "commit: $$c — $$(date -u +%Y-%m-%dT%H:%MZ)"; cat "$(DIST)/mutant-verdicts.log"; } > "$(VERDICTS_RECORD)"
	@test -s "$(VERDICTS_RECORD)" || { echo "promote-verdicts: the copy to $(VERDICTS_RECORD) did not land; refusing to report it durable"; exit 1; }
	@! git check-ignore -q "$(VERDICTS_RECORD)" || { echo "promote-verdicts: $(VERDICTS_RECORD) is git-ignored — filed is not committed; fix .gitignore or choose a tracked path"; exit 1; }
	@echo "promote-verdicts: record durable in $(VERDICTS_RECORD) ($$(wc -l < $(VERDICTS_RECORD) | tr -d ' ') lines, tracked path)"

# AND IT CLEANS UP AFTER ITSELF, exactly as `mutant-check` does (HUM LEAD,
# 2026-09-15). This target is the LARGEST producer of build variants in the
# repo — one full-tree compile per mutant across hours — so it cleans its own.
# A later `make verify` would sweep them too, through `mutant-check`'s own
# `cache-clean`, but a gate that is only clean because a different gate ran is
# not clean.
#
# THE CLEAN RUNS ON FAILURE TOO, and the verdict is preserved across it — a
# sweep that exits non-zero because something SURVIVED is the run most likely
# to be followed by triage, editing and re-running, which is when the disk is
# under most pressure. A sweep ended by a signal (an exit of 128 or more) is
# not a failure but an interrupted run: the recipe stops there, promoting
# nothing.
# THE SAME SWEEP RUNS ON GITHUB (0.19.6 D-39): `.github/workflows/mutant-sweep.yml`,
# dispatched, judges the corpus in eight Linux shards and on macOS what Linux
# did not settle, and its `mutant-sweep` artifact is a log this target's
# `promote-verdicts` reads as its own.
# ITS KILLERS COME FROM THE RELEASE'S RECORD, OR THE NEWEST ONE BEFORE IT
# (0.19.6 A-2). After a tag the release's own record does not exist until its
# first full sweep; `tools/mutantmap killers` then names the newest record by
# the version in its name, and the log says which it read.
# A killer lookup that fails stops the sweep before it starts (red team CQ-20):
# a sweep with no killers runs every test on every mutant, hours, not an error.
mutant-verdicts:
	@killers=$$(go run ./tools/mutantmap killers $(VERDICTS_RECORD)) || { echo "mutant-verdicts: the killers could not be read from $(VERDICTS_RECORD); nothing swept"; exit 1; }; \
	  MUTANT_KILLERS="$$killers" ./scripts/quality/mutant-verdicts.sh $(DIST)/mutant-verdicts.log; rc=$$?; \
	  [ $$rc -lt 128 ] || exit $$rc; \
	  $(MAKE) --no-print-directory promote-verdicts || exit 1; \
	  $(MAKE) --no-print-directory cache-clean || exit 1; \
	  exit $$rc

# THE SCOPED SWEEP, each 0.19.6 code batch's re-vet (C-12, A-11, A-30, D-30).
#
# It judges only the mutants the batch could have disturbed, derived from git
# by `tools/mutantmap derive` against BATCH_BASE, the commit the batch began
# from, and compares every verdict with SCOPED_RECORD, the 0.19.6 baseline
# (A-9). A changed class, a changed killer, an anchor that left its function
# without the batch's maps saying where it went, and a derived mutant that was
# not judged each fail it. SCOPED_PATHS and SCOPED_FUNCS name the batch's move
# and re-home maps, old<TAB>new per line.
#
# THE COMPARATOR IS THE VERDICT, not the sweep's exit: the sweep exits 1 when
# any mutant survives, and five kept equivalents survive by ruling (mAA3 and
# mAA4, caught by the compiler's baselines, 0.19.6 D-85, D-94). A survivor that was caught, a catch that went to another test, and
# NO EVIDENCE are each a changed class, which the comparator fails.
#
# IT NEVER PROMOTES: a partial run is not the release's record, and
# `promote-verdicts` would refuse it anyway. It cleans its build variants on
# every exit, as `mutant-verdicts` does. Exempt from the gate lists by D-30:
# it runs a batch's mutants, by hand, once per batch.
SCOPED_RECORD ?= 7c5e5772:06_docs/mutants/verdicts/since-v0.19.5.log
mutant-scoped:
	@test -n "$(BATCH_BASE)" || { echo "mutant-scoped: name the commit the batch began from: make mutant-scoped BATCH_BASE=<rev>"; exit 2; }
	@mkdir -p $(DIST)
	@go run ./tools/mutantmap derive -base $(BATCH_BASE) -record $(SCOPED_RECORD) > $(DIST)/mutant-scoped.list || exit 1
	@git show $(SCOPED_RECORD) > $(DIST)/mutant-scoped.killers || exit 1
	@if [ ! -s $(DIST)/mutant-scoped.list ] && [ "$(ALLOW_EMPTY)" != 1 ]; then echo "mutant-scoped: FAIL the batch disturbed no mutant since $(BATCH_BASE): a base named wrong reads as nothing to judge; ALLOW_EMPTY=1 says it is meant (red team CQ-21)"; exit 1; fi; \
	  if [ ! -s $(DIST)/mutant-scoped.list ]; then echo "mutant-scoped: the batch disturbed no mutant since $(BATCH_BASE), as ALLOW_EMPTY=1 says; nothing to judge"; exit 0; fi; \
	  MUTANT_KILLERS=$(DIST)/mutant-scoped.killers MUTANT_LIST=$(DIST)/mutant-scoped.list ./scripts/quality/mutant-verdicts.sh $(DIST)/mutant-scoped.log; rc=$$?; \
	  [ $$rc -lt 128 ] || exit $$rc; \
	  go run ./tools/mutantmap compare -base $(BATCH_BASE) -record $(SCOPED_RECORD) -log $(DIST)/mutant-scoped.log -list $(DIST)/mutant-scoped.list $(if $(SCOPED_PATHS),-paths $(SCOPED_PATHS)) $(if $(SCOPED_FUNCS),-funcs $(SCOPED_FUNCS)); cmp=$$?; \
	  $(MAKE) --no-print-directory cache-clean || exit 1; \
	  exit $$cmp

# THE TEST INVENTORY, each 0.19.6 code batch's proof that a move lost no test
# (D-36, RR F5, A-30). It runs app's and modes/tty's tests in three modes
# (plain, -tags property, -race) with `go test -json`, records every test and
# subtest with its outcome, and compares each mode with the committed baseline
# through the batch's move map (INVENTORY_PATHS) and its reviewed renamings
# (INVENTORY_ACCEPT). A test that is gone, one that ends differently, and one
# that fails each fail it; a new test is listed. Exempt from the gate lists by
# D-36: it runs the two trees' suites three times, once per batch, by hand.
INVENTORY_BASE ?= 06_docs/testinv
test-inventory:
	@mkdir -p $(DIST)
	@for m in plain property race; do \
	  go run ./tools/testinv run -mode $$m -out $(DIST)/testinv-$$m.tsv || exit 1; \
	  go run ./tools/testinv compare -base $(INVENTORY_BASE)/$$m.tsv -now $(DIST)/testinv-$$m.tsv $(if $(INVENTORY_PATHS),-paths $(INVENTORY_PATHS)) $(if $(INVENTORY_ACCEPT),-accept $(INVENTORY_ACCEPT)) || exit 1; \
	done

# MUTANT_POLICY decides WHEN the mutant corpus runs in CI. It is
# ONE WORD, AND SWITCHING IS EDITING IT: every mode's plumbing already exists in
# the CI workflow — the schedule trigger, the label trigger and the per-push
# path are all present whatever this says — so a change of mind costs a word
# rather than a workflow rewrite, and no mode's path is deleted to make room for
# another. cmd/watchpost/gates_test.go fails if that stops being true.
#
#   push     every push and pull request. Correct on the merits and the
#            slowest: 1,907 to 3,512 s on 18 cores locally and 131 minutes
#            on a hosted runner at 1,057 mutants (2026-11-09), every time.
#   nightly  the scheduled run only, plus every release tag (the release
#            workflow runs `make verify`, which includes it). Fast pull
#            requests, and a window in which a survived mutant can be merged
#            and found later.
#   label    only when a pull request carries the `run-mutants` label. Fastest,
#            and it trusts whoever remembers to apply it.
#
# HUM LEAD, 2026-09-08: push.
MUTANT_POLICY ?= push

# mutant-policy prints it, so CI reads the decision from the repository rather
# than carrying a second copy of it.
mutant-policy:
	@echo $(MUTANT_POLICY)

# METRIC D: operations implemented more than once with no ratified reason.
# The ledger is 06_docs/duplicates-ratified.md, and a reason in it is RATIFIED
# by the HUM LEAD, never self-issued — the metric's own hardening, without which
# D could be satisfied by writing a justification for every duplicate.
dupes:
	@go run ./tools/dupes

dupes-selftest:
	@go run ./tools/dupes -self-test

# THE PRODUCER/CONSUMER COMPLETENESS CHECK over the closed sets: every member
# has a writer and a reader, or a ratified row saying why not. 0.14.0's debrief
# named it "the single highest-value thing 0.15.0 could inherit".
#
# IN `verify` (HUM LEAD, 2026-09-09). 06_docs/wires-ratified.md holds no
# exemption today; a member left unwired needs a ratified row there, naming the
# writer it awaits and the batch that owes it.
#
# THE LEDGER EXPIRES ITSELF. A row whose member is no longer unwired, or whose
# member no longer exists, is a STALE EXEMPTION and fails. So wiring the member
# is what breaks the build until the row goes — the only version of "remember to
# remove it later" this project has evidence of acting on.
wires:
	@go run ./tools/wires

wires-selftest:
	@go run ./tools/wires -self-test

# lint is golangci-lint (which runs staticcheck) as a BASELINE + RATCHET: this
# tree's known findings are recorded once and anything else fails the build.
# `make lint-update` re-records them, and is the only way an entry leaves.
lint:
	@scripts/lint.sh

lint-update:
	@scripts/lint.sh --update

# Deterministic allocation pins (quality pass §1). They count mallocs, which the race
# detector distorts, so they run in their own non-race step (red-team R2-8); under
# `make race` they skip themselves via the raceEnabled build tag.
#
# THE PATTERN IS NOT ANCHORED, on purpose. A pin's name may say what its
# fixture carries after the budget it measures, as
# TestTickAdvanceAllocBudgetWithATestEventOnTheTape does, and `AllocBudget$$`
# would never select it.
#
# An anchor makes the gate depend on a naming convention nothing enforces, and
# the failure is silent in the worst direction: the test passes locally, is
# listed by `go test -list`, and is never selected. Unanchored, a pin is reached
# because of what it IS rather than what it was remembered to be called.
#
# THREE PINS ARE NAMED, not renamed (0.19.6 PB-7): they were outside the
# pattern, and their names are killer records' names. A race-skipped test that
# measures allocations and that the pattern misses fails
# TestEveryRaceSkippedPinIsInTheAllocBudget (cmd/watchpost).
#
# THE COMPARATOR READS THE RUN (0.19.6 C-8, A-10): every pin reports through
# internal/allocpin, and tools/pins holds each to its baseline, the maximum over
# 10 runs on code identical to e57afeaf: any count above it fails, any byte
# figure more than 0.1 % above it, a baseline pin with no measurement, a test
# that reports none. The run goes to a file, not a pipe: a pipe's exit is its
# last command's, so a red go test would read green. When go test fails the
# comparator still reads the run, to name the failure, and the recipe fails.
# The two gate tests that carry this recipe's name measure nothing, so -skip
# leaves them to `make race`.
PINS_BASELINE ?= 06_docs/perf/pins-e57afeaf.tsv
alloc-budget:
	@mkdir -p $(DIST)
	go test -count=1 -json -run 'AllocBudget|^TestRouterCostsObserverAlmostNothingPerFrame$$|^TestLayoutOncePerViewAndKey$$|^TestTheLineupRowsBuildNoDayCells$$' -skip '^TestTheAllocBudgetSelectsItsPins$$|^TestEveryRaceSkippedPinIsInTheAllocBudget$$' ./... > $(DIST)/alloc-budget.json || { go run ./tools/pins -baseline $(PINS_BASELINE) < $(DIST)/alloc-budget.json; exit 1; }
	go run ./tools/pins -baseline $(PINS_BASELINE) < $(DIST)/alloc-budget.json

# M3'S FIGURES, RE-COUNTED (0.19.6 B0.12, D-30, D-41, D-43, D-44): tools/graph
# type-checks modes/tty and app with their tests and holds the hub's fan-in,
# Dashboard's methods, each area's reach into the model, the map's reach by
# type, app's unexported crossings under the planned map and the map's exports
# no file outside reads at or below 06_docs/graph/figures-0.19.6.tsv, recorded
# on 442a5a01 at 0.19.6's BUILD close so the release's gains hold (D-147).
# MS-7's counts are reported beside theirs. Its own tests show it failing on a
# planted pass-through and a planted rise. Blind spots of the map's exports no
# file outside reads: exported struct fields are not counted, methods named
# Init, Update, View, String or Error are left out by name, and a root test
# counts as a reader.
graph:
	go -C tools/graph run . check -dir ../.. -baseline ../../06_docs/graph/figures-0.19.6.tsv

# M3 READ AGAINST e57afeaf (0.19.6 B0.12): the same figures against
# figures-e57afeaf.tsv, reported and not held, since e57afeaf had no map
# package for the newer figures to count. graph holds the release's figures.
graph-m3:
	go -C tools/graph run . check -read -dir ../.. -baseline ../../06_docs/graph/figures-e57afeaf.tsv

# And the comparator can still fail: against the committed baseline, every pin
# at its maximum passes and each planted fault fails.
pins-selftest:
	@go run ./tools/pins -self-test -baseline $(PINS_BASELINE)

# The map's guard 3 at its full count (0.18.0 W2.4): 10,000 random sequences,
# each printed map compared with a fresh render. Every `go test` runs 200; the
# ten thousand take about two minutes, so they run once, here, not under the
# race detector and not in every mutant's run. Then the history's 90-day
# global-grid soak (0.19.0 W1.2), about 45 seconds and half a gigabyte written.
# EACH TEST BY NAME, OVER ITS TREE (0.19.6 TG-2). A `-run` that matches nothing
# passes with "no tests to run", so a property test a split moved elsewhere
# would leave this gate green and empty: TestThePropertyGatesTestsExist
# (cmd/watchpost) fails when a test named here is declared nowhere under the
# tree it is run over.
property:
	go test -tags property -count=1 -run '^TestThePrintedMapIsAFreshRender$$' ./modes/tty/...
	go test -tags property -count=1 -run '^TestNinetyDaysOfAGlobalGridStayReadable$$' ./platform/history/...

# THE PRODUCT'S WALL-CLOCK BUDGETS, measured without the race detector, on
# every leg (0.19.6 D-124): under it, on a loaded runner, the clock reads the
# runner, so each budget skips under -race and runs here. Each test by name,
# over its tree, as `property`'s are, and TestTheSpeedBudgetGatesTestsExist
# (cmd/watchpost) fails when one is declared nowhere under its tree.
speed-budget:
	go test -count=1 -run '^TestTypeAheadSingleCallBudget$$' ./domains/locations/...
	go test -count=1 -run '^TestPrefixSearchLatencyBudget$$' ./domains/locations/geodata/...

# Wall-clock benchmarks (quality pass §0.1). Local, HUM LEAD. Every benchmark in
# the two trees 0.19.6 splits is in it (0.19.6 D-28), and benchstat is pinned:
#   go install golang.org/x/perf/cmd/benchstat@v0.0.0-20261009192801-be2c69fb417e
# A 0.19.6 batch compares two back-to-back runs against the baseline's on a quiet
# machine: a significant slowdown (p < 0.05) of 2 % or more in both fails the
# batch and goes to the HUM LEAD (D-28). Run outside a batch, it records numbers.
BENCH_PKGS := ./modes/tty/... ./app/... ./platform/snapshot ./domains/fire/hms ./platform/render
quality-bench:
	go test $(BENCH_PKGS) -run '^$$' -bench . -benchmem -count 10 | tee $(DIST)/bench.txt

# The paired comparison D-28 judges a code batch by: the base commit checked
# out in a worktree under dist, then five rounds of base, tree, tree, base,
# each every benchmark in BENCH_PKGS at -count 2, its packages one at a time,
# so each arm's ten samples are spread across the run (0.19.6 D-127), compared
# by the pinned benchstat. A benchmark both pairs show significantly slower by 2 %
# or more fails, and so does a base benchmark with no pair; the result goes to
# the HUM LEAD. Local, on a quiet machine, never in CI: a hosted runner's
# neighbours are not a quiet machine. It starts at `nice` alone, the one heavy
# run never under `taskpolicy -b`, because it measures the performance cores
# (0.19.6 D-86).
BENCH_BASE ?= e57afeaf
bench-pair:
	go run ./tools/benchpair run -base $(BENCH_BASE) -out $(DIST)/benchpair $(BENCH_PKGS)

# THE PUBLIC MIRROR IS REGENERATED AND LINTED HERE, with the other two ledger
# checks, because it is part of the same claim: the gate reads a MACHINE-LOCAL
# ledger — `.gitignore` keeps the harness out of this public repository, rightly
# — so without the mirror every HUM LEAD ratification would live on one disk, a
# fresh clone would report every finding as unratified, and the record of what
# was approved would be one disk failure from gone. Regenerating it here means it
# cannot drift from the ledger it mirrors, and the lint means a machine path
# cannot reach the public tree through it. The gate then fails if the
# regenerated mirror differs from the committed one: a stale public record is a
# finding, and the fix is to commit what was regenerated.
#
# P10 safety-critical check (quality pass §1, red-team R2-2). The harness CLI and the
# exemptions ledger live outside the public tree, so this is a LOCAL gate that must fail
# loud, never skip, when the CLI is absent. A2DH=/path/to/a2dh overrides the lookup.
A2DH ?= a2dh
P10_OUT ?= $(DIST)/p10.json
p10:
	@command -v $(A2DH) >/dev/null 2>&1 || { echo "p10: '$(A2DH)' not found — this gate cannot be skipped; set A2DH=/path/to/a2dh"; exit 1; }
	@mkdir -p $(DIST)
	@$(A2DH) p10 check --json > $(P10_OUT) || { [ -f .a2dh.yml ] || echo "p10: this tree has no .a2dh.yml, the harness's configuration - set the harness up (a2dh init) and run make p10 again"; echo "p10: the P10 check failed - its live findings, or the reason it could not run, are in $(P10_OUT); fix each and run make p10 again"; exit 1; }
	@./scripts/quality/p10-unmatched.sh $(P10_OUT)
	@go run ./tools/p10floor -config .a2dh.yml -ledger .a2dh-p10-exemptions.yml -uncapped $(P10_OUT)
	@./scripts/quality/ledger-ratified.sh
	@python3 ./scripts/quality/p10-ledger-mirror.py
	@./scripts/quality/lint-ledger.sh
	@git diff --quiet --exit-code -- 06_docs/p10-ledger.md || { git diff --stat -- 06_docs/p10-ledger.md; echo "p10: 06_docs/p10-ledger.md differed from the committed copy and has been regenerated; commit the regenerated mirror and run make p10 again"; exit 1; }
	@echo "p10: 0 live, 0 unmatched, 0 unratified ($(P10_OUT))"

# T-M (§10.12): cross-compile matrix — every milestone proves it stays green.
release-matrix:
	@mkdir -p $(DIST)
	@for p in $(PLATFORMS); do \
	  os=$${p%/*}; arch=$${p#*/}; ext=""; [ $$os = windows ] && ext=".exe"; \
	  echo "  building $$os/$$arch"; \
	  CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build $(TRIMPATH) -ldflags '$(LDFLAGS)' -o $(DIST)/$(BINARY)-$$os-$$arch$$ext ./cmd/watchpost || exit 1; \
	done
# `A && B || C` RUNS C WHEN B FAILS: a sha256sum that failed fell through to
# shasum, which succeeded, and the failure was gone. The oracle painted
# sha256sum red alone and release-matrix stayed green.
	@cd $(DIST) && if command -v sha256sum >/dev/null; then sha256sum $(BINARY)-* > checksums.txt; else shasum -a 256 $(BINARY)-* > checksums.txt; fi
	@echo "release-matrix: OK ($(VERSION))"

# hooks installs the pre-push hook into this clone's git folder and points
# git at it: it runs the tests that read the record, in seconds (0.19.0 W0.1,
# FR-10.2). It refuses where it would silence a hook already in place
# (tools/prepush -install). Local to the clone; `git config --unset
# core.hooksPath` takes it off.
hooks:
	@go run ./tools/prepush -install

# Installer smoke test: serve the release matrix locally and run scripts/install.sh
# against it (no GitHub involved), then check the installed binary reports the version.
install-test: release-matrix
	@./scripts/install-test.sh

clean:
	rm -rf $(DIST)

# Regenerate the checked-in JSON Schema (TestPublishedSchemaMatchesGenerator keeps it honest).
# The published file is named for the version it carries, and the version is
# read from the one place that defines it, so a version bump cannot write new
# content under the old file's name while the test, which derives the name,
# looks for a file that does not exist.
SCHEMA_VERSION := $(shell sed -n 's/.*SchemaVersion = "\(.*\)".*/\1/p' platform/snapshot/types.go)
schema:
	go run ./cmd/watchpost schema > pkg/schema/watchpost-report.v$(SCHEMA_VERSION).schema.json
.PHONY: schema
