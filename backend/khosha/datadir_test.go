package khosha

import (
	"os"
	"path/filepath"
	"testing"
)

// DataDir (rename-chitta-khosha D-K3): the pre-rename directory becomes
// the new one when the new one is absent; both present → untouched; a
// fresh home creates only the new one; the legacy path never reappears.
func TestDataDirCarriesTheLegacyDirectory(t *testing.T) {
	home := t.TempDir()
	legacy := filepath.Join(home, "chitta")
	if err := os.MkdirAll(filepath.Join(legacy, "db"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "db", "marker"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir, err := DataDir(home)
	if err != nil || dir != filepath.Join(home, DirName) {
		t.Fatalf("dir = %q err = %v", dir, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "db", "marker")); err != nil {
		t.Fatalf("the contents must move with the directory: %v", err)
	}
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatalf("the legacy directory must be gone: %v", err)
	}
	// a second resolution is a no-op (nothing left to rename)
	if dir2, _ := DataDir(home); dir2 != dir {
		t.Fatalf("dir2 = %q", dir2)
	}
	// both present → the legacy one is left alone
	if err := os.MkdirAll(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _ = DataDir(home); true {
		if _, err := os.Stat(legacy); err != nil {
			t.Fatalf("an existing legacy directory must not be removed: %v", err)
		}
	}
	// a fresh home names the new directory without creating anything
	fresh := t.TempDir()
	if d, _ := DataDir(fresh); d != filepath.Join(fresh, DirName) {
		t.Fatalf("d = %q", d)
	}
	if _, err := os.Stat(filepath.Join(fresh, DirName)); !os.IsNotExist(err) {
		t.Fatalf("DataDir must not create the directory (Open does): %v", err)
	}
	if _, err := os.Stat(filepath.Join(fresh, legacyDirName)); !os.IsNotExist(err) {
		t.Fatal("the legacy path must never be created")
	}
}
