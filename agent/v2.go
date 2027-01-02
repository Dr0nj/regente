package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Dr0nj/regente-agent/journal"
	"github.com/Dr0nj/regente-agent/security"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type v2HTTP struct {
	Base, Token, ID, Caps, Env, Version string
	Slots, Pending                      int
	Client                              *http.Client
}

func (t *v2HTTP) Poll(ctx context.Context, available bool) (*journal.Envelope, error) {
	q := url.Values{"id": {t.ID}, "caps": {t.Caps}, "env": {t.Env}, "protocol": {"2"}, "ver": {t.Version}, "available": {"0"}}
	q.Set("journal", "1")
	q.Set("slots", strconv.Itoa(t.Slots))
	q.Set("pendingLimit", strconv.Itoa(t.Pending))
	q.Set("os", runtime.GOOS)
	q.Set("arch", runtime.GOARCH)
	host, _ := os.Hostname()
	q.Set("host", host)
	if available {
		q.Set("available", "1")
	}
	req, err := http.NewRequestWithContext(ctx, "GET", t.Base+"/api/agent/v2/poll?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+t.Token)
	res, err := t.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == 204 {
		return nil, nil
	}
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("protocol 2 poll: HTTP %d", res.StatusCode)
	}
	var msg journal.Envelope
	if err = json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&msg); err != nil {
		return nil, err
	}
	return &msg, nil
}
func (t *v2HTTP) Post(ctx context.Context, path string, body any) (journal.Receipt, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return journal.Receipt{}, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", t.Base+"/api/agent/v2/"+path, bytes.NewReader(raw))
	if err != nil {
		return journal.Receipt{}, err
	}
	req.Header.Set("Authorization", "Bearer "+t.Token)
	req.Header.Set("Content-Type", "application/json")
	res, err := t.Client.Do(req)
	if err != nil {
		return journal.Receipt{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		// 4xx sobre UMA execução (conflito, inexistente, inválida): o worker segue
		// com as outras. 401/403/429/5xx valem para o agente inteiro e abortam o tick.
		if res.StatusCode == 400 || res.StatusCode == 404 || res.StatusCode == 409 || res.StatusCode == 410 || res.StatusCode == 422 {
			return journal.Receipt{}, &journal.RejectedError{Path: path, Status: res.StatusCode}
		}
		return journal.Receipt{}, fmt.Errorf("protocol 2 %s: HTTP %d; journal retained", path, res.StatusCode)
	}
	var receipt journal.Receipt
	err = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&receipt)
	return receipt, err
}
func runAgentV2(base, token, id, caps, environment, path string, concurrency, pending int, stop <-chan os.Signal) error {
	j, err := journal.Open(path, id)
	if err != nil {
		return err
	}
	defer j.Close()
	j.MaxPending = pending
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-stop:
			cancel()
		case <-ctx.Done():
		}
	}()
	store, err := newKubeStore(j)
	if err != nil {
		return err
	}
	t := &v2HTTP{Base: base, Token: token, ID: id, Caps: caps, Env: environment, Version: agentVersion, Slots: concurrency, Pending: pending, Client: controlClient(10 * time.Second)}
	execute := func(ctx context.Context, e journal.Envelope, emit func(string), resume bool) (code int, out string) {
		var def struct {
			ID          string                 `json:"id"`
			Environment string                 `json:"environment"`
			DryRun      bool                   `json:"dryRun"`
			JobType     string                 `json:"jobType"`
			Params      map[string]interface{} `json:"actionConfig"`
			Timeout     int                    `json:"timeout"`
		}
		if json.Unmarshal(e.Definition, &def) != nil {
			return -1, "invalid frozen execution definition"
		}
		prepared, params, redact, err := security.Prepare(ctx, *executionPolicy, *jobSecrets, def.Environment, def.ID, strings.ToUpper(def.JobType), def.Params)
		if err != nil {
			if resume {
				return journal.RemoteUnknownExitCode, "Kubernetes policy unavailable during observation"
			}
			return -1, err.Error()
		}
		ctx = prepared
		def.Params = params
		defer func() { out = redact(out) }()
		originalEmit := emit
		emit = func(s string) { originalEmit(redact(s)) }
		if def.DryRun {
			return 0, "[dry run] no external effect executed"
		}
		if security.IsKubernetes(def.JobType) {
			return runDurableKube(ctx, store, e, def.Params, def.Timeout, resume, emit)
		}
		if resume {
			return journal.RemoteUnknownExitCode, "unsupported external observation"
		}
		if strings.EqualFold(def.JobType, "HTTP") || strings.EqualFold(def.JobType, "REST") {
			return runRESTContext(ctx, def.Params, def.Timeout, true)
		}
		if strings.EqualFold(def.JobType, "SSH_REMOTE") {
			return runRemoteSSH(ctx, def.Params, def.Timeout, emit)
		}
		code, out = executeJob(ctx, def.JobType, def.Params, def.Timeout, emit)
		switch strings.ToUpper(def.JobType) {
		case "FILE_TRANSFER", "DATABASE", "LAMBDA", "BATCH", "GLUE", "STEP_FUNCTION":
			if code != 0 {
				return journal.UnknownExitCode, "external adapter did not confirm completion; verify destination state before resolving"
			}
		}
		return code, out
	}
	w := journal.NewWorker(j, t, func(ctx context.Context, e journal.Envelope, emit func(string)) (int, string) {
		return execute(ctx, e, emit, false)
	}, concurrency)
	// Stop cancels polling immediately. Give in-flight work a short
	// chance to persist a definitive receipt before interrupting it.
	w.ShutdownGrace = 3 * time.Second
	w.Resumable = store.resumable
	w.Reconcile = func(ctx context.Context, e journal.Envelope, emit func(string)) (int, string) {
		return execute(ctx, e, emit, true)
	}
	defer w.Stop()
	nextCompact := time.Time{}
	var cutoff time.Time
	for {
		if time.Now().After(nextCompact) {
			if err = cleanupKube(ctx, store); err != nil {
				return err
			}
			cutoff = time.Now().Add(-7 * 24 * time.Hour)
			nextCompact = time.Now().Add(time.Hour)
		}
		if !cutoff.IsZero() {
			more, compactErr := j.CompactBatch(cutoff)
			if compactErr != nil {
				return fmt.Errorf("journal retention failed: %w", compactErr)
			}
			if !more {
				cutoff = time.Time{}
			}
		}
		if ctx.Err() != nil {
			return nil
		}
		if err = w.Tick(ctx); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			log.Printf("durable execution: %v", err)
			// Erros de storage não podem permitir novo efeito. Rede conserva o journal e reenvia.
			var network *journal.TransportError
			if !errors.As(err, &network) && !errors.Is(err, journal.ErrCapacity) {
				return fmt.Errorf("durable worker stopped; preserve journal: %w", err)
			}
		}
		// Keep the usual backoff on errors. Only a successful pass may
		// accelerate the next receipt flush. No concurrent Tick or new protocol.
		var done <-chan struct{}
		if err == nil {
			done = w.Completed()
		}
		waitForPoll(ctx, done)
	}
}

func waitForPoll(ctx context.Context, done <-chan struct{}) {
	// A burst of short jobs must not generate one poll per completion.
	const minimum = 200 * time.Millisecond
	started := time.Now()
	select {
	case <-ctx.Done():
		return
	case <-time.After(time.Second):
		return
	case <-done:
	}
	if left := minimum - time.Since(started); left > 0 {
		select {
		case <-ctx.Done():
		case <-time.After(left):
		}
	}
}
