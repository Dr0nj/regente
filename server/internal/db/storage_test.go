package db

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestStorageUpgradeV35(t *testing.T) {
	for _, dialect := range []Dialect{SQLite, Postgres} {
		t.Run(string(dialect), func(t *testing.T) {
			d, _ := migrationTestDB(t, dialect)
			list := sqliteMigrations
			if dialect == Postgres {
				list = pgMigrations
			}
			if err := migrate(context.Background(), d, list[:34], 33, 34); err != nil {
				t.Fatal(err)
			}
			key := filepath.Join(t.TempDir(), "ledger.key")
			if err := d.EnableAudit(key, 100); err != nil {
				t.Fatal(err)
			}
			appendAuditRows(t, d, 3)
			if _, err := d.Exec("UPDATE audit_delivery SET acknowledged=1 WHERE seq<=2"); err != nil {
				t.Fatal(err)
			}
			before, err := d.AuditRecords(0, 10)
			if err != nil || len(before) != 3 {
				t.Fatal(err)
			}
			if err = Migrate(d); err != nil {
				t.Fatal(err)
			}
			if err = d.AuditObservation("example", strings.Repeat("verified", 100)); err != nil {
				t.Fatal(err)
			}
			if err = d.VerifyAudit(); err != nil {
				t.Fatal(err)
			}
			after, err := d.AuditRecords(0, 10)
			if err != nil || len(after) != 4 {
				t.Fatal(err)
			}
			for i, r := range before {
				if r != after[i] {
					t.Fatal("migração alterou registro assinado", i)
				}
			}
			assertCount(t, d, "SELECT COUNT(*) FROM audit_delivery WHERE acknowledged=0", 2)
			assertCount(t, d, "SELECT COUNT(*) FROM audit_delivery WHERE acknowledged=1", 2)
			if err = Migrate(d); err != nil {
				t.Fatal(err)
			}
			if err = d.VerifyAudit(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
