package domain

import (
	"os/exec"
	"strings"
	"testing"
)

// TestPurity enforces the kernel's boundary: this package — tests
// included — imports the standard library and nothing else. The build
// fails the moment a violating import lands.
func TestPurity(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-test", ".").Output()
	if err != nil {
		t.Fatalf("go list -deps: %v", err)
	}
	var offenders []string
	for _, dep := range strings.Fields(string(out)) {
		if dep == "." || dep == "zbot/zh/domain" {
			continue
		}
		first := dep
		if i := strings.IndexByte(dep, '/'); i >= 0 {
			first = dep[:i]
		}
		if strings.Contains(first, ".") {
			offenders = append(offenders, dep)
		}
	}
	if len(offenders) > 0 {
		t.Fatalf("domain purity violated — stdlib only; offending deps: %s", strings.Join(offenders, ", "))
	}
}
