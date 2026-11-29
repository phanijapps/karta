# Findings — contract-parity

## Note on validation

`openspec validate contract-parity --strict` carries one warning: the
MODIFIED "Chat send endpoint" description is 561 characters. The main
spec's own text is already ~500; the validator's instructions forbid
trimming an existing requirement just to fit ("under MODIFIED, keep the
existing requirement block whole"), so the clause was kept as short as
the change allows and the warning is carried. `openspec validate` passes.
