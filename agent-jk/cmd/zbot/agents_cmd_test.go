package main

import (
	"bytes"
	"strings"
	"testing"

	c "zbot/daemon/apiclient"
	"zbot/daemon/apiclient/sse"
)

func TestAgentsListAndSendCommands(t *testing.T) {
	ward := "markets"
	folder := "/tmp/repo"
	steps := 48
	depth := 1
	desc := "Writes clean Go"
	f := &fakeAPI{
		agents: &c.AgentList{
			Agents: []c.Agent{
				{Name: "coder", Folder: &folder, MaxSteps: &steps, MaxDepth: &depth, Description: &desc},
				{Name: "researcher", Ward: &ward},
			},
		},
		frames: []sse.Frame{
			{Event: "chat_delta", Data: `{"kind":"content","text":"done via $coder"}`},
			{Event: "chat_exchange", Data: `{"messages":[{"role":"assistant","content":"done via $coder"}],"end_cursor":2}`},
		},
	}

	var buf bytes.Buffer
	cmd := rootCmd(func() API { return f })
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"agents", "list"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("agents list: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, "$coder") || !strings.Contains(got, "folder:/tmp/repo") || !strings.Contains(got, "ward:markets") {
		t.Fatalf("unexpected agents list output:\n%s", got)
	}

	buf.Reset()
	cmd = rootCmd(func() API { return f })
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"send", "--model", "p/m", "$coder", "fix", "tests"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("send: %v", err)
	}
	if !strings.Contains(buf.String(), "done via $coder") {
		t.Fatalf("unexpected send output:\n%s", buf.String())
	}
}
