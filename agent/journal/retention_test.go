package journal

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func TestRetentionBatchesRollbackAndRestart(t *testing.T) {
	j, path := openTest(t)
	started(t, j, "waiting")
	if err := j.Result("waiting", 0, "preserve"); err != nil {
		t.Fatal(err)
	}
	tx, err := j.DB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for i := range retentionBatch + 1 {
		id := fmt.Sprintf("done%04d", i)
		msg := message(id)
		raw, err := json.Marshal(msg)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec("INSERT INTO journal_entries(execution_id,envelope,fingerprint,state,output,acked_at) VALUES(?,?,?,'acked','content',1)", id, string(raw), fingerprint(msg)); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec("INSERT INTO journal_chunks(execution_id,seq,chunk) VALUES(?,1,'chunk')", id); err != nil {
			t.Fatal(err)
		}
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	check := func(n int) {
		var chunks, done int
		if err := j.DB.QueryRow("SELECT (SELECT COUNT(*) FROM journal_chunks),sum(compacted) FROM journal_entries").Scan(&chunks, &done); err != nil || done != n || chunks != retentionBatch+1-n {
			t.Fatal(err, done, chunks)
		}
	}
	if _, err = j.DB.Exec("CREATE TRIGGER stop_update BEFORE UPDATE ON journal_entries BEGIN SELECT RAISE(ABORT,'test'); END"); err != nil {
		t.Fatal(err)
	}
	if _, err = j.CompactBatch(time.Now()); err == nil {
		t.Fatal("expected interruption")
	}
	check(0)
	if _, err = j.DB.Exec("DROP TRIGGER stop_update"); err != nil {
		t.Fatal(err)
	}
	if more, err := j.CompactBatch(time.Now()); err != nil || !more {
		t.Fatal(err, more)
	}
	check(retentionBatch)
	j.Close()
	j, err = Open(path, "worker")
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err = j.Compact(time.Now()); err != nil {
		t.Fatal(err)
	}
	check(retentionBatch + 1)
	if e, err := j.Accept(message("done0000")); err != nil || e.State != "acked" {
		t.Fatal(e, err)
	}
	if e, err := j.Entry("waiting"); err != nil || e.Output != "preserve" || e.State != "result_pending" {
		t.Fatal(e, err)
	}
	if _, err = j.DB.Exec("CREATE TRIGGER no_rewrite BEFORE UPDATE ON journal_entries BEGIN SELECT RAISE(ABORT,'repeated'); END"); err != nil {
		t.Fatal(err)
	}
	if err = j.Compact(time.Now()); err != nil {
		t.Fatal(err)
	}
}
func TestRetentionPriority(t *testing.T) {
	j, _ := openTest(t)
	started(t, j, "a")
	if err := j.Uncertain("a", "unknown"); err != nil {
		t.Fatal(err)
	}
	accept(t, j, "b")
	started(t, j, "z")
	if err := j.Result("z", 0, "ok"); err != nil {
		t.Fatal(err)
	}
	ids, err := j.pendingIDs()
	if err != nil || fmt.Sprint(ids) != "[z b a]" {
		t.Fatal(ids, err)
	}
}
