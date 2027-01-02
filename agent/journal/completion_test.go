package journal

import (
	"context"
	"testing"
	"time"
)

func TestCompletionWakeCoalescesDurableResults(t *testing.T) {
	j, _ := openTest(t)
	f := &batchTransport{messages: []Envelope{message("a"), message("b")}}
	w := NewWorker(j, f, func(context.Context, Envelope, func(string)) (int, string) { return 0, "ok" }, 2)
	if err := w.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	w.Stop()
	select {
	case <-w.Completed():
	case <-time.After(time.Second):
		t.Fatal("no wake")
	}
	select {
	case <-w.Completed():
		t.Fatal("wake flood")
	default:
	}
	for _, id := range []string{"a", "b"} {
		e, err := j.Entry(id)
		if err != nil || e.State != "result_pending" {
			t.Fatal(id, e.State, err)
		}
	}
	if err := w.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a", "b"} {
		e, err := j.Entry(id)
		if err != nil || e.State != "acked" {
			t.Fatal(id, e.State, err)
		}
	}
}
