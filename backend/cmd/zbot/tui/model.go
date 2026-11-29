package tui

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/charmbracelet/bubbletea"
	c "zbot/backend/internal/apiclient"
	"zbot/backend/internal/apiclient/sse"
)

type focus int

const (
	focusList focus = iota
	focusThread
	focusComposer
)

// line is one rendered thread line; dim lines render muted.
type line struct {
	text string
	dim  bool
	mark string // a leading glyph (kept out of the text so wrapping can indent)
}

// row is one selectable roster row.
type row struct {
	group   string // "Chat" | "Ward Bots" | "Research" | "Wards"
	session c.SessionSummary
}

// Model is the whole TUI (tui-observe D-T2): a pure tea.Model.
type Model struct {
	api           API
	opts          Opts
	ctx           context.Context
	p             *tea.Program
	width, height int

	rows         []row
	cursor       int
	focus        focus
	selected     string // the open thread's session id ("" = none)
	lines        []line
	live         bool
	seen         *recentIds
	pending      int // the in-progress assistant line (-1 = none)
	draft        string
	sending      bool
	model        string
	status       string // a transient status/help line
	quitting     bool
	streamCancel func()
}

// New builds the model; Run drives it.
func New(api API, opts Opts) *Model {
	return &Model{api: api, opts: opts, seen: newRecentIds(4096), pending: -1, width: 100, height: 30}
}

// Init starts the roster and the model lookups.
func (m *Model) Init() tea.Cmd {
	return tea.Batch(loadRoster(m), loadModel(m))
}

// SetContext is called by Run before the program starts.
func (m *Model) SetContext(ctx context.Context) { m.ctx = ctx }

// Update is the whole state machine.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tea.KeyMsg:
		return m, m.key(msg)
	case rosterMsg:
		if msg.err != nil {
			m.status = "roster: " + msg.err.Error()
			return m, nil
		}
		m.rows = group(msg.list)
		if m.opts.Session != "" && m.selected == "" {
			for i, r := range m.rows {
				if r.session.Id == m.opts.Session {
					m.cursor = i
					return m, m.selectRow()
				}
			}
			m.status = "session not in the roster: " + m.opts.Session
			m.selected = m.opts.Session // open it anyway (the stream may still answer)
			return m, openStream(m)
		}
		return m, nil
	case modelMsg:
		if msg.err != nil {
			m.status = "model: " + msg.err.Error()
			return m, nil
		}
		m.model = msg.model
		return m, nil
	case createdMsg:
		if msg.err != nil || msg.sess == nil {
			m.status = "new research: " + errString(msg.err)
			return m, nil
		}
		m.status = ""
		// Select the new session at once (its row goes on top until the
		// roster reload re-groups it); the reload follows in the background.
		m.rows = append([]row{{group: "Research", session: c.SessionSummary{Id: msg.sess.Id, Type: c.SessionSummaryType(msg.sess.Type), Status: c.SessionStatus(msg.sess.Status)}}}, m.rows...)
		m.cursor = 0
		return m, tea.Batch(m.selectRow(), loadRoster(m))
	case framesMsg:
		if msg.id != m.selected {
			return m, nil
		}
		for _, f := range msg.frames {
			m.applyFrame(f)
		}
		if msg.done {
			m.status = "stream ended"
		}
		return m, nil
	case streamErrMsg:
		if msg.id == m.selected {
			m.status = "stream: " + msg.err.Error()
		}
		return m, nil
	case sendFramesMsg:
		for _, f := range msg.frames {
			m.applySendFrame(f)
		}
		return m, nil
	case sendDoneMsg:
		m.sending = false
		if msg.err != nil {
			m.lines = append(m.lines, line{mark: "✗", text: errString(msg.err), dim: true})
			m.trim()
		}
		return m, nil
	}
	return m, nil
}

func errString(err error) string {
	if err == nil {
		return "failed"
	}
	return err.Error()
}

