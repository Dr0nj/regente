package execution

import (
	"errors"
	"testing"
)

func TestUncertainReplayFenceAndLateResult(t *testing.T) {
	f := newFixture(t)
	o := f.order(t, "copy")
	a := f.start(t, o, "first")
	f.running(t, a)
	id := identity(a)
	if _, err := f.e.AcknowledgeReason(id, "uncertain", "first"); err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		stale := id
		switch i {
		case 0:
			stale.Fence++
		case 1:
			stale.AgentID = "other"
		case 2:
			stale.Protocol++
		}
		if _, err := f.e.Acknowledge(stale, "uncertain"); !errors.Is(err, ErrConflict) {
			t.Fatal(i, err)
		}
	}
	if _, err := f.d.Exec("CREATE TRIGGER refuse_lock BEFORE UPDATE ON execution_queue_lock BEGIN SELECT RAISE(ABORT,'write'); END"); err != nil {
		t.Fatal(err)
	}
	if r, err := f.e.Acknowledge(id, "uncertain"); err != nil || !r.Duplicate || !r.Current || r.StartAuthorized || r.State != "uncertain" {
		t.Fatal(r, err)
	}
	if _, err := f.d.Exec("DROP TRIGGER refuse_lock"); err != nil {
		t.Fatal(err)
	}
	result := Result{Identity: id, ExitCode: 0, Output: "done"}
	if r, err := f.e.Complete(result); err != nil || r.Duplicate {
		t.Fatal(r, err)
	}
	if r, err := f.e.Complete(result); err != nil || !r.Duplicate {
		t.Fatal(r, err)
	}
	result.Output = "different"
	if _, err := f.e.Complete(result); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if r, err := f.e.Acknowledge(id, "uncertain"); err != nil || r.State != "succeeded" || r.StartAuthorized {
		t.Fatal(r, err)
	}
	var n int
	if err := f.d.QueryRow("SELECT COUNT(*) FROM execution_events WHERE execution_id=? AND kind='result_recorded'", a.ExecutionID).Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
}
