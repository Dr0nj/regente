package execution

import (
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/Dr0nj/regente-server/internal/db"
	"github.com/Dr0nj/regente-server/internal/telemetry"
	"strings"
)

// Claim só entrega mensagens atribuídas ao agente. O commit antecede qualquer envio.
// Redelivery mantém executionId, fencing e chave; timeout do claim não prova aceite.
func (e *Engine) Claim(agent string) (*Envelope, error) { return e.ClaimCapacity(agent, true) }
func (e *Engine) ClaimCapacity(agent string, available bool) (*Envelope, error) {
	if agent == "" {
		return nil, ErrInvalid
	}
	now := e.now()
	// Os candidatos são apenas pistas; todos são revalidados sob o lock da ordem.
	rows, err := e.DB.Query(`SELECT b.id FROM execution_outbox b JOIN execution_attempts a ON a.execution_id=b.execution_id WHERE a.agent_id=? AND b.state IN ('pending','leased') AND b.next_at<=? AND b.lease_until<=? AND (?=1 OR b.kind='cancel') ORDER BY CASE WHEN b.kind='cancel' THEN 0 ELSE 1 END,b.created_at,b.id LIMIT 32`, agent, now, now, func() int {
		if available {
			return 1
		}
		return 0
	}())
	if err != nil {
		return nil, err
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		msg, err := e.claimOne(id, agent, now)
		if err != nil {
			return nil, err
		}
		if msg != nil {
			return msg, nil
		}
	}
	return nil, nil
}
func (e *Engine) claimOne(id, agent string, now int64) (*Envelope, error) {
	tx, err := e.begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var exec string
	if err = tx.QueryRow(`SELECT execution_id FROM execution_outbox WHERE id=?`, id).Scan(&exec); err != nil {
		return nil, err
	}
	o, a, err := lockedAttempt(tx, exec)
	if err != nil {
		return nil, err
	}
	var state, kind, raw string
	var deliveries int
	var lease, next int64
	if err = tx.QueryRow(`SELECT state,kind,payload,deliveries,lease_until,next_at FROM execution_outbox WHERE id=?`, id).Scan(&state, &kind, &raw, &deliveries, &lease, &next); err != nil {
		return nil, err
	}
	if (state != "pending" && state != "leased") || lease > now || next > now || a.AgentID != agent || !current(o, a) {
		return nil, nil
	}
	if terminal(a.State) || (a.State == "uncertain" && kind == "dispatch") || (kind == "dispatch" && a.State != "dispatch_pending" && a.State != "dispatching") {
		return nil, nil
	}
	if deliveries >= e.MaxDeliveries {
		if _, err = tx.Exec(`UPDATE execution_outbox SET state='paused' WHERE id=?`, id); err != nil {
			return nil, err
		}
		if _, err = tx.Exec(`UPDATE execution_attempts SET state='uncertain',reason='delivery limit exhausted; acceptance unknown' WHERE execution_id=?`, exec); err != nil {
			return nil, err
		}
		if _, err = tx.Exec(`UPDATE lab_orders SET state='uncertain' WHERE id=?`, o.ID); err != nil {
			return nil, err
		}
		a.State = "uncertain"
		a.Reason = "delivery limit exhausted; acceptance unknown"
		if err = e.transition(tx, o, a.Attempt, "uncertain", nil); err != nil {
			return nil, err
		}
		if err = event(tx, exec, "delivery_uncertain", now); err != nil {
			return nil, err
		}
		if err = tx.UseExecutionAudit(exec, "recovery", false); err != nil {
			return nil, err
		}
		return nil, tx.Commit()
	}
	var msg Envelope
	if json.Unmarshal([]byte(raw), &msg) != nil || msg.Protocol != ProtocolVersion || msg.ExecutionID != a.ExecutionID || msg.AgentID != agent || msg.Fence != a.Fence || msg.Kind != kind {
		return nil, ErrConflict
	}
	until := now + e.DeliveryLease.Milliseconds()
	// Retry tem espera persistida e limitada; com lease default, o limite superior é 5min.
	delay := min(int64(1000)<<min(deliveries, 8), int64(300000))
	if _, err = tx.Exec(`UPDATE execution_outbox SET state='leased',deliveries=deliveries+1,lease_until=?,next_at=? WHERE id=?`, until, max(until, now+delay), id); err != nil {
		return nil, err
	}
	if kind == "dispatch" {
		if _, err = tx.Exec(`UPDATE execution_attempts SET state='dispatching' WHERE execution_id=?`, exec); err != nil {
			return nil, err
		}
	}
	// Count both dispatch and cancellation, including each redelivery.
	// A rollback must undo the increment together with the lease.
	if _, err = tx.Exec(`UPDATE execution_delivery_total SET deliveries=deliveries+1 WHERE id=1`); err != nil {
		return nil, err
	}
	if err = event(tx, exec, "delivered_"+kind, now); err != nil {
		return nil, err
	}
	slot := "dispatch"
	if kind == "cancel" {
		slot = "cancel_delivery"
	}
	if err = tx.UseExecutionAudit(exec, slot, false); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &msg, nil
}