// group builds the roster rows the way the web sidebar groups them
// (entities/session/session.svelte.ts:69–101): Chat, Ward Bots (by ward,
// the warden first), Research, Wards.
func group(list *c.SessionList) []row {
	if list == nil {
		return nil
	}
	var rows []row
	byWard := map[string][]c.SessionSummary{}
	var order []string
	var research []c.SessionSummary
	for _, s := range list.Sessions {
		if s.Id == "default" {
			rows = append(rows, row{group: "Chat", session: s})
			continue
		}
		if s.Ward != nil && *s.Ward != "" {
			w := *s.Ward
			if _, ok := byWard[w]; !ok {
				order = append(order, w)
			}
			byWard[w] = append(byWard[w], s)
			continue
		}
		research = append(research, s)
	}
	for _, w := range order {
		ss := byWard[w]
		for i, j := 0, len(ss)-1; i < j; i, j = i+1, j-1 { // warden first
			if ss[i].IsWarden {
				break
			}
			ss[i], ss[j] = ss[j], ss[i]
		}
		for _, s := range ss {
			rows = append(rows, row{group: "Ward Bots", session: s})
		}
	}
	for _, s := range research {
		rows = append(rows, row{group: "Research", session: s})
	}
	return rows
}

// key handles every key by focus (D-T1).
func (m *Model) key(msg tea.KeyMsg) tea.Cmd {
	k := msg.String()
	if k == "ctrl+c" {
		m.quitting = true
		return tea.Quit
	}
	if m.focus == focusComposer {
		if msg.Type == tea.KeyRunes && !m.sending { // typed text (any length; Alt-modified runes excluded)
			m.draft += string(msg.Runes)
			return nil
		}
		switch k {
		case "esc":
			m.focus = focusThread
			return nil
		case "enter":
			return m.send()
		case "backspace":
			if r := []rune(m.draft); len(r) > 0 {
				m.draft = string(r[:len(r)-1])
			}
			return nil
		case "tab", "shift+tab":
			m.focus = focusList
			return nil
		}
		if len(k) == 1 && !m.sending {
			m.draft += k
		}
		return nil
	}
	switch k {
	case "q":
		m.quitting = true
		return tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.rows)-1 {
			m.cursor++
		}
	case "enter":
		return m.selectRow()
	case "tab": // list → thread → composer → list
		m.focus = (m.focus + 1) % 3
	case "shift+tab":
		m.focus = (m.focus + 2) % 3
	case "i":
		m.focus = focusComposer
	case "esc":
		if m.focus != focusList {
			m.focus = focusList
		}
	case "n":
		title := "research"
		return newSession(m, &title)
	case "r":
		return loadRoster(m)
	}
	return nil
}

// selectRow opens the cursor's thread (and focuses it).
func (m *Model) selectRow() tea.Cmd {
	if m.cursor < 0 || m.cursor >= len(m.rows) {
		return nil
	}
	m.selected = m.rows[m.cursor].session.Id
	m.lines = nil
	m.live = false
	m.pending = -1
	m.seen = newRecentIds(4096)
	m.status = ""
	m.focus = focusThread
	return openStream(m)
}

func (m *Model) send() tea.Cmd {
	if m.sending || strings.TrimSpace(m.draft) == "" {
		return nil
	}
	if m.selected == "" || m.model == "" {
		m.status = "select a session and a model first"
		return nil
	}
	text := m.draft
	m.draft = ""
	m.sending = true
	m.lines = append(m.lines, line{mark: "❯", text: text})
	m.pending = len(m.lines)
	m.lines = append(m.lines, line{mark: "▸", text: "", dim: true})
	m.trim()
	return send(m, text)
}

// applyFrame renders one events-stream frame (D-T3).
func (m *Model) applyFrame(f sse.Frame) {
	if f.Event == "replay_done" {
		if !m.live {
			m.live = true
			m.lines = append(m.lines, line{mark: "──", text: "live ──", dim: true})
			m.trim()
		}
		return
	}
	var ev struct {
		ID         string                   `json:"id"`
		Kind       string                   `json:"kind"`
		Text       string                   `json:"text"`
		Agent      string                   `json:"agent"`
		Intent     *c.IntentAnalysisPayload `json:"intent_analysis"`
		Delegation *json.RawMessage         `json:"delegation"`
		Tool       string                   `json:"tool"`
	}
	_ = json.Unmarshal([]byte(f.Data), &ev)
	if ev.ID == "" {
		ev.ID = ev.Kind + "|" + f.Data
	}
	if !m.seen.Add(ev.ID) {
		return
	}
	// The SSE event name IS the kind for timeline frames (and chat_delta /
	// chat_exchange for the composer's stream); the data's `kind` is the
	// sub-kind (reasoning | content for a delta).
	kind := f.Event
	if kind == "" || kind == "message" {
		kind = ev.Kind
	}
	l := line{mark: "·", text: firstLine(ev.Text)}
	switch kind {
	case "agent_step", "session":
		l.mark = "›"
	case "tool_call":
		l.mark = "⚙"
		if ev.Text == "" && ev.Tool != "" {
			l.text = ev.Tool
		}
	case "delegation", "delegation_started", "delegation_completed":
		l.mark = "↳"
		l.dim = true
	case "hook_decision":
		l.mark = "!"
		l.dim = true
	case "compaction_triggered":
		l.mark = "✂"
		l.dim = true
	case "analysis_started", "analysis_completed", "analysis_bypassed", "analysis_failed":
		l.mark = "✦"
		if ev.Intent != nil {
			l.text = "analysis: " + string(ev.Intent.Status) + intentOf(ev.Intent)
		}
	case "chitta_tool_invoked":
		l.mark = "◈"
	case "ward_entered", "ward_created":
		l.mark = "📁"
	case "chat_delta":
		var d struct {
			Kind string `json:"kind"`
			Text string `json:"text"`
		}
		_ = json.Unmarshal([]byte(f.Data), &d)
		m.appendAssistant(d.Text, d.Kind == "reasoning")
		return
	case "chat_exchange":
		m.finishAssistant(f.Data)
		return
	}
	if l.text == "" && kind != "" {
		l.text = kind
	}
	if ev.Agent != "" && ev.Agent != "root" {
		l.text = "[" + ev.Agent + "] " + l.text
	}
	m.lines = append(m.lines, l)
	m.trim()
}

