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
REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)" # captured BEFORE the cd below (03's lesson: a re-derived $0 after a cd is wrong)
cd "$REPO_ROOT/backend"

# ─── baselines (2026-12-05, after slice 1b) — only ever lower these ────────
B_DEADCODE=8      # unreachable funcs (deadcode -test ./...), excluding allowlisted test doubles
B_OVERBUDGET=4    # non-test, non-generated files > 500 LOC
B_NOLINT=220      # nolint directives — each is a suppressed warning. 110 → 209 on 2026-12-05: the ratchet began measuring zh + shards (donor-verbatim directives in the copied engine); 209 → 213 on 2026-12-05: the ratchet began measuring daemon/ (4 donor-verbatim); 213 → 217 on 2026-12-05: the root (4 donor-verbatim — attempted-durable-first emits, best-effort abandons); 217 → 219 on 2026-12-05: the chat ward plane's event emit (2 donor-verbatim, back with 08); 219 → 220 on 2026-12-05: agent-jk/wardtools' best-effort process-group kill (donor-verbatim). Not because debt grew
B_MARKERS=0       # TODO|FIXME|HACK in non-test Go
B_DEPRECATED=0    # 'Deprecated:' markers — none today; tracked, not banned
B_PANICS=12       # panic( outside main/test/generated. 6 → 11 on 2026-12-05: the ratchet began measuring zh + shards — 5 invariant guards (embedded asset missing ×3, crypto/rand unavailable, Must-style duplicate tool name); 11 → 12 on 2026-12-05: apiconformance's runtime.Caller-impossible guard (donor-verbatim)
B_RAWANY=3        # named `any` fields in zh/shards: a JSON-schema object + 2 deliberate YAML sinks (providers/chat.go, registry/skills.go)
B_LINT=50         # golangci-lint (backend config) over zh + every shard: 02/04's exported-comment debt, entered with 05 when the lint was first run there — only ever lower

report_only=0; [[ "${1:-}" == "--report" ]] && report_only=1
fail=0
declare -a ROWS=()
regress() { # name actual baseline
  local name=$1 actual=$2 base=$3 mark="ok"
  if (( actual > base )); then mark="REGRESSION (+$((actual-base)))"; fail=1; fi
  ROWS+=("$(printf '%-14s %5s  baseline %4s  %s' "$name" "$actual" "$base" "$mark")")
}

exclude='-e third_party -e node_modules -e /cmd/ -e _test.go -e gen.go'
# EVERY row measures the donor AND the rebuilt tree (zh + shards). The
# rebuilt tree sits beside backend/, so `find .` from here never saw it:
# five of eight rows were donor-only (05's finding, reviewer P2-7).
gofiles() { find . "$REPO_ROOT/zh" "$REPO_ROOT/shards" "$REPO_ROOT/daemon" "$REPO_ROOT/agent-jk" -name '*.go' ! -path '*/third_party/*' ! -path '*/node_modules/*' ! -name 'gen.go' "${@}" 2>/dev/null; }
# The REBUILT tree (zh + shards) sits BESIDE backend/, so `find .` from here
# never saw it — the LOC budget was measured on the donor alone (05's
# finding: zh/domain had an 865-line file and the gate said over_budget 0).
newtree_gofiles() { gofiles "${@}"; } # kept for the over_budget loop's clarity

# ── dead code: whole-program reachability from mains AND tests ───────────
# deadcode finds exported symbols nothing calls — the bloat `unused` cannot
# see. Allowlist: test-double methods that satisfy an interface on purpose.
dead_raw=$(go run golang.org/x/tools/cmd/deadcode@latest -test ./... 2>/dev/null \
  | grep -E '^[a-z].*\.go:[0-9]+:[0-9]+: unreachable (func|method)' || true)
