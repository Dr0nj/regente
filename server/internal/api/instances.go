package api

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Dr0nj/regente-server/internal/auth"
	"github.com/Dr0nj/regente-server/internal/businessclock"
	"github.com/Dr0nj/regente-server/internal/domain"
	"github.com/Dr0nj/regente-server/internal/scheduler"
	"github.com/go-chi/chi/v5"
)

type instanceRow struct {
	BusinessTime *businessclock.Calendar `json:"businessTime,omitempty"`
	ID           string                  `json:"id"`
	DefinitionID string                  `json:"definitionId"`
	Team         string                  `json:"team,omitempty"`
	OrderDate    string                  `json:"orderDate"`
	Status       string                  `json:"status"`
	ScheduledAt  time.Time               `json:"scheduledAt"`
	StartedAt    *time.Time              `json:"startedAt,omitempty"`
	FinishedAt   *time.Time              `json:"finishedAt,omitempty"`
	AgentID      string                  `json:"agentId,omitempty"`
	ExitCode     int                     `json:"exitCode,omitempty"`
	Output       string                  `json:"output,omitempty"`
	Forced       bool                    `json:"forced,omitempty"`
	// ForceMode — COMO a ordem foi forçada (schemaV15): "" = "Run Now" (bypass
	// total de uma instance existente, SEM marca visual — é só nudge de execução)
	// vs "order" = "Order Force" (ordem NOVA colocada na mão pelo operador →
	// selo 🖐 MANUAL no card). O front usa isto pra distinguir os dois: `forced`
	// sozinho não diferencia, e um Run Now numa daily não deve ganhar tag.
	ForceMode   string `json:"forceMode,omitempty"`
	CarriedFrom string `json:"carriedFrom,omitempty"` // ciclo de vida da daily: dia de origem se foi carregada da diária anterior.
	Confirmed   bool   `json:"confirmed,omitempty"`   // Control-M Confirm: operador liberou (job confirm:true).
	CycleRuns   int    `json:"cycleRuns,omitempty"`   // cyclic runtime: voltas OK completadas no dia.
	// DryRun CONGELADO na ordem (coluna dry_run, ver schemaV9). É a fonte da flag
	// "job roda sem fazer nada" (selo 👻GHOST) no Monitoring — deliberadamente NÃO
	// derivada da definition viva, senão ligar dryRun no Design reescreveria cards
	// de jobs já ordenados. Monitoring é imutável; só a próxima ordem reflete a def.
	DryRun bool `json:"dryRun,omitempty"`
	// HoldScope — origem do HOLD (schemaV14). "" = hold individual (liberável 1-a-1);
	// "folder" = segurado por uma pausa de folder (D-2), só o resume da folder libera.
	// O front usa isto para o cadeado (folder vs individual) e para bloquear o
	// Release individual de um job segurado pela folder.
	HoldScope string `json:"holdScope,omitempty"`
	// HeldFromStatus — status congelado pelo HOLD (schemaV16, hold geral): o hold
	// vale pra qualquer status não-RUNNING e o Release restaura ESTE status (não
	// WAITING cego). '' quando não-HELD ou hold legado (era WAITING). O front usa
	// pra rotular o Release ("volta a NOTOK") — o Delete só olha status=HELD.
	HeldFromStatus string `json:"heldFromStatus,omitempty"`
	// M1 (schemaV18) — Monitoring IMUTÁVEL: tudo que o card/lista/grafo exibem
	// vem CONGELADO da ordem (label/tipo/gates/condições), nunca da def viva.
	// Instances legadas sem backfill ficam com ''/vazio e o front cai na def
	// viva SÓ nesse caso.
	Label       string   `json:"label,omitempty"`
	JobType     string   `json:"jobType,omitempty"`
	ConfirmReq  bool     `json:"confirmReq,omitempty"`
	Environment string   `json:"environment,omitempty"`
	PinnedAgent string   `json:"pinnedAgent,omitempty"`
	CondsIn     []string `json:"condsIn,omitempty"`
	CondsOutAdd []string `json:"condsOutAdd,omitempty"`
	// F15 (schemaV19) — recursos/quotas congelados na ordem (nome→qtd). Entrada
	// do card WAIT RESOURCE; mesmo dado que o gate F15 lê do snapshot.
	Resources map[string]int `json:"resources,omitempty"`
	// CL (schemaV21) — lógica AND/OR congelada na ordem. Entrada das LINHAS OR do
	// grafo (CL-4); nil = sem lógica (linhas AND). Mesma foto que o gate avalia.
	CondLogic *domain.ConditionLogic `json:"condLogic,omitempty"`
}

const instanceCols = `id, definition_id, COALESCE(team,''), order_date, status, scheduled_at,
	started_at, finished_at,
	COALESCE(agent_id,''), COALESCE(exit_code,0), COALESCE(output,''), COALESCE(forced,0), COALESCE(force_mode,''),
	COALESCE(carried_from,''), COALESCE(confirmed,0), COALESCE(cycle_runs,0), COALESCE(dry_run,0),
	COALESCE(hold_scope,''), COALESCE(held_from_status,''),
	COALESCE(label,''), COALESCE(job_type,''), COALESCE(confirm_req,0),
	COALESCE(environment,''), COALESCE(pinned_agent,''), COALESCE(conds_in,''), COALESCE(conds_out_add,''),
	COALESCE(resources,''), COALESCE(cond_logic,''), COALESCE(definition_snapshot,'')`

