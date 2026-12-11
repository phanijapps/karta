# 35b — tasks

- [ ] 35b.1 **Tests first:** `registry` (`TestParseSemantic`, `TestSemanticPromptTrimsTheBodyAtALine`, eight writer tests), `modelrouting` (`TestPickCheapest`, `TestCatalogPrice`, `TestCheapestConfiguredOverARealStore`), `config` (`TestSkillsSemanticModel`), `boot` (`TestSkillSemanticWriterAsksTheCheapestModel`, `TestSkillSemanticWriterWithoutAModelAsksNothing`) — FAIL on `alpha-hand b7715c9` recorded.
- [ ] 35b.2 **The writer:** `registry/skillsemantic.go` (`SemanticWriter`, `SemanticPrompt`, `ParseSemantic`, `mergeSeenSkills`); `ReadSkillIndex`.
- [ ] 35b.3 **The model:** `modelrouting/cheapest.go` (`CheapestConfigured`, `catalogPrice`); the key `skills.semantic_model`.
- [ ] 35b.4 **The wiring:** `daemon/boot/skillsemantic.go`; boot starts the drain in the background; `skillRowsFor` calls `Ensure`.
- [ ] 35b.5 **Records:** the `skill-management` and `config-plane` deltas, four package documents, the product context; plants; the oracle; `zbot-reviewer`.
