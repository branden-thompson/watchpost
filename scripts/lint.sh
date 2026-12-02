#!/usr/bin/env bash
# lint.sh — golangci-lint (which runs staticcheck) as a BASELINE + RATCHET.
#
# WHY NOT A CLEAN BILL. Neither linter has ever run as a gate here, so the tree
# starts with findings that predate the gate; demanding zero would mean either a
# large unrelated change or a gate nobody turns on. The ratchet is what a gate
# is FOR: this tree's known findings are recorded once, and the build fails on
# anything that is not one of them.
#
# IT RATCHETS BOTH WAYS. A finding that has been fixed also fails, with the line
# to delete — otherwise the baseline silently keeps room for a defect to come
# back into, which is the stale-exemption shape platform/closedset exists to
# stop.
#
# THE FINGERPRINT IS FILE + RULE, NOT FILE + LINE. A line number moves whenever
# anything above it does, and a baseline that churns on every edit is one people
# regenerate without reading.
set -uo pipefail
cd "$(dirname "$0")/.."

BASELINE=scripts/lint-baseline.txt
tmp=$(mktemp) || exit 1
trap 'rm -f "$tmp" "$tmp.now"' EXIT

# THE JSON GOES TO A FILE. Both writers default to stdout, so asking for JSON
# there yields the text report interleaved with it — five lines of "JSON" that
# no parser accepts.
# PINNED, as the Makefile's govulncheck is: a linter that tracks its newest
# rules would break this ratchet on somebody else's release schedule. A new rule
# is a decision to take deliberately, by moving this line and re-recording.
# (govulncheck reads the newest advisories whatever its own version.)
# THE EXIT CODE IS READ, NOT DISCARDED (F-118). 0 is clean and 1 is "issues
# found", which the ratchet below judges; anything else (3 = a package failed
# to load, 4 = timeout, 7 = bad config) means the run did not happen, and a run
# that did not happen reports no findings, which must not read as clean.
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 \
  run --output.json.path "$tmp" ./... >/dev/null 2>&1
lint_rc=$?
if [ "$lint_rc" -ne 0 ] && [ "$lint_rc" -ne 1 ]; then
  echo "lint: golangci-lint exited $lint_rc — the run did not complete, so there is nothing to judge" >&2
  exit 1
fi
if [ ! -s "$tmp" ]; then
  echo "lint: golangci-lint produced nothing — the gate cannot report on a run that did not happen" >&2
  exit 1
fi
# THE GRAPH TOOL IS A MODULE OF ITS OWN (0.19.6 D-30): ./... above never
# reaches it, so it is linted in its directory, the same pinned linter, and
# its findings join the ratchet under their repository paths.
graph_json="$tmp.graph"
trap 'rm -f "$tmp" "$tmp.now" "$graph_json"' EXIT
(cd tools/graph && go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 \
  run --output.json.path "$graph_json" ./... >/dev/null 2>&1)
graph_rc=$?
if { [ "$graph_rc" -ne 0 ] && [ "$graph_rc" -ne 1 ]; } || [ ! -s "$graph_json" ]; then
  echo "lint: golangci-lint in tools/graph exited $graph_rc or produced nothing — the run did not complete" >&2
  exit 1
fi

# file<TAB>linter/code — the code is staticcheck's when it names one. The file
# is written with forward slashes, as the baseline is, whatever the system's
# separator: Windows reports app\internal\..., the same file (0.19.6 A-92).
python3 - "$tmp" "$graph_json" >"$tmp.now" <<'PY'
import json, re, sys
sys.stdout.reconfigure(newline="\n")  # Windows' Python ends a printed line with \r\n; the baseline's end with \n
issues = []
for arg, prefix in ((sys.argv[1], ""), (sys.argv[2], "tools/graph/")):
    with open(arg) as f:
        issues += [(prefix, i) for i in json.load(f).get("Issues") or []]
seen = {}
for prefix, i in issues:
    path = (prefix + i.get("Pos", {}).get("Filename", "?")).replace("\\", "/")
    rule = i.get("FromLinter", "?")
    m = re.match(r"([A-Z]{2}\d{4}):", i.get("Text", ""))
    if m:
        rule += "/" + m.group(1)
    key = f"{path}\t{rule}"
    seen[key] = seen.get(key, 0) + 1
for k in sorted(seen):
    print(f"{seen[k]}\t{k}")
PY

if [ "${1-}" = "--update" ]; then
  cp "$tmp.now" "$BASELINE"
  echo "lint: baseline written ($(wc -l <"$BASELINE" | tr -d ' ') entries)"
  exit 0
fi

if [ ! -f "$BASELINE" ]; then
  echo "lint: no baseline yet — run 'make lint-update' and read what it records" >&2
  exit 1
fi

new=$(comm -13 <(sort "$BASELINE") <(sort "$tmp.now"))
gone=$(comm -23 <(sort "$BASELINE") <(sort "$tmp.now"))
rc=0
if [ -n "$new" ]; then
  echo "lint: NEW findings — this change introduced them:" >&2
  echo "$new" | sed 's/^/  /' >&2
  rc=1
fi
if [ -n "$gone" ]; then
  echo "lint: findings in the baseline that no longer occur. Take them out with 'make lint-update'," >&2
  echo "      or the baseline keeps room for them to come back:" >&2
  echo "$gone" | sed 's/^/  /' >&2
  rc=1
fi
[ $rc -eq 0 ] && echo "lint: no new findings ($(wc -l <"$BASELINE" | tr -d ' ') baselined)"
exit $rc
