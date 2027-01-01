package scheduler

import (
	"fmt"
	"sync"
	"testing"
)

// Aceite da spec: 10k emits concorrentes → todas as linhas no banco e a ordem
// POR INSTANCE preservada (ids crescentes na ordem de emissão de cada worker).
func TestEventQueue_10kConcorrentesSemPerdaEOrdemPorInstance(t *testing.T) {
	if testing.Short() {
		t.Skip("pulando teste de volume em -short")
	}
	s := newTestScheduler(t)
	if err := s.StartEventQueue(); err != nil {
		t.Fatal(err)
	}

	const workers, perWorker = 20, 500 // 10k no total; 1 instance por worker
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			inst := fmt.Sprintf("inst-%02d", w)
			for i := 0; i < perWorker; i++ {
				s.emitEvent(inst, "seq", "t", fmt.Sprintf("%05d", i))
			}
		}(w)
	}
	wg.Wait()
	s.Stop() // drena + flush final — depois disso TUDO tem que estar no banco

	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM instance_events WHERE kind='seq'`).Scan(&total); err != nil {
		t.Fatalf("count: %v", err)
	}
	if total != workers*perWorker {
		t.Fatalf("esperava %d eventos no banco, veio %d (perda!)", workers*perWorker, total)
	}

	// Ordem por instance: percorrendo por id crescente, o message (sequência do
	// worker) tem que ser estritamente crescente dentro de cada instance.
	rows, err := s.db.Query(`SELECT instance_id, message FROM instance_events WHERE kind='seq' ORDER BY id`)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()
	last := map[string]string{}
	for rows.Next() {
		var inst, msg string
		if rows.Scan(&inst, &msg) != nil {
			continue
		}
		if prev, ok := last[inst]; ok && msg <= prev {
			t.Fatalf("ordem violada em %s: %s veio depois de %s", inst, msg, prev)
		}
		last[inst] = msg
	}
}

// Fila desligada (default dos testes/modo external) = write síncrono imediato.
func TestEventQueue_DesligadaEhSincrona(t *testing.T) {
	s := newTestScheduler(t)
	s.emitEvent("solo-1", "sync", "t", "m")
	var n int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM instance_events WHERE kind='sync'`).Scan(&n)
	if n != 1 {
		t.Fatalf("sem fila o write deveria ser síncrono imediato, veio %d linhas", n)
	}
	if depth, active := s.EventQueueDepth(); active || depth != 0 {
		t.Fatalf("fila desligada deveria reportar active=false depth=0, veio %v %d", active, depth)
	}
}

// Lote estoura eventBatchMax → múltiplos INSERTs multi-values, nada some.
func TestEventQueue_LotesMultiplos(t *testing.T) {
	s := newTestScheduler(t)
	if err := s.StartEventQueue(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < eventBatchMax*2+1; i++ {
		s.emitEvent("lote-1", "lote", "t", fmt.Sprintf("%d", i))
	}
	s.Stop()
	var n int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM instance_events WHERE kind='lote'`).Scan(&n)
	if n != eventBatchMax*2+1 {
		t.Fatalf("contagem após múltiplos lotes: %d", n)
	}
}
