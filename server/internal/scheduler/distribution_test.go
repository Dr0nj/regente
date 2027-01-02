package scheduler

import (
	"github.com/Dr0nj/regente-server/internal/domain"
	"strings"
	"testing"
	"time"
)

func TestDistributionProjection(t *testing.T) {
	for _, tc := range []struct {
		left, right agentLoad
		cursor      string
		want        bool
	}{
		{agentLoad{"wide", 3, 10}, agentLoad{"narrow", 1, 2}, "", true},
		{agentLoad{"wide", 7, 10}, agentLoad{"narrow", 0, 2}, "", false},
		{agentLoad{"a", 0, 4}, agentLoad{"b", 0, 4}, "a", false},
		{agentLoad{"a", 0, 4}, agentLoad{"b", 0, 4}, "b", true},
	} {
		if tc.left.preferred(tc.right, tc.cursor) != tc.want || tc.right.preferred(tc.left, tc.cursor) == tc.want {
			t.Fatal(tc)
		}
	}
}

func TestDistribution(t *testing.T)            { checkDistribution(t) }
func TestI11PostgresDistribution(t *testing.T) { checkDistribution(t) }
func checkDistribution(t *testing.T) {
	defs := []domain.JobDefinition{}
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		d := i11Def(name)
		d.Resources = nil
		defs = append(defs, d)
	}
	f := durableTest(t, defs...)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := f.d.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO machine_principals(agent_id,environment,capabilities) VALUES('small','','COMMAND,EXECUTION_V2')")
	exec("INSERT INTO agent_tokens(token_hash,label,agent_id,expires_at) VALUES('second','second','small',?)", time.Now().Add(time.Hour).UnixMilli())
	if err := f.s.ReportAgentCapacity("small", 16, 2, true); err != nil {
		t.Fatal(err)
	}
	// The old raw count prefers small by name. The new ratio accounts
	// for the pending limit, including when it is smaller than slots.
	if a, err := f.s.durableAgent(defs[0]); err != nil || a != "worker" {
		t.Fatal(a, err)
	}
	first := defs[0]
	first.AgentID = "small"
	if a, err := f.s.durableAgent(first); err != nil || a != "small" {
		t.Fatal(a, err)
	}
	exec("UPDATE agent_tokens SET revoked_at=1 WHERE agent_id='small'")
	// Revoke between discovery and commit. Nothing can be dispatched.
	f.s.startInstanceOn("a-2026-09-30", defs[0], "small")
	if scalar(t, f.d, "SELECT COUNT(*) FROM execution_attempts") != 0 || scalar(t, f.d, "SELECT COUNT(*) FROM execution_outbox") != 0 {
		t.Fatal("stale route admitted")
	}
	if _, err := f.s.durableAgent(first); err == nil {
		t.Fatal("revoked pin bypassed")
	}
	exec("UPDATE agent_tokens SET revoked_at=0 WHERE agent_id='small'")
	f.s.Tick()
	for _, tc := range []struct {
		q string
		n int
	}{
		{"SELECT COUNT(*) FROM execution_attempts WHERE agent_id='worker'", 4},
		{"SELECT COUNT(*) FROM execution_attempts WHERE agent_id='small'", 2},
		{"SELECT COUNT(*) FROM execution_outbox", 6},
		{"SELECT COUNT(*) FROM instances WHERE status='WAITING'", 1},
		{"SELECT COUNT(DISTINCT instance_id) FROM instance_events WHERE kind='submitted'", 6},
	} {
		if n := scalar(t, f.d, tc.q); n != tc.n {
			t.Fatalf("%s = %d", tc.q, n)
		}
	}
	exec("UPDATE execution_attempts SET state='uncertain' WHERE agent_id='small'")
	if _, err := f.s.durableAgent(first); err == nil {
		t.Fatal("uncertainty must keep its slot")
	}
	if _, err := f.s.durableAgent(defs[0]); err == nil {
		t.Fatal("overcommitted")
	}
}

func TestDistributionLoadPlan(t *testing.T) {
	d := newTestDB(t)
	rows, err := d.Query("EXPLAIN QUERY PLAN "+agentLoadSQL, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(detail, "execution_attempts_active") {
			count++
		}
	}
	if err := rows.Err(); err != nil || count != 1 {
		t.Fatal("expected one indexed active scan", count, err)
	}
}