// scanInstances materializa as linhas. CRÍTICO: propaga rows.Err() e qualquer
// erro de Scan em vez de engolir e devolver lista PARCIAL. Um erro de leitura no
// meio da iteração (ex.: SQLITE_BUSY sob rajada de writes) fazia Next() parar e
// o handler responder 200 com uma lista truncada — o cliente tratava isso como
// snapshot completo e apagava do board tudo que "faltou" (cards sumindo, só
// voltando com F5). Melhor falhar (o cliente preserva o estado atual em erro).
func scanInstances(rows *sql.Rows) ([]instanceRow, error) {
	out := []instanceRow{}
	for rows.Next() {
		var ir instanceRow
		var startedAt, finishedAt sql.NullTime
		var forcedInt, confirmedInt, dryRunInt, confirmReqInt int
		var condsIn, condsOutAdd, resources, condLogic, snapshot string
		if err := rows.Scan(
			&ir.ID, &ir.DefinitionID, &ir.Team, &ir.OrderDate, &ir.Status, &ir.ScheduledAt,
			&startedAt, &finishedAt,
			&ir.AgentID, &ir.ExitCode, &ir.Output, &forcedInt, &ir.ForceMode,
			&ir.CarriedFrom, &confirmedInt, &ir.CycleRuns, &dryRunInt, &ir.HoldScope, &ir.HeldFromStatus,
			&ir.Label, &ir.JobType, &confirmReqInt,
			&ir.Environment, &ir.PinnedAgent, &condsIn, &condsOutAdd, &resources, &condLogic, &snapshot,
		); err != nil {
			return nil, err
		}
		if startedAt.Valid {
			t := startedAt.Time
			ir.StartedAt = &t
		}
		if finishedAt.Valid {
			t := finishedAt.Time
			ir.FinishedAt = &t
		}
		ir.Forced = forcedInt == 1
		ir.Confirmed = confirmedInt == 1
		ir.DryRun = dryRunInt == 1
		ir.ConfirmReq = confirmReqInt == 1
		var temporal struct {
			BusinessTime *businessclock.Calendar `json:"_businessTime"`
		}
		_ = json.Unmarshal([]byte(snapshot), &temporal)
		ir.BusinessTime = temporal.BusinessTime
		ir.ScheduledAt = ir.ScheduledAt.UTC()
		ir.CondsIn = decodeConds(condsIn)
		ir.CondsOutAdd = decodeConds(condsOutAdd)
		ir.Resources = decodeResources(resources)
		ir.CondLogic = decodeCondLogic(condLogic)
		out = append(out, ir)
	}
	return out, rows.Err()
}

// decodeConds — coluna conds_* (” ou JSON array de strings) → slice ([] = nil,
// o omitempty do JSON esconde). Conteúdo inválido é tratado como vazio.
func decodeConds(raw string) []string {
	if raw == "" {
		return nil
	}
	var list []string
	if json.Unmarshal([]byte(raw), &list) != nil || len(list) == 0 {
		return nil
	}
	return list
}

// decodeResources — coluna resources (” ou JSON {nome:qtd}) → mapa (nil quando
// vazio; o omitempty do JSON esconde). Conteúdo inválido é tratado como vazio.
func decodeResources(raw string) map[string]int {
	if raw == "" {
		return nil
	}
	var m map[string]int
	if json.Unmarshal([]byte(raw), &m) != nil || len(m) == 0 {
		return nil
	}
	return m
}

// decodeCondLogic — coluna cond_logic (” ou JSON do domain.ConditionLogic) →
// *ConditionLogic (nil quando vazio/sem grupos; o omitempty esconde). Entrada das
// linhas OR do grafo (CL-4). Conteúdo inválido é tratado como sem lógica.
func decodeCondLogic(raw string) *domain.ConditionLogic {
	if raw == "" {
		return nil
	}
	var l domain.ConditionLogic
	if json.Unmarshal([]byte(raw), &l) != nil || len(l.Groups) == 0 {
		return nil
	}
	return &l
}

// instanceQuery — P2/escala: filtros server-side de /api/instances*. Tudo opcional
// menos a data. Permite filtrar/paginar/contar NO BANCO em vez de baixar o dia
// inteiro e filtrar no cliente (que não escala a 100k+).
type instanceQuery struct {
	date     string
	folder   string   // team exato (a "folder" do Control-M)
	statuses []string // OR entre status
	search   string   // LIKE em id / definition_id
}

// Método (e não função livre) só por causa do default de `date`: ele vem do
// relógio de NEGÓCIO do scheduler, que mora no server.
func (s *server) parseInstanceQuery(r *http.Request) instanceQuery {
	q := instanceQuery{
		date:   r.URL.Query().Get("date"),
		folder: r.URL.Query().Get("folder"),
		search: strings.TrimSpace(r.URL.Query().Get("q")),
	}
	if q.date == "" {
		// DAY-1 — default é a data de NEGÓCIO do server (vira no daily_at), nunca
		// s.cfg.Scheduler.Now(): o dia da tela e o dia que a daily materializou têm que ser o
		// MESMO, senão a ordem existe no banco e some do board.
		q.date = s.cfg.Scheduler.TodayDate()
	}
	if st := r.URL.Query().Get("status"); st != "" {
		for _, v := range strings.Split(st, ",") {
			if v = strings.TrimSpace(v); v != "" {
				q.statuses = append(q.statuses, v)
			}
		}
	}
	return q
}

// where monta o WHERE + args do filtro, já incorporando a restrição de RBAC por
// CONJUNTO de folders legíveis (não por linha). restrict=true + allowed vazio =
// "não vê nada" (1=0).
func (q instanceQuery) where(allowed []string, restrict bool) (string, []any) {
	clauses := []string{"order_date=?"}
	args := []any{q.date}
	if q.folder != "" {
		clauses = append(clauses, "team=?")
		args = append(args, q.folder)
	}
	if len(q.statuses) > 0 {
		clauses = append(clauses, "status IN ("+placeholders(len(q.statuses))+")")
		for _, st := range q.statuses {
			args = append(args, st)
		}
	}
	if q.search != "" {
		clauses = append(clauses, "(id LIKE ? OR definition_id LIKE ?)")
		like := "%" + q.search + "%"
		args = append(args, like, like)
	}
	if restrict {
		if len(allowed) == 0 {
			clauses = append(clauses, "1=0")
		} else {
			clauses = append(clauses, "team IN ("+placeholders(len(allowed))+")")
			for _, t := range allowed {
				args = append(args, t)
			}
		}
	}
	return strings.Join(clauses, " AND "), args
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func parseLimit(r *http.Request, def int) int {
	v := r.URL.Query().Get("limit")
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return def
	}
	if n > 5000 { // teto de segurança por request
		n = 5000
	}
	return n
}

