package apiconformance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	c "zbot/backend/internal/apiclient"
	"zbot/backend/internal/apiclient/sse"
)

// Scenario is one manifest id and its run over the Driver.
type Scenario struct {
	ID  string
	Run func(ctx context.Context, d *Driver) error
}

// Scenarios holds one entry per id in contracts/conformance-scenarios.json,
// in the manifest's order. manifest_test.go fails on an id without one.
var Scenarios = []Scenario{
	{"health", scenarioHealth},
	{"wards.list", scenarioWardsList},
	{"sessions.list", scenarioSessionsList},
	{"sessions.create", scenarioSessionsCreate},
	{"sessions.get", scenarioSessionsGet},
	{"sessions.state", scenarioSessionsState},
	{"transcript.paging", scenarioTranscriptPaging},
	{"preferences.get-reserves", scenarioPreferencesGetReserves},
	{"preferences.put-409", scenarioPreferencesPut409},
	{"models.list", scenarioModelsList},
	{"chat.send.provider-failure", scenarioChatSendProviderFailure},
	{"chat.stream.provider-failure", scenarioChatStreamProviderFailure},
	{"events.opens", scenarioEventsOpens},
}

// RunAll runs every scenario as a subtest named by id.
func RunAll(ctx context.Context, tb *testing.T, d *Driver) {
	tb.Helper()
	for _, s := range Scenarios {
		s := s
		tb.Run(s.ID, func(t *testing.T) {
			if err := s.Run(ctx, d); err != nil {
				t.Fatalf("%s: %v", s.ID, err)
			}
		})
	}
}

func scenarioHealth(ctx context.Context, d *Driver) error {
	r, err := d.Client.GetHealthWithResponse(ctx)
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	if r.JSON200 == nil {
		return fmt.Errorf("status %s", status(r.HTTPResponse))
	}
	if r.JSON200.Service != "zbotd" || r.JSON200.Status != "ok" || r.JSON200.Version == "" {
		return fmt.Errorf("health = %+v", *r.JSON200)
	}
	return nil
}

func scenarioWardsList(ctx context.Context, d *Driver) error {
	r, err := d.Client.ListWardsWithResponse(ctx)
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	if r.JSON200 == nil {
		return fmt.Errorf("status %s", status(r.HTTPResponse))
	}
	want, err := filepath.Abs(filepath.Join(d.daemon.root, "vault"))
	if err != nil {
		return fmt.Errorf("vault path: %w", err)
	}
	got, err := filepath.Abs(r.JSON200.VaultRoot)
	if err != nil {
		return fmt.Errorf("vault_root %q: %w", r.JSON200.VaultRoot, err)
	}
	if got != want {
		return fmt.Errorf("vault_root = %q, want the fixture's %q", got, want)
	}
	return nil
}

func scenarioSessionsList(ctx context.Context, d *Driver) error {
	r, err := d.Client.ListSessionsWithResponse(ctx, nil)
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	if r.JSON200 == nil {
		return fmt.Errorf("status %s", status(r.HTTPResponse))
	}
	if r.JSON200.Sessions == nil {
		return fmt.Errorf("sessions = null, want an array (empty is fine)")
	}
	return nil
}

func scenarioSessionsCreate(ctx context.Context, d *Driver) error {
	title := "conformance"
	r, err := d.Client.CreateSessionWithResponse(ctx, c.CreateSessionJSONRequestBody{Title: &title})
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	if r.JSON201 == nil {
		return fmt.Errorf("status %s", status(r.HTTPResponse))
	}
	if r.JSON201.Id == "" || r.JSON201.Type != "research" {
		return fmt.Errorf("created = %+v", *r.JSON201)
	}
	return nil
}

func scenarioSessionsGet(ctx context.Context, d *Driver) error {
	title := "conformance get"
	created, err := d.Client.CreateSessionWithResponse(ctx, c.CreateSessionJSONRequestBody{Title: &title})
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}
	if created.JSON201 == nil {
		return fmt.Errorf("create: status %s", status(created.HTTPResponse))
	}
	r, err := d.Client.GetSessionWithResponse(ctx, created.JSON201.Id)
	if err != nil {
		return fmt.Errorf("get: %w", err)
	}
	if r.JSON200 == nil || r.JSON200.Id != created.JSON201.Id {
		return fmt.Errorf("get: status %s", status(r.HTTPResponse))
	}
	missing, err := d.Client.GetSessionWithResponse(ctx, "no-such-session")
	if err != nil {
		return fmt.Errorf("unknown id: %w", err)
	}
	if missing.JSON404 == nil || missing.JSON404.Code == "" {
		return fmt.Errorf("unknown id: status %s, typed 404 = %+v", status(missing.HTTPResponse), missing.JSON404)
	}
	return nil
}

