package journal

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type TransportError struct{ Err error }

func (e *TransportError) Error() string { return e.Err.Error() }
func (e *TransportError) Unwrap() error { return e.Err }

// RejectedError: o server RESPONDEU e recusou este pedido (4xx que diz respeito
// a UMA execução). É diferente de rede caída: o resto do journal continua
// entregável e não pode ficar refém desta entrada.
type RejectedError struct {
	Path   string
	Status int
}

func (e *RejectedError) Error() string {
	return fmt.Sprintf("protocol 2 %s: HTTP %d; journal retained", e.Path, e.Status)
}

func transportError(err error) error {
	if err == nil {
		return nil
	}
	return &TransportError{err}
}

type Receipt struct {
	Reconciled      bool   `json:"reconciled"`
	Accepted        bool   `json:"accepted"`
	Duplicate       bool   `json:"duplicate"`
	ExecutionID     string `json:"executionId"`
	State           string `json:"state"`
	Current         bool   `json:"current"`
	StartAuthorized bool   `json:"startAuthorized"`
}
type Identity struct {
	Protocol    int    `json:"protocol"`
	ExecutionID string `json:"executionId"`
	Fence       int64  `json:"fence"`
}
type Transport interface {
	Poll(context.Context, bool) (*Envelope, error)
	Post(context.Context, string, any) (Receipt, error)
}
type Executor func(context.Context, Envelope, func(string)) (int, string)
type Worker struct {
	Journal   *Journal
	Transport Transport
	Execute   Executor
	// Reconcile must only observe an already submitted effect, never submit anew.
	Reconcile  Executor
	Resumable  func(Entry) bool
	Concurrent int
	// ShutdownGrace separates admission from active effects. The owner must
	// stop polling before Stop, which waits for all durable journal writes.
	ShutdownGrace time.Duration
	mu            sync.Mutex
	active        map[string]context.CancelFunc
	heartbeat     map[string]time.Time
	wg            sync.WaitGroup
	fatalErr      error
	completed     chan struct{}
}

