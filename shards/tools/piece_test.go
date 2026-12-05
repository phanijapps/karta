package tools_test

import (
	"context"
	"testing"
	"time"

	"zbot/zh/compose"
	"zbot/zh/domain"

	"zbot/shard/tools"
)

// THE TEST OF THE THESIS: this file is in package tools_test and imports
// the shard ONLY to mount it. The consumer piece below obtains the tools
// through the slot and names NO symbol from zbot/shard/tools.
//
// (ACCEPTANCE AC4: this file's imports of the shard are the mount; the
// consumer's code path has zero.)

func waitActive(t *testing.T, ps *compose.PieceState) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for ps.State() != compose.Active {
		if time.Now().After(deadline) {
			t.Fatalf("state %s, want active (err %v)", ps.State(), ps.Err())
		}
		time.Sleep(time.Millisecond)
	}
}

// consumer is a piece that reads the tools slot. It lives in the test
// package so it cannot accidentally import the shard.
type consumer struct {
	slot   *tools.Slot
	got    []domain.Tool
	loaded chan struct{}
}

func (c *consumer) Name() string             { return "consumer" }
func (c *consumer) Needs() []compose.Binding { return []compose.Binding{c.slot} }
func (c *consumer) On(_ context.Context, v compose.View, _ *compose.Scope) (func(), error) {
	p, _, ok := compose.Value(v, c.slot)
	if !ok {
		return nil, compose.ErrNotSatisfied
	}
	c.got = p.Tools()
	close(c.loaded)
	return nil, nil
}

func TestConsumerGetsToolsThroughTheSlotWithNoShardImport(t *testing.T) {
	p := compose.New()
	slot := compose.NewSlot[domain.Provider](p)
	c := &consumer{slot: slot, loaded: make(chan struct{})}
	p.Mount(c)
	waitActive(t, p.Mount(&tools.Piece{Slot: slot}))
	select {
	case <-c.loaded:
	case <-time.After(3 * time.Second):
		t.Fatal("consumer never activated: tools never arrived through the slot")
	}
	names := map[string]bool{}
	for _, tl := range c.got {
		names[tl.Def().Name] = true
	}
	if !names["clock.now"] || !names["echo"] {
		t.Fatalf("consumer's tools via slot: %v", names)
	}
}

// TestUnmountWithdrawsTheSlot: the binding is a scope effect; unmount
// removes it and the consumer deactivates.
func TestUnmountWithdrawsTheSlot(t *testing.T) {
	p := compose.New()
	slot := compose.NewSlot[domain.Provider](p)
	c := &consumer{slot: slot, loaded: make(chan struct{})}
	ps := p.Mount(&tools.Piece{Slot: slot})
	cps := p.Mount(c)
	waitActive(t, ps)
	<-c.loaded
	if err := p.Unmount(context.Background(), "tools"); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := slot.Get(); ok {
		t.Fatal("slot still bound after unmount")
	}
	deadline := time.Now().Add(3 * time.Second)
	for cps.State() != compose.Sleeping && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if cps.State() != compose.Sleeping {
		t.Fatalf("consumer is %s after the tools shard left", cps.State())
	}
}
