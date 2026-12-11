# intent-analysis delta (38c)

## REMOVED Requirements

### Requirement: The analysis is queryable session state

**Reason**: 38c — the contract no longer carries the analysis payload on the state surface or the event stream; nothing writes an analysis (38b).

**Migration**: its unrelated scenario ("The draft clears at send start") moves to its own requirement below.

## MODIFIED Requirements

### Requirement: Research sessions retain original intent

A research session SHALL retain its original user goal and its original successful analysis when reliably attributable to that goal. Later run events SHALL NOT replace this session intent. When no original analysis is attributable, Karta SHALL expose that absence without inventing an intent. The retained analysis stays in the database; the state surface and the event stream carry only its availability (38c — no analysis is made, and none is exposed).

#### Scenario: Continuation after success
- **WHEN** a user sends an ordinary follow-up after a research run
- **THEN** the next run carries the original goal and available original analysis as bounded session context alongside the new message, without rerunning the intent analyst solely for that follow-up

#### Scenario: Later bypass or failure
- **WHEN** a later run's analysis is bypassed or fails
- **THEN** session intent remains unchanged and the latest run status remains independently visible

#### Scenario: Original analysis unavailable
- **WHEN** the first goal was bypassed or failed, or its historical analysis cannot be reliably attributed
- **THEN** the original goal remains available and the original analysis is shown as unavailable, without promoting a later unrelated decision

#### Scenario: Existing session after restart
- **WHEN** an older research session has a reliably attributable first goal and analysis followed by later bypass events
- **THEN** Karta restores the original intent and preserves every later event without re-running the analyst

#### Scenario: The state carries the availability, not the payload
- **WHEN** a session's state is read
- **THEN** its original intent is the goal and the analysis availability; no analysis payload is on the wire

### Requirement: A session intent is distinct from run state

The interface SHALL present the original session goal and available intent independently of the latest run's analysis state (the goal on the state surface, 38c; the analysis as its availability). A new unrelated research goal SHALL start in a new research session; Karta SHALL NOT automatically replace original intent based on inferred topic change.

#### Scenario: A new turn starts
- **WHEN** a continuation starts, completes, bypasses analysis, or fails
- **THEN** the original intent remains identifiable and the current run status is not presented as the original decision

## ADDED Requirements

### Requirement: The draft clears at send start

The composer's draft SHALL clear the moment a message is sent, not on completion — a multi-minute research run never holds the user's text in the input.

#### Scenario: The draft clears at send start
- **WHEN** the user sends a message
- **THEN** the composer's draft clears immediately (not on completion)
