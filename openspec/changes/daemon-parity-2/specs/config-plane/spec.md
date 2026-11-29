# config-plane

## ADDED Requirements

### Requirement: Chitta extension directory
`config.yaml` SHALL accept `chitta.extension_dir` — an absolute path to the directory holding the vendored LadybugDB extension files — and the daemon SHALL load them from there first, before looking next to its own executable and in the working-directory walk. A relative value SHALL be a load error.

#### Scenario: A daemon installed away from the checkout
- **WHEN** `chitta.extension_dir` names the directory that holds `libfts.lbug_extension` and `libvector.lbug_extension`
- **THEN** the daemon starts from any working directory and its recall pipeline has both lanes

#### Scenario: Relative is an error
- **WHEN** `chitta.extension_dir` is a relative path
- **THEN** config loading fails with a message naming the key

### Requirement: Derived caches live under the home
The daemon's derived caches — the embedding model cache and the tokenizer cache — SHALL live under the daemon home's data directory (`<home>/data/cache/…`), never under the user's `~/.cache`, so a throwaway or relocated home leaves no trace elsewhere. The setup tool SHALL warm the embedding cache at the same location.

#### Scenario: Nothing under ~/.cache
- **WHEN** the daemon runs with `ZBOT_HOME` set to a fresh directory and a model needs its tokenizer or embedding cache
- **THEN** the cache is created under `<home>/data/cache/` and nothing is written under `~/.cache`

#### Scenario: The setup tool warms the same place
- **WHEN** the embedding setup tool runs with the same home
- **THEN** the daemon finds the warmed model there and its embedding producer is on
