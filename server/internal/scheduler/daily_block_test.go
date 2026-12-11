package scheduler

import (
	"errors"
	"strings"
	"testing"
)

// VPS 2026-12-11: token do Git expirado pulava a daily a cada tick e a tela
// dizia só "No instance today". O bloqueio tem de ficar visível, contado, sem
// credencial, e sumir quando a etapa passa.
func TestDailyBlock_RecordsCountsRedactsAndClears(t *testing.T) {
	s := newTestScheduler(t)
	if s.DailyBlocked() != nil {
		t.Fatal("scheduler novo não pode nascer bloqueado")
	}
	err := errors.New("authentication required: https://dron:ghp_SEGREDO@github.com/x/y.git")
	s.noteDailyBlocked("2026-12-11", "git-sync", err)
	s.noteDailyBlocked("2026-12-11", "git-sync", err)

	b := s.DailyBlocked()
	if b == nil || b.OrderDate != "2026-12-11" || b.Stage != "git-sync" || b.Attempts != 2 {
		t.Fatalf("bloqueio esperado com 2 tentativas, veio %+v", b)
	}
	if strings.Contains(b.Reason, "ghp_SEGREDO") || strings.Contains(b.Reason, "dron:") {
		t.Fatalf("motivo vazou credencial: %q", b.Reason)
	}
	if !strings.Contains(b.Reason, "authentication required") {
		t.Fatalf("motivo perdeu a causa: %q", b.Reason)
	}

	// Outra causa na MESMA daily mantém o "desde" e segue contando.
	since := b.Since
	s.noteDailyBlocked("2026-12-11", "materialize", errors.New("disk full"))
	b = s.DailyBlocked()
	if b.Stage != "materialize" || b.Attempts != 3 || !b.Since.Equal(since) {
		t.Fatalf("troca de causa deveria preservar since/contagem: %+v", b)
	}

	// git-sync passou, mas o bloqueio atual é de materialize: continua.
	s.clearDailyBlocked("git-sync")
	if s.DailyBlocked() == nil {
		t.Fatal("limpar git-sync não pode apagar um bloqueio de materialize")
	}
	s.clearDailyBlocked("")
	if s.DailyBlocked() != nil {
		t.Fatal("daily aberta tem de limpar o bloqueio")
	}
}
