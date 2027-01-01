package journal

import (
	"context"
	"testing"
	"time"
)

func TestDrainSeparatesAdmissionAndReceipts(t *testing.T) {
	for _, tc := range []struct {
		name                string
		grace               time.Duration
		interrupt, operator bool
		code                int
		want                string
	}{
		{"success", time.Second, false, false, 0, "result_pending"},
		{"definitive_failure", time.Second, false, false, 17, "result_pending"},
		{"shutdown", 10 * time.Millisecond, true, false, -1, "uncertain"},
		{"immediate_stop", 0, true, false, -1, "uncertain"},
		{"operator_cancel", time.Second, true, true, -1, "cancel_pending"},
		{"unobserved_remote_cancel", time.Second, true, true, RemoteUnknownExitCode, "uncertain"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			j, path := openTest(t)
			started(t, j, "one")
			e, err := j.Entry("one")
			if err != nil {
				t.Fatal(err)
			}
			began, release := make(chan struct{}), make(chan struct{})
			tr := &batchTransport{}
			w := NewWorker(j, tr, func(ctx context.Context, _ Envelope, emit func(string)) (int, string) {
				emit("before stop")
				close(began)
				if tc.interrupt {
					<-ctx.Done()
				} else {
					<-release
					if ctx.Err() != nil {
						t.Error("poll cancellation interrupted drain")
					}
				}
				return tc.code, "receipt"
			}, 1)
			w.ShutdownGrace = tc.grace
			poll, cancel := context.WithCancel(context.Background())
			defer cancel()
			w.launch(poll, e)
			<-began
			if tc.operator {
				m := message("one")
				m.Kind = "cancel"
				m.MessageID = "one-cancel"
				tr.messages = []Envelope{m}
				if err = w.Tick(poll); err != nil {
					t.Fatal(err)
				}
			}
			cancel()
			close(release)
			w.Stop()
			j.Close()
			reopened, err := Open(path, "worker")
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			got, err := reopened.Entry("one")
			if err != nil || got.State != tc.want || got.CancelRequested != tc.operator {
				t.Fatalf("receipt %+v %v", got, err)
			}
			if tc.want == "result_pending" && got.ExitCode != tc.code {
				t.Fatal(got.ExitCode)
			}
			if tc.want == "uncertain" && got.Reason == "" {
				t.Fatal("missing reason")
			}
			if !tc.operator {
				chunks, err := reopened.Chunks("one")
				if err != nil || len(chunks) != 1 || chunks[0].Text != "before stop" {
					t.Fatal(chunks, err)
				}
			}
		})
	}
}
