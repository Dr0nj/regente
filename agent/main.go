// regente-agent — braço executor local.
//
// Conecta ao regente-server via WebSocket (conexão outbound), anuncia
// capabilities (COMMAND, REST, ...), recebe mensagens "dispatch" com
// um JobInstance e executa localmente. Devolve o resultado via mensagem
// "result" na mesma conexão.
//
// Uso:
//
//	regente-agent -server ws://localhost:8080/ws/agent -token rgta_example -id agent-macbook
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Dr0nj/regente-agent/journal"
	"github.com/Dr0nj/regente-agent/security"
	"github.com/gorilla/websocket"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"github.com/tetratelabs/wazero/sys"
)

// agentVersion — versão reportada na tela de Agentes (handshake). processStarted
// marca o início do processo, pra calcular uptime no servidor/UI.
var agentVersion = "dev"

var processStarted = time.Now()

// runRegistry rastreia as execuções EM ANDAMENTO por instanceId para que um
// frame "cancel" (chega pelo MESMO canal do dispatch) consiga ABORTAR o processo
// em execução: cada dispatch registra a cancelFunc do seu context.Context; o
// cancel a invoca e o exec.CommandContext derruba o processo. O resultado que o
// runner devolver vira falha, mas o servidor já finalizou a instance como NOTOK
// (o resultado tardio é ignorado lá). Compartilhado pelos 3 transportes.
type runRegistry struct {
	mu     sync.Mutex
	cancel map[string]context.CancelFunc
}

var running = &runRegistry{cancel: map[string]context.CancelFunc{}}

func (r *runRegistry) add(id string, c context.CancelFunc) {
	if id == "" {
		return
	}
	r.mu.Lock()
	r.cancel[id] = c
	r.mu.Unlock()
}

func (r *runRegistry) remove(id string) {
	r.mu.Lock()
	delete(r.cancel, id)
	r.mu.Unlock()
}

// kill aborta a execução da instance (no-op se já terminou/nunca existiu).
func (r *runRegistry) kill(id string) {
	r.mu.Lock()
	c := r.cancel[id]
	r.mu.Unlock()
	if c != nil {
		c()
	}
}

