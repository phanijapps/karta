# 40b — design

## D1 — Pages, not a bigger cap
A long answer is read on demand: `wait` returns 8 KiB and a pointer; `read` pages the rest at 4 KiB, each page cut on a rune boundary (`runeStart`), with a header the model can follow (`bytes 4096–8192 of 18000 (next: karta delegate read ID --offset 8192)`). Raising `wait`'s cap instead would put every long answer on every later request — the context is the scarce resource (39).

**Alternatives.** A file in the ward the model `cat`s — the answer is the record's, not the ward's, and a ward may not be active. A larger `wait` cap — rejected above.

## D2 — Reading is the session's; acting is the run's
`read` answers for any child of the session with a recorded answer — a later turn may read what an earlier run delegated, as it may read its own earlier rows. `wait`, `status` and `cancel` act on a running child's state, which belongs to the run that started it: another run's child is "no child in this run". A child of another session is never readable.

## D3 — The record closes at boot
The orphan sweep (which predates 40) marks a previous lifetime's executions `interrupted`; it knows nothing of delegations. `store.InterruptedDelegations` lists the children it closed whose record holds no completion naming them; `boot.closeDelegationRecords` writes one `delegation_completed` each — appended, then published, nested under the start frame, under the parent's execution — after the bus exists, before anything serves. A transaction is not needed: the list is computed once at boot and the completion is what removes a child from it.

**Alternatives.** Teaching the sweep about delegations — mixes the store's lifetime bookkeeping with one engine's events. Writing nothing and letting the UI reconcile from the state surface (40a does) — the Timeline would still lack the end of a delegation the person watched start.
