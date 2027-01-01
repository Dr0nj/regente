package scheduler

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/Dr0nj/regente-server/internal/db"
)

func eventPath(t *testing.T, s *Scheduler) string {
	t.Helper()
	var path string
	if err := s.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path); err != nil {
		t.Fatal(err)
	}
	return path + ".events"
}

func syntheticEvents(base, n int) []eventRec {
	rows := make([]eventRec, n)
	for i := range rows {
		rows[i] = eventRec{fmt.Sprintf("order-%d", base+i), "wait", "scheduler", fmt.Sprint(base + i), time.Unix(1790000000, int64(base+i)).UTC()}
	}
	return rows
}

func checkTimeline(t *testing.T, d *db.DB, n int) {
	t.Helper()
	var total, wrong int
	if err := d.QueryRow(`SELECT COUNT(*),coalesce(sum(CASE WHEN instance_id <> 'order-' || CAST((id-1) AS TEXT) OR message<>CAST((id-1) AS TEXT) OR kind<>'wait' THEN 1 ELSE 0 END),0) FROM instance_events`).Scan(&total, &wrong); err != nil {
		t.Fatal(err)
	}
	if total != n || wrong != 0 {
		t.Fatalf("esperados %d eventos em ordem sem duplicações, total=%d divergentes=%d", n, total, wrong)
	}
}

