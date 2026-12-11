package boot

import (
	"os"
	"strings"
)

// The retired-key notice (30, 38d): a home that still names a retired
// key in config.yaml hears it once at boot; the keys are parsed so the
// strict decoder spares the home, and never read. Likewise the pre-run
// analyst's agent seed, a file the seeds never delete.

func retiredKeysNotice(keys []string, logf func(string, ...any)) {
	if len(keys) == 0 {
		return
	}
	logf("config.yaml: %s: retired — remove %s", strings.Join(keys, ", "), pluralKeys(len(keys)))
}

func pluralKeys(n int) string {
	if n == 1 {
		return "it"
	}
	return "them"
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
