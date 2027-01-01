package scheduler

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Dr0nj/regente-server/internal/db"
)

const eventBatchMax = 500
const eventFlushEvery = 250 * time.Millisecond
const eventHighWater = 100_000

type eventRequest struct {
	rows      []eventRec
	persisted chan struct{}
}

type eventRec struct {
	instanceID, kind, actor, message string
	at                               time.Time
}

// Um único escritor da timeline por arquivo. O canal é só um aviso;
// a fila em disco é a fonte de verdade, inclusive durante um SIGKILL.
type eventQueue struct {
	spool    *sql.DB
	stream   string
	requests chan eventRequest
	tail     atomic.Int64
	ack      atomic.Int64
	retries  atomic.Uint64
	wake     chan struct{}
	stop     chan struct{}
	done     chan struct{}
}

func (s *Scheduler) StartEventQueue() error {
	s.eventMu.Lock()
	defer s.eventMu.Unlock()
	if s.events != nil || s.db.Dialect() != db.SQLite {
		return nil
	}
	var path string
	if err := s.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path); err != nil {
		return err
	}
	if path == "" {
		return nil
	}
	q, err := openEventQueue(s.db, path+".events")
	if err != nil {
		return err
	}
	s.events = q
	go q.accept(s.quit)
	go q.run(s.db)
	return nil
}

func openEventQueue(main *db.DB, path string) (*eventQueue, error) {
	q := &eventQueue{requests: make(chan eventRequest, 64), wake: make(chan struct{}, 1), stop: make(chan struct{}), done: make(chan struct{})}
	var delivered int64
	if err := main.QueryRow("SELECT stream,delivered FROM instance_event_cursor WHERE id=1").Scan(&q.stream, &delivered); err != nil {
		return nil, err
	}
	// A fila contém mensagens privadas. Nunca adotar um link ou arquivo público.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err == nil {
		if err = file.Close(); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, os.ErrExist) {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
		return nil, errors.New("event queue requires a private regular file")
	}
	path = filepath.ToSlash(path)
	if runtime.GOOS == "windows" {
		path = "/" + path
	}
	uri := url.URL{Scheme: "file", Path: path}
	// EXCLUSIVE antes de WAL mantém o lock durante a vida do processo.
	q.spool, err = sql.Open("sqlite", uri.String()+"?_pragma=busy_timeout(1000)&_pragma=locking_mode(EXCLUSIVE)&_pragma=journal_mode(WAL)&_pragma=synchronous(FULL)")
	if err != nil {
		return nil, err
	}
	q.spool.SetMaxOpenConns(1)
	if err = q.initialize(delivered); err != nil {
		q.spool.Close()
		return nil, err
	}
	return q, nil
}

func (q *eventQueue) initialize(delivered int64) error {
	var integrity string
	if err := q.spool.QueryRow("PRAGMA quick_check").Scan(&integrity); err != nil {
		return err
	}
	if integrity != "ok" {
		return errors.New("invalid event queue integrity")
	}
	tx, err := q.spool.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var count int
	if err = tx.QueryRow("SELECT count(*) FROM sqlite_schema WHERE type='table' AND name NOT LIKE 'sqlite_%'").Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		if _, err = tx.Exec(`CREATE TABLE checkpoint(id INTEGER PRIMARY KEY CHECK(id=1),stream TEXT NOT NULL,ack INTEGER NOT NULL);
 CREATE TABLE pending(seq INTEGER PRIMARY KEY CHECK(seq>0),instance_id TEXT NOT NULL,kind TEXT NOT NULL,actor TEXT NOT NULL,message TEXT NOT NULL,ts DATETIME NOT NULL)`); err != nil {
			return err
		}
		if _, err = tx.Exec("INSERT INTO checkpoint VALUES(1,?,?)", q.stream, delivered); err != nil {
			return err
		}
	} else if count != 2 {
		return errors.New("unexpected event queue schema")
	}
	var stream string
	var ack, tail, n int64
	if err = tx.QueryRow("SELECT stream,ack FROM checkpoint WHERE id=1").Scan(&stream, &ack); err != nil {
		return err
	}
	if err = tx.QueryRow("SELECT coalesce(max(seq),?),count(*) FROM pending", ack).Scan(&tail, &n); err != nil {
		return err
	}
	if ack < 0 || stream != q.stream || delivered < ack || delivered > tail || tail-ack != n {
		return errors.New("event queue does not match database receipt; restore the matching pair")
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	q.tail.Store(tail)
	return q.confirm(delivered)
}