# The rebuilt tree, measured from the WORKSPACE root so every caller in
# every module is reachable. Since 07 the daemon has a main, so its own
# names are measured too (^zh|^shards|^daemon); 07 deleted the four that
# were dead (two test helpers only the donor's CLI tests used, two dead in
# the donor as well) (inside one module, zh alone reports 72 false
# hits — all called by shards or the composition root).
# The rebuilt tree ONLY (the zhd root is a caller, not a subject: filter
# the output to ^zh/ and ^shards/ or the donor's own dead code leaks in).
# Allowlisted by NAME — the FLOOR (08): one .Def method that satisfies
# domain.Tool by delegation, which deadcode cannot see. 07 made the 14
# harness entry points 04/05 recorded reachable; 08 made NewWardGuard
# reachable (the product's chat ward plane) and deleted ChatToolSet (the
# donor's chat-plane builder, superseded by the seam's Tools() plane).
# WardsTool — the chat's read-only roster — is RESTORED through the seam
# (domain.WardTools.Index); an earlier claim that it was dead was wrong.
# A name here is a promise the next change keeps.
newtree_allow='shards/engine/eino/contextbudget\.go:[0-9]+:[0-9]+: unreachable func: readFileTool\.Def$' dead_newtree=$(cd "$REPO_ROOT" && CGO_ENABLED=1 go run golang.org/x/tools/cmd/deadcode@latest -test zbot/zh/... zbot/shard/... zbot/daemon/... zbot/agent-jk/... ./backend/zh/cmd/zhd/ 2>/dev/null \
  | grep -E '^(zh|shards|daemon|agent-jk)/[^ ]*\.go:[0-9]+:[0-9]+: unreachable (func|method)' \
  | grep -vE "$newtree_allow" || true)
dead_raw="$(printf '%s\n%s\n' "$dead_raw" "$dead_newtree")"
dead_total=$(printf '%s\n' "$dead_raw" | grep -c . || true)
dead_allowed=$(printf '%s\n' "$dead_raw" | grep -cE '_test\.go:.*(fake|stub|spy|double)[A-Za-z]*\.' || true)
regress deadcode $((dead_total - dead_allowed)) $B_DEADCODE

# ── bloat: files over the LOC budget that the gates do not grandfather ───
over=0
while IFS= read -r f; do
  loc=$(wc -l < "$f")
  if (( loc > 500 )); then
    # the LOC grandfathers live in backend-gates.sh; mirror them here
    case "${f#"$REPO_ROOT"/}" in
      ./shards/memory/alaya/internal/ladybug/db.go|./shards/memory/alaya/internal/ladybug/memory_store.go|./shards/memory/alaya/fakedriver.go|./zh/domain/memory.go|shards/memory/alaya/internal/ladybug/db.go|shards/memory/alaya/internal/ladybug/memory_store.go|shards/memory/alaya/fakedriver.go|zh/domain/memory.go) ;;
      *) over=$((over+1)); ROWS+=("$(printf '   over budget: %s (%d LOC)' "$f" "$loc")") ;;
    esac
  fi
done < <(gofiles -not -name '*_test.go'; newtree_gofiles -not -name '*_test.go')
regress over_budget $over $B_OVERBUDGET

# ── suppressed warnings ───────────────────────────────────────────────────
nolint=$(grep -rn 'nolint' --include='*.go' . "$REPO_ROOT/zh" "$REPO_ROOT/shards" "$REPO_ROOT/daemon" "$REPO_ROOT/agent-jk" 2>/dev/null | grep -v third_party | grep -c . || true)
regress nolint $nolint $B_NOLINT

# ── debt markers (may not grow; today zero) ───────────────────────────────
markers=$(grep -rnE '\b(TODO|FIXME|HACK)\b' --include='*.go' . "$REPO_ROOT/zh" "$REPO_ROOT/shards" "$REPO_ROOT/daemon" "$REPO_ROOT/agent-jk" 2>/dev/null | grep -v third_party | grep -v _test.go | grep -c . || true)
regress markers $markers $B_MARKERS

deprecated=$(grep -rni 'Deprecated:' --include='*.go' . 2>/dev/null | grep -v third_party | grep -v _test.go | grep -c . || true)
regress deprecated $deprecated $B_DEPRECATED

