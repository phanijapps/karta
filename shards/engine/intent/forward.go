package intent

// The wrapper's pass-throughs: the engine's own seams, forwarded untouched.

import (
	"context"
	"fmt"

	"zbot/zh/domain"
)

// Cancel passes through.
func (w *Wrapper) Cancel(ctx context.Context, sessionID string) error {
	return w.Engine.Cancel(ctx, sessionID)
}

// Steer forwards to the engine: the wrapper only plans the FIRST turn; a
// running loop is the engine's, and that is where the message lands.
func (w *Wrapper) Steer(ctx context.Context, sessionID string, text string) (int, error) {
	return w.Engine.Steer(ctx, sessionID, text)
}

// ExtendSteps forwards a Continue grant to an engine that takes them (33);
// an engine without the seam is named.
func (w *Wrapper) ExtendSteps(ctx context.Context, sessionID string, additional int) (int, error) {
	if se, ok := w.Engine.(domain.StepExtender); ok {
		return se.ExtendSteps(ctx, sessionID, additional)
	}
	return 0, fmt.Errorf("the %q engine does not take grants", w.Engine.Name())
}
