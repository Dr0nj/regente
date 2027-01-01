package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Dr0nj/regente-agent/journal"
)

func TestDurableHTTPInterruptedAfterEffect(t *testing.T) {
	for _, phase := range []string{"before_headers", "during_body"} {
		t.Run(phase, func(t *testing.T) {
			var calls atomic.Int32
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if phase == "during_body" {
					w.Header().Set("Content-Length", "100")
					_, _ = w.Write([]byte("part"))
					w.(http.Flusher).Flush()
				}
				cancel()
				<-r.Context().Done()
			}))
			defer srv.Close()
			code, _ := runRESTContext(ctx, map[string]any{"method": "POST", "url": srv.URL}, 3, true)
			if code != journal.UnknownExitCode || calls.Load() != 1 {
				t.Fatalf("code=%d effects=%d", code, calls.Load())
			}
		})
	}
}

func TestDurableCommandInterruptionIsNotAnExitReceipt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell")
	}
	for _, tc := range []struct {
		name, cmd string
		interrupt bool
		want      int
	}{
		{"known exit", "exit 17", false, 17},
		{"signal", "kill -TERM $$", false, journal.UnknownExitCode},
		{"shutdown", "echo effect; sleep 30", true, journal.UnknownExitCode},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			var pid int
			ctx = journal.WithProcessRecorder(ctx, func(p int) error { pid = p; return nil })
			code, _ := runCommand(ctx, map[string]any{"command": tc.cmd}, 10, func(string) {
				if tc.interrupt {
					cancel()
				}
			})
			if pid <= 0 || code != tc.want {
				t.Fatalf("pid=%d code=%d want=%d", pid, code, tc.want)
			}
		})
	}
}
