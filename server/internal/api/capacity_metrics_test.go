package api

import (
	"github.com/Dr0nj/regente-server/internal/db"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestI16CapacityMetrics(t *testing.T) {
	d, err := db.Open(db.SQLite, filepath.Join(t.TempDir(), "metrics.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err = db.Migrate(d); err != nil {
		t.Fatal(err)
	}
	now := time.Now().Add(-10 * time.Second)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO instances(id,definition_id,order_date,status,scheduled_at) VALUES('i','d','2026-10-03','OK',?)", now)
	exec("INSERT INTO machine_principals(agent_id,environment,capabilities) VALUES('a','','COMMAND,EXECUTION_V2')")
	exec("INSERT INTO lab_orders(id,source_instance_id,request_key,snapshot,snapshot_checksum,environment,state,created_at,runtime) VALUES('o','i','key','{}','sum','','succeeded',?,1)", now.UnixMilli())
	exec("INSERT INTO runtime_orders(instance_id,order_id) VALUES('i','o')")
	exec("INSERT INTO execution_attempts(execution_id,order_id,attempt,fence,agent_id,request_key,intent,state,created_at,accepted_at,started_at,finished_at) VALUES('e','o',1,1,'a','key','start','succeeded',?,?,?,?)", now.Add(time.Second).UnixMilli(), now.Add(2*time.Second).UnixMilli(), now.Add(3*time.Second).UnixMilli(), now.Add(4*time.Second).UnixMilli())
	exec("INSERT INTO instance_events(instance_id,kind,message,ts) VALUES('i','eligible',?,?)", "Business gates passed at "+now.UTC().Format(time.RFC3339Nano), now)
	s := server{cfg: Config{DB: d}}
	w := httptest.NewRecorder()
	s.capacityMetrics(w)
	for _, want := range []string{"regente_capacity_metrics_available 1", "regente_execution_stage_budget_breaches{stage=\"planned_to_accepted\",window=\"1h_last_10000\",threshold_seconds=\"5\"} 0", "regente_execution_latency_sampled_attempts 1", `stage="ready_to_planned",window="1h_last_10000",quantile="0.99"} 1.000000`, `stage="ready_to_started",window="1h_last_10000",quantile="0.99"} 3.000000`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatal(want, w.Body.String())
		}
	}
	// Quantis completados continuam pequenos, mas a fila não planejada é visível.
	exec("INSERT INTO instances(id,definition_id,order_date,status,scheduled_at) VALUES('waiting','d','2026-10-05','WAITING',?)", now)
	waiting := time.Now().Add(-20 * time.Second)
	exec("INSERT INTO instance_events(instance_id,kind,message,ts) VALUES('waiting','eligible',?,?)", "Business gates passed at "+waiting.UTC().Format(time.RFC3339Nano), waiting)
	// Runtime existente em espera de nova tentativa não é primeira admissão.
	exec("INSERT INTO instances(id,definition_id,order_date,status,scheduled_at) VALUES('retry','d','2026-10-05','WAITING',?)", now)
	exec("INSERT INTO lab_orders(id,source_instance_id,request_key,snapshot,snapshot_checksum,environment,state,created_at,runtime) VALUES('retry-order','retry','retry-key','{}','sum','','queued',?,1)", now.UnixMilli())
	exec("INSERT INTO runtime_orders(instance_id,order_id) VALUES('retry','retry-order')")
	retryReady := time.Now().Add(-90 * time.Second)
	exec("INSERT INTO instance_events(instance_id,kind,message,ts) VALUES('retry','eligible',?,?)", "Business gates passed at "+retryReady.UTC().Format(time.RFC3339Nano), retryReady)
	w = httptest.NewRecorder()
	s.capacityMetrics(w)
	found := false
	for _, line := range strings.Split(w.Body.String(), "\n") {
		if strings.HasPrefix(line, "regente_execution_oldest_eligible_wait_seconds ") {
			age, err := strconv.ParseFloat(strings.TrimPrefix(line, "regente_execution_oldest_eligible_wait_seconds "), 64)
			if err != nil || age < 19 || age >= 90 {
				t.Fatal("Censored backlog or retry exclusion incorrect", line, err)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("Missing eligibility backlog signal", w.Body.String())
	}

}

func TestEligibilityMetricsProbeOnlyWaitingIDs(t *testing.T) {
	d := newTestDB(t)
	defer d.Close()
	rows, err := d.Query("EXPLAIN QUERY PLAN " + oldestEligibleQuery(db.SQLite))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan []string
	for rows.Next() {
		var id, parent, details int
		var step string
		if err = rows.Scan(&id, &parent, &details, &step); err != nil {
			t.Fatal(err)
		}
		plan = append(plan, step)
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(plan) < 3 || !strings.Contains(plan[0], "metrics_waiting") || !strings.Contains(plan[1], "SEARCH ev") || !strings.Contains(plan[1], "instance_events_eligible") || !strings.Contains(plan[2], "SEARCH r") {
		t.Fatal(plan)
	}
}