// allowedTeams resolve, SEM O(N) por linha, quais folders o user pode ler nesta
// data. restrict=false → admin/sem-auth (sem filtro). restrict=true → o caller
// adiciona team IN(teams). Custo = O(folders distintas), não O(instances).
func (s *server) allowedTeams(r *http.Request, date string) (teams []string, restrict bool) {
	u, ok := auth.FromContext(r.Context())
	if !ok || u == nil || u.Role == auth.RoleAdmin {
		return nil, false
	}
	// Erro (query/iteração) é FAIL-CLOSED por construção: folders fora do set só
	// SOMEM da visão do usuário, nunca aparecem a mais — mas registra o porquê.
	var distinct []string
	if rows, err := s.cfg.DB.Query("SELECT DISTINCT team FROM instances WHERE order_date=?", date); err == nil {
		for rows.Next() {
			var t string
			if rows.Scan(&t) == nil && t != "" {
				distinct = append(distinct, t)
			}
		}
		if err := rows.Err(); err != nil {
			log.Printf("[api] allowedTeams: incomplete iteration (RBAC fail-closed): %v", err)
		}
		rows.Close()
	} else {
		log.Printf("[api] allowedTeams: query (RBAC fail-closed): %v", err)
	}
	readable, _ := auth.FilterReadableFolders(s.cfg.DB, u, distinct)
	return readable, true
}

// listInstances — GET /api/instances. Mantém o contrato (array) por compat, mas
// agora filtra/limita NO BANCO (folder, status, q, limit) e aplica RBAC por
// conjunto. Sem filtro/limit = comportamento de antes (dia inteiro).
func (s *server) listInstances(w http.ResponseWriter, r *http.Request) {
	q := s.parseInstanceQuery(r)
	allowed, restrict := s.allowedTeams(r, q.date)
	where, args := q.where(allowed, restrict)

	sqlStr := `SELECT ` + instanceCols + ` FROM instances WHERE ` + where + ` ORDER BY scheduled_at`
	if lim := parseLimit(r, 0); lim > 0 {
		sqlStr += " LIMIT ?"
		args = append(args, lim)
	}
	rows, err := s.cfg.DB.Query(sqlStr, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	list, err := scanInstances(rows)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, 200, list)
}

// instanceDetail — resposta de GET /api/instances/{id}: a linha do runtime +
// a AÇÃO CONGELADA NA ORDEM (definition_snapshot): label, jobType e actionConfig
// do momento em que a instance foi materializada. É o que o drawer do Monitoring
// mostra nas seções Action/Output — a mesma foto que o dispatch executa
// (defForInstance), não a def viva, que pode ter sido editada depois da ordem.
// Snapshot ausente (seed antigo) → campos vazios; o front cai na def de desenho.
// M1: Label/JobType agora vivem no próprio instanceRow (colunas congeladas
// schemaV18); o detalhe acrescenta a action E a DEF CONGELADA INTEIRA
// (definition_snapshot) — o drawer do Monitoring lê Schedule/Condições dela,
// não da def viva do Design (imutabilidade total). Payload só do detalhe (a
// lista de escala não carrega nada disso).
type instanceDetail struct {
	DurableExecution bool `json:"durableExecution"`
	instanceRow
	ActionConfig map[string]interface{} `json:"actionConfig,omitempty"`
	// SnapshotDef — a JobDefinition congelada na ordem (JSON cru do domain, que
	// o front consome como JobDefinition: mesmos json tags). Vazio em instance
	// legada sem snapshot (o drawer cai na def viva só nesse caso).
	SnapshotDef   json.RawMessage `json:"snapshotDef,omitempty"`
	SnapshotError string          `json:"snapshotError,omitempty"`
}

