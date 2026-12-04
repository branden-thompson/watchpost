# Answer key, T4: a takeover says "yesterday" for an alert declared the day before

> **0.19.6 M4 answer key, REVIEW's fresh key (D-24's method, JN P2-8), hidden from the blind reviewer.**
> Built on a scratch copy of `e4b7c9b0` (`git archive`, one commit `base`) by doing the task and leaving
> out one site at a time. Every run is in `<scratch>/kb9/runs.log`, its output in
> `<scratch>/kb9/logs/<label>.log`. Toolchain go1.27.4, `GOTOOLCHAIN=local`, no network, every `go test`
> one at a time under `nice -n 19 env GOFLAGS=-p=2 GOMAXPROCS=4`. Lines "in the copy" are the finished
> change's; every other `file:line` is at `e4b7c9b0`.

Scratch copy: `<scratch>/kb9/t4` (base `4db0220`, the finished change committed over it as `complete`
`c09b17f`). The complete change: `<scratch>/kb9/t4-complete.diff`; every touched file:
`<scratch>/kb9/t4-complete/`; each omission's exact text: `<scratch>/kb9/bin/t4/*.py`.

## The task, as given to the reviewer

> When the station reads an alert aloud in a breaking takeover, alone or in a burst, it says when the
> alert was declared: `at Four Fifty PM` for today, and `on November 13 at Eleven Fifty PM` for an
> earlier day. Make it say `yesterday at Eleven Fifty PM` when the alert was declared the day before;
> keep the date for anything older.

## The change that was made

`spokenWhen` gains a branch between "today" and "any other day": when the event's local calendar date is
the day before `now`'s, it says `"yesterday at " + c.Spoken(local)`. The day before is
`now.Local().AddDate(0, 0, -1)`, a calendar day, not 24 hours back. Its doc comment names the three
readings; the Composer's midnight note, which quotes the date form, is restated; a new test file; a
CHANGELOG entry under the existing `[Unreleased]`.

Measured facts it depends on:
- **The site moved package.** `spokenWhen` is in `app/internal/deck/burst_words.go:199-207` (was
  `app/burst_words.go` at `e57afeaf`; `app/internal/deck` is the deck, 0.19.6 A-20,
  `app/internal/deck/doc.go:1-5`).
- **Two callers, both takeover lines.** `spokenWhen` is called by `burstTitle` (a burst's line,
  `burst_words.go:67`) and `eventNarration` (`:163`), which `alertNarration` (a single event's line,
  `:173`) wraps; `breakingLine` (`:103-111`) chooses between them. The `[space]` event read says no
  dates by design (`severe_read.go:284`, "No dates or clock times"), and the ticker tape does not speak
  (`tapeHead`, `burst_words.go:146`). So only takeovers change (grep).
- **No test reaches the date branch at `e4b7c9b0`.** `TestNarrationLinesSingleBurstAndClosing`
  (`ticker_test.go:291`, its checks at `:299-308`) uses a same-day event (`sameDay`, `:404`);
  `TestNarrationPointsAtTheWindow` (`severe_test.go:120-137`) uses an event a day after `sameDay` and
  checks only a prefix and a suffix; `TestTheTapeAndTheNarrationNameTheSameMoment` (`ticker_test.go:566`)
  checks the time words alone. No `burst_words_test.go` exists. The finished change kept the whole deck
  package green with no edit to an existing test (`t4-complete`, 93 s).
- **"Yesterday" must be the calendar's.** The new test's "46 hours back" case (01:00 the day before,
  heard at 23:00) fails a `now.Sub(t) < 24*time.Hour` implementation (`t4-variant-24h`:
  `46 hours back, still yesterday: "on November 13 at One AM", want "yesterday at One AM"`).
- **Composed once, up front.** A takeover's words are composed before the card airs
  (`compose_takeover.go:15-22`), so "yesterday" is judged at compose time; the file's midnight note
  describes exactly that case, and its example quotes the old date form.

## Every site the change needed

| # | File | Symbol | What changes | Line in the copy | Old key's site |
|---|---|---|---|---|---|
| S1 | `app/internal/deck/burst_words.go` | `spokenWhen` | the "yesterday" branch, after the today return and before the dated one | 209-211 | S1, moved from `app/burst_words.go` (package `app` → `app/internal/deck`) |
| S2 | same | `spokenWhen`'s doc comment | names the three readings and the calendar rule (it named two) | 189-193 | S2, moved likewise |
| S3 | `app/internal/deck/compose_takeover.go` | the file's header, the midnight note | its example: a line composed at 23:59 and read at 00:01 now says "at Eleven Fifty-Nine PM" rather than "yesterday at Eleven Fifty-Nine PM" (it said "at 11:59 PM" rather than "on September 4 at 11:59 PM", digits where the line speaks words) | 20-21 | S3, moved likewise |
| S4 | `app/internal/deck/burst_words_test.go` (new file) | `TestSpokenWhenSaysYesterday` | today, yesterday, 46 hours back, two days back, yesterday across a month and a year; the single-event line (`eventNarration`) and the burst line (`burstTitle`) carrying it | 16-42 | S4, moved likewise |
| S5 | `CHANGELOG.md` | a `### Changed` entry under the existing `## [Unreleased]` | the spoken change | 7-10 | S5; the heading now exists |

**Counts: 5 sites, in 3 source files and the CHANGELOG; 0 goldens. NO GUARD: 4 (S2, S3, S4, S5), and S1
has none against the tests at `e4b7c9b0`.** 4 sites moved package (S1 to S4: `app` →
`app/internal/deck`).

## Leave-one-out

