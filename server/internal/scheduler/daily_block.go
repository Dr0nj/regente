package scheduler

import (
	"log"
	"regexp"
	"sync"
	"time"
)

// DailyBlock — a daily de HOJE está devida mas não consegue abrir (2026-12-11).
//
// Visto ao vivo na VPS: o token do GitHub do workspace expirou, o dailySync
// falhava a cada tick de 2 s e a daily ficou 8 dias sem rodar. A tela só dizia
// "No instance today — the daily materializes jobs automatically", ou seja,
// mentia por omissão; o motivo existia apenas no journal (que o spam encheu).
// Agora o scheduler guarda o bloqueio, o /api/daily/status o expõe e o log sai
// uma vez por causa nova (e um lembrete a cada dailyBlockLogEvery).
type DailyBlock struct {
	OrderDate string    `json:"orderDate"`
	Stage     string    `json:"stage"` // "git-sync" | "materialize"
	Reason    string    `json:"reason"`
	Since     time.Time `json:"since"`
	LastAt    time.Time `json:"lastAt"`
	Attempts  int       `json:"attempts"`
}

const dailyBlockLogEvery = 10 * time.Minute

// credInURL — nunca devolver credencial embutida numa URL (https://user:tok@host).
var credInURL = regexp.MustCompile(`(?i)([a-z][a-z0-9+.-]*://)[^/@\s]+@`)

func redactDailyReason(msg string) string {
	return credInURL.ReplaceAllString(msg, "${1}***@")
}

type dailyBlockState struct {
	mu        sync.Mutex
	cur       *DailyBlock
	lastLogAt time.Time
}

// noteDailyBlocked registra uma tentativa recusada e decide se loga.
func (s *Scheduler) noteDailyBlocked(date, stage string, err error) {
	reason := redactDailyReason(err.Error())
	now := s.Now()
	st := &s.dailyBlock
	st.mu.Lock()
	b := st.cur
	isNew := b == nil || b.OrderDate != date || b.Stage != stage || b.Reason != reason
	if isNew {
		since := now
		attempts := 0
		if b != nil && b.OrderDate == date {
			since, attempts = b.Since, b.Attempts // mesma daily, outra causa: segue contando
		}
		b = &DailyBlock{OrderDate: date, Stage: stage, Reason: reason, Since: since, Attempts: attempts}
		st.cur = b
	}
	b.Attempts++
	b.LastAt = now
	shouldLog := isNew || now.Sub(st.lastLogAt) >= dailyBlockLogEvery
	if shouldLog {
		st.lastLogAt = now
	}
	attempts, since := b.Attempts, b.Since
	st.mu.Unlock()

	if !shouldLog {
		return
	}
	verb := "skipped"
	if stage == "materialize" {
		verb = "incomplete"
	}
	if isNew {
		log.Printf("[scheduler] daily %s %s (%s): %s", date, verb, stage, reason)
	} else {
		log.Printf("[scheduler] daily %s still %s (%s) since %s, %d attempts: %s",
			date, verb, stage, since.UTC().Format(time.RFC3339), attempts, reason)
	}
	if isNew && s.hub != nil {
		s.hub.BroadcastWeb("daily.changed", map[string]interface{}{"orderDate": date})
	}
}

// clearDailyBlocked — a etapa passou; a tela deixa de mostrar o bloqueio.
func (s *Scheduler) clearDailyBlocked(stage string) {
	st := &s.dailyBlock
	st.mu.Lock()
	had := st.cur != nil && (stage == "" || st.cur.Stage == stage)
	var date string
	if had {
		date = st.cur.OrderDate
		st.cur = nil
	}
	st.mu.Unlock()
	if had {
		log.Printf("[scheduler] daily %s unblocked", date)
		if s.hub != nil {
			s.hub.BroadcastWeb("daily.changed", map[string]interface{}{"orderDate": date})
		}
	}
}

// DailyBlocked — o bloqueio atual da daily, ou nil. Cópia: o chamador não
// enxerga mutações posteriores.
func (s *Scheduler) DailyBlocked() *DailyBlock {
	st := &s.dailyBlock
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.cur == nil {
		return nil
	}
	c := *st.cur
	return &c
}