// getInstance — GET /api/instances/{id}. Detalhe de UMA instance, incluindo o
// que a lista deliberadamente NÃO carrega (payload de escala): a action do
// snapshot. RBAC igual ao list: folder ilegível responde 404 (não vaza existência).
func (s *server) getInstance(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	rows, err := s.cfg.DB.Query(`SELECT `+instanceCols+` FROM instances WHERE id=?`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	list, err := scanInstances(rows)
	rows.Close()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if len(list) == 0 {
		http.Error(w, "instance not found", http.StatusNotFound)
		return
	}
	det := instanceDetail{instanceRow: list[0], DurableExecution: s.cfg.RuntimePolicy.Durable()}

	if allowed, restrict := s.allowedTeams(r, det.OrderDate); restrict {
		ok := false
		for _, t := range allowed {
			if t == det.Team {
				ok = true
				break
			}
		}
		if !ok {
			http.Error(w, "instance not found", http.StatusNotFound)
			return
		}
	}

	var snap, checksum string
	_ = s.cfg.DB.QueryRow(`SELECT COALESCE(i.definition_snapshot,''),COALESCE(l.snapshot_checksum,'') FROM instances i LEFT JOIN daily_order_ledger l ON l.instance_id=i.id WHERE i.id=?`, id).Scan(&snap, &checksum)
	if reason := scheduler.OrderSnapshotError(det.DefinitionID, snap, checksum); reason != "" {
		det.SnapshotError = reason
	} else if snap != "" {
		var d domain.JobDefinition
		if json.Unmarshal([]byte(snap), &d) == nil {
			// Label/JobType já vêm das colunas congeladas (M1); reforço só p/
			// instance legada com snapshot mas sem backfill de coluna.
			if det.Label == "" {
				det.Label = d.Label
			}
			if det.JobType == "" {
				det.JobType = d.JobType
			}
			det.ActionConfig = d.Params
			det.SnapshotDef = json.RawMessage(snap) // def congelada inteira p/ Schedule/Deps
		}
	}
	writeJSON(w, 200, det)
}

// pageInstances — GET /api/instances/page. Paginação por CURSOR (keyset estável em
// scheduled_at,id). Resposta {items, nextCursor}; nextCursor vazio = fim. O cursor
// é opaco (o id da última linha); a comparação keyset usa subqueries por PK (sem
// re-bindar timestamp, dialect-safe). É o caminho de escala: o front carrega o
// working set em páginas em vez de baixar o dia inteiro.
func (s *server) pageInstances(w http.ResponseWriter, r *http.Request) {
	q := s.parseInstanceQuery(r)
	allowed, restrict := s.allowedTeams(r, q.date)
	where, args := q.where(allowed, restrict)
	limit := parseLimit(r, 500)
	if limit == 0 {
		limit = 500
	}
	if cur := r.URL.Query().Get("cursor"); cur != "" {
		where += ` AND (scheduled_at > (SELECT scheduled_at FROM instances WHERE id=?)
		           OR (scheduled_at = (SELECT scheduled_at FROM instances WHERE id=?) AND id > ?))`
		args = append(args, cur, cur, cur)
	}
	sqlStr := `SELECT ` + instanceCols + ` FROM instances WHERE ` + where + ` ORDER BY scheduled_at, id LIMIT ?`
	args = append(args, limit+1) // +1 para saber se há próxima página
	// offset opcional (UI-1): random-access pra sidebar virtualizada — um salto
	// de scrollbar pede a página N sem andar cursor a cursor. Ignorado quando há
	// cursor (keyset continua sendo o caminho barato do scroll sequencial).
	if off := r.URL.Query().Get("offset"); off != "" && r.URL.Query().Get("cursor") == "" {
		if n, err := strconv.Atoi(off); err == nil && n > 0 {
			sqlStr += ` OFFSET ?`
			args = append(args, n)
		}
	}
	rows, err := s.cfg.DB.Query(sqlStr, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	items, err := scanInstances(rows)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	next := ""
	if len(items) > limit {
		next = items[limit-1].ID
		items = items[:limit]
	}
	writeJSON(w, 200, map[string]any{"items": items, "nextCursor": next})
}

// summaryInstances — GET /api/instances/summary. Contadores agregados (GROUP BY),
// baratos mesmo com 1M instances (índice em order_date). {total, byStatus, byFolder}
// alimenta o dashboard sem baixar uma linha sequer. Respeita os mesmos filtros/RBAC.
func (s *server) summaryInstances(w http.ResponseWriter, r *http.Request) {
	q := s.parseInstanceQuery(r)
	allowed, restrict := s.allowedTeams(r, q.date)
	where, args := q.where(allowed, restrict)

	// Summary PARCIAL é pior que erro: `total` decide o modo da sidebar windowed
	// e os cards do dashboard — número torto silencioso desorienta o operador.
	// Qualquer falha (query ou iteração) responde 500; o cliente preserva o estado.
	byStatus := map[string]int{}
	total := 0
	rows, err := s.cfg.DB.Query(`SELECT status, COUNT(*) FROM instances WHERE `+where+` GROUP BY status`, args...)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	for rows.Next() {
		var st string
		var n int
		if rows.Scan(&st, &n) == nil {
			byStatus[st] = n
			total += n
		}
	}
	errIter := rows.Err()
	rows.Close()
	if errIter != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "row iteration: " + errIter.Error()})
		return
	}

	byFolder := map[string]int{}
	rows, err = s.cfg.DB.Query(`SELECT team, COUNT(*) FROM instances WHERE `+where+` GROUP BY team`, args...)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	for rows.Next() {
		var t string
		var n int
		if rows.Scan(&t, &n) == nil {
			byFolder[t] = n
		}
	}
	errIter = rows.Err()
	rows.Close()
	if errIter != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "row iteration: " + errIter.Error()})
		return
	}

	// pausedFolders — folders com pelo menos um job segurado por PAUSA DE FOLDER
	// (status HELD + hold_scope='folder', schemaV14). Alimenta o cadeado da folder
	// e o estado do botão pausar/retomar na sidebar do modo windowed (no modo local
	// o front deriva isso do holdScope das próprias instances). [] se nenhuma.
	pausedFolders := []string{}
	rows, err = s.cfg.DB.Query(
		`SELECT DISTINCT team FROM instances WHERE `+where+` AND status=? AND hold_scope='folder'`,
		append(args, string(domain.StatusHeld))...,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	for rows.Next() {
		var t string
		if rows.Scan(&t) == nil {
			pausedFolders = append(pausedFolders, t)
		}
	}
	errIter = rows.Err()
	rows.Close()
	if errIter != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "row iteration: " + errIter.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"date": q.date, "total": total, "byStatus": byStatus, "byFolder": byFolder, "pausedFolders": pausedFolders})
}

func (s *server) holdInstance(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !s.requireInstanceWrite(w, r, id) {
		return
	}
	if s.durableInstanceAction(w, r, id, "hold") {
		return
	}
	// Hold geral (schemaV16): segura QUALQUER status exceto RUNNING (a execução
	// já está no agente — não há o que segurar; cancele ou espere terminar) e o
	// próprio HELD (idempotente). held_from_status congela o status original —
	// o Release restaura ELE, não WAITING cego (que re-executaria um OK).
	// Hold individual: hold_scope='' (liberável 1-a-1). Distinto da pausa de
	// folder, que marca 'folder' e só sai no resume da folder (schemaV14).
	res, err := s.cfg.DB.Exec(
		`UPDATE instances SET held_from_status=status, status=?, hold_scope='' WHERE id=? AND status NOT IN (?,?)`,
		string(domain.StatusHeld), id, string(domain.StatusRunning), string(domain.StatusHeld))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var status string
		if err := s.cfg.DB.QueryRow(`SELECT status FROM instances WHERE id=?`, id).Scan(&status); err != nil {
			http.Error(w, "instance not found", http.StatusNotFound)
			return
		}
		if status == string(domain.StatusRunning) {
			http.Error(w, "a RUNNING job cannot be held — cancel it or wait for it to finish", http.StatusConflict)
			return
		}
		// Já estava HELD: no-op idempotente (ecoa o estado atual).
		writeJSON(w, 200, map[string]string{"id": id, "status": status})
		return
	}
	// heldFromStatus no broadcast: o payload parcial do WS é o que o espelho do
	// front aplica NA HORA (o refresh de cauda reconcilia depois) — sem ele o
	// rótulo "Release (volta a X)" só apareceria no próximo refresh cheio.
	var heldFrom string
	_ = s.cfg.DB.QueryRow(`SELECT COALESCE(held_from_status,'') FROM instances WHERE id=?`, id).Scan(&heldFrom)
	s.cfg.Scheduler.EmitEvent(id, "held", "operator", "")
	s.broadcastWeb("instance.changed", map[string]any{"id": id, "status": string(domain.StatusHeld), "holdScope": "", "heldFromStatus": heldFrom})
	writeJSON(w, 200, map[string]string{"id": id, "status": string(domain.StatusHeld)})
}