func TestEventQueueBusyBeyondTimeout(t *testing.T) {
	s := newTestScheduler(t)
	if err := s.StartEventQueue(); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err = tx.Exec("UPDATE instance_event_cursor SET delivered=delivered WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	// Dois lotes que falharam na produção, mais uma rajada além do canal antigo.
	s.storeEvents(syntheticEvents(0, 255))
	s.storeEvents(syntheticEvents(255, 1))
	const n = 10256
	for i := 256; i < n; i += 500 {
		s.storeEvents(syntheticEvents(i, 500))
	}
	deadline := time.Now().Add(15 * time.Second)
	for s.EventQueueRetries() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	depth, active := s.EventQueueDepth()
	if !active || depth != n || s.EventQueueRetries() == 0 {
		t.Fatalf("fila sob lock: active=%t depth=%d retries=%d", active, depth, s.EventQueueRetries())
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	s.Stop()
	checkTimeline(t, s.db, n)
}

func TestEventQueueCrashRecovery(t *testing.T) {
	if child := os.Getenv("REGENTE_EVENT_TEST_CHILD"); child != "" {
		d, err := db.Open(db.SQLite, child)
		if err != nil {
			t.Fatal(err)
		}
		q, err := openEventQueue(d, child+".events")
		if err != nil {
			t.Fatal(err)
		}
		q.append(syntheticEvents(0, 255))
		q.append(syntheticEvents(255, 1))
		// Simular queda exatamente entre o COMMIT do destino e a limpeza da fila.
		if _, err = q.spool.Exec("CREATE TRIGGER fail_ack BEFORE DELETE ON pending BEGIN SELECT RAISE(ABORT,'test'); END"); err != nil {
			t.Fatal(err)
		}
		if err = q.deliver(context.Background(), d); err == nil {
			t.Fatal("limpeza deveria falhar")
		}
		checkTimeline(t, d, 256)
		if _, err = q.spool.Exec("DROP TRIGGER fail_ack"); err != nil {
			t.Fatal(err)
		}
		q.append(syntheticEvents(256, 244))
		os.Exit(17)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "timeline #1.db")
	d, err := db.Open(db.SQLite, path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err = db.Migrate(d); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestEventQueueCrashRecovery$")
	cmd.Env = append(os.Environ(), "REGENTE_EVENT_TEST_CHILD="+path)
	output, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 17 {
		t.Fatalf("subprocesso: %v %s", err, output)
	}
	q, err := openEventQueue(d, path+".events")
	if err != nil {
		t.Fatal(err)
	}
	defer q.spool.Close()
	if q.depth() != 244 {
		t.Fatalf("pendentes=%d", q.depth())
	}
	if err = q.deliver(context.Background(), d); err != nil {
		t.Fatal(err)
	}
	checkTimeline(t, d, 500)
	var ts time.Time
	if err = d.QueryRow("SELECT ts FROM instance_events WHERE id=300").Scan(&ts); err != nil || !ts.Equal(syntheticEvents(299, 1)[0].at) {
		t.Fatalf("timestamp %v %v", ts, err)
	}
}

func TestEventQueueRollbackAndMismatch(t *testing.T) {
	s := newTestScheduler(t)
	path := eventPath(t, s)
	q, err := openEventQueue(s.db, path)
	if err != nil {
		t.Fatal(err)
	}
	defer q.spool.Close()
	q.append(syntheticEvents(0, 255))
	if _, err = s.db.Exec("CREATE TRIGGER fail_insert BEFORE INSERT ON instance_events BEGIN SELECT RAISE(ABORT,'test'); END"); err != nil {
		t.Fatal(err)
	}
	if err = q.deliver(context.Background(), s.db); err == nil {
		t.Fatal("insert deveria falhar")
	}
	if _, err = s.db.Exec("DROP TRIGGER fail_insert"); err != nil {
		t.Fatal(err)
	}
	checkTimeline(t, s.db, 0)
	if q.depth() != 255 {
		t.Fatal("perdeu pendências")
	}
	if err = q.spool.Close(); err != nil {
		t.Fatal(err)
	}
	other := newTestScheduler(t)
	if wrong, err := openEventQueue(other.db, path); err == nil {
		wrong.spool.Close()
		t.Fatal("adotou fila de outro banco")
	}
	if err = s.StartEventQueue(); err != nil {
		t.Fatal(err)
	}
	s.Stop()
	checkTimeline(t, s.db, 255)
}

func TestEventQueueMillion(t *testing.T) {
	if os.Getenv("REGENTE_EVENT_MILLION") != "1" {
		t.Skip("ensaio de volume explícito")
	}
	s := newTestScheduler(t)
	if err := s.StartEventQueue(); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	const n = 1_000_000
	for i := 0; i < n; i += 256 {
		s.storeEvents(syntheticEvents(i, min(256, n-i)))
	}
	for deadline := time.Now().Add(10 * time.Minute); time.Now().Before(deadline); {
		if depth, _ := s.EventQueueDepth(); depth == 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	s.Stop()
	t.Logf("1 milhão de eventos em %v", time.Since(start))
	checkTimeline(t, s.db, n)
}

func TestEventQueuePostgres(t *testing.T) {
	d, err := db.Open(db.Postgres, durablePGDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err = db.Migrate(d); err != nil {
		t.Fatal(err)
	}
	s := &Scheduler{db: d}
	if err = s.StartEventQueue(); err != nil {
		t.Fatal(err)
	}
	if _, active := s.EventQueueDepth(); active {
		t.Fatal("fila SQLite não deve ser aberta no PG")
	}
	s.storeEvents(syntheticEvents(0, eventBatchMax))
	checkTimeline(t, d, eventBatchMax)
}

func TestEventQueueShutdownWithPending(t *testing.T) {
	s := newTestScheduler(t)
	undo := durableFault(t, s.db, "instance_events", "block_event")
	if err := s.StartEventQueue(); err != nil {
		t.Fatal(err)
	}
	s.storeEvents(syntheticEvents(0, 256))
	s.Stop()
	checkTimeline(t, s.db, 0)
	undo()
	if err := s.StartEventQueue(); err != nil {
		t.Fatal(err)
	}
	s.Stop()
	checkTimeline(t, s.db, 256)
}

func TestEventQueueExclusiveOwner(t *testing.T) {
	s := newTestScheduler(t)
	if err := s.StartEventQueue(); err != nil {
		t.Fatal(err)
	}
	s.storeEvents(syntheticEvents(0, 1))
	if other, err := openEventQueue(s.db, eventPath(t, s)); err == nil {
		other.spool.Close()
		t.Fatal("dois escritores adotaram a mesma fila")
	}
	s.Stop()
	checkTimeline(t, s.db, 1)
}

func TestEventQueueDiskFailureBlocksAcceptance(t *testing.T) {
	s := newTestScheduler(t)
	if err := s.StartEventQueue(); err != nil {
		t.Fatal(err)
	}
	q := s.events
	if _, err := q.spool.Exec("CREATE TRIGGER write_error BEFORE INSERT ON pending BEGIN SELECT RAISE(ABORT,'fault'); END"); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { s.storeEvents(syntheticEvents(0, 1)); close(done) }()
	deadline := time.Now().Add(5 * time.Second)
	for q.retries.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	select {
	case <-done:
		t.Error("confirmação antes da gravação")
	default:
	}
	if _, err := q.spool.Exec("DROP TRIGGER write_error"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("não retomou")
	}
	if q.retries.Load() == 0 {
		t.Fatal("não contabilizou falha")
	}
	s.Stop()
	checkTimeline(t, s.db, 1)
}
