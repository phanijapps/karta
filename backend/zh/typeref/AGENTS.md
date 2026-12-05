# typeref

The ontology registry's one rule for resolving a type reference: `Normalize`
(NFC, whitespace-collapsed, lower-cased) and `Matches` (a blank reference
matches nothing; the stored key compares verbatim; the canonical name and the
aliases compare normalized and case-folded). Used by `alaya`'s acceptance
collision check and by both storage drivers' `ResolveOntologyType` — the three
must never drift. No other responsibilities; do not grow this package.
