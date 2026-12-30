package scheduler

import (
	"database/sql"
	"fmt"
	"github.com/Dr0nj/regente-server/internal/db"
	"github.com/Dr0nj/regente-server/internal/packing"
	"time"
)

// O checksum da diária inclui ODAT e revisão. A chave do conteúdo é só do
// JSON, permitindo que revisões e datas distintas compartilhem os mesmos bytes.
func (s *Scheduler) loadPlan(date string) (string, string, error) {
	var raw, sum, ref string
	var body sql.NullString
	if err := s.db.QueryRow(`SELECT d.plan_json,d.plan_checksum,COALESCE(d.plan_ref,''),p.body
 FROM daily_runs d LEFT JOIN daily_plan_blobs p ON p.digest=d.plan_ref WHERE d.order_date=?`, date).Scan(&raw, &sum, &ref, &body); err != nil {
		return "", "", err
	}
	if ref == "" {
		return raw, sum, nil
	}
	decoded, err := packing.Decode(body.String, packing.MaxPlan)
	if raw != "" || !body.Valid || err != nil || digest(decoded) != ref {
		return "", "", fmt.Errorf("invalid frozen plan content for %s", date)
	}
	return decoded, sum, nil
}

func (s *Scheduler) storePlan(date, sha string, expected int, raw string, legacy bool) error {
	if len(raw) > packing.MaxPlan {
		return fmt.Errorf("daily plan exceeds 1 GiB")
	}
	ref, sum := digest(raw), planDigest(date, sha, raw)
	body := packing.Encode(raw)
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if s.db.Dialect() == db.SQLite {
		if err = tx.LockExecutionQueue(); err != nil {
			return err
		}
	}
	if err = s.guardLeadership(tx); err != nil {
		return err
	}
	result, err := tx.Exec("INSERT INTO daily_plan_blobs(digest,body) VALUES(?,?) ON CONFLICT(digest) DO NOTHING", ref, body)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		var existing string
		if err = tx.QueryRow("SELECT body FROM daily_plan_blobs WHERE digest=?", ref).Scan(&existing); err != nil {
			return err
		}
		if existing != body {
			decoded, e := packing.Decode(existing, packing.MaxPlan)
			if e != nil || decoded != raw {
				return fmt.Errorf("stored daily plan disagrees with digest")
			}
		}
	}
	if legacy {
		result, err = tx.Exec(`UPDATE daily_runs SET plan_ref=?,plan_json='' WHERE order_date=? AND state='completed' AND plan_ref IS NULL AND plan_checksum=? AND target_commit_sha=? AND plan_json=?`, ref, date, sum, sha, raw)
	} else {
		result, err = tx.Exec(`INSERT INTO daily_runs(order_date,started_at,state,target_commit_sha,expected_count,plan_ref,plan_checksum) VALUES(?,?,'planning',?,?,?,?) ON CONFLICT(order_date) DO NOTHING`, date, s.Now(), sha, expected, ref, sum)
	}
	if err != nil {
		return err
	}
	n, err = result.RowsAffected()
	if err != nil || n == 0 {
		return err
	} // rollback também remove eventual blob órfão
	return tx.Commit()
}

// Mantém recibos e checksums. Nenhum dispatch pendente, em recuperação ou
// sem resultado durável participa da retirada do corpo de transporte.
func releaseQuery(dialect db.Dialect) string {
	// No SQLite o predicado externo state faria o planner varrer a fila
	// inteira para atualizar os 256 IDs. A própria instrução já é atômica.
	hint, guard := "", "state='acked' AND payload<>'' AND "
	if dialect == db.SQLite {
		hint, guard = " INDEXED BY idx_outbox_retained", ""
	}
	return "UPDATE execution_outbox SET payload='' WHERE " + guard + `id IN (
 SELECT o.id FROM execution_outbox o` + hint + ` JOIN execution_attempts a ON a.execution_id=o.execution_id
 WHERE o.state='acked' AND o.payload<>'' AND o.created_at<? AND a.state IN ('succeeded','failed')
 AND a.result_checksum<>'' AND a.finished_at>0 AND a.finished_at<?
 ORDER BY o.created_at,o.id LIMIT 256)`
}
func (s *Scheduler) releaseDelivered(before time.Time) error {
	return s.leaderExec(releaseQuery(s.db.Dialect()), before.UnixMilli(), before.UnixMilli())
}

// Migração online de no máximo uma diária concluída. Falha ou mudança da
// linha de origem conserva o plano inline, inclusive para banco legado.
func (s *Scheduler) compactOldPlan() error {
	var date, sha, sum, raw string
	err := s.db.QueryRow(`SELECT order_date,target_commit_sha,plan_checksum,plan_json FROM daily_runs
 WHERE plan_ref IS NULL AND state='completed' AND plan_checksum<>'' AND plan_json<>'' ORDER BY order_date LIMIT 1`).Scan(&date, &sha, &sum, &raw)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if sum != planDigest(date, sha, raw) {
		return fmt.Errorf("invalid legacy daily plan for %s", date)
	}
	return s.storePlan(date, sha, 0, raw, true)
}