# ── panics outside main/test/generated ─────────────────────────────────────
# daemon/boot is the composition recipe — main's body (08): its six
# fail-fast panics (mount.go: unbound-slot getters after a mount, the
# tool plane that could not be evaluated) are startup invariants, main's
# own class — the same six 07 excluded under */cmd/*. The product's main
# package lives at its module root (agent-jk/*.go), not under cmd/ — the
# same exemption by its real name: package main may panic on an
# impossible startup invariant (ui_embed.go's fs.Sub of the embed prefix).
panics=$(gofiles -not -name '*_test.go' -not -path './zh/cmd/*' -not -path './cmd/*' -not -path '*/cmd/*' -not -path '*/daemon/boot/*' -not -path '*/agent-jk/*.go' \
  | xargs grep -c 'panic(' 2>/dev/null | awk -F: '{s+=$2} END{print s+0}')
regress panics $panics $B_PANICS

# ── type-erased seams: a NAMED field or parameter of type `any` in zh/ or a
# shard (the `Deps.Raw any` + type-assert smell). printf-style `...any`
# variadics and json.Unmarshal targets are idiomatic and excluded.
rawany=$(grep -rnE '^\s+[A-Z][A-Za-z]*\s+(\*?any|any)\s*(`|$)|^\s+[a-z][A-Za-z]*\s+any[,)]' --include='*.go' "$REPO_ROOT/zh" "$REPO_ROOT/shards" "$REPO_ROOT/daemon" "$REPO_ROOT/agent-jk" 2>/dev/null \
  | grep -v _test.go | grep -vE '\.\.\.any|, args \.\.\.any|v any\)' | grep -c . || true)
regress raw_any $rawany $B_RAWANY

# golangci-lint over the rebuilt tree (zh + shards, each its own module,
# the backend's config): a count of findings, ratcheted. The Taskfile's
# lint:zh / lint:shards are the strict local form; this is the gate.
lint_total=0
# A missing linter must FAIL the gate, never count as zero findings (the
# fail-open class this repo has already been bitten by twice).
if ! command -v golangci-lint >/dev/null 2>&1; then
  echo "GATE FAIL: golangci-lint not on PATH — the lint ratchet cannot measure" >&2
  fail=1
fi
# glob against the repo root (the cwd is backend/): every module with a go.mod
mods=("$REPO_ROOT"/zh "$REPO_ROOT"/shards/*/ "$REPO_ROOT"/daemon "$REPO_ROOT"/agent-jk)
lint_ran=0
for moddir in "${mods[@]}"; do
  command -v golangci-lint >/dev/null 2>&1 || break
  mod="${moddir#"$REPO_ROOT"/}"; mod="${mod%/}"
  [[ -f "$REPO_ROOT/$mod/go.mod" ]] || continue
  cfg="$REPO_ROOT/backend/.golangci.yml"
  out=$(cd "$REPO_ROOT/$mod" && CGO_ENABLED=1 GOWORK=off golangci-lint run --config "$cfg" ./... 2>&1) || true
  n=$(printf '%s\n' "$out" | grep -cE '\.go:[0-9]+:[0-9]+: ' || true) # grep -c exits 1 on zero: not an error here
  # A linter that did not RUN (bad config, build failure) must fail the
  # gate, not count as zero. golangci-lint prints "0 issues." on a clean
  # run; anything else with zero finding-formatted lines is a broken run.
  if [[ "$n" == 0 ]] && ! printf '%s\n' "$out" | grep -qE '^0 issues\.|no issues'; then
    echo "GATE FAIL: lint over $mod did not run: $(printf '%s\n' "$out" | grep -iE 'level=error|panic:|cannot|failed to|no go files' | head -1)" >&2
    fail=1
  fi
  lint_total=$((lint_total + n))
  lint_ran=$((lint_ran + 1))
done
if (( lint_ran == 0 )); then
  echo "GATE FAIL: lint ran over zero modules — the gate measured nothing" >&2
  fail=1
fi
regress lint "$lint_total" $B_LINT

# ── report ─────────────────────────────────────────────────────────────────
echo "hygiene (rule 7) — ratchet: a number may only go down"
for r in "${ROWS[@]}"; do echo "  $r"; done
if (( fail )) && [[ "${HYGIENE_ENFORCE:-1}" != "0" && $report_only -eq 0 ]]; then
  echo "hygiene gates: FAILED — a number grew above its baseline (see scripts/hygiene-gates.sh)" >&2
  exit 1
fi
echo "hygiene gates: OK"
