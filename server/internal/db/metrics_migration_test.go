package db

import (
	"context"
	"testing"
)

func TestMetricsUpgradePreservesDeliveryHistory(t *testing.T) {
	for _, dialect := range []Dialect{SQLite, Postgres} {
		t.Run(string(dialect), func(t *testing.T) {
			d, _ := migrationTestDB(t, dialect)
			migs := sqliteMigrations
			if dialect == Postgres {
				migs = pgMigrations
			}
			if err := migrate(context.Background(), d, migs[:37], 37, 37); err != nil {
				t.Fatal(err)
			}
			for _, q := range []string{
				"INSERT INTO machine_principals(agent_id,environment,capabilities) VALUES('worker','','COMMAND,EXECUTION_V2')",
				"INSERT INTO instances(id,definition_id,order_date,status,scheduled_at) VALUES('source','job','2026-09-30','UNCERTAIN',CURRENT_TIMESTAMP)",
				"INSERT INTO lab_orders(id,source_instance_id,request_key,snapshot,snapshot_checksum,environment,state,current_execution,created_at,runtime) VALUES('order','source','runtime','{}','fixture','','uncertain','attempt',0,1)",
				"INSERT INTO execution_attempts(execution_id,order_id,attempt,fence,agent_id,request_key,intent,state,created_at) VALUES('attempt','order',1,1,'worker','start','start','uncertain',0)",
				"INSERT INTO execution_outbox(id,execution_id,kind,state,payload,deliveries,created_at) VALUES('d','attempt','dispatch','acked','',3,0),('c','attempt','cancel','leased','{}',2,1)",
			} {
				if _, err := d.Exec(q); err != nil {
					t.Fatal(err)
				}
			}
			for range 2 {
				if err := Migrate(d); err != nil {
					t.Fatal(err)
				}
				var total, raw int64
				if err := d.QueryRow("SELECT deliveries,(SELECT SUM(deliveries) FROM execution_outbox) FROM execution_delivery_total WHERE id=1").Scan(&total, &raw); err != nil || total != 5 || total != raw {
					t.Fatal(total, raw, err)
				}
			}
		})
	}
}