func intentOf(p *c.IntentAnalysisPayload) string {
	if p.PrimaryIntent != nil && *p.PrimaryIntent != "" {
		return " · " + *p.PrimaryIntent
	}
	return ""
}

// appendAssistant streams a delta into the pending assistant line.
func (m *Model) appendAssistant(text string, reasoning bool) {
	if m.pending < 0 || m.pending >= len(m.lines) {
		m.pending = len(m.lines)
		m.lines = append(m.lines, line{mark: "▸"})
	}
	l := &m.lines[m.pending]
	l.text += text
	l.dim = l.dim || reasoning
}

// finishAssistant settles the pending line from the terminal exchange: an
// error renders typed; otherwise the exchange's rows are the truth.
func (m *Model) finishAssistant(data string) {
	var ex c.ChatExchange
	if err := json.Unmarshal([]byte(data), &ex); err != nil {
		return
	}
	if m.pending >= 0 && m.pending < len(m.lines) {
		m.lines = m.lines[:m.pending]
	}
	m.pending = -1
	if ex.Error != nil {
		m.lines = append(m.lines, line{mark: "✗", text: ex.Error.Code + ": " + ex.Error.Message, dim: true})
	} else {
		// The exchange is the durable truth for the ASSISTANT rows; the user's
		// row already stands above (its own line, written at send time).
		for _, msg := range ex.Messages {
			switch msg.Role {
			case "assistant":
				m.lines = append(m.lines, line{mark: "▸", text: firstLine(msg.Content)})
			case "tool":
				m.lines = append(m.lines, line{mark: "⚙", text: firstLine(msg.Content), dim: true})
			}
		}
	}
	m.trim()
}

// applySendFrame handles the composer send's frames.
func (m *Model) applySendFrame(f sse.Frame) {
	switch f.Event {
	case "chat_delta":
		m.applyFrame(f)
	case "chat_exchange":
		m.finishAssistant(f.Data)
	case "error":
		var e c.Error
		_ = json.Unmarshal([]byte(f.Data), &e)
		m.lines = append(m.lines, line{mark: "✗", text: e.Code + ": " + e.Message, dim: true})
		m.trim()
	}
}

const maxLines = 500

func (m *Model) trim() {
	if len(m.lines) > maxLines {
		m.lines = append([]line(nil), m.lines[len(m.lines)-maxLines:]...)
		if m.pending >= 0 {
			m.pending -= len(m.lines) - maxLines
			if m.pending < 0 {
				m.pending = -1
			}
		}
	}
}

func firstLine(s string) string {
	s = strings.ReplaceAll(s, "\n", " ⏎ ")
	if len(s) > 400 {
		s = s[:400] + "…"
	}
	return s
}

// recentIds is a bounded set of recently seen frame ids (the seam's repeats).
type recentIds struct {
	ids map[string]struct{}
	q   []string
	max int
}

func newRecentIds(max int) *recentIds { return &recentIds{ids: map[string]struct{}{}, max: max} }

func (r *recentIds) Add(id string) bool {
	if _, ok := r.ids[id]; ok {
		return false
	}
	r.ids[id] = struct{}{}
	r.q = append(r.q, id)
	if len(r.q) > r.max {
		delete(r.ids, r.q[0])
		r.q = r.q[1:]
	}
	return true
}
