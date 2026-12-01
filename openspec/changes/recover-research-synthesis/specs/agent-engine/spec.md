## ADDED Requirements

### Requirement: Local overflow is typed and terminal for the request

When the composed request exceeds the local input limit and the reclaim pass owned by `retain-session-history-through-compaction` cannot produce a usable request, the engine SHALL report a typed local overflow, retain prior work, and invoke no provider. The outcome SHALL NOT replay completed tools, retry a rejected provider request, or introduce a second recovery path.

#### Scenario: The complete request is 77 tokens over limit
- **WHEN** the tool schemas push an otherwise valid message set over the local input limit and the reclaim pass cannot produce a usable request
- **THEN** the engine records one typed overflow, retains saved work, and invokes no provider

#### Scenario: The protected content cannot fit
- **WHEN** the fixed payload or the newest complete tool batch alone exceeds the local limit, or policy denies reclaim
- **THEN** the engine reports the local overflow and retains prior work without invoking the provider

### Requirement: The user can retry synthesis without repeating research

An explicit synthesis-only retry SHALL use a bounded packet of approved evidence bound to the selected failed execution and preserve the original attempt. It SHALL NOT invoke delegates, research tools, or any history or delegation reader. If the evidence is missing, insufficient, or not approved, Karta SHALL identify the gap without treating unverified notes as established findings.

#### Scenario: A provider failure interrupts synthesis
- **WHEN** the user requests synthesis-only retry for a failed execution with durable approved source evidence
- **THEN** Karta records a new synthesis attempt and returns a report from the evidence without invoking any tool or delegate

#### Scenario: Saved results do not substantiate a claim
- **WHEN** the available results contain drafts without approved supporting evidence
- **THEN** the synthesis attempt identifies the missing evidence instead of awarding a verified verdict
