#!/usr/bin/env bash
# backend-gates.sh — mechanical enforcement for docs/development/go-rules.md.
# Wired into `task verify` (rule [gate] entries). Exit 1 on any violation.
#
# Honest-scope note: these gates are the MECHANICAL floor. Where a rule's
# full claim exceeds what grep can prove (I/O signatures take ctx, test
# files exercise entrypoints, AGENTS.md content quality, channel
# ownership outside engine streams), the residual check is the
# zbot-reviewer's — the rules doc says so per rule.
set -euo pipefail
# Capture the repo root while $0 is still valid from the caller's cwd:
# the rebuilt shards (shards/<name>) are siblings of backend/, and later
# blocks must cd to them — a second `dirname "$0"` after the cd below
# resolves relative to backend/ and fails.
REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$(dirname "$0")/../backend"

# Optional mode: --budget runs the suite and enforces rule 4.3's
# measured warm-run budget (machine-qualified; constants below).
if [[ "${1:-}" == "--budget" ]]; then
  # Seconds, warm run, this dev box, WITHOUT -race (go-rules.md 4.3; rule 3.1's
  # race run is unbudgeted). The ledger of raises:
  #   20→25 add-chat-streaming (~2s of chat-stream tests; 19.8–21.2s variance
  #     made the 20s line flaky);
  #   25→28 add-chat-modes (mode-branch tests ~2s);
  #   28→30 ward-v2/harden-mcp/add-ward-hosting (REAL-process tests: shell
  #     group-kill poll, spawned stdio MCP servers, symlink containment —
  #     ~2.5s that cannot shrink without losing the proofs; observed 28.2s);
  #   30→32 engine-adk-spine + hook-runner + ui-preferences (2026-11-28): the
  #     suites that landed after the 30s line — hook-runner (internal/hook
  #     1.06s, measured; a package the 28→30 raise never saw),
  #     ui-preferences's handler tests (~0.2s, its signoff), engine-adk-spine —
  #     put the suite ~1–3s over the 28.2s baseline on a box with ±1s run
  #     variance: 30.9 / 30.1 / 29.1s in three consecutive warm runs, the
  #     first two over the line (seven runs that day spanned 29.1–31.1s).
  #     NOT uiprefs: it costs this gate 14ms (1.035s with -race, 0.014s
  #     without). mcpclient sits at 4.8–5.4s (the spawned-server proofs
  #     justified above). Headroom is 0.9s over the observed max — less
  #     than the 28→30 raise's 1.8s, which still failed twice: a quiet-box
  #     run over 32 means the next move is shedding fixed cost (the three
  #     ~4–5s packages), not another raise. A change that adds ≥0.9s
  #     still fails.
  #   32→44 complete-goal-runtime-followups + delegation triage (2026-12-04):
  #     the engine package's delegation, handoff, steering and review suites
  #     now complete instead of aborting at the handoff barrier — sixteen tests
  #     that failed fast under a nil-admission harness run to completion with
  #     real SQLite work under the production-faithful one (delegation triage
  #     task 1.1), and the runtime-followups change added both-loop lifecycle,
  #     stream, verdict and steering suites. Three consecutive warm four-thread
  #     runs: 41.6 / 39.6 / 37.0s (internal/engine/eino 14–17s, flagged >5s: it
  #     is the engine package; its heaviest single test is the 5.0s locked-
  #     database observer test, which is also racy in isolation — PASS 5.0s /
  #     FAIL 1.1s — and is the first fixed cost to shed). Headroom is 2.4s over
  #     the observed max. The next structural lever is fixed cost, not another
  #     raise: hundreds of file-backed test databases opened per run in
  #     internal/engine/eino; add-composition-runtime may revisit that harness.
  TOTAL_BUDGET=44
  PER_PKG=5         # seconds; over this a package is flagged
  # Keep the timing workload reproducible without oversubscribing small hosts.
  # An explicit caller setting wins; the separate race suite is unaffected.
  budget_procs="${GOMAXPROCS:-}"
  if [[ -z "$budget_procs" ]]; then
    budget_procs=$(nproc 2>/dev/null || getconf _NPROCESSORS_ONLN 2>/dev/null || printf '1')
    if (( budget_procs > 4 )); then budget_procs=4; fi
  fi
  if [[ ! "$budget_procs" =~ ^[1-9][0-9]*$ ]]; then
    echo "budget gate: GOMAXPROCS must be a positive integer" >&2; exit 1
  fi
  echo "budget workload: GOMAXPROCS=$budget_procs | $(go version | cut -d' ' -f3) @ $(hostname)"
  start=$(date +%s)
  if ! out=$(GOMAXPROCS="$budget_procs" CGO_ENABLED=1 go test -count=1 ./... 2>&1); then
    printf '%s\n' "$out" >&2
    echo "budget gate: tests failed" >&2
    exit 1
  fi
  end=$(date +%s)
  if echo "$out" | grep -qE '^(FAIL|---)'; then
    echo "budget gate: tests failed" >&2; exit 1
  fi
  total=$(echo "$out" | awk '/^ok/ {for(i=1;i<=NF;i++) if ($i ~ /s$/) {gsub(/s/,"",$i); t+=$i}} END {printf "%.1f", t}')
  echo "suite total (per-pkg sum): ${total}s | wall $((end-start))s | GOMAXPROCS=$budget_procs | $(go version | cut -d' ' -f3) @ $(hostname)"
  echo "$out" | awk -v per=$PER_PKG '/^ok/ {for(i=1;i<=NF;i++) if ($i ~ /s$/) {gsub(/s/,"",$i); if ($i+0 > per) print "GATE NOTE: slow package (>" per "s): " $2, $i "s" > "/dev/stderr"}}'
  if awk -v t="$total" -v b=$TOTAL_BUDGET 'BEGIN {exit !(t+0 > b)}'; then
    echo "GATE FAIL: rule 4.3: suite ${total}s exceeds ${TOTAL_BUDGET}s warm budget (this machine)" >&2; exit 1
  fi
  echo "budget gates: OK"; exit 0
