# Acceptance Criteria — 09-clients

- [ ] **AC1 — The UI lives in the product and nowhere else.** `frontend/` does not exist; `agent-jk/ui/package.json` does; `task check:frontend` (svelte-check 0 errors + `vite build`, at the new path) → ok; `task build:ui` → ok.
- [ ] **AC2 — The product serves its UI when built with it, after the API; without it, headless.** `task build:agent-jk` (UI built, embedded via `-tags embedui`) started in a throwaway home (real `$HOME` for the LadybugDB extensions; `wards.vault_root` → a temp dir): `GET /` → 200 `text/html`; an asset named by `index.html` under `/assets/` → 200; `GET /sessions/anything` → 200 `text/html` (SPA fallback); `GET /api/sessions` → 200 JSON; `GET /api/nope` → 404 and not `text/html` (the API's own plain 404, as 06 recorded for unmounted routes — never the shell). The same module built WITHOUT the tag → `GET /` 404.
- [ ] **AC3 — The CLI is the product's client and contract-only.** `task build:cli` → `agent-jk/bin/zbot`; `task test:cli` → ok (unit + the conformance-driven tests against the PRODUCT binary — they read wards); the CLI's PRODUCTION closure (`go list -deps ./...`, output captured and asserted non-empty) names only `zbot/daemon/apiclient` (incl. `sse`) and itself under `zbot/` — no shard, no server package; its test closure may add only `zbot/daemon/apiconformance` (the fixture that drives a daemon through the same client).
  - *Amended 2026-12-05 (measured):* the first text said the `-test` closure names only apiclient and itself; the CLI's conformance-driven tests import the fixture (`apiconformance.BuildDaemon` — restored in `daemon/apiconformance` by reference: 07 had deleted it as "only the donor's CLI tests use it"; its caller has arrived). Contract-only is a property of production code; the AC now says so and allows the fixture in tests.
- [ ] **AC4 — The contract is unchanged; the UI is not in it.** `git diff --quiet main -- contracts/` → no diff; `MountUI` is defined in `daemon/server` and absent from `daemon/server/apigen/`.
- [ ] **AC5 — Rules hold; every gate runs.** Rule 6.3 holds for the whole product incl. the CLI (`task gates:backend` clean except 5.7's pre-existing hit); the CLI's contract-only closure is a gate row (plant: an import of `zbot/shard/engine/config` in the CLI → "GATE FAIL: rule 5.5"); `verify` lists `check:frontend`, `build:ui`, `build:cli`, `build:agent-jk`.

One-shot (from the repo root; each check in its own subshell; the two boot probes run the daemon as the conformance fixture does — cwd `daemon/`, the workspace enabled (`GOWORK=`), the real `$HOME` — so the memory driver resolves the vendored LadybugDB extensions beside the driver module at runtime (`go list -m`, 04; the one-shot's global GOWORK=off would blind that lookup — a shipping binary relies on `~/.lbdb` or `alaya.extension_dir` instead), with the fixture's complete config with its placeholders substituted — the strict loader refuses a file without `engine:`, which the first one-shot found — and a temp vault root so nothing under the operator's Documents is touched):
```bash
export CGO_ENABLED=1 GOWORK=off PATH="$HOME/go/bin:$PATH"
REPO="$PWD"
[ ! -d frontend ] && [ -f agent-jk/ui/package.json ] && \
( task check:frontend >/dev/null 2>&1 ) && ( task build:ui >/dev/null 2>&1 ) && \
( task test:cli >/dev/null 2>&1 ) && \
( cd agent-jk/cmd/zbot && out="$(go list -deps ./... 2>&1)" && [ -n "$out" ] && ! printf '%s\n' "$out" | grep '^zbot/' | grep -vE '^zbot/daemon/apiclient(/|$)|^zbot/agent-jk/cmd/zbot(/|$)' ) && \
( cd agent-jk/cmd/zbot && out="$(go list -deps -test ./... 2>&1)" && [ -n "$out" ] && ! printf '%s\n' "$out" | grep '^zbot/' | grep -vE '^zbot/daemon/apiclient(/|$)|^zbot/daemon/apiconformance(/|$)|^zbot/agent-jk/cmd/zbot(/|\.|_test|\[| |$)' ) && \
! grep -rq "MountUI" daemon/server/apigen/ && grep -q "func (s \*Server) MountUI" daemon/server/*.go && \
git diff --quiet main -- contracts/ && \
( task build:cli >/dev/null 2>&1 && [ -x agent-jk/bin/zbot ] ) && \
( task build:agent-jk >/dev/null 2>&1 && [ -x agent-jk/bin/agent-jk ] ) && \
( H="$(mktemp -d)"; V="$(mktemp -d)/wards"; sed -e "s|__ADDRESS__|127.0.0.1:8787|" -e "s|__VAULT_ROOT__|$V|" daemon/apiconformance/testdata/config.yaml > "$H/config.yaml"; \
  cd daemon; GOWORK= "$REPO/agent-jk/bin/agent-jk" -home "$H" >/tmp/ui-prod.log 2>&1 & pid=$!; \
  for i in $(seq 1 60); do curl -sf -o /dev/null http://127.0.0.1:8787/healthz && break; sleep 0.5; done; \
  st=0; \
  curl -s -o /tmp/ui-index.html -w '%{http_code} %{content_type}\n' http://127.0.0.1:8787/ | grep -qE '^200 text/html' || { echo "GET / failed"; st=1; }; \
  asset="$(grep -oE '/assets/[^"]+\.js' /tmp/ui-index.html | head -1)"; [ -n "$asset" ] && curl -s -o /dev/null -w '%{http_code}\n' "http://127.0.0.1:8787$asset" | grep -q '^200$' || { echo "asset $asset failed"; st=1; }; \
  curl -s -o /dev/null -w '%{http_code} %{content_type}\n' http://127.0.0.1:8787/sessions/anything | grep -qE '^200 text/html' || { echo "SPA fallback failed"; st=1; }; \
  curl -s -o /dev/null -w '%{http_code} %{content_type}\n' http://127.0.0.1:8787/api/sessions | grep -qE '^200 application/json' || { echo "API precedence (sessions) failed"; st=1; }; \
  curl -s -o /dev/null -w '%{http_code} %{content_type}\n' http://127.0.0.1:8787/api/nope | grep -qE '^404 ' | { st=1; }; curl -s -o /dev/null -w '%{http_code} %{content_type}\n' http://127.0.0.1:8787/api/nope | grep -qE '^404 text/html' && { echo "an unknown API path became the app shell"; st=1; }; \
  kill "$pid" 2>/dev/null; wait "$pid" 2>/dev/null; rm -rf "$H" "$(dirname "$V")"; exit $st ) && \
( cd agent-jk && go build -o /tmp/agent-jk-noui . ) && \
( H="$(mktemp -d)"; V="$(mktemp -d)/wards"; sed -e "s|__ADDRESS__|127.0.0.1:8787|" -e "s|__VAULT_ROOT__|$V|" daemon/apiconformance/testdata/config.yaml > "$H/config.yaml"; \
  cd daemon; GOWORK= /tmp/agent-jk-noui -home "$H" >/tmp/ui-noui.log 2>&1 & pid=$!; \
  for i in $(seq 1 60); do curl -sf -o /dev/null http://127.0.0.1:8787/healthz && break; sleep 0.5; done; \
  st=0; curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8787/ | grep -q '^404$' || { echo "untagged build served a UI"; st=1; }; \
  kill "$pid" 2>/dev/null; wait "$pid" 2>/dev/null; rm -rf "$H" "$(dirname "$V")" /tmp/agent-jk-noui; exit $st ) && \
! ( task gates:backend 2>&1 | grep "GATE FAIL" | grep -v "rule 5.7" | grep -q . ) && \
grep -q 'check:frontend' Taskfile.yml && grep -q 'build:ui' Taskfile.yml && grep -q 'build:cli' Taskfile.yml && \
echo "ALL ACS MET"
```