// Confirma produtores concorrentes no mesmo fsync, sem temporizador.
// O emissor aguarda o commit antes de reutilizar seu slice ou retornar.
// Durante indisponibilidade prolongada, limitar o crescimento da fila.
// No Stop persistir também o último grupo em vez de bloquear a drenagem.
func (q *eventQueue) accept(quit <-chan struct{}) {
	for first := range q.requests {
		group := []eventRequest{first}
		n := len(first.rows)
	gather:
		for n < eventBatchMax {
			select {
			case next, ok := <-q.requests:
				if !ok {
					break gather
				}
				group = append(group, next)
				n += len(next.rows)
			default:
				break gather
			}
		}
	pressure:
		for q.depth() >= eventHighWater {
			select {
			case <-quit:
				break pressure
			case <-time.After(100 * time.Millisecond):
			}
		}
		batch := first.rows
		if len(group) > 1 {
			batch = make([]eventRec, 0, n)
			for _, request := range group {
				batch = append(batch, request.rows...)
			}
		}
		for len(batch) > 0 {
			size := min(len(batch), eventBatchMax)
			q.append(batch[:size])
			batch = batch[size:]
		}
		for _, request := range group {
			close(request.persisted)
		}
	}
}

// A chave é estável numa repetição após resultado de commit desconhecido.
// Nenhuma sequência fica visível ao consumidor antes da confirmação local.
func (q *eventQueue) append(batch []eventRec) {
	base := q.tail.Load()
	args := make([]any, 0, 6*len(batch))
	for i, r := range batch {
		args = append(args, base+int64(i)+1, r.instanceID, r.kind, r.actor, r.message, r.at)
	}
	query := "INSERT INTO pending(seq,instance_id,kind,actor,message,ts) VALUES " + eventValues(len(batch), "(?,?,?,?,?,?)") + " ON CONFLICT(seq) DO NOTHING"
	for attempt := 0; ; attempt++ {
		if _, err := q.spool.Exec(query, args...); err == nil {
			break
		}
		// Sem espaço ou com falha de E/S, segurar o produtor. Não confirmar em RAM.
		q.retry("persist", attempt)
		time.Sleep(eventBackoff(attempt))
	}
	q.tail.Add(int64(len(batch)))
	if q.depth() >= eventBatchMax {
		select {
		case q.wake <- struct{}{}:
		default:
		}
	}
}

func eventValues(n int, row string) string { return strings.Repeat(row+",", n-1) + row }

func (q *eventQueue) depth() int { ack := q.ack.Load(); return int(q.tail.Load() - ack) }
func (q *eventQueue) retry(stage string, attempt int) {
	q.retries.Add(1)
	if attempt == 0 || attempt%12 == 0 {
		log.Printf("[scheduler] instance event queue %s failed; retrying (pending=%d)", stage, q.depth())
	}
}
func eventBackoff(n int) time.Duration { return 25 * time.Millisecond << min(n, 7) }

func (q *eventQueue) confirm(through int64) error {
	tx, err := q.spool.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("DELETE FROM pending WHERE seq<=?", through); err != nil {
		return err
	}
	if _, err = tx.Exec("UPDATE checkpoint SET ack=? WHERE id=1", through); err != nil {
		return err
	}
	if err = tx.Commit(); err == nil {
		q.ack.Store(through)
	}
	return err
}

func (q *eventQueue) readBatch(after int64) ([]eventRec, error) {
	rows, err := q.spool.Query("SELECT seq,instance_id,kind,actor,message,ts FROM pending WHERE seq>? AND seq<=? ORDER BY seq LIMIT ?", after, q.tail.Load(), eventBatchMax)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var batch []eventRec
	for rows.Next() {
		var seq int64
		var rec eventRec
		if err = rows.Scan(&seq, &rec.instanceID, &rec.kind, &rec.actor, &rec.message, &rec.at); err != nil {
			return nil, err
		}
		if seq != after+int64(len(batch))+1 {
			return nil, errors.New("noncontiguous event queue")
		}
		batch = append(batch, rec)
	}
	return batch, rows.Err()
}

