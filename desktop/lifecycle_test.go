package main

import (
	"context"
	"errors"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"zbot/desktop/sidecar"
)

// The fake product is this test binary re-executed by the sidecar package's
// own machinery (KARTA_FAKE_DAEMON=1 is routed in sidecar's TestMain; here
// the binary is the main package's test binary, so the fake is this file's
// TestMain below — the same contract, a few lines).
func TestMain(m *testing.M) {
	if os.Getenv("KARTA_FAKE_DAEMON") == "1" {
		time.Sleep(300 * time.Millisecond)
		serveHealthz(os.Getenv("KARTA_FAKE_PORT"))
		return
	}
	os.Exit(m.Run())
}

func TestLaunchThenCloseStopsTheProduct(t *testing.T) {
	addr := freePort(t)
	var sh shell
	got, err := launchFake(t, &sh, addr)
	if err != nil {
		t.Fatal(err)
	}
	if got != addr {
		t.Fatalf("launch returned %q, want %q", got, addr)
	}
	sh.close()
	if !refused(addr) {
		t.Fatal("the product outlived close()")
	}
	sh.close() // idempotent
	if err := sh.stopError(); err != nil {
		t.Fatalf("close: %v", err)
	}
}

// The race that matters: the window closes WHILE the product is starting.
// launch must then stop the product as soon as it has started it, so
// nothing outlives the window.
func TestCloseDuringLaunchLeavesNoProductBehind(t *testing.T) {
	addr := freePort(t)
	var sh shell
	done := make(chan error, 1)
	go func() {
		_, err := launchFake(t, &sh, addr)
		done <- err
	}()
	time.Sleep(150 * time.Millisecond) // inside Start, before readiness
	sh.close()
	err := <-done
	if !errors.Is(err, errClosed) {
		t.Fatalf("launch after close: %v (want errClosed)", err)
	}
	if c, err := net.DialTimeout("tcp", addr, 3*time.Second); err == nil {
		c.Close()
		t.Fatal("a product started by the closed shell is still listening")
	}
}

func TestLaunchFailureIsReportedAndNothingIsHeld(t *testing.T) {
	var sh shell
	_, err := sh.launch(context.Background(), sidecar.Spec{Bin: "/nonexistent/agent-jk", Home: t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "task build:desktop") {
		t.Fatalf("launch: %v", err)
	}
	sh.close() // nothing to stop; must not panic
}

// launchFake runs the fake product through the shell; it answers /healthz
// on addr after ~300 ms.
func launchFake(t *testing.T, sh *shell, addr string) (string, error) {
	t.Helper()
	t.Setenv("KARTA_FAKE_DAEMON", "1")
	t.Setenv("KARTA_FAKE_PORT", strings.TrimPrefix(addr, "127.0.0.1:"))
	return sh.launch(context.Background(), sidecar.Spec{Bin: os.Args[0], Home: t.TempDir(), Address: addr, Timeout: 10 * time.Second})
}

func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

// refused reports that nothing accepts connections on addr (a product that
// was listening there is gone).
func refused(addr string) bool {
	c, err := net.DialTimeout("tcp", addr, 300*time.Millisecond)
	if err != nil {
		return true
	}
	c.Close()
	return false
}

func serveHealthz(port string) {
	l, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		os.Exit(1)
	}
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			buf := make([]byte, 4096)
			_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
			_, _ = c.Read(buf)
			_, _ = c.Write([]byte("HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nok"))
		}(c)
	}
}