func NewWorker(j *Journal, t Transport, exec Executor, n int) *Worker {
	return &Worker{completed: make(chan struct{}, 1), Journal: j, Transport: t, Execute: exec, Concurrent: n, active: map[string]context.CancelFunc{}, heartbeat: map[string]time.Time{}}
}
func (w *Worker) identity(e Entry) Identity {
	return Identity{2, e.Envelope.ExecutionID, e.Envelope.Fence}
}
func (w *Worker) phase(ctx context.Context, e Entry, kind string) (Receipt, error) {
	id := w.identity(e)
	r, err := w.Transport.Post(ctx, "ack", struct {
		Identity
		Kind   string `json:"kind"`
		Reason string `json:"reason,omitempty"`
	}{id, kind, func() string {
		if kind == "uncertain" {
			return e.Reason
		}
		return ""
	}()})
	return r, transportError(err)
}
func terminal(s string) bool           { return s == "succeeded" || s == "failed" || s == "cancelled" }
func received(r Receipt, e Entry) bool { return r.Accepted && r.ExecutionID == e.Envelope.ExecutionID }
func (w *Worker) Sync(ctx context.Context, e Entry) error {
	j := w.Journal
	switch e.State {
	case "uncertain":
		if e.Reason == "worker restarted with an unresolved effect" && e.StartedAck && w.Reconcile != nil && w.Resumable != nil && w.Resumable(e) {
			w.mu.Lock()
			available := len(w.active) < w.Concurrent
			w.mu.Unlock()
			if !available {
				return nil
			}
			r, err := w.phase(ctx, e, "status")
			if err != nil {
				return err
			}
			if !received(r, e) {
				return errors.New("invalid reconciliation receipt")
			}
			if terminal(r.State) {
				return j.Ack(e.Envelope.ExecutionID)
			}
			if r.Current && (r.State == "running" || r.State == "cancel_requested") {
				if err := j.ResumeObservation(e.Envelope.ExecutionID, r.State == "cancel_requested"); err != nil {
					return err
				}
				w.launchWith(ctx, e, w.Reconcile)
				return nil
			}
		}
		r, err := w.phase(ctx, e, "uncertain")
		if err != nil {
			return err
		}
		if !received(r, e) {
			return errors.New("invalid durable receipt")
		}
		if terminal(r.State) {
			return j.Ack(e.Envelope.ExecutionID)
		}
		// Sysout persistido permanece legível mesmo quando o resultado é incerto.
	case "accepted", "starting":
		w.mu.Lock()
		available := len(w.active) < w.Concurrent
		w.mu.Unlock()
		if !available {
			return nil
		}
		if !e.AcceptedAck {
			r, err := w.phase(ctx, e, "accepted")
			if err != nil {
				return err
			}
			if !received(r, e) {
				return errors.New("invalid acceptance receipt")
			}
			if r.State == "cancel_requested" {
				return j.CancelBeforeEffect(e.Envelope.ExecutionID)
			}
			if terminal(r.State) || !r.Current || r.State == "uncertain" {
				return j.Uncertain(e.Envelope.ExecutionID, "server no longer authorizes this execution")
			}
			if err = j.AckPhase(e.Envelope.ExecutionID, "accepted"); err != nil {
				return err
			}
		}
		if e.State == "accepted" {
			ok, err := j.BeginEffect(e.Envelope.ExecutionID)
			if err != nil {
				return err
			}
			if !ok {
				return nil
			}
		}
		// Marcador starting já durável: perda de processo aqui não autoriza reexecutar no restart.
		r, err := w.phase(ctx, e, "started")
		if err != nil {
			return err
		}
		if r.State == "cancel_requested" {
			return j.CancelBeforeEffect(e.Envelope.ExecutionID)
		}
		if !received(r, e) || !r.StartAuthorized {
			return j.Uncertain(e.Envelope.ExecutionID, "server refused start authorization")
		}
		if err = j.AckPhase(e.Envelope.ExecutionID, "started"); err != nil {
			return err
		}
		if err = j.Running(e.Envelope.ExecutionID); err != nil {
			return err
		}
		w.launch(ctx, e)
		return nil
	case "running":
		w.mu.Lock()
		last := w.heartbeat[e.Envelope.ExecutionID]
		w.mu.Unlock()
		if time.Since(last) > 30*time.Second {
			r, err := w.phase(ctx, e, "heartbeat")
			if err != nil {
				return err
			}
			if !received(r, e) {
				return errors.New("invalid heartbeat receipt")
			}
			w.mu.Lock()
			w.heartbeat[e.Envelope.ExecutionID] = time.Now()
			w.mu.Unlock()
		}
	case "result_pending", "cancel_pending":
		r, err := w.phase(ctx, e, "status")
		if err != nil {
			return err
		}
		if !received(r, e) {
			return errors.New("invalid reconciliation receipt")
		}
		if r.Reconciled && terminal(r.State) {
			return j.Ack(e.Envelope.ExecutionID)
		}
	default:
		return fmt.Errorf("unsupported journal state %q", e.State)
	}
	// Chunks são enviados em sequência e só apagados após receipt do mesmo executionId.
	if e.StartedAck {
		chunks, err := j.Chunks(e.Envelope.ExecutionID)
		if err != nil {
			return err
		}
		for _, c := range chunks {
			r, err := w.Transport.Post(ctx, "output", struct {
				Identity
				Seq   int64  `json:"seq"`
				Chunk string `json:"chunk"`
			}{w.identity(e), c.Seq, c.Text})
			if err != nil {
				return transportError(err)
			}
			if !received(r, e) {
				return errors.New("invalid output receipt")
			}
			if err = j.AckChunk(e.Envelope.ExecutionID, c.Seq); err != nil {
				return err
			}
		}
		remaining, err := j.Chunks(e.Envelope.ExecutionID)
		if err != nil {
			return err
		}
		if len(remaining) > 0 {
			return nil
		}
	}
	if e.State == "result_pending" {
		r, err := w.Transport.Post(ctx, "result", struct {
			Identity
			ExitCode int    `json:"exitCode"`
			Output   string `json:"output"`
		}{w.identity(e), e.ExitCode, e.Output})
		if err != nil {
			return transportError(err)
		}
		if !received(r, e) {
			return errors.New("invalid result receipt")
		}
		return j.Ack(e.Envelope.ExecutionID)
	}
	if e.State == "cancel_pending" {
		r, err := w.phase(ctx, e, "cancelled")
		if err != nil {
			return err
		}
		if !received(r, e) {
			return errors.New("invalid cancellation receipt")
		}
		return j.Ack(e.Envelope.ExecutionID)
	}
	return nil
}
func (w *Worker) launch(parent context.Context, e Entry) {
	w.launchWith(parent, e, w.Execute)
}
func (w *Worker) launchWith(parent context.Context, e Entry, execute Executor) {
	w.mu.Lock()
	if _, ok := w.active[e.Envelope.ExecutionID]; ok {
		w.mu.Unlock()
		return
	}
	if w.ShutdownGrace > 0 {
		parent = context.WithoutCancel(parent)
	}
	ctx, cancel := context.WithCancel(parent)
	w.active[e.Envelope.ExecutionID] = cancel
	w.heartbeat[e.Envelope.ExecutionID] = time.Now()
	w.mu.Unlock()
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		defer cancel()
		defer func() {
			w.mu.Lock()
			delete(w.active, e.Envelope.ExecutionID)
			w.mu.Unlock()
			select {
			case w.completed <- struct{}{}:
			default:
			}
		}()
		defer func() {
			if r := recover(); r != nil {
				if err := w.Journal.Uncertain(e.Envelope.ExecutionID, "executor panicked; effect outcome unknown"); err != nil {
					w.fail(err)
				}
			}
		}()
		fresh, err := w.Journal.Entry(e.Envelope.ExecutionID)
		if err != nil {
			w.fail(err)
			return
		}
		if fresh.CancelRequested {
			cancel()
		}
		var writeErr error
		var emitMu sync.Mutex
		emit := func(text string) {
			emitMu.Lock()
			defer emitMu.Unlock()
			if writeErr != nil {
				return
			}
			err := w.Journal.Append(e.Envelope.ExecutionID, text)
			if errors.Is(err, ErrOutputLimit) {
				return
			} // cap persistido; resultado final também é limitado.
			if err != nil {
				writeErr = err
				cancel()
				w.fail(err)
			}
		}
		ctx = WithProcessRecorder(ctx, func(pid int) error {
			err := w.Journal.Process(e.Envelope.ExecutionID, pid)
			if err != nil {
				emitMu.Lock()
				writeErr = err
				emitMu.Unlock()
				cancel()
				w.fail(err)
			}
			return err
		})
		code, out := execute(ctx, e.Envelope, emit)
		if code == DeferredObservationExitCode && ctx.Err() != nil {
			// Preserve running for an explicitly supported observer on restart.
			return
		}
		// A local shutdown is not a negative receipt. An adapter may
		// report -1 when its context is cancelled after starting work.
		if code == -1 && ctx.Err() != nil {
			code, out = UnknownExitCode, "executor interrupted without a receipt; effect outcome unknown"
		}
		if code == UnknownExitCode || code == RemoteUnknownExitCode {
			latest, readErr := w.Journal.Entry(e.Envelope.ExecutionID)
			if readErr != nil {
				w.fail(readErr)
				return
			}
			if code == RemoteUnknownExitCode || !latest.CancelRequested {
				if err := w.Journal.Uncertain(e.Envelope.ExecutionID, out); err != nil {
					w.fail(err)
				}
				return
			}
			code = -1
		}
		emitMu.Lock()
		err = writeErr
		emitMu.Unlock()
		if err != nil {
			return
		}
		if err = w.Journal.Result(e.Envelope.ExecutionID, code, out); err != nil {
			w.fail(err)
		}
	}()
}
func (w *Worker) fail(err error) {
	w.mu.Lock()
	if w.fatalErr == nil {
		w.fatalErr = err
	}
	w.mu.Unlock()
}
func (w *Worker) Tick(ctx context.Context) error {
	w.mu.Lock()
	fatal := w.fatalErr
	w.mu.Unlock()
	if fatal != nil {
		return fmt.Errorf("journal persistence failed; new effects stopped: %w", fatal)
	}
	entries, err := w.Journal.Pending()
	if err != nil {
		return err
	}
	// Uma entrada recusada pelo server NÃO interrompe a passagem. Na VPS
	// (14/11/2026) um ack "uncertain" passou a receber 409 e o tick abortava
	// nela a cada segundo: as entradas seguintes ficaram 1 h sem heartbeat nem
	// reconciliação, o lease delas venceu e 9 execuções viraram UNCERTAIN. A
	// recusa é guardada e devolvida no fim, para continuar aparecendo no log.
	var rejected error
	skip := func(id string, err error) bool {
		var r *RejectedError
		if !errors.As(err, &r) {
			return false
		}
		if rejected == nil {
			rejected = &TransportError{fmt.Errorf("execution %s: %w", id, err)}
		}
		return true
	}
	// Alterna entregas novas com a fila existente. Resultados/sysout não podem
	// bloquear todos os ACKs até o fim de uma passagem inteira pelo journal.
	// A fila antiga ainda é visitada inteira e novas entregas têm teto por tick.
	polling := true
	for i := 0; i < max(len(entries), 32); i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		w.mu.Lock()
		fatal = w.fatalErr
		w.mu.Unlock()
		if fatal != nil {
			return fmt.Errorf("journal persistence failed; new effects stopped: %w", fatal)
		}
		if i < len(entries) {
			// Um cancel/redelivery intercalado pode ter alterado esta entrada.
			e, err := w.Journal.Entry(entries[i].Envelope.ExecutionID)
			if err != nil {
				return err
			}
			if e.State != "acked" {
				if err = w.Sync(ctx, e); err != nil && !skip(e.Envelope.ExecutionID, err) {
					return err
				}
			}
		}
		if !polling || i >= 32 {
			continue
		}
		pending, err := w.Journal.PendingCount()
		if err != nil {
			return err
		}
		message, err := w.Transport.Poll(ctx, pending < w.Journal.MaxPending)
		if err != nil {
			return transportError(err)
		}
		if message == nil {
			polling = false
			continue
		}
		e, err := w.Journal.Accept(*message)
		if err != nil {
			return err
		}
		if message.Kind == "cancel" {
			w.mu.Lock()
			c := w.active[e.Envelope.ExecutionID]
			w.mu.Unlock()
			if c != nil {
				c()
			}
		}
		// Tombstone confirmado continua aceitando redelivery sem novo efeito.
		if e.State != "acked" {
			if err = w.Sync(ctx, e); err != nil && !skip(e.Envelope.ExecutionID, err) {
				return err
			}
		}
	}

	return rejected
}

// Completed coalesces executor exits. Only a hint to run the regular
// journal loop sooner. Lost or redundant notifications never lose results.
func (w *Worker) Completed() <-chan struct{} { return w.completed }

func (w *Worker) Stop() {
	if w.ShutdownGrace > 0 {
		timer := time.AfterFunc(w.ShutdownGrace, w.cancelActive)
		defer timer.Stop()
	} else {
		w.cancelActive()
	}
	w.wg.Wait()
}

func (w *Worker) cancelActive() {
	w.mu.Lock()
	for _, c := range w.active {
		c()
	}
	w.mu.Unlock()
}
