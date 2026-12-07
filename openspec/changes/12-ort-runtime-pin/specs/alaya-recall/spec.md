# alaya-recall

## ADDED Requirements

### Requirement: The ONNX runtime follows the binding

The ONNX Runtime the setup provisions SHALL be the version the selected
`github.com/yalue/onnxruntime_go` binding targets — read from the binding's
own README and `ORT_API_VERSION`, not remembered — pinned by the SHA-256 of
the real package and the extracted library. A binding upgrade without a pin
bump SHALL fail the shard's tests, and on a provisioned machine the pinned
runtime SHALL initialize through the binding.

#### Scenario: The pin matches the binding

- **WHEN** the memory shard's tests run (`task test:shards`)
- **THEN** a test reads the selected binding's stated runtime version and
  API version and fails unless `ORTVersion` is that version

#### Scenario: The provisioned runtime loads

- **WHEN** `~/.zbot/data/cache/onnxruntime/<ORTVersion>/…` exists and the
  shard's tests run
- **THEN** the test loads that library through the binding and
  `ort.Initialize()` succeeds (skipped, saying so, when nothing is
  provisioned)

#### Scenario: The digests are the artifacts'

- **WHEN** the env-gated fetch test runs (`ALAYA_ORT_FETCH=1`)
- **THEN** it downloads the pinned package, verifies the package and
  library digests, and extracts the library

#### Scenario: The product turns semantic recall on

- **WHEN** the product starts in a throwaway home whose model cache is the
  operator's (symlinked) after `task setup:alaya`
- **THEN** its log carries no "embedding producer off" line