fi

fail=0
note() { echo "GATE FAIL: $*" >&2; fail=1; }

# --- Rule 1.1: 500-LOC budget ------------------------------------------------
# Grandfather list = recorded cohesion reviews (go-rules.md 1.1). Scope
# excludes generated code, vendored code, tests, declared test doubles,
# and the tools/ one-shot mains (documented in the rule).
LOC_BUDGET=500
# Cohesion reviews (go-rules 1.1). The SAME relative paths exist in the
# donor (backend/) and the new tree (repo root): the memory shard was
# copied by reference, so its large driver files are the same files. One
# entry covers both trees — until the donor is deleted, when the
# "donor" half of each reason is moot.
GRANDFATHER=(
  "shards/memory/alaya/internal/ladybug/db.go"           # LadybugDB driver core: schema, extensions, vendored walk. Donor 888 / new tree 910. F-17 ctx-threading will reshape it.
  "shards/memory/alaya/internal/ladybug/memory_store.go" # The memory store over the driver. Donor 706 / new 706. Same cohesion verdict.
  "shards/memory/alaya/fakedriver.go"                   # 651 — the in-memory driver: one fake per driver method, by construction. Test infra that ships as production (4 callers).
  "zh/domain/memory.go"                                 # The memory contract: 546 donor / 704 new — every type the memory shard names. Purity-guarded.
)
is_grandfathered() {
  local want="${1#./}" g
  for g in "${GRANDFATHER[@]}"; do [[ "$g" == "$want" ]] && return 0; done
  return 1
}
while IFS= read -r f; do
  loc=$(wc -l < "$f")
  if (( loc > LOC_BUDGET )) && ! is_grandfathered "$f"; then
    note "rule 1.1: $f is $loc LOC (budget $LOC_BUDGET) — split it or grandfather it with a cohesion verdict"
  fi
done < <(find . -name '*.go' ! -name '*_test.go' \
  ! -path './zh/server/apigen/*' \
  ! -path './zh/apiclient/gen.go' \
  ! -path './third_party/*' \
  ! -path './shards/memory/alaya/fakedriver.go' \
  ! -path './tools/*' -type f)

# --- Rule 1.2: banned generic file names (name QUALITY is reviewer-owned) ----
while IFS= read -r f; do
  note "rule 1.2: generic name '$f' — files name their content"
