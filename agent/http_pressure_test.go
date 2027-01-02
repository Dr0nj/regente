package main

import (
	"context"
	"github.com/Dr0nj/regente-agent/journal"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"
)

func TestPressureSinglePOSTAndIsolation(t *testing.T) {
	var calls atomic.Int32
	busy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "10")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer busy.Close()
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer other.Close()
	send := func(ctx context.Context, u string) int {
		c, _ := runRESTContext(ctx, map[string]any{"url": u, "method": "POST", "body": "data"}, 2, true)
		return c
	}
	if c := send(t.Context(), busy.URL+"/one"); c != http.StatusTooManyRequests {
		t.Fatal(c)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 80*time.Millisecond)
	defer cancel()
	if c := send(ctx, busy.URL+"/two?key=example"); c != -2 || calls.Load() != 1 {
		t.Fatal(c, calls.Load())
	}
	if c := send(t.Context(), other.URL); c != 0 {
		t.Fatal(c)
	}
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, busy.URL, http.StatusTemporaryRedirect)
	}))
	defer redirect.Close()
	ctx2, cancel2 := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel2()
	if c := send(ctx2, redirect.URL); c != journal.UnknownExitCode || calls.Load() != 1 {
		t.Fatal(c, calls.Load())
	}
}
func TestPressureRetryAfterAndCapacity(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	for h, want := range map[string]time.Duration{"": time.Second, "0": time.Second, "bad": time.Second, "7": 7 * time.Second, "18446744073709551615": time.Hour, now.Add(10 * time.Second).Format(http.TimeFormat): 10 * time.Second} {
		if retryDelay(h, now) != want {
			t.Fatal(h)
		}
	}
	u, _ := url.Parse("https://a:b@EXAMPLE.org.:443/a?q=1")
	if originKey(u) != "https://example.org:443" {
		t.Fatal("origin")
	}
	p := &originPool{entries: make(map[string]*originState)}
	for range httpParallel {
		if _, err := p.acquire(t.Context(), "a"); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if _, err := p.acquire(ctx, "a"); err == nil {
		t.Fatal("unbounded")
	}
	for range httpParallel {
		p.release("a", p.entries["a"])
	}
	if len(p.entries) != 0 {
		t.Fatal("active origin leaked")
	}
}
