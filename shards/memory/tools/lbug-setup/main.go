// Command lbug-setup warms the LadybugDB extension cache (INSTALL) and
// copies the engine extension libraries into third_party/ladybug-ext so
// the daemon never downloads at runtime (local-first). Run via
// `task setup:alaya`.
//
// It VERIFIES what it vendored. The engine loads official extensions from
// ~/.lbdb/extension/<ENGINE-VERSION>/<os>_<arch>/<name>/ and refuses any
// other version ("not installed"). A stale cache from an older library —
// the engine moved 0.22.0 → 0.22.3 and the cache did not follow — used to
// be vendored silently, producing a daemon that could not open memory. The
// tool now reads the engine's version (CALL db_version()) and vendors only
// the extensions from the matching directory, failing loudly otherwise.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	lbug "github.com/LadybugDB/go-ladybug"
)

func main() {
	outDir := "third_party/ladybug-ext"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	scratch, err := os.MkdirTemp("", "lbug-setup-*")
	if err != nil {
		fatal(err)
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	db, err := lbug.OpenDatabase(filepath.Join(scratch, "db"), lbug.DefaultSystemConfig())
	if err != nil {
		fatal(err)
	}
	conn, err := lbug.OpenConnection(db)
	if err != nil {
		fatal(err)
	}
	// The engine's own version decides which extension directory it will
	// load from. Read it rather than assume it matches the vendored library.
	version, err := engineVersion(conn)
	if err != nil {
		fatal(err)
	}
	for _, ext := range []string{"fts", "vector"} {
		if res, err := conn.Query("INSTALL " + ext); err != nil {
			fatal(fmt.Errorf("install %s: %w", ext, err))
		} else {
			res.Close()
		}
	}
	conn.Close()
	db.Close()

	home, _ := os.UserHomeDir()
	// ONLY the directory matching the engine's version. An older cache
	// beside it is reported and ignored, never vendored.
	extRoot := filepath.Join(home, ".lbdb", "extension")
	matches, _ := filepath.Glob(filepath.Join(extRoot, version, "*", "*", "lib*.lbug_extension"))
	if len(matches) == 0 {
		var have []string
		if ents, err := os.ReadDir(extRoot); err == nil {
			for _, e := range ents {
				have = append(have, e.Name())
			}
		}
		fatal(fmt.Errorf("engine %s installed no extensions under %s/%s (cache holds: %v) — INSTALL did not download; check the extension repository is reachable, or remove the stale cache and rerun", version, extRoot, version, have))
	}
	for _, m := range matches {
		base := filepath.Base(m)
		dst := filepath.Join(outDir, base)
		if err := copyFile(m, dst); err != nil {
			fatal(err)
		}
		fmt.Printf("vendored %s (%s)\n", dst, version)
	}
	if ents, err := os.ReadDir(extRoot); err == nil {
		for _, e := range ents {
			if e.Name() != version {
				fmt.Printf("note: stale extension cache %s/%s is not used by engine %s\n", extRoot, e.Name(), version)
			}
		}
	}
}

// engineVersion returns the engine's own version via CALL db_version().
func engineVersion(conn *lbug.Connection) (string, error) {
	res, err := conn.Query("CALL db_version() RETURN *")
	if err != nil {
		return "", fmt.Errorf("read engine version: %w", err)
	}
	defer res.Close()
	if !res.HasNext() {
		return "", fmt.Errorf("read engine version: empty result")
	}
	row, err := res.Next()
	if err != nil {
		return "", fmt.Errorf("read engine version: %w", err)
	}
	defer row.Close()
	vals, err := row.GetAsSlice()
	if err != nil {
		return "", fmt.Errorf("read engine version: %w", err)
	}
	for _, v := range vals {
		if s, ok := v.(string); ok && s != "" {
			return s, nil
		}
	}
	return "", fmt.Errorf("read engine version: non-string result %v", vals)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func() { _ = out.Close() }()
	_, err = io.Copy(out, in)
	return err
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "lbug-setup:", err)
	os.Exit(1)
}