func main() {
	var (
		server    = flag.String("server", "ws://localhost:8080/ws/agent", "regente-server WebSocket URL")
		token     = flag.String("token", envOr("REGENTE_TOKEN", ""), "Agent token created in Settings > Agents")
		agentID   = flag.String("id", hostnameOr("agent-local"), "Agent ID (unique)")
		caps      = flag.String("caps", "COMMAND,SCRIPT,HTTP,REST,WASM,DATABASE,FILE_WATCH,FILE_TRANSFER,MFT", "Comma-separated capabilities advertised")
		agentEnv  = flag.String("env", envOr("REGENTE_AGENT_ENV", ""), "Deprecated legacy label; ignored for routing")
		transport = flag.String("transport", envOr("REGENTE_AGENT_TRANSPORT", "ws"), "Transport: v2 (durable journal) | ws (WebSocket) | http (long-poll) | sse (Server-Sent Events, immediate push) — the last two are serverless-friendly")
	)
	tokenFile := flag.String("token-file", "", "Protected file containing the machine credential")
	journalPath := flag.String("journal", envOr("REGENTE_AGENT_JOURNAL", ""), "Durable local journal path (required for v2)")
	checkJournal := flag.Bool("check-journal", false, "Initialize or validate the durable journal identity offline, without polling or executing jobs")
	concurrency := flag.Int("concurrency", 32, "Maximum concurrent durable executions (1-256); size it to the host: I/O-bound HTTP jobs tolerate far more than CPU-bound commands")
	pending := flag.Int("max-pending", 1000, "Maximum unconfirmed durable executions")
	showCompatibility := flag.Bool("compatibility", false, "Print offline runtime compatibility descriptor")
	showVersion := flag.Bool("version", false, "Print build version")
	tlsCert := flag.String("tls-cert", os.Getenv("REGENTE_AGENT_TLS_CERT"), "Client certificate PEM file")
	tlsKey := flag.String("tls-key", os.Getenv("REGENTE_AGENT_TLS_KEY"), "Client private key PEM file")
	tlsCA := flag.String("tls-ca", os.Getenv("REGENTE_AGENT_TLS_CA"), "Server CA PEM file (empty uses system trust)")
	executionPolicy = flag.String("execution-policy", os.Getenv("REGENTE_EXECUTION_POLICY"), "Protected local execution policy JSON")
	jobSecrets = flag.String("job-secrets-file", os.Getenv("REGENTE_JOB_SECRETS_FILE"), "Protected runtime secrets JSON; never persisted in the journal")
	flag.Parse()
	if *showCompatibility {
		json.NewEncoder(os.Stdout).Encode(map[string]any{"component": "agent", "build": agentVersion, "protocol": 2, "journal": journal.Version})
		return
	}
	if *showVersion {
		fmt.Println(agentVersion)
		return
	}
	if *checkJournal {
		j, err := journal.Open(*journalPath, *agentID)
		if err != nil {
			log.Fatal(err)
		}
		if err := j.Close(); err != nil {
			log.Fatal(err)
		}
		fmt.Println("journal identity and integrity verified")
		return
	}
	if *tokenFile != "" {
		raw, err := os.ReadFile(*tokenFile)
		if err != nil || len(raw) > 16384 {
			log.Fatal("cannot read protected machine credential file")
		}
		*token = strings.TrimSpace(string(raw))
	}
	if err := configureControl(*server, *tlsCert, *tlsKey, *tlsCA, *tokenFile); err != nil {
		log.Fatal(err)
	}
	if *executionPolicy != "" {
		if _, err := security.Load(*executionPolicy); err != nil {
			log.Fatal("execution policy unavailable or invalid")
		}
		if strings.ToLower(*transport) != "v2" {
			log.Fatal("execution policy requires durable protocol 2")
		}
	}
	mode := strings.ToLower(*transport)
	if mode != "ws" && mode != "http" && mode != "sse" && mode != "v2" {
		log.Fatal("unknown transport; use ws, http, sse or v2")
	}
	if strings.TrimSpace(*token) == "" {
		log.Fatal("agent token required: create one in Settings > Agents and set -token or REGENTE_TOKEN")
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	if mode == "v2" {
		if *concurrency < 1 || *concurrency > 256 || *pending < *concurrency || *pending > 1000 {
			log.Fatal("durable limits require 1 <= concurrency <= 256 and concurrency <= max-pending <= 1000")
		}
		if err := runAgentV2(httpBase(*server), *token, *agentID, *caps+",EXECUTION_V2", *agentEnv, *journalPath, *concurrency, *pending, stop); err != nil {
			log.Fatal(err)
		}
		return
	}

	// Fase 2 — transporte HTTP long-poll: control plane stateless (scale-to-zero).
	if strings.EqualFold(*transport, "http") {
		base := httpBase(*server)
		log.Printf("regente-agent id=%s caps=%s env=%q transport=http -> %s", *agentID, *caps, *agentEnv, base)
		runAgentHTTP(base, *token, *agentID, *caps, *agentEnv, stop)
		return
	}
	// ARCH-4 — transporte SSE: mesmo modelo outbound/stateless do long-poll, mas
	// com push imediato do dispatch (sem a janela de ~25s do poll).
	if strings.EqualFold(*transport, "sse") {
		base := httpBase(*server)
		log.Printf("regente-agent id=%s caps=%s env=%q transport=sse -> %s", *agentID, *caps, *agentEnv, base)
		runAgentSSE(base, *token, *agentID, *caps, *agentEnv, stop)
		return
	}

	u, err := url.Parse(*server)
	if err != nil {
		log.Fatalf("parse url: %v", err)
	}
	q := u.Query()
	q.Del("token")
	q.Set("id", *agentID)
	q.Set("caps", *caps)
	if *agentEnv != "" {
		q.Set("env", *agentEnv) // ADV-2 — roteamento por ambiente
	}
	// Metadata pra tela de Agentes (OS/host/versão/uptime).
	q.Set("os", runtime.GOOS)
	q.Set("arch", runtime.GOARCH)
	if h, err := os.Hostname(); err == nil {
		q.Set("host", h)
	}
	q.Set("ver", agentVersion)
	q.Set("started", processStarted.Format(time.RFC3339))
	u.RawQuery = q.Encode()

	log.Printf("regente-agent id=%s caps=%s transport=ws -> %s", *agentID, *caps, *server)

	for {
		select {
		case <-stop:
			log.Println("shutting down")
			return
		default:
		}
		if err := runAgent(u.String(), *token); err != nil {
			log.Printf("connection lost: %v (reconnect in 3s)", err)
			select {
			case <-stop:
				return
			case <-time.After(3 * time.Second):
			}
		}
	}
}

func runAgent(wsURL string, tokens ...string) error {
	header := http.Header{}
	if len(tokens) > 0 {
		header.Set("Authorization", "Bearer "+tokens[0])
	}
	c, _, err := controlDialer.Dial(wsURL, header)
	if err != nil {
		return err
	}
	defer c.Close()
	log.Println("connected")

	// Escritas no ws vêm de várias goroutines (heartbeat, result, output
	// streaming) — serializa com mutex (gorilla não é safe p/ writes concorrentes).
	var writeMu sync.Mutex
	send := func(v interface{}) error {
		raw, _ := json.Marshal(v)
		writeMu.Lock()
		defer writeMu.Unlock()
		return c.WriteMessage(websocket.TextMessage, raw)
	}

	// Heartbeat a cada 30s
	hbDone := make(chan struct{})
	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-hbDone:
				return
			case <-t.C:
				if err := send(map[string]string{"event": "heartbeat"}); err != nil {
					return
				}
			}
		}
	}()
	defer close(hbDone)

	for {
		_, msg, err := c.ReadMessage()
		if err != nil {
			return err
		}
		var job struct {
			Event      string                 `json:"event"`
			InstanceID string                 `json:"instanceId"`
			JobType    string                 `json:"jobType"`
			Params     map[string]interface{} `json:"params"`
			Timeout    int                    `json:"timeout"`
			PingID     string                 `json:"pingId"`
		}
		if err := json.Unmarshal(msg, &job); err != nil {
			continue
		}
		// Ping ativo (health) — responde na hora pra o servidor medir latência.
		if job.Event == "ping" {
			_ = send(map[string]string{"event": "pong", "pingId": job.PingID})
			continue
		}
		// Cancel: o operador mandou matar um job RUNNING — aborta o processo.
		if job.Event == "cancel" {
			running.kill(job.InstanceID)
			continue
		}
		if job.Event != "dispatch" {
			continue
		}
		log.Printf("dispatch instance=%s jobType=%s", job.InstanceID, job.JobType)
		go func() {
			// emit streama stdout/stderr em chunks durante a execução (B4).
			emit := func(chunk string) {
				_ = send(map[string]interface{}{
					"event":      "output",
					"instanceId": job.InstanceID,
					"chunk":      chunk,
				})
			}
			// context cancelável registrado por instanceId: o frame "cancel"
			// (running.kill) aborta o processo via exec.CommandContext.
			ctx, cancel := context.WithCancel(context.Background())
			running.add(job.InstanceID, cancel)
			defer func() { running.remove(job.InstanceID); cancel() }()
			code, out := executeJob(ctx, job.JobType, job.Params, job.Timeout, emit)
			if err := send(map[string]interface{}{
				"event":      "result",
				"instanceId": job.InstanceID,
				"exitCode":   code,
				"output":     out,
			}); err != nil {
				log.Printf("send result: %v", err)
			}
			log.Printf("instance=%s done exitCode=%d", job.InstanceID, code)
		}()
	}
}