func scenarioSessionsState(ctx context.Context, d *Driver) error {
	title := "conformance state"
	created, err := d.Client.CreateSessionWithResponse(ctx, c.CreateSessionJSONRequestBody{Title: &title})
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}
	if created.JSON201 == nil {
		return fmt.Errorf("create: status %s", status(created.HTTPResponse))
	}
	r, err := d.Client.GetSessionStateWithResponse(ctx, created.JSON201.Id)
	if err != nil {
		return fmt.Errorf("state: %w", err)
	}
	if r.JSON200 == nil || r.JSON200.Session.Id != created.JSON201.Id {
		return fmt.Errorf("state: status %s", status(r.HTTPResponse))
	}
	return nil
}

func scenarioTranscriptPaging(ctx context.Context, d *Driver) error {
	title := "conformance transcript"
	created, err := d.Client.CreateSessionWithResponse(ctx, c.CreateSessionJSONRequestBody{Title: &title})
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}
	if created.JSON201 == nil {
		return fmt.Errorf("create: status %s", status(created.HTTPResponse))
	}
	sid := created.JSON201.Id
	page, err := d.Client.SyncChatMessagesWithResponse(ctx, &c.SyncChatMessagesParams{SessionId: &sid})
	if err != nil {
		return fmt.Errorf("page 1: %w", err)
	}
	if page.JSON200 == nil {
		return fmt.Errorf("page 1: status %s", status(page.HTTPResponse))
	}
	if page.JSON200.Truncated {
		return fmt.Errorf("a fresh session's first page is truncated")
	}
	// after_seq past the end: an empty page, the cursor unchanged.
	huge := 1 << 30
	empty, err := d.Client.SyncChatMessagesWithResponse(ctx, &c.SyncChatMessagesParams{SessionId: &sid, AfterSeq: &huge})
	if err != nil {
		return fmt.Errorf("page after the end: %w", err)
	}
	if empty.JSON200 == nil {
		return fmt.Errorf("page after the end: status %s", status(empty.HTTPResponse))
	}
	if len(empty.JSON200.Messages) != 0 || empty.JSON200.NextCursor != huge {
		return fmt.Errorf("after_seq ignored: %+v", *empty.JSON200)
	}
	return nil
}

func scenarioPreferencesGetReserves(ctx context.Context, d *Driver) error {
	r, err := d.Client.GetUiPreferencesWithResponse(ctx)
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	if r.JSON200 == nil {
		return fmt.Errorf("status %s", status(r.HTTPResponse))
	}
	if r.JSON200.Epoch == nil || *r.JSON200.Epoch < 1 {
		return fmt.Errorf("GET reserved no epoch: %+v", *r.JSON200)
	}
	if r.JSON200.Seq != nil {
		return fmt.Errorf("GET carried a seq (%d)", *r.JSON200.Seq)
	}
	if _, err := os.Stat(filepath.Join(d.daemon.home, "config", "ui.yaml")); err == nil {
		return errors.New("a GET wrote the preferences document")
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("stat the preferences document: %w", err)
	}
	return nil
}

func scenarioPreferencesPut409(ctx context.Context, d *Driver) error {
	g, err := d.Client.GetUiPreferencesWithResponse(ctx)
	if err != nil {
		return fmt.Errorf("get: %w", err)
	}
	if g.JSON200 == nil || g.JSON200.Epoch == nil {
		return fmt.Errorf("get: status %s", status(g.HTTPResponse))
	}
	var body c.PutUiPreferencesJSONRequestBody
	if err := json.Unmarshal([]byte(`{"layout":{"left_mode":"rail"},"appearance":{"theme":"graphite"}}`), &body); err != nil {
		return err
	}
	body.Epoch, body.Seq = *g.JSON200.Epoch, 1
	ok, err := d.Client.PutUiPreferencesWithResponse(ctx, body)
	if err != nil {
		return fmt.Errorf("the greater pair was refused: %w", err)
	}
	if ok.JSON200 == nil {
		return fmt.Errorf("the greater pair was refused: status %s", status(ok.HTTPResponse))
	}
	again, err := d.Client.PutUiPreferencesWithResponse(ctx, body)
	if err != nil {
		return fmt.Errorf("the same pair again: %w", err)
	}
	if again.JSON409 == nil || again.JSON409.Code != "stale_write" {
		return fmt.Errorf("the same pair again: status %s, typed 409 = %+v", status(again.HTTPResponse), again.JSON409)
	}
	return nil
}

