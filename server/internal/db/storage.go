package db

import "github.com/Dr0nj/regente-server/internal/packing"

// As linhas de entrega continuam obrigatórias na verificação integral.
// Somente o trabalho pendente precisa dos índices adicionais.
func schemaV35() string {
	return `CREATE TABLE daily_plan_blobs (digest TEXT PRIMARY KEY, body TEXT NOT NULL);
ALTER TABLE daily_runs ADD COLUMN plan_ref TEXT REFERENCES daily_plan_blobs(digest);
CREATE INDEX idx_daily_plan_ref ON daily_runs(plan_ref);
CREATE INDEX idx_delivery_open_seq ON audit_delivery(seq) WHERE acknowledged=0;
CREATE INDEX idx_delivery_open_category ON audit_delivery(category,seq) WHERE acknowledged=0;
CREATE INDEX idx_pending_effect_by_instance ON execution_effects(instance_id) WHERE state NOT IN ('done','cancelled');
CREATE INDEX idx_outbox_retained ON execution_outbox(created_at,id) WHERE state='acked' AND payload<>'';
DROP INDEX idx_audit_delivery_pending;
DROP INDEX audit_delivery_pending_category;`
}

// Descompacta apenas na fronteira do armazenamento, antes da verificação.
// Nunca interpreta bytes recebidos do coletor ou da rede como dados locais.
func scanAudit(row interface{ Scan(...any) error }, r *AuditRecord) error {
	if err := row.Scan(&r.Seq, &r.TS, &r.Previous, &r.Payload, &r.Hash, &r.Signature); err != nil {
		return err
	}
	raw, err := packing.Decode(r.Payload, MaxAuditPayloadBytes)
	if err != nil {
		return err
	}
	r.Payload = raw
	return nil
}

func schemaV36() string {
	return `CREATE INDEX instances_waiting_recovery ON instances(order_date,scheduled_at,id) WHERE status='WAITING';`
}

// O recibo é transacional com instance_events. Apenas o SQLite de arquivo
// precisa de uma fila independente do lock do banco principal.
func schemaV37(d Dialect) string {
	q := `CREATE TABLE instance_event_cursor (
 id INTEGER PRIMARY KEY CHECK(id=1),
 stream TEXT NOT NULL,
 delivered BIGINT NOT NULL CHECK(delivered>=0)
 );`
	if d == SQLite {
		q += `INSERT INTO instance_event_cursor(id,stream,delivered) VALUES(1,lower(hex(randomblob(16))),0);`
	}
	return q
}
