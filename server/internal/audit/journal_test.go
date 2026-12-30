package audit

import (
	"bytes"
	"encoding/json"
	"github.com/Dr0nj/regente-server/internal/db"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJournalSparseBoundary(t *testing.T) {
	d, err := db.Open(db.SQLite, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	d.Raw().SetMaxOpenConns(1)
	if err = db.Migrate(d); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	key := filepath.Join(dir, "signing.key")
	if err = d.EnableAudit(key, 5000); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < stride+7; i++ {
		if err = d.AuditObservation("test", "complete"); err != nil {
			t.Fatal(err)
		}
	}
	rs, err := d.AuditRecords(0, stride+7)
	if err != nil {
		t.Fatal(err)
	}
	public, err := os.ReadFile(key + ".pub")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "journal")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	enc := json.NewEncoder(f)
	for _, record := range rs {
		if err = enc.Encode(record); err != nil {
			t.Fatal(err)
		}
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	for _, pack := range []bool{false, true, false} {
		c, err := OpenJournal(path, string(public), strings.Repeat("t", 32), pack)
		if err != nil {
			t.Fatal(err)
		}
		if len(c.points) != 2 || !c.matches(rs[stride-2:]) || !c.matches(rs[stride+1:]) || c.matches([]db.AuditRecord{rs[2], rs[4]}) {
			t.Fatal("replay incorreto na troca de bloco")
		}
		if err = c.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestJournalUpgradeAndReplay(t *testing.T) {
	d, key := durableTestDB(t, db.SQLite)
	public, err := os.ReadFile(key + ".pub")
	if err != nil {
		t.Fatal(err)
	}
	token := strings.Repeat("t", 32)
	path := filepath.Join(t.TempDir(), "journal")
	open := func(pack bool) *Collector {
		c, e := OpenJournal(path, string(public), token, pack)
		if e != nil {
			t.Fatal(e)
		}
		return c
	}
	for i := 0; i < 10; i++ {
		if e := d.AuditObservation("test", strings.Repeat("compressible event ", 120)); e != nil {
			t.Fatal(e)
		}
	}
	var stored string
	if err = d.QueryRow("SELECT payload FROM security_audit WHERE seq=1").Scan(&stored); err != nil || !strings.HasPrefix(stored, "@z1:") {
		t.Fatal("payload sem compactação", err)
	}
	if err = d.VerifyAudit(); err != nil {
		t.Fatal(err)
	}
	records, err := d.AuditRecords(0, 10)
	if err != nil || len(records) != 10 {
		t.Fatal(err)
	}
	send := func(c *Collector, rs []db.AuditRecord, code int) {
		t.Helper()
		raw, e := json.Marshal(Batch{Records: rs})
		if e != nil {
			t.Fatal(e)
		}
		req := httptest.NewRequest("POST", "/", bytes.NewReader(raw))
		req.Header.Set("Content-Type", BatchContentType)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		c.ServeHTTP(w, req)
		if w.Code != code {
			t.Fatalf("status %d esperado %d", w.Code, code)
		}
		if code == http.StatusOK {
			var ack ACK
			if json.Unmarshal(w.Body.Bytes(), &ack) != nil || ack.Hash != rs[len(rs)-1].Hash || ack.Seq != rs[len(rs)-1].Seq {
				t.Fatal("recibo diferente")
			}
		}
	}
	plain := open(false)
	send(plain, records[:5], 200)
	head := plain.Checkpoint()
	plain.Close()
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	packed := open(true)
	if packed.Checkpoint() != head || !packed.packed {
		t.Fatal("conversão perdeu a cabeça")
	}
	send(packed, records[2:7], 200)
	send(packed, records[:2], 200)
	changed := records[3]
	changed.Payload += "x"
	send(packed, []db.AuditRecord{changed}, 409)
	packed.Close()
	packed = open(false)
	send(packed, records[5:], 200)
	send(packed, records[1:8], 200)
	if packed.Checkpoint().Hash != records[9].Hash {
		t.Fatal("replay alterou a cabeça")
	}
	packed.Close()
	data, err := os.ReadFile(path)
	if err != nil || len(data) >= len(original) {
		t.Fatal("sem redução", err)
	}
	damaged := bytes.Clone(data)
	damaged[len(damaged)-1] ^= 1
	invalid := bytes.Clone(original)
	invalid[bytes.Index(invalid, []byte("compressible"))] ^= 1
	for _, bad := range [][]byte{data[:len(data)-1], damaged, invalid, original[:len(original)-1]} {
		if err = os.WriteFile(path, bad, 0600); err != nil {
			t.Fatal(err)
		}
		if c, e := OpenJournal(path, string(public), token, true); e == nil {
			c.Close()
			t.Fatal("aceitou corrupção")
		}
		after, e := os.ReadFile(path)
		if e != nil || !bytes.Equal(after, bad) {
			t.Fatal("alterou a origem após falha")
		}
	}
	if _, err = d.Raw().Exec("UPDATE security_audit SET payload='@z1:AAAA' WHERE seq=4"); err != nil {
		t.Fatal(err)
	}
	if d.VerifyAudit() == nil {
		t.Fatal("aceitou payload inválido")
	}
}