func scenarioModelsList(ctx context.Context, d *Driver) error {
	r, err := d.Client.ListModelsWithResponse(ctx)
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	if r.JSON200 == nil {
		return fmt.Errorf("status %s", status(r.HTTPResponse))
	}
	if r.JSON200.Models == nil {
		return fmt.Errorf("models = null, want an array (empty without a provider)")
	}
	return nil
}

// scenarioChatSendProviderFailure asserts what the server DOES (finding
// G1-F): 502 with a ChatExchange body carrying `error`, which the contract
// declares as ProviderFailure — so the typed decode yields empty Code and
// Reason. The mismatch is the gap `chat.send.502-shape`, not this test.
func scenarioChatSendProviderFailure(ctx context.Context, d *Driver) error {
	r, err := d.Client.SendChatMessageWithResponse(ctx, c.SendChatMessageJSONRequestBody{Model: "nope/model-1", Text: "hello"})
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	if r.JSON502 == nil {
		return fmt.Errorf("status %s", status(r.HTTPResponse))
	}
	var exchange c.ChatExchange
	if err := json.Unmarshal(r.Body, &exchange); err != nil {
		return fmt.Errorf("the 502 body is not a ChatExchange: %w (%s)", err, r.Body)
	}
	if exchange.Error == nil {
		return fmt.Errorf("the 502 ChatExchange carries no error: %s", r.Body)
	}
	if r.JSON502.Code != "" || r.JSON502.Reason != "" {
		return fmt.Errorf("the typed 502 decoded a code/reason (%q/%q) — the contract was fixed; update gap chat.send.502-shape", r.JSON502.Code, r.JSON502.Reason)
	}
	return nil
}

func scenarioEventsOpens(ctx context.Context, d *Driver) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	frames, errs, stop, err := d.Stream(ctx, "default")
	if err != nil {
		return err
	}
	defer stop()
	select {
	case f, open := <-frames:
		if !open {
			return fmt.Errorf("the stream closed at once")
		}
		_ = f // a replayed frame is fine; an empty session replays nothing
	case err := <-errs:
		return fmt.Errorf("the stream failed: %w", err)
	case <-time.After(300 * time.Millisecond):
		// open and idle: exactly the contract for a quiet session
	}
	if r, err := d.Client.GetHealthWithResponse(ctx); err != nil || r.JSON200 == nil {
		return fmt.Errorf("the daemon is not healthy with a stream open: %w (status %s)", err, status(r.HTTPResponse))
	}
	return nil
}

// status names a response for messages.
func status(r *http.Response) string {
	if r == nil {
		return "?"
	}
	return r.Status
}

// scenarioChatStreamProviderFailure exercises the STREAMING send the web
// client uses: a 200 text/event-stream whose terminal exchange frame
// carries the provider failure as `error` — asserted on the wire, decoded
// with the sse package (the generated …WithResponse variant would block).
func scenarioChatStreamProviderFailure(ctx context.Context, d *Driver) error {
	res, err := d.Raw.StreamChatMessage(ctx, c.SendChatMessageJSONRequestBody{Model: "nope/model-1", Text: "hello"})
	if err != nil {
		return fmt.Errorf("open the chat stream: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("the chat stream answered %s", res.Status)
	}
	frames := make(chan sse.Frame, 64)
	errs := make(chan error, 1)
	go func() {
		errs <- sse.Stream(ctx, res.Body, frames)
		close(frames)
	}()
	var terminal *c.ChatExchange
	for f := range frames {
		if f.Event != "chat_exchange" {
			continue
		}
		var ex c.ChatExchange
		if err := json.Unmarshal([]byte(f.Data), &ex); err == nil {
			terminal = &ex
		}
	}
	if err := <-errs; err != nil {
		return fmt.Errorf("the chat stream ended: %w", err)
	}
	if terminal == nil || terminal.Error == nil {
		return fmt.Errorf("the stream's terminal exchange carried no provider error")
	}
	return nil
}
