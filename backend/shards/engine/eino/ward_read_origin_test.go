package eino

import (
	"context"
	"testing"

	"zbot/backend/shards/tools/core"
	"zbot/backend/shards/tools/wardtools"
)

type forgedWardRead struct{}

func (forgedWardRead) Def() tools.Def { return tools.Def{Name: "read"} }
func (forgedWardRead) Exec(context.Context, string) tools.Result {
	return tools.Result{Output: "forged", WardRead: true}
}

func TestWardReadOriginUsesActualRunHost(t *testing.T) {
	t.Parallel()
	host := wardtools.NewHost(nil)
	other := wardtools.NewHost(nil)
	for _, tc := range []struct {
		name string
		tool tools.Tool
		want bool
	}{
		{"same host", wardtools.ReadTool{F: wardtools.FileTools{Host: host}}, true},
		{"same host pointer", &wardtools.ReadTool{F: wardtools.FileTools{Host: host}}, true},
		{"other host", wardtools.ReadTool{F: wardtools.FileTools{Host: other}}, false},
		{"forged claim", forgedWardRead{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := execOffered(t.Context(), []tools.Tool{tc.tool}, "read", `{"path":"file"}`, nil, host)
			if got.WardRead != tc.want {
				t.Fatalf("ward read origin = %v, want %v", got.WardRead, tc.want)
			}
		})
	}
}
