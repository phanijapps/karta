package tui

import (
	"time"

	"github.com/charmbracelet/bubbletea"
	"zbot/backend/internal/apiclient/sse"
)

// The only I/O in the TUI (D-T2): tea.Cmds that call the API seam and the
// streams and return messages. Stream readers send batches through the
// program (set by Run); they stop when the body is closed (cancel) or the
// program's context ends. Every Cmd closes over the model for its context.

func loadRoster(m *Model) tea.Cmd {
	return func() tea.Msg {
		list, err := m.api.ListSessions(m.ctx)
		return rosterMsg{list: list, err: err}
	}
}

func loadModel(m *Model) tea.Cmd {
	return func() tea.Msg {
		model, err := m.api.FirstModel(m.ctx)
		return modelMsg{model: model, err: err}
	}
}

func newSession(m *Model, title *string) tea.Cmd {
	return func() tea.Msg {
		s, err := m.api.CreateSession(m.ctx, title)
		return createdMsg{sess: s, err: err}
	}
}

// openStream starts the selected session's events reader (replay → the
// replay_done boundary → live), batching frames for the model.
func openStream(m *Model) tea.Cmd {
	return func() tea.Msg {
		if m.p == nil {
			return nil
		}
		id := m.selected
		frames, errs, cancel, err := m.api.Stream(m.ctx, id)
		if err != nil {
			return streamErrMsg{id: id, err: err}
		}
		if m.streamCancel != nil {
			m.streamCancel()
		}
		m.streamCancel = cancel
		p := m.p
		go func() {
			batch := make([]sse.Frame, 0, 32)
			flush := time.NewTicker(40 * time.Millisecond)
			defer flush.Stop()
			defer p.Send(framesMsg{id: id, done: true})
			for {
				select {
				case f, ok := <-frames:
					if !ok {
						if len(batch) > 0 {
							p.Send(framesMsg{id: id, frames: batch})
						}
						return
					}
					batch = append(batch, f)
					if len(batch) >= 32 {
						p.Send(framesMsg{id: id, frames: batch})
						batch = make([]sse.Frame, 0, 32)
					}
				case err, ok := <-errs:
					if ok && err != nil {
						p.Send(streamErrMsg{id: id, err: err})
					}
				case <-flush.C:
					if len(batch) > 0 {
						p.Send(framesMsg{id: id, frames: batch})
						batch = make([]sse.Frame, 0, 32)
					}
				case <-m.ctx.Done():
					return
				}
			}
		}()
		return nil
	}
}

// send streams the composer's message: deltas + the terminal exchange.
func send(m *Model, text string) tea.Cmd {
	return func() tea.Msg {
		if m.p == nil {
			return sendDoneMsg{err: errNoProgram}
		}
		frames, errs, cancel, err := m.api.StreamChat(m.ctx, m.model, m.selected, text)
		if err != nil {
			return sendDoneMsg{err: err}
		}
		p := m.p
		go func() {
			defer cancel()
			for f := range frames {
				p.Send(sendFramesMsg{frames: []sse.Frame{f}})
			}
			err := error(nil)
			select {
			case e, ok := <-errs:
				if ok {
					err = e
				}
			default:
			}
			p.Send(sendDoneMsg{err: err})
		}()
		return nil
	}
}

// errNoProgram: a Cmd ran outside a program (the tests drive Update directly,
// so a nil program is simply "nothing to send").
var errNoProgram = errStringT("tui: no program")

type errStringT string

func (e errStringT) Error() string { return string(e) }
