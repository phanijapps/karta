package store

import (
	"database/sql"
	"errors"
	"testing"
)

func TestClearSessionRemovesDelegationViews(t *testing.T) {
	t.Parallel()
	s := openMem(t)
	execution, err := s.EnsureSession("delegation-views", "research")
	if err != nil {
		t.Fatal(err)
	}
	original, err := s.Append(Message{ID: "foldback", SessionID: "delegation-views", ExecutionID: execution, Role: "tool", Content: "raw result"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDelegationView(original.ID, "bounded view", true); err != nil {
		t.Fatal(err)
	}
	chunk, size, err := s.ReadDelegationRange("delegation-views", execution, original.ID, 4, 6)
	if err != nil || string(chunk) != "result" || size != 10 {
		t.Fatalf("invalid raw byte range: %q, %d, %v", chunk, size, err)
	}
	if err := s.ClearSession("delegation-views"); err != nil {
		t.Fatal(err)
	}
	if _, found, err := s.DelegationView(original.ID); err != nil || found {
		t.Fatalf("old projection survives clear: %t, %v", found, err)
	}
	if _, _, err := s.ReadDelegationRange("delegation-views", execution, original.ID, 0, 3); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("old original remains readable: %v", err)
	}
}