done < <(find . -name '*.go' ! -path './third_party/*' | grep -E '/(util|utils|common|helpers|misc)[./]' || true)

# --- Rule 2.2: context discipline --------------------------------------------
# Mechanical part: literal context.Background()/context.TODO() outside
# tests is a finding UNLESS the line carries a `ctx-ok: <ledger-id>`
# marker naming its owning follow-up, or sits in the ladybug directory
# (F-17 owns the wholesale re-threading). Signature-shape enforcement
# ("I/O funcs take ctx first") is reviewer-owned (see rule text).
CTX_ALLOWLIST='(_test\.go|shards/memory/alaya/internal/ladybug/|shards/engine/seams/contracttest/|testdata/|zh/compose/|zh/cmd/zhd/|daemon/cmd/zbotd/|daemon/boot/)'
while IFS=$'\t' read -r f l; do
  note "rule 2.2: context.Background/TODO at $f:$l — thread the caller ctx or mark the line 'ctx-ok: <ledger-id>'"
done < <(grep -rn -E 'context\.(Background|TODO)\(' --include='*.go' zh/ shards/ agent-jk/ ../daemon/ 2>/dev/null \
  | grep -Ev "$CTX_ALLOWLIST" \
  | grep -v 'ctx-ok:' \
  | awk -F: '{print $1"\t"$2}' || true)
# Scope note: the rebuilt zh/ and shards/ (29 unmarked sites from 01-05) are
# NOT yet under 2.2 — threading those contexts is a follow-up, recorded in
# go-rules 2.2. The daemon is (its sites carry ctx-ok from the donor).

# --- Rule 4.1: test floor (file existence; entrypoint exercise is reviewer+suite) --
# Rule scope: zh/ + shards/ + agent-jk/. Out of scope: cmd mains,
# tools/ one-shots, generated apigen, and the contracttest test-infra
# package (its suite runs in consumers' tests).
while IFS= read -r d; do
  note "rule 4.1: package $d has no _test.go"