// httpBase converte a -server (ws://…/ws/agent) na origem HTTP do control plane.
// Aceita também http(s):// direto.
func httpBase(server string) string {
	b := server
	b = strings.Replace(b, "wss://", "https://", 1)
	b = strings.Replace(b, "ws://", "http://", 1)
	b = strings.TrimSuffix(b, "/ws/agent")
	return strings.TrimRight(b, "/")
}

// runAgentHTTP — loop de long-poll (transporte HTTP, Fase 2). Resiliente:
// erros de rede viram retry com backoff curto; não derruba o processo.
func runAgentHTTP(base, token, id, caps, env string, stop <-chan os.Signal) {
	pollURL := base + "/api/agent/poll?id=" + url.QueryEscape(id) + "&caps=" + url.QueryEscape(caps)
	if env != "" {
		pollURL += "&env=" + url.QueryEscape(env) // ADV-2
	}
	// Client com timeout > janela de long-poll do server (25s) para não cortar.
	client := controlClient(35 * time.Second)
	post := httpPost(base, token)

	for {
		select {
		case <-stop:
			log.Println("shutting down")
			return
		default:
		}

		req, _ := http.NewRequest("GET", pollURL, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := client.Do(req)
		if err != nil {
			log.Printf("poll: %v (retry in 3s)", err)
			if sleepOrStop(stop, 3*time.Second) {
				return
			}
			continue
		}
		if res.StatusCode == http.StatusNoContent {
			res.Body.Close()
			continue // nada pendente; re-polla imediatamente
		}
		if res.StatusCode != http.StatusOK {
			res.Body.Close()
			log.Printf("poll: HTTP %d (retry in 3s)", res.StatusCode)
			if sleepOrStop(stop, 3*time.Second) {
				return
			}
			continue
		}
		raw, _ := io.ReadAll(res.Body)
		res.Body.Close()
		handleFrame(raw, post)
	}
}

// handleFrame decodifica um frame (JSON de 1 linha, o mesmo em todos os
// transportes HTTP) e o processa: "cancel" aborta um job em andamento;
// "dispatch" executa o job numa goroutine, devolvendo output/result pelos POSTs.
// Outros eventos / JSON inválido = ignora. Compartilhado entre long-poll e SSE.
func handleFrame(raw []byte, post func(path string, v interface{})) {
	var job struct {
		Event      string                 `json:"event"`
		InstanceID string                 `json:"instanceId"`
		JobType    string                 `json:"jobType"`
		Params     map[string]interface{} `json:"params"`
		Timeout    int                    `json:"timeout"`
	}
	if err := json.Unmarshal(raw, &job); err != nil {
		return
	}
	// Cancel: o operador mandou matar um job RUNNING — aborta o processo.
	if job.Event == "cancel" {
		running.kill(job.InstanceID)
		return
	}
	if job.Event != "dispatch" {
		return
	}
	log.Printf("dispatch instance=%s jobType=%s", job.InstanceID, job.JobType)
	go func() {
		emit := func(chunk string) {
			post("/api/agent/output", map[string]interface{}{"instanceId": job.InstanceID, "chunk": chunk})
		}
		// context cancelável registrado por instanceId: o frame "cancel"
		// (running.kill) aborta o processo via exec.CommandContext.
		ctx, cancel := context.WithCancel(context.Background())
		running.add(job.InstanceID, cancel)
		defer func() { running.remove(job.InstanceID); cancel() }()
		code, out := executeJob(ctx, job.JobType, job.Params, job.Timeout, emit)
		post("/api/agent/result", map[string]interface{}{"instanceId": job.InstanceID, "exitCode": code, "output": out})
		log.Printf("instance=%s done exitCode=%d", job.InstanceID, code)
	}()
}

// httpPost devolve o closure de POST autenticado usado pelos transportes HTTP
// (long-poll e SSE) para devolver output/result.
func httpPost(base, token string) func(path string, v interface{}) {
	return func(path string, v interface{}) {
		raw, _ := json.Marshal(v)
		req, err := http.NewRequest("POST", base+path, bytes.NewReader(raw))
		if err != nil {
			return
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		if res, err := controlClient(35 * time.Second).Do(req); err == nil {
			res.Body.Close()
		} else {
			log.Printf("post %s: %v", path, err)
		}
	}
}

// runAgentSSE — transporte SSE (ARCH-4): mantém UM stream text/event-stream
// aberto e recebe dispatch por PUSH IMEDIATO (sem a janela de ~25s do
// long-poll). Resultados voltam pelos MESMOS POSTs. O stream cai? reconecta com
// backoff curto — não derruba o processo.
func runAgentSSE(base, token, id, caps, env string, stop <-chan os.Signal) {
	eventsURL := base + "/api/agent/events?id=" + url.QueryEscape(id) + "&caps=" + url.QueryEscape(caps)
	if env != "" {
		eventsURL += "&env=" + url.QueryEscape(env) // ADV-2
	}
	post := httpPost(base, token)
	// Sem Timeout no client: o stream é de longa duração (o keep-alive do server
	// detecta conexão morta).
	client := controlClient(0)

	for {
		select {
		case <-stop:
			log.Println("shutting down")
			return
		default:
		}

		req, _ := http.NewRequest("GET", eventsURL, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "text/event-stream")
		res, err := client.Do(req)
		if err != nil {
			log.Printf("sse connect: %v (retry in 3s)", err)
			if sleepOrStop(stop, 3*time.Second) {
				return
			}
			continue
		}
		if res.StatusCode != http.StatusOK {
			res.Body.Close()
			log.Printf("sse: HTTP %d (retry in 3s)", res.StatusCode)
			if sleepOrStop(stop, 3*time.Second) {
				return
			}
			continue
		}

		// Lê linhas do stream, juntando os campos `data:` de um evento até a linha
		// em branco que o encerra. Comentários (`:` no início, ex.: keep-alive) e
		// outros campos são ignorados.
		sc := bufio.NewScanner(res.Body)
		sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024) // dispatch pode ter params grandes
		var data strings.Builder
		for sc.Scan() {
			select {
			case <-stop:
				res.Body.Close()
				return
			default:
			}
			line := sc.Text()
			if line == "" { // fim do evento
				if data.Len() > 0 {
					handleFrame([]byte(data.String()), post)
					data.Reset()
				}
				continue
			}
			if strings.HasPrefix(line, ":") { // comentário/keep-alive
				continue
			}
			if v, ok := strings.CutPrefix(line, "data:"); ok {
				data.WriteString(strings.TrimSpace(v))
			}
		}
		res.Body.Close()
		// Stream encerrou (server caiu, timeout de proxy, etc.) → reconecta.
		log.Printf("sse: stream fechado (reconnect in 3s)")
		if sleepOrStop(stop, 3*time.Second) {
			return
		}
	}
}

// sleepOrStop espera d ou o sinal de parada; retorna true se foi parada.
func sleepOrStop(stop <-chan os.Signal, d time.Duration) bool {
	select {
	case <-stop:
		return true
	case <-time.After(d):
		return false
	}
}

func executeJob(ctx context.Context, jobType string, params map[string]interface{}, timeoutSec int, emit func(string)) (int, string) {
	if security.HasRefs(params) {
		return -1, "secret references require authorized durable execution"
	}
	switch strings.ToUpper(jobType) {
	case "COMMAND":
		return runCommand(ctx, params, timeoutSec, emit)
	case "SCRIPT":
		return runScript(ctx, params, timeoutSec, emit)
	case "HTTP", "REST":
		return runRESTContext(ctx, params, timeoutSec, false)
	case "FILE_WATCH", "FILEWATCH":
		return runFileWatch(params, timeoutSec, emit)
	case "FILE_TRANSFER", "MFT":
		return runFileTransfer(params, timeoutSec, emit)
	case "DATABASE", "DB":
		return runDatabase(params, timeoutSec, emit)
	case "WASM":
		return runWASM(params, timeoutSec, emit)
	case "K8S_JOB", "K8S":
		return runK8sJob(params, timeoutSec, emit)
	case "LAMBDA", "AWS_LAMBDA":
		return runLambdaJob(params, timeoutSec, emit)
	case "BATCH", "AWS_BATCH":
		return runBatchJob(params, timeoutSec, emit)
	case "GLUE", "AWS_GLUE":
		return runGlueJob(params, timeoutSec, emit)
	case "STEP_FUNCTION", "STEP_FUNCTIONS":
		return runStepFunctionJob(params, timeoutSec, emit)
	case "GCP_RUN", "CLOUD_RUN_JOB":
		return runCloudRunJob(params, timeoutSec, emit)
	default:
		return -1, fmt.Sprintf("unsupported jobType %q", jobType)
	}
}

// streamWriter acumula a saída do processo num buffer E emite cada chunk em
// tempo real (B4 — stream de stdout/stderr pro detalhe da instance).
type streamWriter struct {
	buf  *bytes.Buffer
	emit func(string)
	mu   sync.Mutex
}

func (w *streamWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	remaining := (5 << 20) - w.buf.Len()
	if remaining > len(p) {
		remaining = len(p)
	}
	if remaining > 0 {
		w.buf.Write(p[:remaining])
	}
	if w.emit != nil {
		w.emit(string(p))
	}
	return len(p), nil
}

// runScript — executa um arquivo de script no OS do agent.
// Params: scriptPath (obrigatório), args (string, opcional), cwd (opcional).
// Resolve o interpretador pela extensão: .ps1→powershell, .bat/.cmd→cmd,
// .sh→sh; senão executa o próprio arquivo.
func runScript(ctx context.Context, params map[string]interface{}, timeoutSec int, emit func(string)) (int, string) {
	path, _ := params["scriptPath"].(string)
	if path == "" {
		return -1, "missing 'scriptPath' param"
	}
	args, _ := params["args"].(string)
	var name string
	var argv []string
	lower := strings.ToLower(path)
	switch {
	case strings.HasSuffix(lower, ".ps1"):
		name = "powershell"
		argv = []string{"-ExecutionPolicy", "Bypass", "-File", path}
	case strings.HasSuffix(lower, ".bat"), strings.HasSuffix(lower, ".cmd"):
		name = "cmd"
		argv = []string{"/c", path}
	case strings.HasSuffix(lower, ".sh"):
		name = "sh"
		argv = []string{path}
	default:
		name = path
		argv = []string{}
	}
	if args != "" {
		argv = append(argv, strings.Fields(args)...)
	}
	if timeoutSec <= 0 {
		timeoutSec = 300
	}
	// O context derruba o processo por TIMEOUT ou por KILL do operador (o frame
	// "cancel" → running.kill cancela o ctx pai): exec.CommandContext mata o
	// processo quando o ctx fecha.
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(runCtx, name, argv...)
	configureCancel(cmd)
	cmd.WaitDelay = 5 * time.Second
	var buf bytes.Buffer
	sw := &streamWriter{buf: &buf, emit: emit}
	cmd.Stdout = sw
	cmd.Stderr = sw
	if cwd, ok := params["cwd"].(string); ok && cwd != "" {
		cmd.Dir = cwd
	}
	err := runProcess(runCtx, cmd)
	return processResult(runCtx, cmd, err, &buf)
}

// runCommand — executa um comando shell no OS do agent.
// Params: command (string, obrigatório), cwd (string, opcional).
func runCommand(ctx context.Context, params map[string]interface{}, timeoutSec int, emit func(string)) (int, string) {
	cmdStr, _ := params["command"].(string)
	if cmdStr == "" {
		return -1, "missing 'command' param"
	}
	var shell, flagArg string
	if runtime.GOOS == "windows" {
		shell, flagArg = "powershell", "-Command"
	} else {
		shell, flagArg = "sh", "-c"
	}
	if timeoutSec <= 0 {
		timeoutSec = 300
	}
	// context derruba o processo por TIMEOUT ou por KILL do operador (frame
	// "cancel" → running.kill cancela o ctx pai).
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(runCtx, shell, flagArg, cmdStr)
	// Cancel/timeout deve derrubar a ÁRVORE inteira, não só o shell (senão o
	// comando filho fica órfão segurando o pipe e cmd.Wait() pendura — bug da CI
	// Linux em TestRunCommand_CancelAbortsProcess). Ver process_{unix,windows}.go.
	configureCancel(cmd)
	// Backstop: se algum descendente escapar do kill e ainda segurar o pipe,
	// Wait não espera além disso — devolve falha e o Cancel volta na hora.
	cmd.WaitDelay = 5 * time.Second
	var buf bytes.Buffer
	sw := &streamWriter{buf: &buf, emit: emit}
	cmd.Stdout = sw
	cmd.Stderr = sw
	if cwd, ok := params["cwd"].(string); ok && cwd != "" {
		cmd.Dir = cwd
	}
	err := runProcess(runCtx, cmd)
	return processResult(runCtx, cmd, err, &buf)
}

// A killed process may have committed an external change before being
// interrupted. Keep its output in journal chunks, not in the audit reason.
func processResult(ctx context.Context, cmd *exec.Cmd, err error, buf *bytes.Buffer) (int, string) {
	if err == nil {
		return 0, buf.String()
	}
	ee, exited := err.(*exec.ExitError)
	if cmd.Process != nil && journal.HasProcessRecorder(ctx) && (ctx.Err() != nil || !exited || ee.ExitCode() < 0) {
		return journal.UnknownExitCode, "process interrupted after start; effect outcome unknown"
	}
	if exited {
		return ee.ExitCode(), buf.String()
	}
	buf.WriteString("\n" + err.Error())
	return -1, buf.String()
}

// runRESTContext — executa uma chamada HTTP.
// Params: method (default GET), url (obrigatório), headers (map), body (string),
//
//	expectStatus ([]int opcional — se definido e não bater, vira falha).
func runRESTContext(ctx context.Context, params map[string]interface{}, timeoutSec int, durable bool) (int, string) {
	method, _ := params["method"].(string)
	if method == "" {
		method = "GET"
	}
	urlStr, _ := params["url"].(string)
	if urlStr == "" {
		return -1, "missing 'url' param"
	}
	var body io.Reader
	if b, ok := params["body"].(string); ok && b != "" {
		body = strings.NewReader(b)
	}
	if timeoutSec <= 0 {
		timeoutSec = 60
	}
	client := security.HTTPClient(ctx, time.Duration(timeoutSec)*time.Second)
	req, err := http.NewRequestWithContext(ctx, strings.ToUpper(method), urlStr, body)
	if err != nil {
		return -1, err.Error()
	}
	if headers, ok := params["headers"].(map[string]interface{}); ok {
		for k, v := range headers {
			if sv, ok := v.(string); ok {
				req.Header.Set(k, sv)
			}
		}
	}
	if security.Restricted(ctx) {
		if req.URL.User != nil || (req.URL.Scheme != "http" && req.URL.Scheme != "https") {
			return -1, "HTTP destination denied by execution policy"
		}
		port := req.URL.Port()
		if port == "" {
			port = "80"
			if req.URL.Scheme == "https" {
				port = "443"
			}
		}
		if _, err := security.PinnedAddress(ctx, req.URL.Hostname(), port); err != nil {
			return -1, "HTTP destination denied by execution policy"
		}
	}
	transport := &pressureTransport{pool: restPressure, base: client.Transport}
	if transport.base == nil {
		transport.base = http.DefaultTransport
	}
	client.Transport = transport
	res, err := client.Do(req)
	if err != nil {
		if !transport.sent {
			return -2, "HTTP request not dispatched: destination busy or deadline exceeded"
		}
		if durable {
			return journal.UnknownExitCode, "HTTP request ended without a receipt; external effect outcome unknown"
		}
		return -1, err.Error()
	}
	defer res.Body.Close()
	raw, readErr := io.ReadAll(io.LimitReader(res.Body, 5<<20))
	if readErr != nil && durable {
		return journal.UnknownExitCode, "HTTP response was incomplete; external effect outcome unknown"
	}
	code := 0
	if res.StatusCode >= 400 {
		code = res.StatusCode
	}
	// expectStatus override — aceita lista, escalar OU string CSV "200,204"
	// (schema ADV-1: intlist). `expectStatus: 200` no YAML chegava como número
	// solto e era IGNORADO; a UI emite CSV e também era ignorada.
	exp, _ := params["expectStatus"].([]interface{})
	if n, ok := toInt(params["expectStatus"]); ok {
		exp = []interface{}{n}
	}
	if s, ok := params["expectStatus"].(string); ok {
		for _, part := range strings.Split(s, ",") {
			if n, err := strconv.Atoi(strings.TrimSpace(part)); err == nil {
				exp = append(exp, n)
			}
		}
	}
	if len(exp) > 0 {
		match := false
		for _, e := range exp {
			if n, ok := toInt(e); ok && n == res.StatusCode {
				match = true
				break
			}
		}
		if !match {
			code = res.StatusCode
			if code == 0 {
				code = -1
			}
		} else {
			code = 0
		}
	}
	return code, fmt.Sprintf("HTTP %d\n%s", res.StatusCode, string(raw))
}

func toInt(v interface{}) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	}
	return 0, false
}

