package db

import (
	"context"
	"sync"
	"time"

	"github.com/Dr0nj/regente-server/internal/telemetry"
)

// Um único escritor SQLite por configuração auditada, inclusive cópias com
// identidades distintas e ACK do exportador. A fila espera fora do pool.
// O lock do journal continua obrigatório (outros processos e conexões).
func (d *DB) reserveWriter(ctx context.Context) (func(), error) {
	gate := d.audit.writer
	start := time.Now()
	defer func() { telemetry.ObserveDuration(telemetry.SQLiteWait, time.Since(start)) }()
	select {
	case gate <- struct{}{}:
	default:
		timer := time.NewTimer(5 * time.Second)
		defer timer.Stop()
		select {
		case gate <- struct{}{}:
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-timer.C:
			telemetry.Count(telemetry.SQLiteTimeout, 1)
			return nil, ErrAuditUnavailable
		}
	}
	held := time.Now()
	return sync.OnceFunc(func() {
		<-gate
		telemetry.ObserveDuration(telemetry.SQLiteHold, time.Since(held))
	}), nil
}

func (t *Tx) releaseWriter() {
	if t.release != nil {
		t.release()
	}
}
func (t *Tx) Rollback() error {
	defer t.releaseWriter()
	return t.Tx.Rollback()
}
