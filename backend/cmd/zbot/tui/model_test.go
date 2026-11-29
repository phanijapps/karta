package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbletea"
	c "zbot/backend/internal/apiclient"
	"zbot/backend/internal/apiclient/sse"
)

// fakeAPI drives the model without a daemon (the CLI's fake, narrowed to
// the TUI's interface).
type fakeAPI struct {
	list    *c.SessionList
	model   string
	sent    []string
	chat    []sse.Frame
	chatErr error
	created *c.Session
}

func (f *fakeAPI) Address() string                                      { return "http://fake" }
func (f *fakeAPI) ListSessions(context.Context) (*c.SessionList, error) { return f.list, nil }
func (f *fakeAPI) CreateSession(context.Context, *string) (*c.Session, error) {
	if f.created == nil {
		f.created = &c.Session{Id: "new-1", Type: "research", Status: "created", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	}
	return f.created, nil
}
func (f *fakeAPI) FirstModel(context.Context) (string, error) { return f.model, nil }
func (f *fakeAPI) StreamChat(_ context.Context, _, _, text string) (<-chan sse.Frame, <-chan error, func(), error) {
	f.sent = append(f.sent, text)
	ch := make(chan sse.Frame, len(f.chat))
	for _, fr := range f.chat {
		ch <- fr
	}
	close(ch)
	errs := make(chan error, 1)
	if f.chatErr != nil {
		errs <- f.chatErr
	}
	close(errs)
	return ch, errs, func() {}, nil
}
func (f *fakeAPI) Stream(context.Context, string) (<-chan sse.Frame, <-chan error, func(), error) {
	ch := make(chan sse.Frame)
	close(ch)
	errs := make(chan error)
	close(errs)
	return ch, errs, func() {}, nil
}

func sp(s string) *string { return &s }

func newModel(t *testing.T) (*Model, *fakeAPI) {
	t.Helper()
	api := &fakeAPI{model: "ollama/m", list: &c.SessionList{Sessions: []c.SessionSummary{
		{Id: "r-plain", Type: "research", Status: "created", Title: sp("plain shell"), UpdatedAt: time.Now()},
		{Id: "default", Type: "chat", Status: "completed", UpdatedAt: time.Now()},
		{Id: "ward-briefs", Type: "research", Status: "completed", Ward: sp("briefs"), IsWarden: true, UpdatedAt: time.Now()},
		{Id: "r-stock", Type: "research", Status: "completed", Ward: sp("stock"), Title: sp("stock work"), UpdatedAt: time.Now()},
		{Id: "ward-stock", Type: "research", Status: "completed", Ward: sp("stock"), IsWarden: true, UpdatedAt: time.Now()},
	}}}
	m := New(api, Opts{})
	m.ctx = context.Background()
	return m, api
}

func frame(event string, data string) sse.Frame { return sse.Frame{Event: event, Data: data} }

// D-T1: the roster groups as the web sidebar does — Chat, Ward Bots by ward
// with the warden first, Research.
func TestRosterGroupsLikeTheSidebar(t *testing.T) {
	m, _ := newModel(t)
	m.Update(rosterMsg{list: m.api.(*fakeAPI).list})
	var got []string
	for _, r := range m.rows {
		got = append(got, r.group+":"+r.session.Id)
	}
	want := []string{"Chat:default", "Ward Bots:ward-briefs", "Ward Bots:ward-stock", "Ward Bots:r-stock", "Research:r-plain"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("rows = %v", got)
	}
	view := m.View()
	for _, s := range []string{"Chat", "Ward Bots", "Research", "Warden", "stock work", "plain shell"} {
		if !strings.Contains(view, s) {
			t.Errorf("view lacks %q:\n%s", s, view)
		}
	}
}

// D-T3: replay → the replay_done boundary → live; a seam repeat renders once.
func TestThreadReplayBoundaryAndDedupe(t *testing.T) {
	m, _ := newModel(t)
	m.Update(rosterMsg{list: m.api.(*fakeAPI).list})
	m.cursor = 3 // r-stock
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.selected != "r-stock" || m.focus != focusThread {
		t.Fatalf("select: %q focus %v", m.selected, m.focus)
	}
	m.Update(framesMsg{id: "r-stock", frames: []sse.Frame{
		frame("agent_step", `{"id":"e1","kind":"agent_step","text":"reading the ward"}`),
		frame("tool_call", `{"id":"e2","kind":"tool_call","text":"clock_now","agent":"root"}`),
		frame("analysis_completed", `{"id":"e3","kind":"analysis_completed","intent_analysis":{"status":"analyzed","primary_intent":"compare GPUs"}}`),
		frame("agent_step", `{"id":"e1","kind":"agent_step","text":"reading the ward"}`), // a repeat
	}})
	if m.live {
		t.Fatal("live before the control frame")
	}
	m.Update(framesMsg{id: "r-stock", frames: []sse.Frame{
		frame("replay_done", `{"type":"replay_done","last_event_id":"e3","count":3}`),
		frame("agent_step", `{"id":"e1","kind":"agent_step","text":"reading the ward"}`), // the seam repeat
		frame("agent_step", `{"id":"e4","kind":"agent_step","text":"live step"}`),
	}})
	if !m.live {
		t.Fatal("the control frame must mark the boundary")
	}
	view := m.View()
	if strings.Count(view, "reading the ward") != 1 || !strings.Contains(view, "live ──") || !strings.Contains(view, "live step") || !strings.Contains(view, "compare GPUs") {
		t.Fatalf("view:\n%s", view)
	}
}

// D-T4: the composer sends through the streaming endpoint; deltas stream
// into the pending line; the terminal exchange replaces it; a typed failure
// renders inline.
func TestComposerSendsAndStreams(t *testing.T) {
	m, api := newModel(t)
	m.Update(rosterMsg{list: api.list})
	m.Update(modelMsg{model: "ollama/m"})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("hi")})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // selects r-plain (cursor 0)
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("i")})
	if m.focus != focusComposer {
		t.Fatalf("i must focus the composer (focus %v)", m.focus)
	}
	for _, r := range "hello" {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	m.p = tea.NewProgram(m) // a program for the send Cmd (never run)
	cmd := m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil || !m.sending || m.draft != "" {
		t.Fatalf("enter must send: cmd=%v sending=%v draft=%q", cmd, m.sending, m.draft)
	}
	api.chat = []sse.Frame{
		frame("chat_delta", `{"kind":"reasoning","text":"thinking"}`),
		frame("chat_delta", `{"kind":"content","text":"the answer"}`),
		frame("chat_exchange", `{"messages":[{"role":"user","content":"hello"},{"role":"assistant","content":"the answer"}],"end_cursor":2}`),
	}
	// the Cmd's goroutine would Send; drive the model directly with the same messages
	m.Update(sendFramesMsg{frames: api.chat[:2]})
	view := m.View()
	if !strings.Contains(view, "thinkingthe answer") {
		t.Fatalf("deltas must stream into the pending line:\n%s", view)
	}
	m.Update(sendFramesMsg{frames: api.chat[2:]})
	m.Update(sendDoneMsg{})
	view = m.View()
	if !strings.Contains(view, "▸ the answer") || m.sending {
		t.Fatalf("the exchange must settle the line:\n%s", view)
	}
	// a typed failure
	api.chatErr = nil
	api.chat = []sse.Frame{frame("chat_exchange", `{"messages":[],"end_cursor":0,"error":{"code":"provider_unavailable","message":"no such model","reason":"unreachable"}}`)}
	m.focus = focusComposer
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	if cmd := m.key(tea.KeyMsg{Type: tea.KeyEnter}); cmd != nil {
		_ = cmd() // runs StreamChat on the fake (its goroutine Sends to the unstarted program: a no-op error)
	}
	m.Update(sendFramesMsg{frames: api.chat})
	m.Update(sendDoneMsg{})
	view = m.View()
	if !strings.Contains(view, "provider_unavailable: no such model") {
		t.Fatalf("a typed failure must render inline:\n%s", view)
	}
	if len(api.sent) != 1 || api.sent[0] != "x" {
		t.Fatalf("sent = %v", api.sent)
	}
}

