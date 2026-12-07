# Tasks

Capabilities advertise; planes derive. Per commit: the touched units green;
the oracle is "advertised == offered" holding structurally, plus 14's
regression.

## 1. The seam and the publishers

- [ ] 1.1 Worktree.
- [ ] 1.2 `zh/domain/capability.go`: `Capability` (Name, Provider, Planes,
  Prompt, Policies) and `CapabilityRegistry`; purity tests cover it; a
  slot for it on the plate (`zh/compose`).
- [ ] 1.3 The four publishers, each from its own shard: tools (builtins),
  memory (memory + knowledge tools, with the model-facing text moved out of
  the seed file), the ward host (the product's ward tools), the MCP live
  roster. A `daemon/boot` test: the mounted product's registry holds all
  four, each with a description.

## 2. The planes

- [ ] 2.1 The research inventory reads the registry (planes: research);
  `boot.go` stops building `domain.Multi(builtins, alaya)`.
- [ ] 2.2 The chat exchange reads the registry (planes: chat) for its
  extra tools; `chatplane.go` stops hand-assembling ward + MCP (the ward
  and memory guards keep their per-plane application — follow-up C).
- [ ] 2.3 The prompt: the Tools section of every exchange renders the
  offered roster from the capabilities' own text, as a dynamic section in
  the Tools position; `tools.md` keeps discipline only and loses its list
  and its "Coming" paragraph.
- [ ] 2.4 The guards as tests: `TestAdvertisedEqualsOffered` over both
  planes; `TestChatRememberStoresARecord` (14's floor).

## 3. The record

- [ ] 3.1 Specs (`capabilities` ADDED; `system-prompt`, `chat-modes`,
  `composition-root` MODIFIED) validated; the AGENTS.md files that
  describe the root and the planes say "mounts pieces, not lists"; each AC
  verified to FAIL first; the one-shot prints `ALL ACS MET`.

## 4. Review and hardening

- [ ] 4.1 Read-only `zbot-reviewer` over the change scope; every P0/P1
  fixed, each finding re-verified by running.
- [ ] 4.2 `task verify` green after the fixes.
