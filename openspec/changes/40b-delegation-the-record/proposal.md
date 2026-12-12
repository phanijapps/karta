# 40b — delegation, the record

## Why
40a brought delegation back: a child runs as an execution of the parent's session, `wait` folds its answer back. Two gaps remained in the record. A long answer is cut at 8 KiB with no way to read the rest. And a restart closes a child the daemon left running as `interrupted`, but no run then writes its `delegation_completed` — the Timeline shows a delegation that started and never ended.

## What
- **Read in pages.** `karta delegate read ID [--offset BYTES]` returns a child's answer in 4 KiB pages that never split a character, under a header naming the bytes shown and the next page. It reads a child of this session — one this run started, or one an earlier run of the session started (`wait`, `status` and `cancel` stay bound to the run that started the child: they act on a live run). `wait` returns the first 8 KiB of a long answer and says where to read on.
- **The record closes on a restart.** At boot, after the orphan sweep, each child it closed as `interrupted` gets one `delegation_completed` (status `interrupted`), durable first then published, nested under its `delegation_started` — once: a completion naming the child takes it off the list. The child is never rerun.

Backend only (the owner's call): no UI work, no UI tests. The chat stream names `delegate_read` as a delegation verb already, but its command matcher (`DELEGATE_COMMAND` in `delegation.ts`) lists only run/wait/status/cancel, so a `karta delegate read …` call still shows as a bash call until 40c adds `read` to it.

## Depends on
40a-delegation-the-verb.