// releaseSQL — Release/Resume restauram o status congelado pelo hold
// (held_from_status, schemaV16); ” = hold legado (pré-migração), cai em
// WAITING como sempre foi. Compartilhado pelo release individual, bulk e
// resume de folder — os três só divergem no WHERE (escopo).
const releaseSQL = `UPDATE instances
	SET status = CASE WHEN COALESCE(held_from_status,'')='' THEN 'WAITING' ELSE held_from_status END,
	    held_from_status='', hold_scope=''`

func (s *server) releaseInstance(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !s.requireInstanceWrite(w, r, id) {
		return
	}
	if s.durableInstanceAction(w, r, id, "release") {
		return
	}
	// Um job segurado por uma PAUSA DE FOLDER (hold_scope='folder') NÃO pode ser
	// liberado individualmente — só o resume da folder inteira destrava (paridade
	// Control-M "Hold folder" ⇒ "Release folder"). O Release individual só age em
	// holds individuais (hold_scope=''). O front já esconde o botão nesse caso;
	// este 409 é a rede de segurança do servidor (idempotente/atômico).
	res, err := s.cfg.DB.Exec(releaseSQL+` WHERE id=? AND status=? AND hold_scope=''`,
		id, string(domain.StatusHeld))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// Nada liberado: ou já não estava em hold individual, ou está segurado pela
		// folder. Distingue os dois pra dar um erro claro (o não-hold é idempotente).
		var status, scope string
		_ = s.cfg.DB.QueryRow(`SELECT status, COALESCE(hold_scope,'') FROM instances WHERE id=?`, id).Scan(&status, &scope)
		if status == string(domain.StatusHeld) && scope == "folder" {
			http.Error(w, "job held by a folder pause — release it through the folder (Release folder), not individually", http.StatusConflict)
			return
		}
	}
	// O status restaurado depende do que o hold congelou — lê o resultado real.
	status := string(domain.StatusWaiting)
	_ = s.cfg.DB.QueryRow(`SELECT status FROM instances WHERE id=?`, id).Scan(&status)
	s.cfg.Scheduler.EmitEvent(id, "released", "operator", "")
	s.broadcastWeb("instance.changed", map[string]any{"id": id, "status": status, "holdScope": "", "heldFromStatus": ""})
	writeJSON(w, 200, map[string]string{"id": id, "status": status})
}

