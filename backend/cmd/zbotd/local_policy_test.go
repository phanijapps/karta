package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"zbot/backend/internal/chat"
	"zbot/backend/internal/providers"
	"zbot/backend/internal/store"
	"zbot/backend/internal/tools"
	"zbot/backend/internal/wards"
	"zbot/backend/internal/wardtools"
)

type allowedWardTool struct{}

func (allowedWardTool) Def() tools.Def { return tools.Def{Name: "ward_use"} }
func (allowedWardTool) Exec(context.Context, string) tools.Result {
	return tools.Result{Output: "entered"}
}

func localPolicyFixture(t *testing.T) (*wards.Vault, *store.Store) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "wards")
	if err := wards.Bootstrap(t.Context(), root); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "private-ward", ".zbot")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("local_only: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	vault, err := wards.Open(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(t.TempDir(), "policy.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return vault, db
}

func TestWardLocalPolicySurvivesLeavingAndChecksActiveHost(t *testing.T) {
	vault, db := localPolicyFixture(t)
	if _, err := db.EnsureSession("s", "research"); err != nil {
		t.Fatal(err)
	}
	if err := db.SetSessionWard("s", "private-ward"); err != nil {
		t.Fatal(err)
	}
	policy := wardLocalOnly(vault, db, func(string) string { return "" })
	if local, err := policy("s"); err != nil || !local {
		t.Fatalf("ward policy: %t %v", local, err)
	}
	if err := db.SetSessionWard("s", ""); err != nil {
		t.Fatal(err)
	}
	if local, err := policy("s"); err != nil || !local {
		t.Fatalf("lost local history restriction: %t %v", local, err)
	}
	if err := db.ClearSession("s"); err != nil {
		t.Fatal(err)
	}
	if local, err := policy("s"); err != nil || local {
		t.Fatalf("clear did not reset restriction: %t %v", local, err)
	}
	mismatch := wardLocalOnly(vault, db, func(string) string { return "private-ward" })
	if _, err := mismatch("s"); err == nil {
		t.Fatal("unbound active host accepted")
	}
}

func TestQuickChatLocalWardRequiresLocalModelAndTaintsSession(t *testing.T) {
	vault, db := localPolicyFixture(t)
	if _, err := db.EnsureSession(chat.DefaultSessionID, "chat"); err != nil {
		t.Fatal(err)
	}
	host := wardtools.NewHost(vault)
	guard := chatWardGuard{inner: allowedWardTool{}, host: host, db: db, sessionID: chat.DefaultSessionID}
	if got := guard.Exec(t.Context(), `{"name":"private-ward"}`); got.Err == nil {
		t.Fatal("cloud chat entered local-only ward")
	}
	guard.local = true
	if got := guard.Exec(t.Context(), `{"name":"private-ward"}`); got.Err != nil {
		t.Fatal(got.Err)
	}
	catalog := providers.NewCatalog()
	local := providers.Provider{Name: "p", Type: "openai-compatible", BaseURL: "http://127.0.0.1:11434/v1"}
	catalog.Set("p", []providers.Model{{ID: "local", Tier: "local", ProviderFingerprint: providers.Fingerprint(local)}})
	policy := chatLocalModelPolicy(host, db, catalog)
	if err := policy(chat.DefaultSessionID, local, "local"); err != nil {
		t.Fatal(err)
	}
	remote := local
	remote.BaseURL = "https://remote.example/v1"
	if err := policy(chat.DefaultSessionID, remote, "local"); err == nil {
		t.Fatal("tainted quick chat sent to changed remote endpoint")
	}
}

func TestNonDefaultLeanSessionRetainsLocalRestrictionAfterSwitch(t *testing.T) {
	vault, db := localPolicyFixture(t)
	if _, err := db.EnsureSession("external-chat", "chat"); err != nil {
		t.Fatal(err)
	}
	host := wardtools.NewHost(vault)
	guard := chatWardGuard{inner: allowedWardTool{}, host: host, db: db, sessionID: "external-chat", local: true}
	if got := guard.Exec(t.Context(), `{"name":"private-ward"}`); got.Err != nil {
		t.Fatal(got.Err)
	}
	if got := guard.Exec(t.Context(), `{"name":"public-ward"}`); got.Err != nil {
		t.Fatal(got.Err)
	}
	local, err := db.SessionLocalOnly("external-chat")
	if err != nil || !local {
		t.Fatalf("non-default session not restricted: %t %v", local, err)
	}
	if got := (chatMemoryGuard{inner: allowedWardTool{}, db: db, sessionID: "external-chat"}).Exec(t.Context(), `{}`); got.Err == nil {
		t.Fatal("local-only lean session wrote shared memory")
	}
	if _, err := db.Append(store.Message{ID: "private-message", SessionID: "external-chat", ExecutionID: "exec-root-external-chat", Role: "user", Content: "PRIVATE_SENTINEL"}); err != nil {
		t.Fatal(err)
	}
	source := storeSource{db: db}
	sessions, err := source.FinishedSessions(t.Context(), 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, session := range sessions {
		for _, message := range session.Messages {
			if strings.Contains(message.Content, "PRIVATE_SENTINEL") {
				t.Fatal("local-only transcript reached distillation source")
			}
		}
	}
}