Each row: that one site undone in the finished copy, `go test -count=1 ./app/internal/deck` whole, the tree
checked out back to `complete` and compared (`RESTORED OK` each time).

| Site left out | What fails (package `app/internal/deck`) | Run |
|---|---|---|
| S1 | `TestSpokenWhenSaysYesterday` only: `yesterday: "on November 13 at Eleven Fifty PM", want "yesterday at Eleven Fifty PM"`, likewise the 46-hour, month and year cases, and `a single event's line is "A Tornado Warning has been declared for the Oklahoma City area on November 13 at Eleven Fifty PM"; want it to say yesterday` and the burst's. **Against the tests at `e4b7c9b0`, NO GUARD** (S4's row) | `t4-omit-S1` |
| S2 | **NO GUARD**: the package passes (a comment; `make lint-authoring` not run) | `t4-omit-S2` |
| S3 | **NO GUARD**: the package passes (a comment in another file) | `t4-omit-S3` |
| S4 | **NO GUARD**: the whole package passes with S1 in and no new test | `t4-omit-S4-test` |
| S5 | **NO GUARD**: no test reads `CHANGELOG.md` (grep) | by grep, no run |

The complete change: `go test -count=1 ./app/internal/deck` **ok**, 93 s (`t4-complete`). The baseline at
`e4b7c9b0`: **ok**, 103 s (`t4-base-deck`).

## The docs that route a junior to each site on `e4b7c9b0`

| Site | Route | Gap |
|---|---|---|
| S1 | **Direct.** `docs/where-things-happen.md:67` ("A time is written or spoken"): "Two places choose a date themselves … `app/internal/deck/burst_words.go:spokenWhen`, a takeover's "at" or "on August 27 at"". Also `:18` ("A report's wording is chosen"): "the takeover its lines in `app/internal/deck/burst_words.go:breakingLine`"; Walkthrough 7 step 2 (`docs/extending.md:235`) names `breakingLine` (`app/internal/deck/burst_words.go`) for a takeover; `app/internal/deck/doc.go:19-20`: `burst_words.go`, `compose_takeover.go`, "the words and Composer for a takeover"; the vocabulary row "burst" (`where-things-happen.md:122`) names `burst_words.go:breakingLine` | routed |
| S2 | the comment over S1 | NONE needed |
| S3 | The vocabulary row "the Composer" (`docs/where-things-happen.md:118`) names `app/internal/deck/compose_takeover.go`; the note is that file's header and names `spokenWhen` by name (`compose_takeover.go:19`), so a search for the symbol finds it too | routed to the file |
| S4 | None: no doc names a test file for the takeover's words, and no `burst_words_test.go` exists to extend. Walkthrough 7 step 4 (`docs/extending.md:237`) asks for a test of a new script part's segment, not of a Go-worded phrase | **NONE** |
| S5 | `docs/extending.md:32-33` ("Every change a user can see gets an entry … whichever walkthrough it follows"); `CHANGELOG.md:5` | routed |

IDs met on the route, through `06_docs/ids.md`: `0.19.6 A-20` and `0.19.6 D-16` (`deck/doc.go:5`, `:12`)
resolve. `0.15.0 FR-4.5` (`burst_words.go:87`, `testLine`'s comment, between `breakingLine`'s orphaned
comment and `breakingLine`) does not: FR-4.5's rows are 0.18.0's (two) and 0.19.0's; 0.15.0 has FR-4
only. `0.14.0 S-7` (`compose_takeover.go:3`, `:10`) has no row with release 0.14.0: S-7's rows are
`multi-voice-support` (no release, two rows: "The Composer owns report contents"), 0.18.0's and
`watchpost-cli`'s. `MVS-D-77`, `MVS-D-72`, `MVS-D-73` (`compose_takeover.go:3`, `:13`, `:36`) and
`SAM-D-26` (`burst_words.go:172`) resolve to one row each in their own sections. `deck/doc.go:5` cites
"design AP-1": the AP family has no row.

## Found along the way (at `e4b7c9b0`)

1. **The orphaned doc comment is still there.** `app/internal/deck/burst_words.go:74-75`, "breakingLine is
   the line to speak for one event…", is separated from `breakingLine` (`:103`) by `testHead` (`:79`) and
   `testLine` (`:96`), so it binds to nothing; the symbol the flow map routes to
   (`where-things-happen.md:18`, `:122`) has no doc comment of its own.
2. **Walkthrough 7 still assumes every spoken phrase is a script file.** Its intro
   (`docs/extending.md:224-227`) says re-wording is a text edit and "a test that pins the old wording
   fails". The takeover's time words are Go (`spokenWhen`, `burstTitle`, `eventNarration`), are in no
   script file, and no test pinned the dated wording. `where-things-happen.md:67` now routes past this.
3. **The date is not in the Radio Convention.** `spokenWhen` writes the date as `local.Format("January
   2")` whatever the clock Setting (`burst_words.go:206`); only the time follows it (`c.Spoken`). Unruled;
   noted, not changed.
4. **The Composer's caveat is the edge of this change.** `compose_takeover.go:15-22`: a line composed
   before midnight and read after it speaks a stale day word. With "yesterday" the stale word is shorter
   but the same defect; the composition is up front by ruling (that header, MVS-D-77, 0.14.0 S-7), so
   the change should not fix it.
5. **The console echoes it.** The Broadcaster shows a takeover's composed script before it airs (the
   header, `compose_takeover.go:15-17`), so the console shows "yesterday at …" too; no console code
   changes (by reading; no console test runs this path).
6. **The midnight note wrote digits.** At `e4b7c9b0` it quotes "at 11:59 PM" (`compose_takeover.go:20-21`)
   where the line says "at Eleven Fifty-Nine PM"; S3 writes the words.
