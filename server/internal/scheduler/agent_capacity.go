package scheduler

import (
	"github.com/Dr0nj/regente-server/internal/db"
	"github.com/Dr0nj/regente-server/internal/execution"
	"time"
)

// Informações do processo autenticado; reduções não cancelam reservas existentes.
func (s *Scheduler) ReportAgentCapacity(agent string, slots, pending int, available bool) error {
	if agent == "" || slots < 1 || slots > 10000 || pending < 1 || pending > 100000 {
		return execution.ErrInvalid
	}
	yes := 0
	if available {
		yes = 1
	}
	_, err := s.db.Exec("INSERT INTO execution_agent_capacity(agent_id,slots,pending_limit,available,last_seen) VALUES(?,?,?,?,?) ON CONFLICT(agent_id) DO UPDATE SET slots=excluded.slots,pending_limit=excluded.pending_limit,available=excluded.available,last_seen=excluded.last_seen WHERE execution_agent_capacity.slots<>excluded.slots OR execution_agent_capacity.pending_limit<>excluded.pending_limit OR execution_agent_capacity.available<>excluded.available OR execution_agent_capacity.last_seen<=excluded.last_seen-1000 OR execution_agent_capacity.last_seen>excluded.last_seen", agent, slots, pending, yes, time.Now().UnixMilli())
	return err
}

// Revalidate the credential at admission even when selection succeeded.
const eligiblePrincipal = `(p.internal=1 OR EXISTS(
 SELECT 1 FROM agent_tokens t WHERE t.agent_id=p.agent_id
 AND t.revoked_at=0 AND (t.rotated_at=0 OR t.expires_at>?)))`

func (s *Scheduler) durableAgentAdmission(tx *db.Tx, agent string) error {
	var slots, pending, available, used int
	var seen int64
	const admissionSQL = `SELECT c.slots,c.pending_limit,c.available,c.last_seen
 FROM execution_agent_capacity c JOIN machine_principals p ON c.agent_id=p.agent_id
 WHERE c.agent_id=? AND ` + eligiblePrincipal
	if err := tx.QueryRow(admissionSQL, agent, time.Now().UnixMilli()).Scan(&slots, &pending, &available, &seen); err != nil {
		return err
	}
	if err := tx.QueryRow("SELECT COUNT(*) FROM execution_attempts WHERE agent_id=? AND state NOT IN ('succeeded','failed','cancelled')", agent).Scan(&used); err != nil {
		return err
	}
	// Esta tentativa já foi inserida na mesma transação. Não há oversubscription.
	if available != 1 || seen < time.Now().Add(-15*time.Second).UnixMilli() || used > slots || used > pending {
		return execution.ErrCapacity
	}
	return nil
}

// AgentAdmissions devolve a ocupação de slots de cada agente que anunciou
// capacidade. Erro de leitura devolve vazio: é telemetria para alerta e tela.
func (s *Scheduler) AgentAdmissions() []AgentAdmission {
	rows, err := s.db.Query("SELECT c.agent_id,c.slots,(SELECT COUNT(*) FROM execution_attempts a WHERE a.agent_id=c.agent_id AND a.state NOT IN ('succeeded','failed','cancelled')),(SELECT COUNT(*) FROM execution_attempts a WHERE a.agent_id=c.agent_id AND a.state NOT IN ('succeeded','failed','cancelled') AND a.state='uncertain') FROM execution_agent_capacity c ORDER BY c.agent_id")
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []AgentAdmission{}
	for rows.Next() {
		var a AgentAdmission
		if rows.Scan(&a.AgentID, &a.Slots, &a.InUse, &a.Uncertain) == nil {
			out = append(out, a)
		}
	}
	return out
}
