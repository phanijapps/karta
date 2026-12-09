# Acceptance — 26-discovery-carries-the-schema

Exactly five, each a command. Each FAILED on `main` before implementation
(recorded below); each must pass on the branch; the one-shot must print
`ALL ACS MET`.

`pass` runs the named top-level tests with `-race` and requires every
`--- PASS: <name> (` line (the module directory is the `pass` directory):

```bash
pass() (
  dir=$1; pkg=$2; shift 2
  cd "$dir" || exit 1
  output=$(GOWORK=off CGO_ENABLED=1 go test -race -count=1 -v -run "^($(printf '%s|' "$@" | sed 's/|$//'))$" "$pkg" 2>&1 || :)
  if printf '%s\n' "$output" | grep -Eq '^--- FAIL:|^panic:|^FAIL([[:space:]]|$)'; then printf '%s\n' "$output"; exit 1; fi
  for name in "$@"; do printf '%s\n' "$output" | grep -Eq "^--- PASS: ${name} \(" || exit 1; done
)
```

- [ ] **AC1 — Help carries the arguments.** `karta help` lists a summary
  per verb and the footer; `karta help VERB` and `VERB --help` print the
  description, the schema and a derived example; a family lists its verbs;
  later, unoffered and unknown verbs answer typed; `--help` with anything
  else is refused; the refusals name `karta help VERB`; the `bash`
  description says it.

```bash
pass engines/einohand . TestHelpCarriesTheArguments && echo "AC1 MET"
```

- [ ] **AC2 — The owner's session, replayed.** The ten commands of
  `research-1796775990105127492-1` in order, against a `memory_remember`
  that validates as alaya does: the help round that was a refusal is the
  schema, the array refusal names where the arguments are, and the
  documented shape is accepted on its first use.

```bash
pass engines/einohand . TestDiscoveryReplayOfTheQuizSession && echo "AC2 MET"
```

- [ ] **AC3 — alaya names the accepted shape.** The real tool: an unknown
  top-level field names the fields the payload takes; a missing batch
  names the key and the array under it.

```bash
pass shards/memory ./alaya TestRememberErrorsNameTheAcceptedShape && echo "AC3 MET"
```

- [ ] **AC4 — The kernel's strict decode names the fields.**
  `DecodeAlayaWrite` appends the payload's own field names to an
  unknown-field error; a read stays tolerant.

```bash
pass zh ./domain TestDecodeAlayaWriteNamesAcceptedFields && echo "AC4 MET"
```

- [ ] **AC5 — The documents and the record.** Both package documents state
  the rule; the change validates.

```bash
grep -q 'karta help VERB' engines/einohand/AGENTS.md && grep -q 'names the accepted shape' shards/memory/alaya/AGENTS.md && ( export PATH="$HOME/go/bin:$PATH"; openspec validate 26-discovery-carries-the-schema ) && echo "AC5 MET"
```

## Each one FAILED on `main` first

Run against a clean detached worktree of `main` `f7983ec` with only the
three test files copied in; each command exactly as written:

| AC | On `main` | Exit |
|---|---|---|
| AC1 | `help_test.go:83: help lacks "karta memory recall … — Ranked hybrid retrieval…"` | 1 |
| AC2 | `help_test.go:213: step 1 "karta help": output lacks "karta memory remember --json {…} —"` | 1 |
| AC3 | `tools_test.go:1127: a flat object must name the payload's fields: error: alaya invalid_input: unknown or malformed field: json: unknown field "kind"` | 1 |
| AC4 | `memory_test.go:182: the error must name the payload's fields: alaya invalid_input: unknown or malformed field: json: unknown field "kind"` | 1 |
| AC5 | `engines/einohand/AGENTS.md` has no `karta help VERB` (grep exit 1) | 1 |

On `main`, `karta memory remember --help --json {}` also **executed the
tool** (`--help` was an argument) — the new test refuses it.

## Plants

| Guard | Plant | What failed |
|---|---|---|
| 26.2 a verb's help is its schema | `verbHelp` without the schema line | `karta help memory remember: help lacks "\"observations\": {"` |
| 26.2 asking is never a parse error | the lone `--help` not recognised | replay step 8: `code "invalid_input", want ""` |
| 26.2 help about help | `karta help --help` as a verb lookup | `karta help --help = {…[not_available] `karta help` is not a Karta command…}` (during development) |
| 26.2 a later verb before a family | the family branch first | `later verb = {… karta skill commands this run may use:}` (during development) |
| 26.3 a refusal says where the arguments are | `takes --json {…}` without the pointer | `no --json = {…[invalid_input] … takes --json {…} err:invalid_input…}` |
| 26.3 the array refusal teaches | `not a JSON object` without the pointer | replay step 9: `output lacks "karta help memory remember"` |
| 26.3 the description says it | the 19 description | `description = "Run a bash command …"` lacks `karta help VERB` |
| 26.4 alaya names the shape | `pass an ARRAY of {kind, content} objects` again | `an empty batch must name the key and the array: … pass an ARRAY` |
| 26.4 the kernel names the fields | `DecodeAlayaWrite` without the listing | `the error must name the payload's fields: … unknown field "kind"` |

Each restored byte-identical (`cmp`); the engine module green after
(`-race`, 13.8 s).
