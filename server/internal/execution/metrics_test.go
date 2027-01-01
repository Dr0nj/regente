package execution

import (
	"testing"
	"time"
)

func TestMetricsClaimRollbackRedeliveryAndRestart(t *testing.T) {
	f := newFixture(t)
	f.start(t, f.order(t, "metrics"), "start")
	check := func(want Metrics) {
		t.Helper()
		m, err := f.e.Metrics()
		if err != nil || m != want {
			t.Fatal(m, want, err)
		}
		var raw int64
		if err = f.d.QueryRow("SELECT SUM(deliveries) FROM execution_outbox").Scan(&raw); err != nil || m.Deliveries != raw {
			t.Fatal(m.Deliveries, raw, err)
		}
	}
	check(Metrics{Pending: 1})
	// Fail after the increment but before the transaction commits.
	if _, err := f.d.Exec("CREATE TRIGGER reject_dispatch BEFORE UPDATE OF state ON execution_attempts BEGIN SELECT RAISE(ABORT,'test rollback'); END"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.e.Claim("agent-a"); err == nil {
		t.Fatal("claim succeeded")
	}
	check(Metrics{Pending: 1})
	if _, err := f.d.Exec("DROP TRIGGER reject_dispatch"); err != nil {
		t.Fatal(err)
	}
	for i := int64(1); i <= 2; i++ {
		if msg, err := f.e.Claim("agent-a"); err != nil || msg == nil {
			t.Fatal(msg, err)
		}
		check(Metrics{Leased: 1, Deliveries: i})
		f.now = f.now.Add(time.Minute)
	}
	f.reopen(t)
	check(Metrics{Leased: 1, Deliveries: 2})
}