// D-T1: the focus cycle; n creates research; q quits.
func TestFocusCycleNewResearchAndQuit(t *testing.T) {
	m, _ := newModel(t)
	m.Update(rosterMsg{list: m.api.(*fakeAPI).list})
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.focus != focusThread {
		t.Fatalf("tab → thread (focus %v)", m.focus)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.focus != focusComposer {
		t.Fatalf("tab → composer (focus %v)", m.focus)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.focus != focusList {
		t.Fatalf("tab → list (focus %v)", m.focus)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.focus != focusComposer || m.draft != "" {
		t.Fatalf("shift+tab → composer (focus %v)", m.focus)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.focus != focusThread {
		t.Fatalf("esc → thread (focus %v)", m.focus)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	if len(m.rows) != 5 {
		t.Fatal("n must issue a create Cmd (resolved by createdMsg)")
	}
	m.Update(createdMsg{sess: &c.Session{Id: "new-1", Type: "research", Status: "created"}})
	m.Update(rosterMsg{list: &c.SessionList{Sessions: append(m.api.(*fakeAPI).list.Sessions, c.SessionSummary{Id: "new-1", Type: "research", Status: "created"})}})
	if m.selected != "new-1" {
		t.Fatalf("the new session must be selected: %q", m.selected)
	}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if cmd == nil {
		t.Fatal("q must quit (a QuitMsg Cmd)")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("q must produce a QuitMsg: %T", cmd())
	}
	// the help line names the keys; the focused pane is marked
	view := m.View()
	for _, s := range []string{"↑/↓ move", "Enter select", "Tab focus", "i compose", "n new research", "q quit"} {
		if !strings.Contains(view, s) {
			t.Errorf("help lacks %q", s)
		}
	}
}
