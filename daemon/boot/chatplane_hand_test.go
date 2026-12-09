//go:build einohand

package boot

import (
	"io"
	"log"
	"path/filepath"
	"testing"

	"zbot/daemon/chat"
	"zbot/shard/engine/config"
	"zbot/shard/engine/providers"
	"zbot/shard/engine/registry"
	"zbot/shard/engine/store"
)

// TestHandChatPlaneOffersTheCommandTool (24): through the real
// wireChatToolPlane, not the kit closure alone — the hand build's chat
// exchange offers exactly one tool, bash, and the exchange completes.
func TestHandChatPlaneOffersTheCommandTool(t *testing.T) {
	ctx := t.Context()
	home := t.TempDir()
	if err := mkdirAll(home); err != nil {
		t.Fatal(err)
	}
	mounted, err := mountAll(ctx, registry.Dirs{}, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatalf("mountAll: %v", err)
	}
	t.Cleanup(func() { _ = mounted.Shutdown(ctx) })
	db, err := store.Open(filepath.Join(home, "kit.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	paths := config.NewPaths(home)
	if err := mkdirAll(paths.ProvidersDir); err != nil {
		t.Fatal(err)
	}
	ps, err := providers.NewStore(paths, config.Config{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ps.Close)
	kit := &engineKit{}
	if err := mounted.mountEngine(ctx, engineMountInputs{cfg: config.Config{}, reg: registry.New(), provStore: ps, db: db, caps: mounted.caps, paths: paths}, kit); err != nil {
		t.Fatalf("mountEngine: %v", err)
	}
	if kit.chatTools == nil {
		t.Fatal("the hand build sets the chat tools hook")
	}
	svc, fc, _ := chatForTest(t, ctx, home, filepath.Join(home, "config", "mcps"), func(k *engineKit) { k.chatTools = kit.chatTools })
	fc.responses = []providers.ChatResponse{{Message: providers.ChatMessage{Role: "assistant", Content: "done"}}}
	if out := svc.SendIn(ctx, chat.DefaultSessionID, "hello", "fake", "model"); out.Err != nil {
		t.Fatalf("send: %v", out.Err)
	}
	defs := fc.defs()
	if len(defs) != 1 || defs[0].Function.Name != "bash" {
		names := make([]string, 0, len(defs))
		for _, d := range defs {
			names = append(names, d.Function.Name)
		}
		t.Fatalf("the hand build's chat exchange offered %v, want exactly one bash", names)
	}
}
