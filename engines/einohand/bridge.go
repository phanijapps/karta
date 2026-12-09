package einohand

// The run bridge (20): `karta` callable from inside a script. On the first
// `shell` call of a run the engine opens a Unix socket under the run's
// directory and puts it on the call's context; the product's shell tool
// puts a `karta` shim first on the script's PATH (it dials the socket in the
// product binary's hidden `__karta` mode). Every call arrives here as argv,
// goes through the ONE dispatch path under the run's scope — hooks under the
// inner name, the allowlist, the local-only rule — is recorded as a
// `script:` row and a frame nested under the shell step, and answers the
// script with stdout/stderr and an exit code. No capability is ever a CLI
// process.

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"zbot/zh/domain"
)

// The script's contract (design D3): exit codes the shell reads.
const (
	bridgeExitOK      = 0
	bridgeExitFailed  = 1 // the capability failed
	bridgeExitRefused = 3 // a typed refusal: `[code] text` on stderr
	bridgeExitEnded   = 4 // the run ended; the socket is gone
)

// bridgeCall is what the shim sends: the words after `karta`, and the
// script's working directory (for the record).
type bridgeCall struct {
	Argv []string `json:"argv"`
	Cwd  string   `json:"cwd"`
}

// bridgeReply is what the engine answers.
type bridgeReply struct {
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Code   int    `json:"code"`
	Inner  string `json:"inner"`
}

// bridge is one run's listener: the socket, the shell step the current
// script belongs to (its frames' parent), and a counter for `script:` ids.
type bridge struct {
	sock     string
	shortDir string // when the socket could not live in the run directory
	ln       net.Listener
	ctx      context.Context // the run's, uncancelled by any one step: inner calls end when the bridge closes
	mu       sync.Mutex
	stepID   string
	calls    int
	closed   bool
	engine   *Engine
	rc       runScope
	inv      []domain.Tool
	hooks    domain.HookRunner
}

// bridgeFor returns the run's bridge, opening it on first use. The caller's
// context bounds nothing here: the bridge lives as long as the run.
func (e *Engine) bridgeFor(ctx context.Context, rc runScope, inv []domain.Tool, hooks domain.HookRunner) (*bridge, error) {
	e.mu.Lock()
	if e.bridges == nil {
		e.bridges = map[string]*bridge{}
	}
	b, ok := e.bridges[rc.execID]
	if !ok {
		dir := rc.rundir
		if dir == "" {
			dir = filepath.Join(os.TempDir(), "karta-"+rc.sessionID)
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			e.mu.Unlock()
			return nil, err
		}
		sock := filepath.Join(dir, "karta.sock")
		shortDir := ""
		if len(sock) > maxSocketPath { // a Unix socket path is bounded (104 on Linux): a long session id gets a short home
			var err error
			if shortDir, err = os.MkdirTemp("", "karta-"); err != nil {
				e.mu.Unlock()
				return nil, err
			}
			sock = filepath.Join(shortDir, "karta.sock")
		}
		_ = os.Remove(sock) // a stale socket from a crashed run
		ln, err := net.Listen("unix", sock)
		if err != nil {
			e.mu.Unlock()
			return nil, err
		}
		if err := os.Chmod(sock, 0o600); err != nil {
			e.mu.Unlock()
			return nil, err
		}
		// the caller's context carries the run; no single step may cancel it
		b = &bridge{sock: sock, ln: ln, ctx: context.WithoutCancel(ctx), shortDir: shortDir, engine: e, rc: rc, inv: inv, hooks: hooks}
		e.bridges[rc.execID] = b
		go b.serve()
	}
	e.mu.Unlock()
	return b, nil
}

// closeBridge ends the run's bridge: the listener closes (a script blocked
// in a `karta` call gets exit 4), the socket file goes, the step is forgotten.
func (e *Engine) closeBridge(execID string) {
	e.mu.Lock()
	b := e.bridges[execID]
	delete(e.bridges, execID)
	e.mu.Unlock()
	if b == nil {
		return
	}
	b.mu.Lock()
	b.closed = true
	b.mu.Unlock()
	_ = b.ln.Close()
	_ = os.Remove(b.sock)
	if b.shortDir != "" {
		_ = os.Remove(b.shortDir)
	}
}

// setStep records the shell step the next inner calls belong to.
func (b *bridge) setStep(id string) {
	b.mu.Lock()
	b.stepID = id
	b.mu.Unlock()
}

// serve accepts connections until the listener closes; each is answered
// in its own goroutine (a script may fan out).
func (b *bridge) serve() {
	for {
		c, err := b.ln.Accept()
		if err != nil {
			return
		}
		go b.answer(c)
	}
}

// answer handles one shim call: argv → one command → the one dispatch path
// → the record → the reply.
func (b *bridge) answer(c net.Conn) {
	defer c.Close()
	var call bridgeCall
	if json.NewDecoder(c).Decode(&call) != nil || len(call.Argv) == 0 {
		return
	}
	b.mu.Lock()
	closed, step := b.closed, b.stepID
	b.calls++
	b.mu.Unlock()
	if closed {
		_ = json.NewEncoder(c).Encode(bridgeReply{Stderr: "[run_ended] the run has ended", Code: bridgeExitEnded})
		return
	}
	// the shell already tokenised: re-quote each word so the one parser
	// sees them as the literals they are (a JSON object stays one token)
	words := make([]string, 0, len(call.Argv)+1)
	words = append(words, mediatedWord)
	for _, a := range call.Argv {
		words = append(words, "'"+strings.ReplaceAll(a, "'", `'\''`)+"'")
	}
	ctx, cancel := context.WithTimeout(b.ctx, bridgeCallTimeout)
	defer cancel()
	rc := b.rc
	rc.losses = &lossLog{} // a lost write here is logged, never fails the run
	var res toolResult
	cmd, err := Parse(strings.Join(words, " "))
	if err != nil {
		res = refusalResult(ToolName, CodeInvalidInput, err.Error())
	} else {
		res = b.engine.dispatch(ctx, rc, b.inv, b.hooks, cmd, time.Now())
	}
	// the record: one row and one frame per inner call, nested under the
	// shell step; the model never replays these rows (they are the person's)
	res.eventID = newEventID()
	if b.engine.deps.Store != nil {
		if _, err := b.engine.appendToolRow(rc, fmt.Sprintf("script:%d", b.calls), res.inner, res.output); err != nil {
			rc.losses.add("script row", err)
		}
	}
	b.engine.emitScriptCall(ctx, rc, res, step, call.Cwd)
	if n := rc.losses.count(); n > 0 {
		log.Printf("einohand: bridge: %d durable write(s) failed; first: %s", n, rc.losses.first())
	}
	reply := bridgeReply{Inner: res.inner, Code: bridgeExitOK, Stdout: res.output}
	switch {
	case res.code != "":
		reply = bridgeReply{Inner: res.inner, Code: bridgeExitRefused, Stderr: res.output}
	case res.err != "":
		reply = bridgeReply{Inner: res.inner, Code: bridgeExitFailed, Stderr: res.output}
	}
	_ = json.NewEncoder(c).Encode(reply)
}

// bridgeCallTimeout bounds one inner call (a script's own timeout bounds
// the whole script).
const bridgeCallTimeout = 5 * time.Minute

// maxSocketPath keeps the socket path under the kernel's limit for Unix
// sockets (104 bytes on Linux, 104 on macOS).
const maxSocketPath = 96
