package main

// mount.go is the mount list: the daemon's one front door. Every capability
// that is a compose piece is mounted here, and nowhere else. A piece not in
// this list does not exist (constitution: one front door; a piece that wires
// itself into five places can never be removed).
//
// Adoption is incremental by design. Today the registry is mounted here; the
// hand-written wiring in main.go for everything else is strangled one piece
// at a time as each gets its jacket under internal/pieces. See
// openspec/changes/add-composition-runtime.

import (
	"context"
	"fmt"
	"log"

	"zbot/backend/internal/compose"
	"zbot/backend/internal/pieces/registrypiece"
	"zbot/backend/internal/registry"
)

// mounts is what the daemon runs. The plate outlives every request; it is
// shut down once, at process exit, by Shutdown.
type mounts struct {
	plate    *compose.Plate
	registry *compose.Slot[*registry.Registry]
}

// mountAll builds the plate, declares the slots, and mounts every piece.
// It returns once the registry is live (the daemon cannot serve without
// config), so a broken config tree fails startup here rather than later.
func mountAll(ctx context.Context, dirs registry.Dirs, logger *log.Logger) (*mounts, error) {
	p := compose.New()
	m := &mounts{plate: p}
	m.registry = compose.NewSlot[*registry.Registry](p, "registry")

	ps := p.Mount(&registrypiece.Registry{
		Dirs: dirs,
		Slot: m.registry,
		Log:  func(err error) { logger.Printf("zbotd: registry: %v", err) },
	})
	switch err := ps.Wait(ctx); {
	case err == nil:
		return m, nil
	case ctx.Err() != nil:
		return nil, ctx.Err()
	default:
		return nil, fmt.Errorf("mount registry: %w", err)
	}
}

// registry returns the live config registry through its slot — the only
// way the rest of the daemon is allowed to reach it.
func (m *mounts) getRegistry() *registry.Registry {
	reg, _, ok := m.registry.Get()
	if !ok {
		// mountAll returned successfully, so this is unreachable unless the
		// piece was unmounted out from under us; fail loudly, not silently.
		panic("mounts: registry slot is unbound")
	}
	return reg
}

// Shutdown unmounts every piece in reverse mount order and waits for each
// to finish unloading. Pieces that registered teardown through the plate
// need nothing else; a piece with an external process closes it in its undo.
func (m *mounts) Shutdown(ctx context.Context) error {
	for _, name := range []string{"registry"} {
		if err := m.plate.Unmount(ctx, name); err != nil {
			return fmt.Errorf("unmount %s: %w", name, err)
		}
	}
	return nil
}
