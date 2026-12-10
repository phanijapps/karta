# 34 — tasks

- [ ] 34.1 **Tests first:** `registry.TestScanSkillDir`, `TestSkillRows`, `TestSkillIndexPrecedence`, `TestSkillIsPersonOnly`; `intent.TestWrapperSkillsAreRows`; `boot.TestSkillIndexWrittenAtBoot`, `TestSkillRowsFollowTheActiveWard`; `wardtools.TestWardUseListsTheWardSkills`; `einohand.TestKartaSkillList` — FAIL on `alpha-hand 764baa5` recorded.
- [ ] 34.2 **The index:** `registry/skillindex.go`; `SkillSpec.DisableModelInvocation` + the frontmatter key.
- [ ] 34.3 **The prompt:** the wrapper's `SkillRows`; the analysis-recommended bodies removed.
- [ ] 34.4 **The composition root:** `boot/skillindex.go` (the index at boot, rows per run), the kit's `activeWardDir`, `WardView.Dir` through the hosts, the engine's `SkillsForSession` + `karta skill list`.
- [ ] 34.5 **The ward packet:** `ward_use` lists the ward's skills.
- [ ] 34.6 **Records:** the spec deltas (`system-prompt`, `skill-management`), the package documents, plants; the oracle; `zbot-reviewer`.
