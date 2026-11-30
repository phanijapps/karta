# Findings — memory-browse-exposed

## The operator's decision (2026-11-30)

"I like 0.0.0.0 for backend and frontend." The daemon and the frontend
run on every interface by choice; the loopback-only refusal of the browse
routes (memory-browse D-MB8, a G1 reviewer finding taken) made the Memory
view unusable on the operator's own machine while every other read —
sessions, transcripts, chat messages — was served there. **D-MB8 is
revised**: the browse routes follow the GET policy of every other read.
What D-MB8 protected stays protected by other means: `no-store`, no query
or record in the logs, fixed messages for non-validation errors, the Host
guard on a loopback bind. A bearer-backed read policy for a LAN setup that
wants one remains a recorded follow-up.