// runWASM — executor WASM (Fase 3). Roda um módulo WebAssembly WASI no próprio
// agent via wazero (runtime pure-Go, sem CGO — mesmo ethos do SQLite modernc).
// Sandbox por construção: o módulo só enxerga o que for explicitamente provido.
//
// Params: wasmPath (arquivo local) OU wasmUrl (baixa o .wasm); args (string),
//
//	stdin (string). O módulo deve ser um "command" WASI (exporta _start),
//	compilável de Rust/Go/TinyGo/C com target wasm32-wasi.
func runWASM(params map[string]interface{}, timeoutSec int, emit func(string)) (int, string) {
	var wasmBytes []byte
	if path, _ := params["wasmPath"].(string); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return -1, "read wasm: " + err.Error()
		}
		wasmBytes = b
	} else if wurl, _ := params["wasmUrl"].(string); wurl != "" {
		b, err := downloadWASM(wurl, timeoutSec)
		if err != nil {
			return -1, err.Error()
		}
		wasmBytes = b
	} else {
		return -1, "missing 'wasmPath' or 'wasmUrl' param"
	}
	args, _ := params["args"].(string)
	stdin, _ := params["stdin"].(string)
	if timeoutSec <= 0 {
		timeoutSec = 300
	}
	return execWASM(wasmBytes, args, stdin, timeoutSec, emit)
}