done < <(for d in $(go list ./... | grep -v '/cmd/'); do
  case "$d" in
    *tools/*|*third_party/*|*server/apigen|*engine/seams/contracttest|*engine/contracttest) continue;;
  esac
  ls "${d#zbot/backend/}"/*_test.go >/dev/null 2>&1 || echo "$d"
done)

# --- Rule 4.2: no live network in unit tests ---------------------------------
# Mechanical part: literal remote URLs in the convenience helpers.
# Variable-URL calls, http.Client.Do, and other clients are reviewer-
# owned (see rule text).
while IFS=$'\t' read -r f l; do
  note "rule 4.2: literal-URL HTTP call at $f:$l — use fakes/httptest"
done < <(grep -rn -E 'http\.(Get|Post|Head)\(\s*"?https?://' --include='*_test.go' . 2>/dev/null \
  | grep -v 'httptest\|127\.0\.0\.1\|localhost' | awk -F: '{print $1"\t"$2}' || true)

# --- Rule 5.1: constitution boundaries ---------------------------------------
while IFS= read -r f; do
  note "rule 5.1: eino imported outside engine/eino: $f"
done < <(grep -rln 'cloudwego/eino' --include='*.go' . | grep -v 'shards/engine/eino/' || true)
# Client packages: the backend module (zbot/backend) must not be imported
# into internal/ from cmd, and no frontend/desktop module path may appear
# at all (they are separate modules; any such import is a boundary break).
while IFS= read -r f; do
  note "rule 5.1: zh/, shards/ or agent-jk/ imports a client package: $f"
done < <(grep -rln -E '"([^"]*/)?(frontend|desktop)(/[^"]*)?"|zbot/backend/cmd/' --include='*.go' zh/ shards/ agent-jk/ || true)

# --- Rule 5.5: the edges are gated (client-conformance) ----------------------
# (a) Preferences are a server-only leaf: the uiprefs import appears only
#     under zh/server (and the package itself) — zh/cmd/zhd and the
#     agent's zone included in the ban — and the file names appear nowhere
#     else in Go: the mechanical proxy for "no agent surface". Path-anchored
#     on the quoted import, so comments that do not quote the name cannot
#     match; the generated client (internal/apiclient) is excluded too — its
#     doc comments carry the contract's text and, as a leaf, it cannot open
#     the file.
while IFS= read -r f; do
  note "rule 5.5a: internal/uiprefs imported outside zh/server: $f"
done < <(grep -rln --include='*.go' '"zbot/backend/zh/uiprefs"' . \
  | grep -v -E '^\./(zh/server|zh/uiprefs|zh/apiclient)/' || true)
#     internal/apiconformance may NAME the file: its scenario asserts the
#     document was not written (a Stat, never an open).
while IFS=$'\t' read -r f l; do
  note "rule 5.5a: a preferences file name outside zh/{uiprefs,server,apiclient,apiconformance}: $f:$l"
done < <(grep -rn --include='*.go' -E '"[^"]*(ui\.yaml|ui\.epoch)' . \
  | grep -v -E '^\./(zh/server|zh/uiprefs|zh/apiclient|zh/apiconformance)/' | awk -F: '{print $1"\t"$2}' || true)
# (b) Clients are contract-only: every cmd/ but zbotd reaches the backend
#     module only through internal/apiclient (its subtree, any file — the
#     generated client and its sse decoder) or, in _test.go files only,
#     internal/apiconformance (the suite its tests run). The plugin zone
#     is included (alaya, distiller own ~/.zbot data too). Matched on the
#     import TOKEN, so a trailing comment naming an allowed package cannot
#     hide a violation (the earlier grep -v chain dropped such lines).
for d in cmd/*/; do
  n="${d#cmd/}"; n="${n%/}"
  if [[ "$n" == "zbotd" ]]; then continue; fi
  while IFS=$'\t' read -r f l; do
    note "rule 5.5b: cmd/$n imports the backend module outside zh/apiclient (any file) / zh/apiconformance (_test.go) at $f:$l"
  done < <(grep -rn --include='*.go' -E '^\s*((import\s+)?([A-Za-z_][A-Za-z0-9_]*|[._])\s+)?"zbot/backend/' "cmd/$n" \
    | awk -F: -v n="$n" '
        { if (!match($0, /"zbot\/backend\/[^"]*"/)) next
          p = substr($0, RSTART+1, RLENGTH-2)
          if (p ~ /^zbot\/backend\/zh/apiclient(\/|$)/) next
          if (p == "zbot/backend/cmd/" n || index(p, "zbot/backend/cmd/" n "/") == 1) next
          if (p == "zbot/backend/zh/apiconformance" && $1 ~ /_test\.go$/) next
          print $1 "\t" $2 }' || true)
done

# --- Rule 5.2: every package carries an AGENTS.md (content is reviewer-owned) -
while IFS= read -r d; do
  note "rule 5.2: package dir ${d#zbot/backend/} lacks AGENTS.md"
done < <(for d in $(go list ./...); do
  dir="${d#zbot/backend/}"
  [[ "$dir" == "tools/"* || "$dir" == "third_party/"* ]] && continue
  [[ -f "$dir/AGENTS.md" ]] || echo "$d"
done)

# --- Rule 3.1: -race stays on THE backend test task (not just anywhere) ------
awk '/^  test:/{f=1;next} f && /^  [a-z][a-z:-]*:/{f=0} f' ../Taskfile.yml | grep -q -- '-race' \
  || note "rule 3.1: -race missing from the backend test task in Taskfile.yml"

# --- Rule 5.3: contract drift (HARD gate) ------------------------------------
# (a) contracts/openapi.yaml must be clean in `git diff HEAD` unless the
#     run declares CONTRACT_CHANGE=1 (a change that declares contract
#     modification). NOTE: this workspace's baseline tree carries prior,
#     CONSISTENT contract+codegen work uncommitted — verify runs during
#     change backend-code-quality-refactor set CONTRACT_CHANGE=1 with the
#     pre-existing diff recorded in that change's findings.md.
if [[ "${CONTRACT_CHANGE:-0}" != "1" ]]; then
  if git diff HEAD --stat -- ../contracts/openapi.yaml 2>/dev/null | grep -q '^ contracts'; then
    note "rule 5.3: contracts/openapi.yaml changed without CONTRACT_CHANGE=1 — contract-first flow: declare, codegen, then implement"
  fi
fi
# (b) generated output must MATCH the contract: regenerate and compare —
#     any delta means the working generated code is stale.
# The SERVER types are generated into daemon/ since 06 (task codegen); the
# donor's zh/server/apigen is frozen with the donor and no longer
# regenerated, so hashing it would check nothing. The daemon's is the
# live one and MUST be in the hash (reviewer P1: a stale daemon gen.go
# left before == after and passed).
gen_hash() { md5sum ../daemon/server/apigen/gen.go ../daemon/apiclient/gen.go zh/apiclient/gen.go ../agent-jk/ui/src/shared/api/client.ts ../agent-jk/ui/src/shared/api/schema.d.ts 2>/dev/null | md5sum | cut -d' ' -f1; }
# A missing generated file hashes as nothing (2>/dev/null) and would hide
# the drift: name it before hashing.
for gen in ../daemon/server/apigen/gen.go ../daemon/apiclient/gen.go zh/apiclient/gen.go ../agent-jk/ui/src/shared/api/client.ts ../agent-jk/ui/src/shared/api/schema.d.ts; do
  [[ -f "$gen" ]] || note "rule 5.3: generated file $gen missing — run task codegen"
done
before=$(gen_hash)
if ! (cd .. && task codegen >/dev/null 2>&1); then
  note "rule 5.3: task codegen itself failed — contract or toolchain broken"
fi
after=$(gen_hash)
if [[ "$before" != "$after" ]]; then
  note "rule 5.3: codegen drift — regenerating changed generated output; run task codegen and commit the result"
fi

# Rule 5.7: the retired capability names "chitta" and "khosha" (renamed
# to Alaya; rename-chitta-khosha, rename-khosha-alaya) live only in the
# renames' own seams — the legacy directories/table/config keys they
# migrate, their tests, the rule texts, the archives and the dated
# records — and in the comments that POINT at archived change names.
# Anywhere else, either is a missed rename.
retired_allow='^(openspec/changes/archive/|openspec/specs/alaya/spec\.md$|openspec/specs/config-plane/spec\.md$|docs/architecture/|docs/development/go-rules\.md$|docs/SESSION-HANDOFF\.md$|scripts/backend-gates\.sh$|backend/zbotd$|backend/AGENTS\.md$|backend/zh/config/config(_test)?\.go$|backend/zh/domain/memory\.go$|backend/zh/cmd/zhd/(AGENTS\.md|main\.go)$|backend/internal/domain/memory\.go$|backend/internal/config/config(_test)?\.go$|backend/shards/memory/alaya/(AGENTS\.md|recallpipe\.go|open\.go|datadir_test\.go)$|backend/shards/memory/alaya/internal/ladybug/(AGENTS\.md|db\.go|legacy_meta(_test)?\.go)$|shards/memory/alaya/(AGENTS\.md|recallpipe\.go|open\.go|datadir_test\.go)$|shards/memory/alaya/internal/ladybug/(AGENTS\.md|db\.go|legacy_meta(_test)?\.go)$|zh/config/config(_test)?\.go$|zh/domain/memory\.go$)'
# `|| true`: an empty hit list makes xargs exit 1 (123), which set -e would read as a gate crash.
# -co --exclude-standard: tracked AND untracked files (a new file must not
# slip past before its first `git add`).
retired_hits=$(cd .. && git ls-files -co --exclude-standard | grep -v -E "$retired_allow" | xargs -r grep -l -i -E "chitta|khosha" 2>/dev/null | sort -u || true)
if [[ -n "$retired_hits" ]]; then
  fail=1
  echo "GATE FAIL: rule 5.7: a retired name ('chitta'/'khosha') outside the renames' seams:" >&2
  echo "$retired_hits" | sed 's/^/  /' >&2
fi
# The same rule, second half: a blanket replace mangles the PREVIOUS
# change's name inside pointers ("rename-chitta-khosha" →
# "rename-chitta-alaya") — never a valid name, anywhere outside the archives.
mangled_hits=$(cd .. && git ls-files -co --exclude-standard | grep -v -E '^openspec/changes/archive/|^scripts/backend-gates\.sh$|^docs/development/go-rules\.md$|^docs/SESSION-HANDOFF\.md$' | xargs -r grep -l "rename-chitta-alaya" 2>/dev/null | sort -u || true)
if [[ -n "$mangled_hits" ]]; then
  fail=1
  echo "GATE FAIL: rule 5.7: the mangled change name 'rename-chitta-alaya' (a pointer meant rename-chitta-khosha):" >&2
  echo "$mangled_hits" | sed 's/^/  /' >&2
fi

# --- Rule 6: unit boundaries (the zh + shards + agent-jk taxonomy). ------
# The tree has three kinds of unit and one rule each. These are the rules
# the taxonomy move exists to make mechanical:
#   6.1  zh/        imports nothing outside zh/ and the standard library
#                   — EXCEPT zh/cmd/zhd, the composition root, which is the
#                   one place that names shards
#   6.2  shards/X/  imports zh/, itself, and the standard library — never
#                   another shard, never agent-jk/
#   6.3  agent-jk/  may import zh/ and shards/; nothing imports agent-jk/
# Each is a `go list -deps` closure check, so a transitive reach through a
# helper package counts — a convention cannot hide behind an intermediary.
unit_offenders() { # $1 = unit dir; prints deps outside the allowed prefixes
  local dir="$1"; shift
  local allowed=("$@")
  while read -r dep; do
    [[ "$dep" == zbot/backend* ]] || continue
    local ok=1
    for a in "${allowed[@]}"; do [[ "$dep" == "$a"* ]] && ok=0 && break; done
    (( ok )) && echo "$dep"
  done < <(go list -deps "./$dir/..." 2>/dev/null)
}
# ADVISORY until the taxonomy slices land (openspec change `zh-shards`):
# the rules print every violation so the distance is always visible, and
# fail the gate only once BOUNDARY_ENFORCE=1 — flip it when slices 1b and 4
# close the list, which is the point at which the convention becomes law.
boundary_hits=0
for shard in shards/*/; do
  shard="${shard%/}"
  while read -r dep; do
    echo "GATE NOTE (advisory): rule 6.2: $shard reaches outside zh/ and itself: $dep" >&2
    boundary_hits=$((boundary_hits+1))
  done < <(unit_offenders "$shard" "zbot/backend/zh" "zbot/backend/$shard")
done
while read -r dep; do
  echo "GATE NOTE (advisory): rule 6.1: zh/ reaches outside itself: $dep" >&2
  boundary_hits=$((boundary_hits+1))
done < <(for pkg in $(go list ./zh/... 2>/dev/null | grep -v '^zbot/backend/zh/cmd/zhd'); do go list -deps "$pkg" 2>/dev/null; done | grep '^zbot/backend/' | grep -v '^zbot/backend/zh/' | sort -u)
while read -r dep; do
  echo "GATE NOTE (advisory): rule 6.3: something imports agent-jk/ from outside it: $dep" >&2
  boundary_hits=$((boundary_hits+1))
done < <(grep -rln --include='*.go' '"zbot/backend/agent-jk/' zh/ shards/ 2>/dev/null)
echo "boundary rules: $boundary_hits violation(s) remaining (advisory; BOUNDARY_ENFORCE=1 to fail)" >&2
if [[ "${BOUNDARY_ENFORCE:-0}" == "1" ]] && (( boundary_hits )); then
  note "rule 6: $boundary_hits unit-boundary violation(s)"
fi

# --- Rule 6.2 (NEW TREE): a shard imports zh and itself — ENFORCED. ------
# The rebuilt shards live at <repo>/shards/<name>, siblings of backend/,
# each its own module. For every shard in ENFORCED_SHARDS the gate walks
# the FULL -test closure and fails on any zbot/ path outside zbot/zh and
# the shard itself. Shards not yet listed stay advisory under rule 6.
#
# Two rules about the check itself:
#   - STANDALONE (GOWORK=off): the module's own go.mod must resolve its
#     imports. A workspace resolving them for it is a boundary verified by
#     accident, and the module would not build where it is deployed alone.
#   - go list failing is a FAILURE, never an empty pass. A broken module
#     must not sail through because the grep saw no output.
ENFORCED_SHARDS="${ENFORCED_SHARDS:-tools memory engine}"
# Fail CLOSED: a listed shard whose directory is missing is a failure, not a
# skip (a renamed/typo'd shard would otherwise enforce nothing silently),
# and enforcing zero shards is a failure — the same rule the lint ratchet
# follows (reviewer P1-6).
enforced=0
for name in $ENFORCED_SHARDS; do
  dir="$REPO_ROOT/shards/$name"
  if [[ ! -d "$dir" ]]; then
    fail=1
    echo "GATE FAIL: rule 6.2: enforced shard shards/$name does not exist (fix ENFORCED_SHARDS or restore the shard)" >&2
    continue
  fi
  enforced=$((enforced+1))
  # go vet, not go build: vet LOADS _test.go, type-checks them, and
  # verifies go.sum for test deps too. A _test.go importing another
  # shard passes `go build` and fails here — the hole a build-only
  # check leaves open. CGO_ENABLED=1: a cgo shard is legitimate.
  if ! (cd "$dir" && CGO_ENABLED=1 GOWORK=off go vet ./... >/dev/null 2>&1); then
    fail=1
    echo "GATE FAIL: rule 6.2: shards/$name does not resolve its own imports standalone (GOWORK=off go vet) — run go mod tidy in the shard" >&2
    continue
  fi
  # Capture the closure's status explicitly: a process substitution
  # hides a failing go list (pipefail cannot see it) and an empty list
  # would read as clean.
  deps=$(cd "$dir" && CGO_ENABLED=1 GOWORK=off go list -deps -test ./... 2>&1) \
    || { fail=1; echo "GATE FAIL: rule 6.2: shards/$name: go list failed: $deps" >&2; continue; }
  while read -r dep; do
    fail=1
    echo "GATE FAIL: rule 6.2: shards/$name reaches outside zh/ and itself: $dep" >&2
  done < <(printf '%s\n' "$deps" | grep '^zbot/' \
           | grep -vE "^zbot/zh(/|\.|$)|^zbot/shard/$name(/|\.|_test|\[|$)" | sort -u)
done

if (( enforced == 0 )); then
  fail=1
  echo "GATE FAIL: rule 6.2: ENFORCED_SHARDS listed nothing — the boundary gate measured zero shards" >&2
fi

# ── 6.4  the daemon: a composer above zh and shards (06) ─────────────
#   (a) nothing BELOW the daemon may import it: the full -test closures of
#       zh and every shard contain no zbot/daemon path;
#   (b) the daemon's own closure names only zh, shards and itself — never
#       the donor (zbot/backend) or a product (zbot/agent-jk).
#   A missing daemon/ is a failure, never a skip (the unit exists as of 06).
daemon_dir="$REPO_ROOT/daemon"
if [[ ! -d "$daemon_dir" ]]; then
  fail=1
  echo "GATE FAIL: rule 6.4: daemon/ does not exist — the daemon unit is missing" >&2
else
  below_out=$(cd "$REPO_ROOT" && CGO_ENABLED=1 go list -deps -test zbot/zh/... zbot/shard/... 2>&1)
  below_st=$?
  if (( below_st != 0 )); then
    fail=1
    echo "GATE FAIL: rule 6.4: go list over zh + shards failed — cannot verify nothing reaches the daemon: $(printf '%s\n' "$below_out" | tail -2 | tr '\n' ' ')" >&2
  fi
  below=$(printf '%s\n' "$below_out" | grep '^zbot/daemon' | sort -u || true)
  # and the raw-text check: an import literal naming the daemon anywhere
  # outside daemon/ (a package that fails to resolve still shows here)
  raw=$(grep -rln --include='*.go' '"zbot/daemon' "$REPO_ROOT/zh" "$REPO_ROOT/shards" 2>/dev/null | sort -u || true)
  if [[ -n "$raw" ]]; then
    fail=1
    echo "GATE FAIL: rule 6.4: a file below the daemon imports it by name:" >&2
    printf '%s\n' "$raw" | sed "s|$REPO_ROOT/||; s/^/    /" >&2
  fi
  if [[ -n "$below" ]]; then
    fail=1
    echo "GATE FAIL: rule 6.4: a package below the daemon imports it:" >&2
    printf '%s\n' "$below" | sed 's/^/    /' >&2
  fi
  daemon_deps=$(cd "$daemon_dir" && CGO_ENABLED=1 GOWORK=off go list -deps -test ./... 2>&1) \
    || { fail=1; echo "GATE FAIL: rule 6.4: daemon: go list failed: $daemon_deps" >&2; daemon_deps=""; }
  while read -r dep; do
    fail=1
    echo "GATE FAIL: rule 6.4: the daemon reaches outside zh, shards and itself: $dep" >&2
  done < <(printf '%s\n' "$daemon_deps" | grep '^zbot/' \
           | grep -vE '^zbot/(zh|shard|daemon)(/|\.|_test|\[|$)' | sort -u)
fi

# ── 6.3  the product (08): nothing below it imports it; its own closure
#        names only zh, shards, the daemon and itself — never the donor.
agentjk_dir="$REPO_ROOT/agent-jk"
if [[ ! -d "$agentjk_dir" ]]; then
  fail=1
  echo "GATE FAIL: rule 6.3: agent-jk/ does not exist — the product unit is missing" >&2
else
  below_out=$(cd "$REPO_ROOT" && CGO_ENABLED=1 go list -deps -test zbot/zh/... zbot/shard/... zbot/daemon/... 2>&1)
  below_st=$?
  if (( below_st != 0 )); then
    fail=1
    echo "GATE FAIL: rule 6.3: go list over zh + shards + daemon failed — cannot verify nothing reaches the product: $(printf '%s\n' "$below_out" | tail -2 | tr '\n' ' ')" >&2
  fi
  below=$(printf '%s\n' "$below_out" | grep '^zbot/agent-jk' | sort -u || true)
  raw=$(grep -rln --include='*.go' '"zbot/agent-jk' "$REPO_ROOT/zh" "$REPO_ROOT/shards" "$REPO_ROOT/daemon" 2>/dev/null | sort -u || true)
  if [[ -n "$below$raw" ]]; then
    fail=1
    echo "GATE FAIL: rule 6.3: something below the product imports it (a product composes; it is never composed):" >&2
    printf '%s\n%s\n' "$below" "$raw" | sed "s|$REPO_ROOT/||; s/^/    /" >&2
  fi
  product_deps=$(cd "$agentjk_dir" && CGO_ENABLED=1 GOWORK=off go list -deps -test ./... 2>&1) \
    || { fail=1; echo "GATE FAIL: rule 6.3: agent-jk: go list failed: $product_deps" >&2; product_deps=""; }
  while read -r dep; do
    fail=1
    echo "GATE FAIL: rule 6.3: the product reaches outside zh, shards, the daemon and itself: $dep" >&2
  done < <(printf '%s\n' "$product_deps" | grep '^zbot/' \
           | grep -vE '^zbot/(zh|shard|daemon|agent-jk)(/|\.|_test|\[|$)' | sort -u)
fi

# ── 5.5  the CLI is contract-only (09): agent-jk/cmd/zbot's PRODUCTION
#        closure names the generated client and itself — never a shard,
#        never the server. (Its tests may use the conformance fixture.)
cli_dir="$REPO_ROOT/agent-jk/cmd/zbot"
if [[ ! -d "$cli_dir" ]]; then
  fail=1
  echo "GATE FAIL: rule 5.5: agent-jk/cmd/zbot does not exist — the CLI is missing" >&2
else
  cli_deps=$(cd "$cli_dir" && CGO_ENABLED=1 GOWORK=off go list -deps ./... 2>&1) \
    || { fail=1; echo "GATE FAIL: rule 5.5: CLI: go list failed: $cli_deps" >&2; cli_deps=""; }
  cli_out=$(printf '%s\n' "$cli_deps" | grep '^zbot/' || true)
  if [[ -z "$cli_out" ]]; then
    fail=1
    echo "GATE FAIL: rule 5.5: CLI closure measured nothing under zbot/ — a client at least imports the generated client" >&2
  fi
  while read -r dep; do
    fail=1
    echo "GATE FAIL: rule 5.5: the CLI reaches beyond the generated client — a client is contract-only: $dep" >&2
  done < <(printf '%s\n' "$cli_out" \
           | grep -vE '^zbot/daemon/apiclient(/|$)|^zbot/agent-jk/cmd/zbot(/|$)' | sort -u)
fi
if (( fail )); then
  echo "backend gates: FAILED" >&2
  exit 1
fi
echo "backend gates: OK"
