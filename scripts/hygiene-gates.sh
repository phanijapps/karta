#!/usr/bin/env bash
# scripts/hygiene-gates.sh — rule 7: bloat, dead code and tech debt.
#
# A structure rots from the inside. This gate measures four things per
# unit (zh, each shard, agent-jk) and fails if any number GROWS above its
# recorded baseline. There are no absolute targets: the baseline only
# moves down, so the tree can never get worse than the day the gate landed.
# To lower a baseline, fix the debt, then edit the number here in the same
# commit — the diff is the record.
#
# Run: scripts/hygiene-gates.sh [--report]
#   (default) fail on any regression; --report prints the table only.
# Env:   HYGIENE_ENFORCE=0 prints regressions without failing (advisory).
set -euo pipefail
cd "$(dirname "$0")/../backend"

# ─── baselines (2026-12-05, after slice 1b) — only ever lower these ────────
B_DEADCODE=8      # unreachable funcs (deadcode -test ./...), excluding allowlisted test doubles
B_OVERBUDGET=4    # non-test, non-generated files > 500 LOC
B_NOLINT=110      # nolint directives — each is a suppressed warning
B_MARKERS=0       # TODO|FIXME|HACK in non-test Go
B_DEPRECATED=0    # 'Deprecated:' markers — none today; tracked, not banned
B_PANICS=6        # panic( outside main/test/generated
B_RAWANY=3        # named `any` fields in zh/shards: a JSON-schema object + 2 deliberate YAML sinks (providers/chat.go, registry/skills.go)

report_only=0; [[ "${1:-}" == "--report" ]] && report_only=1
fail=0
declare -a ROWS=()
regress() { # name actual baseline
  local name=$1 actual=$2 base=$3 mark="ok"
  if (( actual > base )); then mark="REGRESSION (+$((actual-base)))"; fail=1; fi
  ROWS+=("$(printf '%-14s %5s  baseline %4s  %s' "$name" "$actual" "$base" "$mark")")
}

exclude='-e third_party -e node_modules -e /cmd/ -e _test.go -e gen.go'
gofiles() { find . -name '*.go' ! -path '*/third_party/*' ! -path '*/node_modules/*' ! -name 'gen.go' "${@}"; }

# ── dead code: whole-program reachability from mains AND tests ───────────
# deadcode finds exported symbols nothing calls — the bloat `unused` cannot
# see. Allowlist: test-double methods that satisfy an interface on purpose.
dead_raw=$(go run golang.org/x/tools/cmd/deadcode@latest -test ./... 2>/dev/null \
  | grep -E '^[a-z].*\.go:[0-9]+:[0-9]+: unreachable (func|method)' || true)
dead_total=$(printf '%s\n' "$dead_raw" | grep -c . || true)
dead_allowed=$(printf '%s\n' "$dead_raw" | grep -cE '_test\.go:.*(fake|stub|spy|double)[A-Za-z]*\.' || true)
regress deadcode $((dead_total - dead_allowed)) $B_DEADCODE

# ── bloat: files over the LOC budget that the gates do not grandfather ───
over=0
while IFS= read -r f; do
  loc=$(wc -l < "$f")
  if (( loc > 500 )); then
    # the LOC grandfathers live in backend-gates.sh; mirror them here
    case "$f" in
      ./shards/memory/alaya/internal/ladybug/db.go|./shards/memory/alaya/internal/ladybug/memory_store.go|./shards/memory/alaya/fakedriver.go|./zh/domain/memory.go) ;;
      *) over=$((over+1)); ROWS+=("$(printf '   over budget: %s (%d LOC)' "$f" "$loc")") ;;
    esac
  fi
done < <(gofiles -not -name '*_test.go')
regress over_budget $over $B_OVERBUDGET

# ── suppressed warnings ───────────────────────────────────────────────────
nolint=$(grep -rn 'nolint' --include='*.go' . 2>/dev/null | grep -v third_party | grep -c . || true)
regress nolint $nolint $B_NOLINT

# ── debt markers (may not grow; today zero) ───────────────────────────────
markers=$(grep -rnE '\b(TODO|FIXME|HACK)\b' --include='*.go' . 2>/dev/null | grep -v third_party | grep -v _test.go | grep -c . || true)
regress markers $markers $B_MARKERS

deprecated=$(grep -rni 'Deprecated:' --include='*.go' . 2>/dev/null | grep -v third_party | grep -v _test.go | grep -c . || true)
regress deprecated $deprecated $B_DEPRECATED

# ── panics outside main/test/generated ─────────────────────────────────────
panics=$(gofiles -not -name '*_test.go' -not -path './zh/cmd/*' -not -path './cmd/*' -not -path '*/cmd/*' \
  | xargs grep -c 'panic(' 2>/dev/null | awk -F: '{s+=$2} END{print s+0}')
regress panics $panics $B_PANICS

# ── type-erased seams: a NAMED field or parameter of type `any` in zh/ or a
# shard (the `Deps.Raw any` + type-assert smell). printf-style `...any`
# variadics and json.Unmarshal targets are idiomatic and excluded.
rawany=$(grep -rnE '^\s+[A-Z][A-Za-z]*\s+(\*?any|any)\s*(`|$)|^\s+[a-z][A-Za-z]*\s+any[,)]' --include='*.go' zh shards 2>/dev/null \
  | grep -v _test.go | grep -vE '\.\.\.any|, args \.\.\.any|v any\)' | grep -c . || true)
regress raw_any $rawany $B_RAWANY

# ── report ─────────────────────────────────────────────────────────────────
echo "hygiene (rule 7) — ratchet: a number may only go down"
for r in "${ROWS[@]}"; do echo "  $r"; done
if (( fail )) && [[ "${HYGIENE_ENFORCE:-1}" != "0" && $report_only -eq 0 ]]; then
  echo "hygiene gates: FAILED — a number grew above its baseline (see scripts/hygiene-gates.sh)" >&2
  exit 1
fi
echo "hygiene gates: OK"