// deleteInstance — Control-M "Delete job": remove a ordem da tela (e do state
// store). SÓ vale para job em HOLD — como RUNNING não é segurável, um job em
// execução nunca é deletável; qualquer outro status vira deletável passando
// pelo hold primeiro (o fluxo do usuário: Hold → Delete). O POOL de condições
// fica intacto: condições que a instance adicionou/removeu em términos OK já
// aconteceram (deletar a ordem não desfaz história); um WAITING deletado nunca
// aplicou saídas. Os instance_events morrem junto (mesmo padrão do archiveGC).
func (s *server) deleteInstance(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !s.requireInstanceWrite(w, r, id) {
		return
	}
	if s.durableInstanceAction(w, r, id, "delete") {
		return
	}
	scope, err := s.instanceWebScope(id)
	if err != nil {
		http.Error(w, "Unable to resolve event scope", http.StatusInternalServerError)
		return
	}
	var status string
	if err := s.cfg.DB.QueryRow(`SELECT status FROM instances WHERE id=?`, id).Scan(&status); err != nil {
		http.Error(w, "instance not found", http.StatusNotFound)
		return
	}
	if status != string(domain.StatusHeld) {
		http.Error(w, "delete requires the job to be on HOLD (hold it first; RUNNING is not deletable)", http.StatusConflict)
		return
	}
	if _, err := s.cfg.DB.Exec(`DELETE FROM instance_events WHERE instance_id=?`, id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// OL-1 — o sysout (instance_output) morre junto com a ordem, como os events.
	if _, err := s.cfg.DB.Exec(`DELETE FROM instance_output WHERE instance_id=?`, id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res, err := s.cfg.DB.Exec(`DELETE FROM instances WHERE id=? AND status=?`, id, string(domain.StatusHeld))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		http.Error(w, "the instance changed state during the delete — reload", http.StatusConflict)
		return
	}
	go s.cfg.Scheduler.Tick()
	s.broadcastWeb("instance.deleted", map[string]any{"id": id, "_scope": scope})
	writeJSON(w, 200, map[string]string{"id": id, "status": "deleted"})
}

// cancelInstance — POST /instances/{id}/cancel. O que "cancelar" faz depende do
// status (ver Scheduler.Cancel): RUNNING é MORTO (sinal de kill ao agente aborta
// o processo) e finaliza NOTOK sem retry; WAITING/HELD viram CANCELLED. O Skip e
// o bulk-cancel também caem aqui.
func (s *server) cancelInstance(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !s.requireInstanceWrite(w, r, id) {
		return
	}
	if s.durableInstanceAction(w, r, id, "cancel") {
		return
	}
	status, err := s.cfg.Scheduler.Cancel(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	writeJSON(w, 200, map[string]string{"id": id, "status": string(status)})
}

// confirmInstance — Control-M "Confirm": libera um job definido com
// confirm:true (gate WAIT_CONFIRM). Vale para WAITING e HELD (confirmar um job
// em hold conta; ele roda quando for liberado). Cutuca o tick — confirmou,
// disparou.
func (s *server) confirmInstance(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !s.requireInstanceWrite(w, r, id) {
		return
	}
	if s.durableInstanceAction(w, r, id, "confirm") {
		return
	}
	res, err := s.cfg.DB.Exec(`UPDATE instances SET confirmed=1 WHERE id=? AND status IN (?,?)`,
		id, string(domain.StatusWaiting), string(domain.StatusHeld))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		http.Error(w, "instance not found or not in WAITING/HELD", http.StatusBadRequest)
		return
	}
	s.cfg.Scheduler.EmitEvent(id, "confirmed", "operator", "")
	var status string
	_ = s.cfg.DB.QueryRow(`SELECT status FROM instances WHERE id=?`, id).Scan(&status)
	s.broadcastWeb("instance.changed", map[string]interface{}{"id": id, "status": status, "confirmed": true})
	go s.cfg.Scheduler.Tick()
	writeJSON(w, 200, map[string]interface{}{"id": id, "status": status, "confirmed": true})
}

func (s *server) rerunInstance(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !s.requireInstanceWrite(w, r, id) {
		return
	}
	if s.durableInstanceAction(w, r, id, "rerun") {
		return
	}
	// Modelo único de condições: rerun NÃO toca o pool — o gate re-avalia o que
	// EXISTE. Rerun após OK espera de novo (o próprio OK consumiu a condição de
	// entrada via OutRemove); rerun após NOTOK roda direto (falha não consome,
	// a condição segue no pool).
	//
	// BUG-2: `confirmed` SOBREVIVE ao rerun — um job que já passou pelo gate
	// Confirm não volta pro CONFIRM ao ser re-rodado; ele re-entra direto no
	// gating normal (deps/janela). Quem nunca confirmou segue exigindo Confirm.
	//
	// O bypass do Run Now NÃO é pegajoso: rerun de instance com forced=1 e
	// force_mode='' volta ao gating normal (senão o rerun re-dispara na hora,
	// ignorando WAIT COND — quer bypass de novo? Run Now de novo). A cópia de
	// Order Force (mode='order') mantém o forced: ela nunca teve janela real.
	_, err := s.cfg.DB.Exec(
		`UPDATE instances SET status=?, started_at=NULL, finished_at=NULL, exit_code=NULL, output=NULL,
		        held_from_status='',
		        forced = CASE WHEN COALESCE(force_mode,'')='' THEN 0 ELSE forced END
		 WHERE id=?`,
		string(domain.StatusWaiting), id,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.cfg.Scheduler.EmitEvent(id, "rerun", "operator", "reset to WAITING")
	// Ciclo de vida do alerta: o operador agiu no job → marca alertas como tratados.
	s.markAlertsHandled(id, "rerun")
	s.broadcastWeb("instance.changed", map[string]string{"id": id, "status": string(domain.StatusWaiting)})
	// BUG-10/11: rerun com os gates já satisfeitos (ex.: horário que já passou)
	// entra NA HORA — cutuca o tick em vez de esperar o próximo ciclo.
	go s.cfg.Scheduler.Tick()
	writeJSON(w, 200, map[string]string{"id": id, "status": string(domain.StatusWaiting)})
}

// setOKInstance — Control-M "Set OK": flip NOTOK/CANCELLED -> OK,
// destrava sucessores on-success.
func (s *server) setOKInstance(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !s.requireInstanceWrite(w, r, id) {
		return
	}
	if s.durableInstanceAction(w, r, id, "set-ok") {
		return
	}
	if err := s.cfg.Scheduler.SetOK(id); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// Ciclo de vida do alerta: set OK trata os alertas pendentes do job.
	s.markAlertsHandled(id, "set_ok")
	// BUG-4/10: o Set OK materializa evento/conditions pros dependentes — cutuca
	// o tick pra eles entrarem na hora, sem esperar o próximo ciclo.
	go s.cfg.Scheduler.Tick()
	writeJSON(w, 200, map[string]string{"id": id, "status": string(domain.StatusOK)})
}

func (s *server) runDaily(w http.ResponseWriter, r *http.Request) {
	if err := s.cfg.Scheduler.BusinessCalendar().Validate(); err != nil {
		writeJSON(w, 409, map[string]string{"error": err.Error()})
		return
	}
	s.materializeDailyResponse(w, s.cfg.Scheduler.TodayDate())
}
func (s *server) resumeDaily(w http.ResponseWriter, r *http.Request) {
	var body struct {
		OrderDate string `json:"orderDate"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		http.Error(w, "orderDate is required", 400)
		return
	}
	run, err := s.cfg.Scheduler.DailyRun(body.OrderDate)
	if err != nil {
		http.Error(w, "Daily not found", 404)
		return
	}
	if run.State == "legacy" {
		http.Error(w, "Legacy daily has no frozen plan; it cannot be resumed", http.StatusConflict)
		return
	}
	s.materializeDailyResponse(w, body.OrderDate)
}
func (s *server) materializeDailyResponse(w http.ResponseWriter, date string) {
	run, created, err := s.cfg.Scheduler.MaterializeDaily(date)
	resp := map[string]interface{}{"orderDate": date, "created": created, "run": run}
	code := 200
	if err != nil {
		resp["error"] = err.Error()
		code = 409
	}
	writeJSON(w, code, resp)
}

// dailyStatus — estado da daily pelo relógio de NEGÓCIO do servidor: última
// execução (daily_runs) + horário (settings.daily_at) + timezone (E1,
// settings.daily_timezone; "" = relógio local do server). É a fonte da verdade
// do rodapé do Monitoring — o front NÃO persiste mais isso em localStorage em
// server mode.
func (s *server) dailyStatus(w http.ResponseWriter, r *http.Request) {
	if err := s.cfg.Scheduler.BusinessCalendar().Validate(); err != nil {
		writeJSON(w, 409, map[string]string{"error": err.Error()})
		return
	}
	var lastDate string
	var lastAt sql.NullTime
	_ = s.cfg.DB.QueryRow(
		`SELECT order_date, started_at FROM daily_runs WHERE state IN ('completed','legacy') ORDER BY order_date DESC LIMIT 1`,
	).Scan(&lastDate, &lastAt)
	run, runErr := s.cfg.Scheduler.DailyRun(s.cfg.Scheduler.TodayDate())
	if runErr != nil && runErr != sql.ErrNoRows {
		http.Error(w, "Unable to read daily state", 500)
		return
	}
	pending, pendingErr := s.cfg.Scheduler.PendingDaily()
	if pendingErr != nil && pendingErr != sql.ErrNoRows {
		http.Error(w, "Unable to read pending daily", 500)
		return
	}
	tzName, _ := s.cfg.Scheduler.DailyTimezone()
	now := s.cfg.Scheduler.NowLocal()
	resp := map[string]interface{}{
		// DAY-1 — a data de NEGÓCIO (vira no daily_at). É daqui que a SPA aprende
		// que dia é "hoje"; ela NÃO calcula mais pelo relógio do browser.
		"orderDate":   s.cfg.Scheduler.TodayDate(),
		"dailyAt":     s.cfg.Scheduler.DailyAt(),
		"timezone":    tzName,
		"lastRunDate": lastDate,
		"run":         run,
		"pending":     pending,
		"serverNow":   now.Format(time.RFC3339),
	}
	// blocked — a daily de hoje está devida mas falha ao abrir (ex.: token do
	// Git expirado). Sem isto a tela dizia "materializa sozinha" e escondia o motivo.
	if b := s.cfg.Scheduler.DailyBlocked(); b != nil {
		resp["blocked"] = b
	}
	// lateStart no rodapé do Monitoring (só quando há daily): reusa a fonte única
	// de pontualidade (mesma flag do /api/daily/report), sem os counts.
	if lastAt.Valid {
		resp["lastRunAt"] = lastAt.Time.Format(time.RFC3339)
		resp["lateStart"] = s.cfg.Scheduler.IsDailyLate(lastDate, lastAt.Time)
	}
	writeJSON(w, 200, resp)
}

// dailyReport — E5: relatório/SLO da daily (o que rodou, o que falhou, atraso).
// Default = a diária de HOJE na timezone de negócio. Fonte do card compacto do
// Monitoring e do push opcional (daily_report_channels).
func (s *server) dailyReport(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if date == "" {
		date = s.cfg.Scheduler.TodayDate()
	}
	rep, err := s.cfg.Scheduler.BuildDailyReport(date)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, 200, rep)
}

// dryRunDaily — Diferencial "simular a daily de uma data futura SEM materializar":
// quem roda, quem espera (depois de quem) e quem nunca dispara (e por quê). Default
// date = amanhã. Não toca o banco.
func (s *server) dryRunDaily(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if date == "" {
		// "amanhã" = a PRÓXIMA diária (DAY-1), não now+24h.
		date = scheduler.AddDays(s.cfg.Scheduler.TodayDate(), 1)
	}
	dr, err := s.cfg.Scheduler.DryRun(date)
	if err != nil {
		http.Error(w, "invalid date (use YYYY-MM-DD)", http.StatusBadRequest)
		return
	}
	writeJSON(w, 200, dr)
}

// diffDaily — Diferencial "o que mudou entre duas diárias?". Default: to=hoje,
// from=a diária anterior. ?folder= escopa a uma folder/team. Lê só os snapshots
// congelados (DNA Git-native) — diff exato, sem reprocessar Git.
func (s *server) diffDaily(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	to := q.Get("to")
	if to == "" {
		to = s.cfg.Scheduler.TodayDate() // DAY-1: a diária corrente, não o dia do relógio
	}
	from := q.Get("from")
	if from == "" {
		from = s.cfg.Scheduler.PrevDailyDate(to)
	}
	if from == "" {
		http.Error(w, "no previous daily to compare against (pass ?from=YYYY-MM-DD)", http.StatusBadRequest)
		return
	}
	diff, err := s.cfg.Scheduler.DiffDaily(from, to, q.Get("folder"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, 200, diff)
}

// schedulerTick — Fase 1 (serverless): dispara um ciclo de scheduling sob
// demanda. Pensado para -scheduler=external, onde um cron externo (Cloud
// Scheduler, k8s CronJob, GitHub Actions) bate aqui em vez do ticker interno.
// Idempotente e leader-guarded; seguro chamar com frequência.
func (s *server) schedulerTick(w http.ResponseWriter, r *http.Request) {
	s.cfg.Scheduler.Tick()
	writeJSON(w, 200, map[string]interface{}{"ok": true, "at": s.cfg.Scheduler.Now().UTC().Format(time.RFC3339)})
}

// schedulerDaily — ARCH-5: gatilho de daily DEDICADO. Materializa a diária de
// hoje se devida (idempotente, leader-guarded), SEM rodar o ciclo de dispatch.
// Pensado para um cron DIÁRIO separado do tick de alta frequência — no modo
// serverless você aponta um cron de minutos em /scheduler/tick (dispatch) e um
// cron diário aqui (materialização), em vez de cada tick checar a daily.
func (s *server) schedulerDaily(w http.ResponseWriter, r *http.Request) {
	s.cfg.Scheduler.RunDailyIfDue()
	writeJSON(w, 200, map[string]interface{}{
		"ok": true, "orderDate": s.cfg.Scheduler.TodayDate(), "at": s.cfg.Scheduler.Now().UTC().Format(time.RFC3339),
	})
}

func (s *server) forceOrder(w http.ResponseWriter, r *http.Request) {
	defID := chi.URLParam(r, "id")
	// F11.10b — precisa de write na folder da definition.
	def, found, err := s.cfg.Store.DefinitionContext(r.Context(), defID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !found || def.Team == "" {
		http.Error(w, "definition not found", http.StatusNotFound)
		return
	}
	if !s.requireFolderWrite(w, r, def.Team) {
		return
	}
	id, err := s.cfg.Scheduler.ForceOrder(defID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, 200, map[string]string{"instanceId": id})
}

// forceRunInstance — "Run Now" sobre a instance EXISTENTE (Control-M "Force"
// aplicado a uma ordem já materializada, não um novo Order Force). Marca a
// instância WAITING/HELD como forced=1 e reagenda para agora; o tick (ramo
// forced) então bypassa janela/deps/conditions/recursos. NÃO bypassa agente
// indisponível nem o gate Confirm — mesma semântica do force-order. O job que
// sofre a ação é o MESMO (preserva o snapshot imutável da ordem); nenhuma nova
// instance é criada.
func (s *server) forceRunInstance(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !s.requireInstanceWrite(w, r, id) {
		return
	}
	if s.durableInstanceAction(w, r, id, "force") {
		return
	}
	// BUG-1: force_mode='' explícito — um Run Now sobre uma cópia criada por
	// "Order Force" (force_mode='order', que RESPEITA os gates de runtime e pode
	// estar presa em WAIT EVENT) converte a instance pro modo bypass TOTAL. Sem
	// isso o ramo forced do tick (`ForceMode != order`) nunca ativava e o job
	// continuava aguardando evento mesmo depois do Run Now.
	res, err := s.cfg.DB.Exec(
		`UPDATE instances SET status=?, forced=1, force_mode='', held_from_status='', scheduled_at=? WHERE id=? AND status IN (?,?)`,
		string(domain.StatusWaiting), s.cfg.Scheduler.Now(), id,
		string(domain.StatusWaiting), string(domain.StatusHeld),
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		http.Error(w, "instance not found or not in WAITING/HELD", http.StatusBadRequest)
		return
	}
	s.cfg.Scheduler.EmitEvent(id, "force-ordered", "operator", "run now — bypasses window/deps/conditions/resources")
	s.broadcastWeb("instance.changed", map[string]interface{}{"id": id, "status": string(domain.StatusWaiting), "forced": true})
	// Cutuca o tick (leader-gated) pra despachar já, sem esperar o ciclo de 2s.
	go s.cfg.Scheduler.Tick()
	writeJSON(w, 200, map[string]interface{}{"id": id, "status": string(domain.StatusWaiting), "forced": true})
}

type instanceEvent struct {
	ID         int64     `json:"id"`
	InstanceID string    `json:"instanceId"`
	TS         time.Time `json:"ts"`
	Kind       string    `json:"kind"`
	Actor      string    `json:"actor,omitempty"`
	Message    string    `json:"message,omitempty"`
}

// explainInstance — Diferencial "por que esse job não rodou?": expõe, por
// instance, o gating que o scheduler já computa (janela · deps · conditions ·
// recursos) via a FONTE ÚNICA gateInstance. Determinístico (sem IA); o futuro
// tool MCP explain_job() chama exatamente isto.
func (s *server) explainInstance(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	ex, err := s.cfg.Scheduler.Explain(id)
	if err != nil {
		http.Error(w, "instance not found", http.StatusNotFound)
		return
	}
	writeJSON(w, 200, ex)
}

// blastRadius — Diferencial "se eu cancelar/segurar este job AGORA, qual o
// impacto?": jobs downstream que deixam de rodar (cascata), SLAs em risco e times
// afetados. Percorre o grafo de deps a partir do alvo, visitando só o raio.
func (s *server) blastRadius(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	br, err := s.cfg.Scheduler.BlastRadius(id)
	if err != nil {
		http.Error(w, "instance not found", http.StatusNotFound)
		return
	}
	writeJSON(w, 200, br)
}

// neighborhood — Diferencial "grafo local do job": ancestrais (de quem depende) e
// descendentes (quem depende dele) até `radius` saltos, com status por instance.
// Contexto de vizinhança antes de agir. Read-only.
func (s *server) neighborhood(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	radius := 1
	if v := r.URL.Query().Get("radius"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			radius = n
		}
	}
	nb, err := s.cfg.Scheduler.Neighborhood(id, radius)
	if err != nil {
		http.Error(w, "instance not found", http.StatusNotFound)
		return
	}
	writeJSON(w, 200, nb)
}

// rca — Diferencial "causa raiz": sobe a cadeia de upstreams falhos e aponta o job
// que falhou por conta própria e derrubou o resto. Read-only.
func (s *server) rca(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	res, err := s.cfg.Scheduler.RCA(id)
	if err != nil {
		http.Error(w, "instance not found", http.StatusNotFound)
		return
	}
	writeJSON(w, 200, res)
}

func (s *server) listInstanceEvents(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	// OL-2 — a aba Logs mostra o jornal de AGENDAMENTO; o sysout legado gravado
	// como kind=output (antes da OL-1) fica de fora por default. ?include=output
	// traz de volta pra runs históricas.
	where := "instance_id=?"
	if !includesOutput(r) {
		where += " AND kind != 'output'"
	}
	rows, err := s.cfg.DB.Query(
		`SELECT id, instance_id, ts, kind, COALESCE(actor,''), COALESCE(message,'')
		 FROM instance_events WHERE `+where+` ORDER BY id DESC`,
		id,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	out := []instanceEvent{}
	for rows.Next() {
		var e instanceEvent
		if err := rows.Scan(&e.ID, &e.InstanceID, &e.TS, &e.Kind, &e.Actor, &e.Message); err != nil {
			continue
		}
		out = append(out, e)
	}
	if !rowsOK(w, rows) {
		return
	}
	writeJSON(w, 200, out)
}