func (e *Engine) Acknowledge(id Identity, kind string) (Receipt, error) {
	return e.AcknowledgeReason(id, kind, "")
}
func (e *Engine) AcknowledgeReason(id Identity, kind, reason string) (Receipt, error) {
	defer telemetry.Measure(telemetry.ExecutionAck)()
	if len(reason) > 2000 {
		return Receipt{}, ErrInvalid
	}
	if kind != "accepted" && kind != "started" && kind != "heartbeat" && kind != "cancelled" && kind != "uncertain" && kind != "status" {
		return Receipt{}, ErrInvalid
	}
	// Só o recibo já persistido, ainda incerto e atual, dispensa a transação.
	// A leitura única preserva o corte entre ordem, tentativa e evento.
	if kind == "uncertain" && id.Protocol == ProtocolVersion {
		var a record
		var o Order
		err := e.DB.QueryRow(`SELECT a.execution_id,a.agent_id,a.fence,a.state,o.current_execution,o.fence
   FROM execution_attempts a JOIN lab_orders o ON o.id=a.order_id
   WHERE a.execution_id=? AND a.state='uncertain'
   AND EXISTS(SELECT 1 FROM execution_events ev WHERE ev.execution_id=a.execution_id AND ev.kind='uncertain')`, id.ExecutionID).Scan(&a.ExecutionID, &a.AgentID, &a.Fence, &a.State, &o.CurrentExecution, &o.Fence)
		if err == nil && identityOK(a, id) && current(o, a) {
			telemetry.Count(telemetry.UncertainReplay, 1)
			return phaseReceipt(o, a, true), nil
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return Receipt{}, err
		}
	}
	tx, err := e.begin()
	if err != nil {
		return Receipt{}, err
	}
	defer tx.Rollback()
	o, a, err := lockedAttempt(tx, id.ExecutionID)
	if err != nil {
		return Receipt{}, err
	}
	if !identityOK(a, id) {
		return Receipt{}, ErrConflict
	}
	if kind == "status" {
		return phaseReceipt(o, a, true), nil
	}
	if (kind == "cancelled" && a.State == "cancelled") || (kind == "accepted" && a.AcceptedAt != 0) || (kind == "started" && a.StartedAt != 0) {
		return phaseReceipt(o, a, true), nil
	}
	if kind == "uncertain" && terminal(a.State) {
		return phaseReceipt(o, a, true), nil
	}
	if !current(o, a) || terminal(a.State) {
		return Receipt{}, ErrConflict
	}
	if kind == "uncertain" {
		if reason == "" {
			reason = "agent reported an unresolved effect"
		}
		var recorded int
		if err = tx.QueryRow("SELECT COUNT(*) FROM execution_events WHERE execution_id=? AND kind='uncertain'", a.ExecutionID).Scan(&recorded); err != nil {
			return Receipt{}, err
		}
		if recorded > 0 {
			// Já está incerta: o agente e o server concordam no estado, e é isso
			// que o ack pede. O MOTIVO pode divergir sem ser conflito — na VPS
			// (14/11/2026) um CANCEL do operador trocou o motivo do server
			// ("delivery limit exhausted") e o agente, com o motivo antigo, passou a
			// receber 409 para sempre, travando o journal inteiro dele. O primeiro
			// motivo registrado é preservado.
			return phaseReceipt(o, a, true), nil
		}
	}
	now := e.now()
	next := a.State
	dup := false
	var transitionResult *Result
	switch kind {
	case "uncertain":
		next = "uncertain"
		a.Reason = reason
		if a.Reason == "" {
			a.Reason = "agent reported an unresolved effect"
		}
		if _, err = tx.Exec(`UPDATE lab_orders SET state='uncertain' WHERE id=?`, o.ID); err != nil {
			return Receipt{}, err
		}
		if _, err = tx.Exec(`UPDATE execution_outbox SET state='paused',lease_until=0 WHERE execution_id=? AND state IN ('pending','leased')`, a.ExecutionID); err != nil {
			return Receipt{}, err
		}

	case "accepted":
		if a.AcceptedAt != 0 {
			return phaseReceipt(o, a, true), nil
		}
		if a.State != "dispatching" && a.State != "uncertain" && a.State != "cancel_requested" {
			return Receipt{}, ErrConflict
		}
		if a.State != "cancel_requested" {
			next = "accepted"
		}
		if _, err = tx.Exec(`UPDATE execution_attempts SET accepted_at=? WHERE execution_id=?`, now, a.ExecutionID); err != nil {
			return Receipt{}, err
		}
		if _, err = tx.Exec(`UPDATE execution_outbox SET state='acked',lease_until=0 WHERE execution_id=? AND kind='dispatch'`, a.ExecutionID); err != nil {
			return Receipt{}, err
		}
	case "started":
		if a.StartedAt != 0 {
			return phaseReceipt(o, a, true), nil
		}
		if a.AcceptedAt == 0 || a.State == "dispatch_pending" || a.State == "dispatching" {
			return Receipt{}, ErrConflict
		}
		if a.State != "cancel_requested" && a.State != "uncertain" {
			next = "running"
		}
		if _, err = tx.Exec(`UPDATE execution_attempts SET started_at=? WHERE execution_id=?`, now, a.ExecutionID); err != nil {
			return Receipt{}, err
		}
	case "heartbeat":
		if a.AcceptedAt == 0 {
			return Receipt{}, ErrConflict
		}
	case "cancelled":
		if a.State != "cancel_requested" && a.State != "uncertain" {
			return Receipt{}, ErrConflict
		}
		var n int
		if err = tx.QueryRow(`SELECT COUNT(*) FROM execution_outbox WHERE execution_id=? AND kind='cancel'`, a.ExecutionID).Scan(&n); err != nil {
			return Receipt{}, err
		}
		if n != 1 {
			return Receipt{}, ErrConflict
		}
		next = "cancelled"
		cancelOutput, err := cancellationOutput(tx, a.ExecutionID)
		if err != nil {
			return Receipt{}, err
		}
		transitionResult = &Result{Identity: Identity{Protocol: 2, ExecutionID: a.ExecutionID, Fence: a.Fence, AgentID: a.AgentID}, ExitCode: -1, Output: cancelOutput}
		if _, err = tx.Exec(`UPDATE execution_attempts SET finished_at=?,exit_code=-1,result_output=? WHERE execution_id=?`, now, cancelOutput, a.ExecutionID); err != nil {
			return Receipt{}, err
		}
		if _, err = tx.Exec(`UPDATE execution_outbox SET state='acked',lease_until=0 WHERE execution_id=?`, a.ExecutionID); err != nil {
			return Receipt{}, err
		}
		if _, err = tx.Exec(`UPDATE lab_orders SET state='cancelled' WHERE id=? AND current_execution=? AND fence=?`, o.ID, a.ExecutionID, a.Fence); err != nil {
			return Receipt{}, err
		}
	}
	leaseUntil := now + e.ExecutionLease.Milliseconds()
	if terminal(next) || next == "uncertain" {
		leaseUntil = 0
	}
	if kind == "heartbeat" {
		_, err = tx.Exec(`UPDATE execution_attempts SET lease_until=?,last_contact=? WHERE execution_id=? AND state=?`, leaseUntil, now, a.ExecutionID, a.State)
	} else {
		_, err = tx.Exec(`UPDATE execution_attempts SET state=?,lease_until=?,last_contact=?,reason=? WHERE execution_id=? AND state=?`, next, leaseUntil, now, a.Reason, a.ExecutionID, a.State)
	}
	if err != nil {
		return Receipt{}, err
	}
	a.State = next
	a.LastContact = now
	if kind == "started" {
		a.StartedAt = now
	}
	if kind == "accepted" {
		a.AcceptedAt = now
	}
	if err = e.transition(tx, o, a.Attempt, kind, transitionResult); err != nil {
		return Receipt{}, err
	}
	if kind != "heartbeat" {
		if err = event(tx, a.ExecutionID, kind, now); err != nil {
			return Receipt{}, err
		}
	}
	if kind != "heartbeat" {
		slot := kind
		if kind == "cancelled" {
			slot = "terminal"
		}
		if kind == "uncertain" {
			slot = "recovery"
		}
		if err = tx.UseExecutionAudit(a.ExecutionID, slot, terminal(next)); err != nil {
			return Receipt{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return Receipt{}, err
	}
	e.notify(a.ExecutionID)
	a.State = next
	if kind == "started" {
		a.StartedAt = now
	}
	return phaseReceipt(o, a, dup), nil
}

// Cancel antes de qualquer entrega é definitivo. Após entrega, espera ACK/resultado.
func (e *Engine) Cancel(orderID string) (Attempt, error) { return e.CancelFor(orderID, "operator") }
func (e *Engine) CancelFor(orderID, actor string) (Attempt, error) {
	if actor == "" {
		return Attempt{}, ErrInvalid
	}
	tx, err := e.begin()
	if err != nil {
		return Attempt{}, err
	}
	defer tx.Rollback()
	o, err := lockOrder(tx, orderID)
	if err != nil {
		return Attempt{}, err
	}
	if o.CurrentExecution == "" {
		return Attempt{}, ErrConflict
	}
	a, err := scanAttempt(tx.QueryRow(attemptSelect, o.CurrentExecution))
	if err != nil {
		return Attempt{}, err
	}
	if a.State == "cancel_requested" || a.State == "cancelled" {
		return a.Attempt, nil
	}
	if terminal(a.State) {
		return Attempt{}, ErrConflict
	}
	var deliveries int
	if err = tx.QueryRow(`SELECT deliveries FROM execution_outbox WHERE execution_id=? AND kind='dispatch'`, a.ExecutionID).Scan(&deliveries); err != nil {
		return Attempt{}, err
	}
	now := e.now()
	state, orderState := "cancel_requested", "uncertain"
	if deliveries == 0 && a.State == "dispatch_pending" {
		state, orderState = "cancelled", "cancelled"
		if _, err = tx.Exec(`UPDATE execution_outbox SET state='cancelled' WHERE execution_id=?`, a.ExecutionID); err != nil {
			return Attempt{}, err
		}
	} else {
		msg, err := json.Marshal(Envelope{ProtocolVersion, "cancel", a.ExecutionID + "-cancel", a.ExecutionID, o.ID, a.Attempt.Attempt, a.AgentID, a.Fence, a.ExecutionID, nil})
		if err != nil {
			return Attempt{}, err
		}
		if _, err = tx.Exec(`INSERT INTO execution_outbox(id,execution_id,kind,state,payload,created_at) VALUES(?,?,'cancel','pending',?,?) ON CONFLICT(execution_id,kind) DO NOTHING`, a.ExecutionID+"-cancel", a.ExecutionID, string(msg), now); err != nil {
			return Attempt{}, err
		}
		if _, err = tx.Exec(`UPDATE execution_outbox SET state='cancelled' WHERE execution_id=? AND kind='dispatch' AND state!='acked'`, a.ExecutionID); err != nil {
			return Attempt{}, err
		}
	}
	if _, err = tx.Exec(`UPDATE execution_attempts SET state=?,finished_at=? WHERE execution_id=? AND state=?`, state, func() int64 {
		if state == "cancelled" {
			return now
		}
		return 0
	}(), a.ExecutionID, a.State); err != nil {
		return Attempt{}, err
	}
	if _, err = tx.Exec(`UPDATE lab_orders SET state=? WHERE id=?`, orderState, o.ID); err != nil {
		return Attempt{}, err
	}
	a.State = state
	if err = e.transition(tx, o, a.Attempt, state, nil); err != nil {
		return Attempt{}, err
	}
	if _, err = tx.Exec("INSERT INTO execution_decisions(request_key,execution_id,actor,decision,reason,created_at) VALUES(?,?,?,'cancel_requested','operator requested cancellation',?) ON CONFLICT(request_key) DO NOTHING", "cancel:"+a.ExecutionID, a.ExecutionID, actor, now); err != nil {
		return Attempt{}, err
	}
	if err = event(tx, a.ExecutionID, "cancel_requested", now); err != nil {
		return Attempt{}, err
	}
	if err = tx.UseExecutionAudit(a.ExecutionID, "cancel", terminal(state)); err != nil {
		return Attempt{}, err
	}
	if err = tx.Commit(); err != nil {
		return Attempt{}, err
	}
	e.notify(a.ExecutionID)
	return e.Attempt(a.ExecutionID)
}

func (e *Engine) Reconcile() (int, error) {
	now := e.now()
	rows, err := e.DB.Query(`SELECT execution_id FROM execution_attempts WHERE state NOT IN ('succeeded','failed','cancelled') AND state IN ('accepted','running','cancel_requested') AND lease_until>0 AND lease_until<=?`, now)
	if err != nil {
		return 0, err
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return 0, err
	}
	changed := 0
	for _, id := range ids {
		ok, err := e.expire(id, now)
		if err != nil {
			return changed, err
		}
		if ok {
			changed++
		}
	}
	return changed, nil
}
func (e *Engine) expire(id string, now int64) (bool, error) {
	tx, err := e.begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	o, a, err := lockedAttempt(tx, id)
	if err != nil {
		return false, err
	}
	if !current(o, a) || terminal(a.State) || a.State == "uncertain" || a.LeaseUntil == 0 || a.LeaseUntil > now {
		return false, nil
	}
	if _, err = tx.Exec(`UPDATE execution_attempts SET state='uncertain',reason='execution lease expired; effect outcome unknown' WHERE execution_id=? AND state=?`, id, a.State); err != nil {
		return false, err
	}
	if _, err = tx.Exec(`UPDATE lab_orders SET state='uncertain' WHERE id=? AND current_execution=? AND fence=?`, o.ID, id, a.Fence); err != nil {
		return false, err
	}
	a.State = "uncertain"
	a.Reason = "execution lease expired; effect outcome unknown"
	if err = e.transition(tx, o, a.Attempt, "uncertain", nil); err != nil {
		return false, err
	}
	if err = event(tx, id, "lease_uncertain", now); err != nil {
		return false, err
	}
	if err = tx.UseExecutionAudit(id, "recovery", false); err != nil {
		return false, err
	}
	if err = tx.Commit(); err != nil {
		return false, err
	}
	e.notify(id)
	return true, nil
}

func cancellationOutput(tx *db.Tx, id string) (string, error) {
	rows, err := tx.Query("SELECT chunk FROM execution_output WHERE execution_id=? ORDER BY seq", id)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	for rows.Next() {
		var chunk string
		if err = rows.Scan(&chunk); err != nil {
			rows.Close()
			return "", err
		}
		out.WriteString(chunk)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return "", err
	}
	note := "(cancellation acknowledged; external effects are not rolled back)"
	if out.Len()+len(note)+1 <= MaxOutputBytes {
		if out.Len() > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(note)
	}
	return out.String(), nil
}
