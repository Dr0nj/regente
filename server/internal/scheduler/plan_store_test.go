package scheduler

import (
	"fmt"
	"github.com/Dr0nj/regente-server/internal/db"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPlanStorage(t *testing.T) {
	checkPlanStorage(t, newTestScheduler(t))
}
func TestPlanStoragePostgres(t *testing.T) {
	d, err := db.Open(db.Postgres, durablePGDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err = db.Migrate(d); err != nil {
		t.Fatal(err)
	}
	s := &Scheduler{db: d, nowFn: time.Now}
	checkPlanStorage(t, s)
	if err = s.releaseDelivered(time.Now()); err != nil {
		t.Fatal(err)
	}
}
func checkPlanStorage(t *testing.T, s *Scheduler) {
	raw := "[" + strings.Repeat(`{"command":"immutable"},`, 3000) + "{}]"
	for i := 1; i <= 2; i++ {
		day := fmt.Sprintf("2026-12-%02d", i)
		if err := s.storePlan(day, "revision", 3001, raw, false); err != nil {
			t.Fatal(err)
		}
		got, sum, err := s.loadPlan(day)
		if err != nil || got != raw || planDigest(day, "revision", got) != sum {
			t.Fatal("retomada de plano", err)
		}
	}
	var n int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM daily_plan_blobs").Scan(&n); err != nil || n != 1 {
		t.Fatal("conteúdo duplicado", n, err)
	}
	day := "2026-12-03"
	if _, err := s.db.Exec("INSERT INTO daily_runs(order_date,state,started_at,plan_json,plan_checksum) VALUES(?,'completed',?,?,?)", day, time.Now(), raw, planDigest(day, "", raw)); err != nil {
		t.Fatal(err)
	}
	if err := s.compactOldPlan(); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow("SELECT COUNT(*) FROM daily_runs WHERE plan_ref IS NOT NULL AND plan_json=''").Scan(&n); err != nil || n != 3 {
		t.Fatal("conversão", err, n)
	}
	if _, err := s.db.Exec("UPDATE daily_plan_blobs SET body='@z1:broken'"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.loadPlan(day); err == nil {
		t.Fatal("aceitou corrupção")
	}
	if err := s.storePlan("2026-12-04", "revision", 3001, raw, false); err == nil {
		t.Fatal("reutilizou conteúdo inválido")
	}
}

func populateDelivered(t *testing.T, s *Scheduler, n int) {
	t.Helper()
	must := func(query string, args ...any) {
		t.Helper()
		if _, err := s.db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	must("INSERT INTO machine_principals(agent_id,environment,capabilities) VALUES('storage','test','COMMAND')")
	for start := 1; start <= n; start += 10000 {
		end := min(start+9999, n)
		must(`WITH RECURSIVE numbers(x) AS (SELECT ? UNION ALL SELECT x+1 FROM numbers WHERE x<?)
 INSERT INTO lab_orders(id,source_instance_id,request_key,snapshot,snapshot_checksum,environment,state,created_at)
 SELECT printf('%08d',x),'source',printf('%08d',x),'{}','digest','test','succeeded',1 FROM numbers`, start, end)
		lo, hi := fmt.Sprintf("%08d", start), fmt.Sprintf("%08d", end)
		must(`INSERT INTO execution_attempts(execution_id,order_id,attempt,fence,agent_id,request_key,intent,state,created_at,finished_at,result_checksum)
 SELECT id,id,1,1,'storage',id,'start','succeeded',1,2,'stable' FROM lab_orders WHERE id BETWEEN ? AND ?`, lo, hi)
		must(`INSERT INTO execution_outbox(id,execution_id,kind,state,payload,created_at)
 SELECT id,id,'dispatch','acked',?,1 FROM lab_orders WHERE id BETWEEN ? AND ?`, strings.Repeat("a", 1035), lo, hi)
	}
}

func TestOutboxRetentionPlan(t *testing.T) {
	s := newTestScheduler(t)
	rows, err := s.db.Query("EXPLAIN QUERY PLAN "+releaseQuery(s.db.Dialect()), 5000, 5000)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan string
	for rows.Next() {
		var i, j, k int
		var line string
		if err = rows.Scan(&i, &j, &k, &line); err != nil {
			t.Fatal(err)
		}
		plan += line + "\n"
	}
	if rows.Err() != nil || !strings.Contains(plan, "idx_outbox_retained") || strings.Contains(plan, "idx_execution_outbox_claim") || strings.Contains(plan, "TEMP B-TREE") || strings.Contains(plan, "SCAN execution_outbox") {
		t.Fatal(plan, rows.Err())
	}
}
func TestOutboxRetention(t *testing.T) {
	s := newTestScheduler(t)
	populateDelivered(t, s, 265)
	for _, q := range []string{
		"UPDATE execution_attempts SET state='uncertain' WHERE execution_id='00000001'",
		"UPDATE execution_attempts SET state='running' WHERE execution_id='00000002'",
		"UPDATE execution_outbox SET state='leased' WHERE id='00000003'",
		"UPDATE execution_outbox SET state='pending' WHERE id='00000004'",
		"UPDATE execution_attempts SET result_checksum='' WHERE execution_id='00000005'",
		"UPDATE execution_attempts SET finished_at=5000 WHERE execution_id='00000006'",
		"UPDATE execution_outbox SET state='paused' WHERE id='00000007'",
		"UPDATE execution_attempts SET state='failed' WHERE execution_id='00000008'",
	} {
		if _, err := s.db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range []int{256, 258, 258} {
		if err := s.releaseDelivered(time.UnixMilli(5000)); err != nil {
			t.Fatal(err)
		}
		var count, kept int
		if err := s.db.QueryRow("SELECT COUNT(*),SUM(CASE WHEN id<='00000007' THEN 1 ELSE 0 END) FROM execution_outbox WHERE payload=''").Scan(&count, &kept); err != nil || count != want || kept != 0 {
			t.Fatal(count, want, kept, err)
		}
	}
}

// Bancada opt-in de retenção. Não representa execução de comandos pelo agente.
func TestMillionRetainedMessages(t *testing.T) {
	if os.Getenv("REGENTE_STORAGE_MILLION") != "1" {
		t.Skip("opt-in storage load")
	}
	s := newTestScheduler(t)
	const n = 1000000
	populateDelivered(t, s, n)
	started := time.Now()
	for i := 0; i < n; i += 256 {
		if err := s.releaseDelivered(time.UnixMilli(5000)); err != nil {
			t.Fatal(err)
		}
	}
	elapsed := time.Since(started)
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM execution_outbox o JOIN execution_attempts a ON a.execution_id=o.execution_id
 WHERE o.state='acked' AND o.payload='' AND a.result_checksum='stable' AND a.state='succeeded'`).Scan(&count); err != nil || count != n {
		t.Fatal(count, err)
	}
	t.Logf("recibos=%d duração dos lotes=%v mensagens/s=%.1f", count, elapsed, n/elapsed.Seconds())
}
