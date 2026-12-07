package providers

import "zbot/shard/engine/modelsdev"

// The active model-metadata snapshot and the facts it lends a catalogued
// model. A snapshot answers "what is this model"; the provider's own
// listing answers "which models"; nothing here decides availability,
// locality or eligibility for routing.

// SnapshotFloor is the smallest context a cross-vendor match may lend:
// below it the input budget could not fit the reserve, and a model that
// runs today must never stop running because of a community row.
const SnapshotFloor = MinInputTokens + DefaultReserveTokens

// Metadata returns the active snapshot — the binary's pin until a
// refresh fetched a newer one. Nil-safe: a nil index answers "unknown".
// The pin is decoded once, lazily; a pin that fails its digest is a
// broken binary and is reported as no snapshot (never as an empty one).
func (s *Store) Metadata() *modelsdev.Index {
	if s == nil {
		return nil
	}
	if ix := s.snapshot.Load(); ix != nil {
		return ix
	}
	ix, err := modelsdev.Bundled()
	if err != nil {
		s.setLastErr(err)
		return nil
	}
	s.snapshot.Store(ix)
	return ix
}

// activate makes a snapshot the active one. Callers own the rule that
// it must be the newest (a refresh never downgrades the pin).
func (s *Store) activate(ix *modelsdev.Index) {
	if ix != nil {
		s.snapshot.Store(ix)
	}
}

// Binding resolves a configured provider's catalog binding against the
// active snapshot.
func (s *Store) Binding(p Provider) modelsdev.Binding {
	return s.Metadata().Bind(p.Catalog, p.BaseURL)
}

// Enrich returns the Catalog's read hook: every catalogued model gains
// the facts the active snapshot declares for it through its configured
// provider's binding. Only the Catalog* fields are written — never a
// provider-reported field, never a routing input.
func (s *Store) Enrich() func(provider string, m Model) Model {
	return func(provider string, m Model) Model {
		p, err := s.Lookup(provider)
		if err != nil {
			return m
		}
		return applySnapshot(m, s.Metadata().Lookup(s.Binding(p), m.ID, SnapshotFloor))
	}
}

// applySnapshot copies a lookup's answer onto the model's Catalog*
// fields and nothing else.
func applySnapshot(m Model, r modelsdev.Result) Model {
	switch r.Scope {
	case modelsdev.ScopeBound:
		m.CatalogScope = modelsdev.ScopeBound
		m.CatalogContext = r.Context
		m.CatalogOutput = r.Output
		if r.Model != nil {
			m.CatalogTools = r.Model.ToolCall
			m.CatalogReasoning = r.Model.Reasoning
			m.CatalogEffortLevels = r.Model.EffortLevels()
		}
	case modelsdev.ScopeCross:
		m.CatalogScope = modelsdev.ScopeCross
		m.CatalogContextMin = r.Context
		m.CatalogOutput = r.Output
	}
	return m
}
