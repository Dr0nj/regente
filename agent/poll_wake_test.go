package main

import (
	"context"
	"testing"
	"time"
)

func TestCompletionPollPacing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{}, 1)
	done <- struct{}{}
	start := time.Now()
	waitForPoll(ctx, done)
	if time.Since(start) < 200*time.Millisecond || len(done) != 0 {
		t.Fatal("completion not coalesced")
	}
	// Errors disable expedited polling. Cancellation must still exit promptly.
	done <- struct{}{}
	cancel()
	exited := make(chan struct{})
	go func() { waitForPoll(ctx, nil); close(exited) }()
	select {
	case <-exited:
	case <-time.After(time.Second):
		t.Fatal("shutdown blocked")
	}
	if len(done) != 1 {
		t.Fatal("unexpected notification consumption")
	}
}
