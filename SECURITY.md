# Security

This is Karta’s local trust boundary and the controls that enforce it.

- **Treat the daemon as local and unauthenticated.** The
  [default bind](engines/einohand/lib/config/defaults.go) is `127.0.0.1:8787`.
  The [request guard](daemon/server/guard.go) checks `Host` even on reads when
  the bind is loopback. An operator-configured non-loopback bind disables that
  check; it does not add authentication, TLS, or tenant isolation. Keep the
  default unless the network and all clients can be trusted.
- **Mutation protection is not authentication.** Non-GET/HEAD requests check
  Origin when supplied. They require a JSON content type except for DELETE
  and the specific multipart skill-import preview. Loopback and same-host
  origins are accepted.
- **Secrets and data have different homes.** The
  [provider secret store](engines/einohand/lib/providers/secret.go) uses the
  platform keyring with a service namespace derived from the home path; there
  is no plaintext fallback for daemon-managed provider credentials. This is
  not a promise that arbitrary user-authored environment settings are secrets
  or that model and MCP calls stay on the device. A configured remote provider
  can receive prompt and tool context needed for a run.
- **Agent folder checks protect Karta’s own home.**
  [`ValidateAgentFolder`](engines/einohand/lib/registry/agents.go) resolves
  existing symlink ancestors and rejects folders inside or above the Karta
  home, the filesystem root, and the whole user home. Runtime setup
  [revalidates agent folders](agent-jk/wardtools/shell.go). This is path
  validation, not a general shell sandbox. Only configure providers, MCPs,
  hooks, agents and tools you trust.
- **Selected endpoints cap request bodies.** [Agent writes](daemon/server/agent_handlers.go)
  cap JSON at 512 KiB; the [skillhub upload preview](daemon/server/skillhub_handlers.go)
  caps the body at 10 MiB. Limits are route-specific, not a blanket guarantee.
- **Model-written Markdown is untrusted.** [Rendering](agent-jk/ui/src/shared/markdown/render.ts)
  sanitizes with DOMPurify and forbids tags such as `iframe`, `form` and `button`.
  The app’s [copy controls](agent-jk/ui/src/shared/markdown/code-copy.ts) are
  inserted after sanitizing, not accepted from model HTML.

See [Engineering Rules, §4](docs/ENGINEERING_RULES.md#4-testing-floors-and-runtime-budgets)
for the no-live-network unit test rule, and [Architecture](ARCHITECTURE.md) for
state and process ownership.
