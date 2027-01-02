package db

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestWriterContentionAudit(t *testing.T) {
	d, _, _ := auditDB(t, SQLite, 5000)
	const workers, writes = 24, 40
	var before, after int64
	if err := d.QueryRow("SELECT seq FROM audit_head WHERE id=1").Scan(&before); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	elapsed := make(chan time.Duration, workers)
	for i := range workers {
		wg.Go(func() {
			scoped := d.WithAuditActor(fmt.Sprintf("actor%d", i))
			<-start
			var worst time.Duration
			for range writes {
				then := time.Now()
				if err := scoped.AuditObservation("writer.test", "success"); err != nil {
					t.Error(err)
					return
				}
				worst = max(worst, time.Since(then))
			}
			elapsed <- worst
		})
	}
	then := time.Now()
	close(start)
	wg.Wait()
	close(elapsed)
	var worst time.Duration
	for dur := range elapsed {
		worst = max(dur, worst)
	}
	t.Logf("writes=%d wall=%s max=%s", workers*writes, time.Since(then), worst)
	if err := d.QueryRow("SELECT seq FROM audit_head WHERE id=1").Scan(&after); err != nil || after-before != workers*writes {
		t.Fatalf("missing audit rows: delta=%d err=%v", after-before, err)
	}
	if err := d.VerifyAudit(); err != nil {
		t.Fatal(err)
	}
}

func TestWriterReleaseOnCancellation(t *testing.T) {
	d, _, _ := auditDB(t, SQLite, 500)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	held, err := d.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Rollback()
	timeout, stop := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer stop()
	if _, err = d.WithAuditActor("exporter").ExecContext(timeout, "UPDATE audit_delivery SET acknowledged=1 WHERE seq=-1"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	cancel()
	// Após cancelamento database/sql efetua o rollback, mesmo sem chamada explícita.
	if err = d.AuditObservation("after.cancel", "success"); err != nil {
		t.Fatal(err)
	}
	_ = held.Rollback()
	if err = d.VerifyAudit(); err != nil {
		t.Fatal(err)
	}
}
