package main

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Limites por agente, sem compartilhar credenciais, caminhos ou parâmetros.
// Nenhuma resposta 429 é repetida pelo transporte.
const (
	httpParallel = 4
	httpOrigins  = 4096
	maxCooldown  = time.Hour
)

var restPressure = &originPool{entries: make(map[string]*originState)}

type originPool struct {
	mu      sync.Mutex
	entries map[string]*originState
}
type originState struct {
	slots chan struct{}
	users int
	until time.Time
}

func originKey(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}
	return u.Scheme + "://" + net.JoinHostPort(strings.TrimSuffix(strings.ToLower(u.Hostname()), "."), port)
}
func retryDelay(value string, now time.Time) time.Duration {
	value = strings.TrimSpace(value)
	if seconds, err := strconv.ParseUint(value, 10, 64); err == nil {
		return time.Duration(min(uint64(maxCooldown/time.Second), max(uint64(1), seconds))) * time.Second
	}
	if date, err := http.ParseTime(value); err == nil {
		return min(maxCooldown, max(time.Second, date.Sub(now)))
	}
	return time.Second
}
func (p *originPool) drop(key string, s *originState) {
	p.mu.Lock()
	defer p.mu.Unlock()
	s.users--
	if s.users == 0 && !s.until.After(time.Now()) {
		delete(p.entries, key)
	}
}
func (p *originPool) acquire(ctx context.Context, key string) (*originState, error) {
	p.mu.Lock()
	s := p.entries[key]
	if s == nil {
		if len(p.entries) >= httpOrigins {
			now := time.Now()
			for k, e := range p.entries {
				if e.users == 0 && !e.until.After(now) {
					delete(p.entries, k)
				}
			}
			if len(p.entries) >= httpOrigins {
				p.mu.Unlock()
				return nil, errors.New("HTTP origin capacity reached")
			}
		}
		s = &originState{slots: make(chan struct{}, httpParallel)}
		p.entries[key] = s
	}
	s.users++
	p.mu.Unlock()
	select {
	case s.slots <- struct{}{}:
	case <-ctx.Done():
		p.drop(key, s)
		return nil, ctx.Err()
	}
	for {
		p.mu.Lock()
		remaining := time.Until(s.until)
		p.mu.Unlock()
		if remaining <= 0 && ctx.Err() == nil {
			return s, nil
		}
		timer := time.NewTimer(max(0, remaining))
		select {
		case <-timer.C:
			if ctx.Err() == nil {
				continue
			}
		case <-ctx.Done():
			timer.Stop()
		}
		p.release(key, s)
		return nil, ctx.Err()
	}
}
func (p *originPool) release(key string, s *originState) {
	<-s.slots
	p.drop(key, s)
}

type limitedBody struct {
	io.ReadCloser
	release func()
}

func (b *limitedBody) Close() error { defer b.release(); return b.ReadCloser.Close() }

// Um transporte por execução. Se um redirect já foi enviado, um timeout
// subsequente continua inconclusivo, mesmo que ocorra aguardando outra origem.
type pressureTransport struct {
	pool *originPool
	base http.RoundTripper
	sent bool
}

func (t *pressureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	key := originKey(r.URL)
	s, err := t.pool.acquire(r.Context(), key)
	if err != nil {
		if r.Body != nil {
			_ = r.Body.Close()
		}
		return nil, err
	}
	release := sync.OnceFunc(func() { t.pool.release(key, s) })
	t.sent = true
	res, err := t.base.RoundTrip(r)
	if err != nil {
		release()
		return nil, err
	}
	if res.StatusCode == http.StatusTooManyRequests {
		now := time.Now()
		until := now.Add(retryDelay(res.Header.Get("Retry-After"), now))
		t.pool.mu.Lock()
		if until.After(s.until) {
			s.until = until
		}
		t.pool.mu.Unlock()
	}
	if res.Body == nil {
		release()
	} else {
		res.Body = &limitedBody{res.Body, release}
	}
	return res, nil
}