func insertEvents(ctx context.Context, dst interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, batch []eventRec) error {
	args := make([]any, 0, len(batch)*5)
	for _, r := range batch {
		args = append(args, r.instanceID, r.kind, r.actor, r.message, r.at)
	}
	_, err := dst.ExecContext(ctx, "INSERT INTO instance_events(instance_id,kind,actor,message,ts) VALUES "+eventValues(len(batch), "(?,?,?,?,?)"), args...)
	return err
}

// Recibo e eventos na MESMA transação. Se o commit chegou ao disco,
// mas faltou limpar a fila, avançar somente o checkpoint local.
func (q *eventQueue) deliver(ctx context.Context, main *db.DB) error {
	var delivered int64
	if err := main.QueryRowContext(ctx, "SELECT delivered FROM instance_event_cursor WHERE id=1 AND stream=?", q.stream).Scan(&delivered); err != nil {
		return err
	}
	if delivered < q.ack.Load() || delivered > q.tail.Load() {
		return errors.New("invalid event receipt")
	}
	if delivered > q.ack.Load() {
		return q.confirm(delivered)
	}
	batch, err := q.readBatch(delivered)
	if err != nil {
		return err
	}
	if len(batch) == 0 {
		return errors.New("missing pending event")
	}
	end := delivered + int64(len(batch))
	tx, err := main.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, "UPDATE instance_event_cursor SET delivered=? WHERE id=1 AND stream=? AND delivered=?", end, q.stream, delivered)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return errors.New("event cursor changed")
	}
	if err = insertEvents(ctx, tx, batch); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return q.confirm(end)
}

func (q *eventQueue) run(main *db.DB) {
	defer close(q.done)
	tick := time.NewTicker(eventFlushEvery)
	defer tick.Stop()
	for {
		select {
		case <-q.stop:
			return
		case <-tick.C:
		case <-q.wake:
		}
		attempt := 0
		for q.depth() > 0 {
			select {
			case <-q.stop:
				return
			default:
			}
			if err := q.deliver(context.Background(), main); err == nil {
				attempt = 0
				continue
			}
			q.retry("delivery", attempt)
			select {
			case <-q.stop:
				return
			case <-time.After(eventBackoff(attempt)):
			}
			attempt++
		}
	}
}

func (s *Scheduler) stopEvents() {
	s.eventMu.Lock()
	defer s.eventMu.Unlock()
	q := s.events
	if q == nil {
		return
	}
	// Sob eventMu exclusivo não há requisição em voo, nem novo remetente.
	close(q.requests)
	close(q.stop)
	<-q.done
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for q.depth() > 0 {
		if err := q.deliver(ctx, s.db); err != nil {
			log.Printf("[scheduler] deferred %d persisted events until restart", q.depth())
			break
		}
	}
	if err := q.spool.Close(); err != nil {
		log.Print("[scheduler] event queue close failed")
	}
	s.events = nil
}

func (s *Scheduler) EventQueueDepth() (int, bool) {
	s.eventMu.RLock()
	defer s.eventMu.RUnlock()
	if s.events == nil {
		return 0, false
	}
	return s.events.depth(), true
}

func (s *Scheduler) EventQueueRetries() uint64 {
	s.eventMu.RLock()
	defer s.eventMu.RUnlock()
	if s.events == nil {
		return 0
	}
	return s.events.retries.Load()
}

func (s *Scheduler) storeEvents(batch []eventRec) {
	if len(batch) == 0 {
		return
	}
	s.eventMu.RLock()
	defer s.eventMu.RUnlock()
	if s.events != nil {
		r := eventRequest{rows: batch, persisted: make(chan struct{})}
		s.events.requests <- r
		<-r.persisted
		return
	}
	// PostgreSQL, SQLite em memória e modo externo: confirmação síncrona.
	// Repetir somente rejeições conhecidas, nunca um commit ambíguo.
	for attempt := 0; ; attempt++ {
		err := insertEvents(context.Background(), s.db, batch)
		if err == nil {
			return
		}
		var sqlite interface{ Code() int }
		var pg interface{ SQLState() string }
		if !(errors.As(err, &sqlite) && (sqlite.Code()&255 == 5 || sqlite.Code()&255 == 6)) && !(errors.As(err, &pg) && (pg.SQLState() == "40001" || pg.SQLState() == "40P01" || pg.SQLState() == "55P03")) {
			log.Printf("[scheduler] synchronous instance event insert failed (%T, count=%d)", err, len(batch))
			return
		}
		time.Sleep(eventBackoff(attempt))
	}
}
