# Karta

A local-first agent workspace. The current frontend is an Open WebUI-style workspace: mock chat, two sidebars, and a Settings dialog whose Providers, MCP, and Skills sections are live, manageable daemon views (`zbotd` — provider CRUD with OS-keyring credentials; MCP server and skill CRUD over the config-tree registry with a per-transport connection probe; Logging/Advanced are previews). Chat is live: one persistent conversation (SQLite at `~/.zbot/data/zbot.db`), replies from the selected model with basic tools; agents and streaming are pending. `config.yaml` itself is never written by the daemon.

## Run the preview

Install Node.js 22.12+ and pnpm 9.15.9, then:

```sh
cd agent-jk/ui
pnpm install --frozen-lockfile
pnpm dev
```

Open http://127.0.0.1:9245. No daemon, credentials, or external service is needed. See [frontend setup and conventions](frontend/README.md) for tests, builds, and structure.

## Verify the repository

Additional prerequisites: Go 1.26+, [Task](https://taskfile.dev/installation/), and golangci-lint v2 compatible with your Go toolchain.

```sh
cd agent-jk/ui && pnpm exec playwright install chromium && cd ..
task verify
```

`task verify` validates/regenerates the local API types, lints and race-tests Go, builds the backend, checks/builds the SPA, and runs offline browser tests. Package installation and code generation require development network access; the running shell does not.

## Repository guide

- [Product context](docs/product/product-context.md): vision, concepts, and current delivery status.
- [Founding architecture](docs/architecture/architecture-brief.md): daemon/client boundaries and locked stack.
- [Frontend architecture](docs/architecture/frontend-shell.md): shell responsibilities, visual reference, and mock boundaries.
- [Frontend evidence](docs/architecture/frontend-shell-evidence.md): checks, screenshots, and known gaps.
- `contracts/openapi.yaml`: authoritative Karta HTTP/SSE contract.
- `openspec/`: maintained behavior specs and active change plans.
- `AGENTS.md`: repository contribution boundaries and verification rules.

Karta is the user-facing product name. Internal `zbot` identifiers and the existing storage layout are retained for compatibility. Persistent production state belongs under `~/.zbot/`. The preview keeps all state in page memory and does not create or access that tree. A Wails desktop wrapper and live agent/configuration integration are future work.

## The new tree's binaries

- `task build:daemon` → `daemon/bin/zbotd` — the headless daemon, no ward vault.
- `task build:agent-jk` → `agent-jk/bin/agent-jk` — Karta: the same recipe with the ward vault bound (`wards.vault_root`, else `~/Documents/wards`) and its web UI embedded (built by the task; served at `http://127.0.0.1:8787/`).
- `task build:cli` → `agent-jk/bin/zbot` — the terminal client, talking to either daemon over the contract.

Both take `-home <dir>`. `task test:conformance` and `task test:conformance:product` drive each through the generated client.
