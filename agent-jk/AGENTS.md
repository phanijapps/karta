# agent-jk

THE PRODUCT — module `zbot/agent-jk`, rule 6.3: it composes zh + the
shards + the daemon; **nothing below it imports it** (enforced both ways
in `scripts/backend-gates.sh`, plant-falsified). Karta.

## What it is

The composition recipe is `daemon/boot` (07 wrote it, 08 made it a
library). This module adds the one thing no shard may own — **the ward
vault** — and binds it:

- `wards/` — the vault (bootstrap, conf + the four-rule lint,
  `TouchLastUsed`, the v2 migration, roster/detail). It IS the seam's
  `domain.WardVault` (+ the policy reads the seam added). Its ward types
  are aliases of `zh/domain`'s — one definition.
- `wardtools/` — the per-session host and the file/shell tools. The host
  IS the seam's `domain.WardHost`: `Active()` is the engine's name-only
  view; the rich read is its own. The source guards here are the security
  boundary the engine's re-authorization depends on.
- `main.go` — `boot.Main(Config{Name: "agent-jk", Wards: openWards})`.
  `openWards` (`wards_provider.go`) is the factory the recipe calls once
  the config is loaded: resolve the vault root (rule 1 — OUTSIDE ~/.zbot,
  `~/Documents/wards` by default, a root inside the home is rejected),
  seed templates write-once, migrate additively, open, and wrap as the
  `domain.WardProvider` (`Vault()` + `NewHost()`).

The embedded UI joins in 09 (the CLI too) — this binary today is the
daemon with wards.

## Run it

`task build:agent-jk` → `agent-jk/bin/agent-jk`; `-home <dir>` as zbotd.
The ward vault root: `wards.vault_root` in config.yaml (absolute), else
`~/Documents/wards`. `GET /api/wards` lists it.

## Verification

`task test:agent-jk` (vet + `-race` over the vault, the host/tools — the
source guards, containment, the tool plane against a REAL vault: the test
that caught a nil-vault panic on `ward_use` no HTTP scenario could see)
and `task lint:agent-jk`; both in `verify`, with `build:agent-jk`.
`task test:conformance:product` — the suite builds this binary FRESH and
drives every scenario: the vault scenarios run and pass here and skip on
zbotd; `wards.unwired` is the inverse. `task hygiene` measures this
module in every row. The deadcode allowlist's floor is one name.