// execWASM instancia e roda o módulo (testável isoladamente). Captura
// stdout+stderr no buffer e os streama via emit; o exit code WASI vira o
// exitCode do job (0 = OK).
func execWASM(wasmBytes []byte, argStr, stdin string, timeoutSec int, emit func(string)) (int, string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	var buf bytes.Buffer
	sw := &streamWriter{buf: &buf, emit: emit}

	rt := wazero.NewRuntime(ctx)
	defer rt.Close(ctx)
	wasi_snapshot_preview1.MustInstantiate(ctx, rt)

	argv := []string{"job"} // args[0] = nome do "programa" (convenção WASI)
	if argStr != "" {
		argv = append(argv, strings.Fields(argStr)...)
	}
	cfg := wazero.NewModuleConfig().WithStdout(sw).WithStderr(sw).WithArgs(argv...)
	if stdin != "" {
		cfg = cfg.WithStdin(strings.NewReader(stdin))
	}

	_, err := rt.InstantiateWithConfig(ctx, wasmBytes, cfg)
	code := 0
	if err != nil {
		if ee, ok := err.(*sys.ExitError); ok {
			code = int(ee.ExitCode()) // exit(n) do módulo
		} else {
			code = -1
			buf.WriteString("\n" + err.Error())
		}
	}
	return code, buf.String()
}

func downloadWASM(url string, timeoutSec int) ([]byte, error) {
	if timeoutSec <= 0 {
		timeoutSec = 60
	}
	client := &http.Client{Timeout: time.Duration(timeoutSec) * time.Second}
	res, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("download wasm: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("download wasm: HTTP %d", res.StatusCode)
	}
	return io.ReadAll(res.Body)
}

func hostnameOr(def string) string {
	h, err := os.Hostname()
	if err != nil || h == "" {
		return def
	}
	return "agent-" + h
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func runProcess(ctx context.Context, cmd *exec.Cmd) error {
	cmd.Env = childEnvironment()
	if err := cmd.Start(); err != nil {
		return err
	}
	if err := journal.RecordProcess(ctx, cmd.Process.Pid); err != nil {
		if cmd.Cancel != nil {
			_ = cmd.Cancel()
		} else {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
		return err
	}
	return cmd.Wait()
}
