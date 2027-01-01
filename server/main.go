// regente-server — orquestrador daemon.
//
// Arquitetura (F10):
//   - HTTP/REST API (chi) para web e operações administrativas
//   - WebSocket hub (gorilla) para web (eventos live) e agents (dispatch)
//   - Scheduler core (goroutine) que roda daily, avalia deps e promove instances
//   - Storage de definitions em disco (YAML em ./workspace/definitions/<folder>/<id>.yaml)
//     com commit opcional via git
//   - SQLite como state store de instances/agents/runs (pure-Go, sem CGO)
package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	// E1 — base IANA de timezones EMBUTIDA no binário: settings.daily_timezone
	// usa time.LoadLocation, e Windows/containers scratch não têm zoneinfo do
	// sistema. Custa ~450KB e torna o binário auto-suficiente.
	_ "time/tzdata"

	"github.com/Dr0nj/regente-agent/security"
	"github.com/Dr0nj/regente-server/internal/api"
	"github.com/Dr0nj/regente-server/internal/audit"
	"github.com/Dr0nj/regente-server/internal/auth"
	"github.com/Dr0nj/regente-server/internal/bus"
	"github.com/Dr0nj/regente-server/internal/db"
	"github.com/Dr0nj/regente-server/internal/domain"
	"github.com/Dr0nj/regente-server/internal/execution"
	"github.com/Dr0nj/regente-server/internal/hub"
	"github.com/Dr0nj/regente-server/internal/leader"
	"github.com/Dr0nj/regente-server/internal/oidc"
	"github.com/Dr0nj/regente-server/internal/runtimeprofile"
	"github.com/Dr0nj/regente-server/internal/scheduler"
	"github.com/Dr0nj/regente-server/internal/secrets"
	"github.com/Dr0nj/regente-server/internal/sectls"
	"github.com/Dr0nj/regente-server/internal/serveragent"
	"github.com/Dr0nj/regente-server/internal/storage"
	"github.com/Dr0nj/regente-server/internal/telemetry"
	"path/filepath"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// version — versão do build, injetada pela release:
//
//	go build -ldflags "-X main.version=v1.2.3"
//
// "dev" é o valor de quem builda do código-fonte, e é honesto: não existe
// release correspondente. Exposta no boot, em `regente-server -version` e em
// GET /api/version (que é o que o rodapé da UI mostra) — a pergunta "atualizei
// mesmo?" tem de ser respondível SEM olhar o disco.
var version = "dev"

func main() {
	for i, arg := range os.Args[1:] {
		arg = "-" + strings.TrimLeft(arg, "-")
		path := ""
		if strings.HasPrefix(arg, "-config-env=") {
			path = strings.TrimPrefix(arg, "-config-env=")
		}
		if arg == "-config-env" && i+2 < len(os.Args) {
			path = os.Args[i+2]
		}
		if path != "" {
			if err := runtimeprofile.LoadEnvironment(path); err != nil {
				log.Fatal(err)
			}
		}
	}

	var (
		profile                      = flag.String("profile", envOr("REGENTE_PROFILE", "development"), "Runtime profile: development | production")
		environment                  = flag.String("environment", os.Getenv("REGENTE_ENVIRONMENT"), "Deprecated legacy label; ignored for routing")
		network                      = flag.String("network-boundary", os.Getenv("REGENTE_NETWORK_BOUNDARY"), "Production boundary: loopback | proxy | tls")
		controlPlane                 = flag.String("control-plane-execution", os.Getenv("REGENTE_CONTROL_PLANE_EXECUTION"), "Production execution policy: deny | http | http-ssh")
		executionMode                = flag.String("execution-mode", envOr("REGENTE_EXECUTION_MODE", "auto"), "Execution contract: auto (durable in production), durable or legacy (development only)")
		executionLab                 = flag.Bool("execution-lab", envOr("REGENTE_EXECUTION_LAB", "") == "1", "I08 development laboratory for protocol v2 attempts; unavailable in production")
		checkConfig                  = flag.Bool("check-config", false, "Validate static configuration and TLS files without opening the database or services")
		addr                         = flag.String("addr", envOr("REGENTE_ADDR", "127.0.0.1:8080"), "HTTP listen address (loopback by default)")
		profilingAddr                = flag.String("profiling-addr", os.Getenv("REGENTE_PROFILING_ADDR"), "Optional pprof listener on numeric loopback:port; disabled when empty")
		definitionsBuildTimeout      = flag.Duration("definitions-build-timeout", 5*time.Minute, "Maximum time to build or reconcile the workspace definition snapshot")
		definitionsReconcileInterval = flag.Duration("definitions-reconcile-interval", 15*time.Second, "Delay between completed periodic definition scans")
		spaDir                       = flag.String("spa-dir", envOr("REGENTE_SPA_DIR", ""), "Single-origin hosting: serve the built SPA from this directory (UI+API+WS on the same port). Empty = API only")
		docsDir                      = flag.String("docs-dir", envOr("REGENTE_DOCS_DIR", ""), "ADV-7: serve the docs site (cmd/docsite) at /docs on the same port. Empty = no docs")
		workspace                    = flag.String("workspace", envOr("REGENTE_WORKSPACE", "./workspace"), "Path to regente workspace (contains definitions/)")
		sessionsDir                  = flag.String("sessions-dir", os.Getenv("REGENTE_SESSIONS_DIR"), "Design clone cache directory (default: sessions next to workspace; must be writable)")
		dbPath                       = flag.String("db", envOr("REGENTE_DB", "./regente.db"), "DB DSN: path to the SQLite file, or a Postgres connection string when -db-driver=postgres")
		dbDriver                     = flag.String("db-driver", envOr("REGENTE_DB_DRIVER", "sqlite"), "State store backend: sqlite | postgres")
		backupTo                     = flag.String("backup", "", "R6/DR: writes an online backup of the state store to this path and exits (SQLite: VACUUM INTO; Postgres: use pg_dump — see docs/dr-backup.md)")
		migrateOnly                  = flag.Bool("migrate-only", false, "Apply and verify schema migrations, then exit before starting services")
		migrationTimeout             = flag.Duration("migration-timeout", 2*time.Minute, "Total schema upgrade and lock wait timeout")
		// Segurança — TLS/mTLS opcional (vazio = HTTP plano, comportamento atual).
		tlsCert           = flag.String("tls-cert", envOr("REGENTE_TLS_CERT", ""), "Security: server TLS cert (empty = plain HTTP)")
		tlsKey            = flag.String("tls-key", envOr("REGENTE_TLS_KEY", ""), "Security: server TLS key")
		tlsClientCA       = flag.String("tls-client-ca", envOr("REGENTE_TLS_CLIENT_CA", ""), "Security: CA for certificate-bound machine routes (web and probes remain HTTPS)")
		auditVerify       = flag.Bool("audit-verify", false, "Verify audit ledger and optional independent checkpoint, then exit")
		auditStartup      = flag.String("audit-startup-verify", "incremental", "Ledger verification before serving: incremental (records after the last signed local checkpoint; older records are re-verified in the background) | full (every record, every start)")
		auditCheckpoint   = flag.String("audit-checkpoint", "", "Independent collector checkpoint JSON file for rollback detection")
		auditKey          = flag.String("audit-key", envOr("REGENTE_AUDIT_KEY", ""), "External audit signing key file (default: SQLite DB path plus .audit.key; required for PostgreSQL)")
		auditBatchSize    = flag.Int("audit-batch-size", 1, "Audit records per request (1-128); upgrade collector before enabling batches")
		auditCapacity     = flag.Int64("audit-capacity", 100000, "Maximum unacknowledged mandatory audit records")
		auditTokenFile    = flag.String("audit-token-file", os.Getenv("REGENTE_AUDIT_TOKEN_FILE"), "Separate collector bearer token file")
		collectorCompress = flag.Bool("audit-collector-compress", os.Getenv("REGENTE_COLLECTOR_COMPRESS") == "1", "Verify and repack the collector journal into checksummed Zstandard frames on startup")
		collectorFile     = flag.String("audit-collector-file", "", "Run only an independent audit collector with this journal file")
		collectorPublic   = flag.String("audit-collector-public-key", "", "Collector public key file; private key is never required")
		auditSIEMURL      = flag.String("audit-siem-url", envOr("REGENTE_AUDIT_SIEM_URL", ""), "Durable audit collector endpoint; requires explicit sequence/hash ACK (empty = retain locally)")
		secretsFile       = flag.String("secrets-file", envOr("REGENTE_SECRETS_FILE", ""), "H3: JSON secrets file {\"github_token\":...}; the REGENTE_SECRET_<KEY> env takes priority")
		tickMs            = flag.Int("tick-ms", 2000, "Scheduler tick interval (ms) — used in internal mode")
		// Fase 1/2 (serverless) — papel do processo + origem do tick. Ver docs/architecture-future.md.
		role                 = flag.String("role", envOr("REGENTE_ROLE", "all"), "Process role: all | api | scheduler")
		incrementalScheduler = flag.Bool("scheduler-incremental", false, "Evaluate bounded candidate pages and dependency notifications (enable after shadow qualification)")
		schedulerMode        = flag.String("scheduler", envOr("REGENTE_SCHEDULER", "internal"), "Scheduler trigger: internal (goroutine ticker) | external (cron via POST /api/scheduler/tick)")
		// R5 — bus distribuído (opt-in). hub (default) = comportamento local de sempre.
		busMode = flag.String("bus", envOr("REGENTE_BUS", "hub"), "Hub transport: hub (local) | nats (distributed)")
		natsURL = flag.String("nats-url", envOr("REGENTE_NATS_URL", "nats://localhost:4222"), "NATS URL (when -bus=nats)")
		nodeID  = flag.String("node-id", envOr("REGENTE_NODE_ID", defaultNodeID()), "Unique id of this node in the cluster (presence/routing R5)")
		// I1 — observabilidade: tracing OTLP opt-in (vazio = off, no-op).
		// R7 — auto-SLO do control plane (auto-monitoramento: tick parado/DB/leader flapping/agentes).
		selfmon          = flag.Bool("selfmon", true, "R7: control-plane auto-SLO (alerts on stalled tick/DB/leader flapping/agent fleet). -selfmon=false turns it off")
		selfmonInterval  = flag.Int("selfmon-interval-sec", 30, "R7: auto-monitoring cadence (s)")
		selfmonTickStale = flag.Int("selfmon-tick-stale-sec", 90, "R7: last-tick age above which it alerts (s)")
		otelEndpoint     = flag.String("otel-endpoint", envOr("OTEL_EXPORTER_OTLP_ENDPOINT", ""), "OTLP/HTTP endpoint for distributed tracing (empty = off)")
		otelService      = flag.String("otel-service", envOr("OTEL_SERVICE_NAME", "regente-server"), "service.name in the traces")
		gitEnable        = flag.Bool("git-commit", false, "Commit saves via git (workspace must be a git repo)")
		apiToken         = flag.String("api-token", envOr("REGENTE_TOKEN", ""), "Bearer token for API + WS")
		demoMode         = flag.Bool("demo-mode", envOr("REGENTE_DEMO_MODE", "") == "1", "Demo/playground: with no agent online, jobs are mock-finalized OK. Default OFF (production): with no agent, the instance stays WAITING and retries when an agent connects")
		serverAgent      = flag.Bool("server-agent", envOr("REGENTE_SERVER_AGENT", "1") != "0", "Registers the built-in SERVER-AGENT (runs HTTP/REST jobs on the server itself, no external agent). Turn it off with -server-agent=false / REGENTE_SERVER_AGENT=0")
		trustedProxyCIDR = flag.String("trusted-proxies", envOr("REGENTE_TRUSTED_PROXIES", ""), "Comma-separated CIDRs/IPs allowed to set X-Forwarded-For / X-Real-IP (empty = loopback only, which is the nginx-in-front layout of deploy/vps). Headers from any other peer are ignored, so the audit trail cannot be spoofed")

		// F13 GitOps — SEM default de repositório: cada instalação aponta pro SEU
		// workspace (o repo é diferente em cada instalação). Vazio = modo offline,
		// só disco local. Um default aqui faria toda instalação nova tentar clonar
		// o repo de outra pessoa.
		gitSource    = flag.String("git-source", envOr("REGENTE_GIT_SOURCE", ""), "Git remote URL of YOUR workspace repo (source of truth for job definitions). Empty = offline, local disk only")
		gitBranch    = flag.String("git-branch", envOr("REGENTE_GIT_BRANCH", "main"), "Git branch tracked as source-of-truth")
		gitPollSec   = flag.Int("git-poll-interval", 30, "Git polling interval in seconds (0 = disabled)")
		gitWriteMode = flag.String("git-write-mode", envOr("REGENTE_GIT_WRITE_MODE", "direct"), "Write mode: direct | pr-required")

		driftReconcileSec  = flag.Int("drift-reconcile-sec", intEnvOr("REGENTE_DRIFT_RECONCILE_SEC", 0), "Enterprise: cadence (s) of the GitOps drift reconciler; alerts (and optionally reconciles) when runtime≠Git. 0 = off")
		driftReconcileMode = flag.String("drift-reconcile-mode", envOr("REGENTE_DRIFT_RECONCILE_MODE", "alert"), "Drift reconciler: alert (only alerts through the R7 channels) | sync (automatic fetch+reset+reload)")
		ghToken            = flag.String("github-token", envOr("GITHUB_TOKEN", ""), "GitHub PAT for push/PR")
		ghRepo             = flag.String("github-repo", envOr("REGENTE_GIT_REPO", ""), "YOUR workspace repo as 'owner/name' (enables push/PR and the webhook). Empty = disabled")
		ghWebhookSec       = flag.String("github-webhook-secret", envOr("REGENTE_WEBHOOK_SECRET", ""), "Shared secret for GitHub webhook HMAC validation")

		// P3 (2026-04-26) — design session GC.
		designSessionTTLMin    = flag.Int("design-session-ttl-min", 1440, "Design session TTL in minutes (idle since lastTouch); 0 disables GC")
		designSessionGCTickMin = flag.Int("design-session-gc-tick-min", 60, "Design session GC tick interval in minutes; 0 disables GC")

		// H1 (2026-06-14) — SSO/OIDC. auth-mode=oidc ativa o flow; default local (admin/senha).
		authMode         = flag.String("auth-mode", envOr("REGENTE_AUTH_MODE", "local"), "Auth mode: local | hybrid | oidc (SSO required)")
		emergencyUser    = flag.String("auth-emergency-user", envOr("REGENTE_AUTH_EMERGENCY_USER", ""), "Optional dedicated local administrator for emergency access")
		oidcIssuer       = flag.String("oidc-issuer", envOr("REGENTE_OIDC_ISSUER", ""), "OIDC issuer URL (e.g. https://idp/realms/regente)")
		oidcClientID     = flag.String("oidc-client-id", envOr("REGENTE_OIDC_CLIENT_ID", ""), "OIDC client id")
		oidcClientSecret = flag.String("oidc-client-secret", envOr("REGENTE_OIDC_CLIENT_SECRET", ""), "OIDC client secret")
		oidcRedirectURL  = flag.String("oidc-redirect-url", envOr("REGENTE_OIDC_REDIRECT_URL", ""), "OIDC redirect URL (e.g. http://localhost:8080/api/auth/oidc/callback)")
		oidcDefaultRole  = flag.String("oidc-default-role", envOr("REGENTE_OIDC_DEFAULT_ROLE", "viewer"), "Role on the 1st federated login: viewer|operator|admin")
		appURL           = flag.String("app-url", envOr("REGENTE_APP_URL", ""), "SPA URL for the post-OIDC-login redirect (e.g. http://localhost:5173)")

		showCompatibility = flag.Bool("compatibility", false, "Print offline runtime compatibility descriptor")
		showVersion       = flag.Bool("version", false, "print the build version and exit")
	)
	executionPolicy := flag.String("execution-policy", os.Getenv("REGENTE_EXECUTION_POLICY"), "Protected local execution policy JSON")
	jobSecrets := flag.String("job-secrets-file", os.Getenv("REGENTE_JOB_SECRETS_FILE"), "Protected runtime job secrets JSON")
	flag.String("config-env", "", "Protected KEY=VALUE file; environment and flags override it")
	initConfig := flag.String("init-config", "", "Create a new private production configuration interactively")
	insecureDev := flag.Bool("insecure-dev-auth", os.Getenv("REGENTE_INSECURE_DEV_AUTH") == "1", "Explicit loopback-only fixture credentials; never production")
	adminSocket := flag.String("admin-socket", os.Getenv("REGENTE_ADMIN_SOCKET"), "Local administration Unix socket (default with SQLite: <db>.admin.sock; 'off' disables). Only root and the service user can use it")
	resolveUncertain := flag.Bool("resolve-uncertain", false, "Ask the RUNNING server, through the local admin socket, to resolve executions stuck in UNCERTAIN/cancel_requested, then exit")
	resolveDecision := flag.String("resolve-decision", "failed", "With -resolve-uncertain: failed | cancelled | succeeded")
	resolveReason := flag.String("resolve-reason", "", "With -resolve-uncertain: evidence recorded in the audit trail (required unless -resolve-dry-run)")
	resolveAgent := flag.String("resolve-agent", "", "With -resolve-uncertain: only executions held by this agent")
	resolveExecutions := flag.String("resolve-executions", "", "With -resolve-uncertain: comma-separated execution IDs (default: all)")
	resolveDryRun := flag.Bool("resolve-dry-run", false, "With -resolve-uncertain: list what would be resolved without recording anything")
	flag.Parse()
	// Socket de administração local: ao lado do banco SQLite, como a chave de
	// auditoria. Com Postgres não há diretório de dados óbvio — só com flag.
	if *adminSocket == "" && *dbDriver == "sqlite" {
		*adminSocket = *dbPath + ".admin.sock"
	}
	if *adminSocket == "off" {
		*adminSocket = ""
	}
	if *resolveUncertain {
		if *adminSocket == "" {
			log.Fatal("[admin] no local admin socket: pass -admin-socket with the path the running server uses")
		}
		req := api.LocalResolveRequest{Decision: *resolveDecision, Reason: *resolveReason, Agent: *resolveAgent, DryRun: *resolveDryRun}
		for _, id := range strings.Split(*resolveExecutions, ",") {
			if id = strings.TrimSpace(id); id != "" {
				req.Executions = append(req.Executions, id)
			}
		}
		out, err := api.LocalAdminResolve(*adminSocket, req)
		if err != nil {
			log.Fatalf("[admin] %v", err)
		}
		verb := "resolved as " + out.Decision
		if out.DryRun {
			verb = "would be resolved"
		}
		for _, it := range out.Resolved {
			fmt.Printf("%s: execution %s instance %s agent %s (was %s)\n", verb, it.ExecutionID, it.InstanceID, it.AgentID, it.State)
		}
		for _, it := range out.Failed {
			fmt.Printf("NOT resolved: execution %s instance %s: %s\n", it.ExecutionID, it.InstanceID, it.Error)
		}
		fmt.Printf("%d %s, %d refused\n", len(out.Resolved), verb, len(out.Failed))
		if len(out.Failed) > 0 {
			os.Exit(1)
		}
		return
	}
	if *initConfig != "" {
		if err := runtimeprofile.Initialize(os.Stdin, os.Stdout, *initConfig); err != nil {
			log.Fatal(err)
		}
		return
	}

	// Antes de abrir banco, workspace ou porta: `-version` tem de responder numa
	// máquina onde o serviço já está rodando, sem disputar nada com ele.
	if *showCompatibility {
		json.NewEncoder(os.Stdout).Encode(map[string]any{"component": "server", "build": version, "schemaMin": db.MinSupportedSchema, "schemaMax": db.MaxSupportedSchema, "protocol": execution.ProtocolVersion, "journal": execution.JournalVersion, "mixedRelease": false})
		return
	}
	if *showVersion {
		fmt.Println(version)
		return
	}

	if *collectorFile != "" {
		public, err := os.ReadFile(*collectorPublic)
		if err != nil {
			log.Fatal("collector public key unavailable")
		}
		token, err := os.ReadFile(*auditTokenFile)
		if err != nil {
			log.Fatal("collector token unavailable")
		}
		collector, err := audit.OpenJournal(*collectorFile, string(public), strings.TrimSpace(string(token)), *collectorCompress)
		if err != nil {
			log.Fatal(err)
		}
		defer collector.Close()
		if *tlsCert == "" || *tlsKey == "" {
			log.Fatal("collector requires TLS certificate and key")
		}
		srv := &http.Server{Addr: *addr, Handler: collector, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12}}
		log.Fatal(srv.ListenAndServeTLS(*tlsCert, *tlsKey))
		return
	}

	explicit := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { explicit[f.Name] = true })
	tokenEnv, tokenSet := os.LookupEnv("REGENTE_TOKEN")
	if tokenSet && !explicit["api-token"] {
		*apiToken = tokenEnv
	}
	if *profile == "production" {
		if *controlPlane == "" {
			*controlPlane = "deny"
		}
		if !tokenSet && !explicit["api-token"] {
			*apiToken = ""
		}
		if _, set := os.LookupEnv("REGENTE_SERVER_AGENT"); !set && !explicit["server-agent"] {
			*serverAgent = *controlPlane != "deny"
		}
	}
	policy := runtimeprofile.Config{Profile: *profile, Environment: *environment, Network: *network, ControlPlane: *controlPlane,
		Addr: *addr, AppURL: *appURL, Token: *apiToken, AuthMode: *authMode, TLSCert: *tlsCert, TLSKey: *tlsKey, TLSClientCA: *tlsClientCA,
		TrustedProxies: *trustedProxyCIDR, OIDCIssuer: *oidcIssuer, OIDCClientID: *oidcClientID, OIDCRedirect: *oidcRedirectURL,
		OIDCRole: *oidcDefaultRole, Role: *role, Scheduler: *schedulerMode, Bus: *busMode, Demo: *demoMode, ServerAgent: *serverAgent, ExecutionLab: *executionLab, ExecutionMode: *executionMode}
	serving := (*backupTo == "" && !*migrateOnly) || *checkConfig
	var tlsCfg *tls.Config
	var mtlsOn bool
	mode, modeErr := auth.Mode(*authMode)
	trustedProxies, tpErr := api.ParseTrustedProxies(*trustedProxyCIDR)
	if *auditBatchSize < 1 || *auditBatchSize > audit.MaxBatchRecords {
		log.Fatal("audit-batch-size must be between 1 and 128")
	}
	if *definitionsBuildTimeout <= 0 || *definitionsReconcileInterval <= 0 {
		log.Fatal("definition build timeout and reconciliation interval must be positive")
	}
	if serving {
		if err := telemetry.ValidateProfilingAddress(*profilingAddr); err != nil {
			log.Fatal(err)
		}
		if *insecureDev && (*profile != "development" || !runtimeprofile.LocalAddress(*addr)) {
			log.Fatal("insecure-dev-auth requires development on numeric loopback")
		}
		if *profile == "development" && !runtimeprofile.LocalAddress(*addr) {
			log.Fatal("development requires numeric loopback; use an explicit production profile for network exposure")
		}
		if value, set := os.LookupEnv("REGENTE_EXECUTION_LAB"); set && !explicit["execution-lab"] && value != "0" && value != "1" {
			log.Fatal("[config] REGENTE_EXECUTION_LAB must be 0 or 1")
		}
		if err := policy.Validate(); err != nil {
			log.Fatalf("[config] %v", err)
		}
		if policy.Production() {
			for key, name := range map[string]string{"REGENTE_SERVER_AGENT": "server-agent", "REGENTE_DEMO_MODE": "demo-mode"} {
				if value, set := os.LookupEnv(key); set && !explicit[name] && value != "0" && value != "1" {
					log.Fatalf("[config] %s must be 0 or 1", key)
				}
			}
		}
		if modeErr != nil {
			log.Fatal("[config] invalid auth mode")
		}
		if tpErr != nil {
			log.Fatal("[config] invalid trusted proxies")
		}
		if _, err := db.ParseDialect(*dbDriver); err != nil {
			log.Fatal("[config] invalid database driver")
		}
		if *migrationTimeout <= 0 {
			log.Fatal("[config] migration-timeout must be positive")
		}
		var tlsErr error
		tlsCfg, mtlsOn, tlsErr = sectls.ServerTLS(*tlsCert, *tlsKey, *tlsClientCA)
		if tlsErr != nil {
			log.Fatal("[config] unable to load TLS certificate, key or client CA")
		}
	}
	if serving && *executionPolicy != "" {
		if _, err := security.Load(*executionPolicy); err != nil {
			log.Fatal("[config] execution policy unavailable or invalid")
		}
		if !policy.Durable() {
			log.Fatal("[config] execution policy requires durable execution")
		}
	}
	if *checkConfig {
		log.Printf("[config] static configuration valid: profile=%s auth=%s server-agent=%t; database, accounts and reachability not checked", *profile, mode, *serverAgent)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if serving {
		if _, address, err := telemetry.StartProfiling(ctx, *profilingAddr); err != nil {
			log.Fatalf("[profiling] %v", err)
		} else if address != nil {
			log.Printf("[profiling] administrative listener on %s", address)
		}
	}

	dialect, err := db.ParseDialect(*dbDriver)
	if err != nil {
		log.Fatalf("db driver: %v", err)
	}
	database, err := db.Open(dialect, *dbPath)
	if err != nil {
		if policy.Production() {
			log.Fatal("[config] database unavailable; check connection configuration and permissions")
		}
		log.Fatalf("db open: %v", err)
	}
	defer database.Close()
	// R6/DR — modo backup one-shot: -backup <dest> faz um snapshot online e sai.
	if *backupTo != "" {
		if err := db.OnlineBackup(database, *backupTo); err != nil {
			log.Fatalf("[backup] %v", err)
		}
		log.Printf("[backup] online snapshot written to %s", *backupTo)
		return
	}
	if *migrationTimeout <= 0 {
		log.Fatal("migration-timeout must be positive")
	}
	migrationCtx, migrationCancel := context.WithTimeout(context.Background(), *migrationTimeout)
	err = db.MigrateContext(migrationCtx, database)
	migrationCancel()
	if err != nil {
		log.Fatalf("db migrate: %v", err)
	}
	log.Printf("[db] driver=%s schema=%d supported=[%d,%d]", dialect, db.MaxSupportedSchema, db.MinSupportedSchema, db.MaxSupportedSchema)
	if *migrateOnly {
		return
	}

	auditKeyPath := *auditKey
	if auditKeyPath == "" {
		if dialect == db.Postgres {
			log.Fatal("PostgreSQL requires an explicit shared audit-key file")
		}
		auditKeyPath = *dbPath + ".audit.key"
	}
	auditStarted := time.Now()
	if *auditStartup != "incremental" && *auditStartup != "full" {
		log.Fatal("[config] audit-startup-verify must be incremental or full")
	}
	var auditBackground *db.AuditStartup
	// -audit-verify é o pedido explícito de verificação integral: nunca incremental.
	if *auditStartup == "full" || *auditVerify {
		log.Print("[audit] verifying full ledger before serving; large histories may take several minutes")
		if err := database.EnableAudit(auditKeyPath, *auditCapacity); err != nil {
			log.Fatalf("[audit] startup refused: %v", err)
		}
		log.Printf("[audit] ledger verified in %s", time.Since(auditStarted).Round(time.Millisecond))
	} else {
		started, err := database.EnableAuditIncremental(auditKeyPath, *auditCapacity)
		if err != nil {
			log.Fatalf("[audit] startup refused: %v", err)
		}
		if started.Deferred == 0 {
			log.Printf("[audit] full ledger verified in %s (%d records); signed checkpoint written", time.Since(auditStarted).Round(time.Millisecond), started.Head)
		} else {
			log.Printf("[audit] verified records %d..%d in %s from the signed checkpoint; records 1..%d are re-verified in the background", started.Deferred+1, started.Head, time.Since(auditStarted).Round(time.Millisecond), started.Deferred)
		}
		auditBackground = &started
	}
	if auditBackground != nil && !*auditVerify {
		go func(start db.AuditStartup) {
			// Só retorna por shutdown ou por falha de INTEGRIDADE. Nesta última o
			// checkpoint já foi apagado: encerrar faz o próximo boot verificar tudo
			// e recusar a partida, que é o comportamento de sempre para trilha violada.
			if err := database.VerifyAuditBackground(ctx, start, 10*time.Minute); errors.Is(err, db.ErrAuditBackground) {
				log.Fatalf("[audit] %v — stopping; the next start verifies the full ledger", err)
			}
		}(*auditBackground)
	}
	if *auditVerify {
		if *auditCheckpoint != "" {
			b, err := os.ReadFile(*auditCheckpoint)
			if err != nil {
				log.Fatal("independent checkpoint unavailable")
			}
			var checkpoint audit.ACK
			if err = json.Unmarshal(b, &checkpoint); err != nil {
				log.Fatal("invalid independent checkpoint")
			}
			if err = database.VerifyAuditCheckpoint(checkpoint.Stream, checkpoint.Seq, checkpoint.Hash); err != nil {
				log.Fatal(err)
			}
		}
		log.Print("[audit] ledger and supplied checkpoint verified")
		return
	}
	var auditToken string
	if *auditSIEMURL != "" {
		b, err := os.ReadFile(*auditTokenFile)
		if err != nil {
			log.Fatal("audit token file unavailable")
		}
		auditToken = strings.TrimSpace(string(b))
		if err = audit.ValidateDestination(*auditSIEMURL, auditToken, policy.Production()); err != nil {
			log.Fatal(err)
		}
	}

	if policy.Production() {
		if err := auth.BootstrapProduction(database, envOr("REGENTE_BOOTSTRAP_USER", "admin"), os.Getenv("REGENTE_BOOTSTRAP_PASSWORD"), *emergencyUser); err != nil {
			log.Fatalf("[config] %v", err)
		}
	}
	if err := runtimeprofile.Bind(database, policy); err != nil {
		log.Fatalf("[config] %v", err)
	}
	log.Printf("[config] profile=%s auth=%s server-agent=%t", *profile, mode, *serverAgent)

	// I1 — tracing OTLP (opt-in). Sem endpoint, no-op (zero overhead).
	otelShutdown, otelErr := telemetry.Init(context.Background(), *otelEndpoint, *otelService)
	if otelErr != nil {
		log.Printf("[otel] init failed (%v) — tracing off", otelErr)
	} else if *otelEndpoint != "" {
		log.Printf("[otel] tracing OTLP -> %s (service=%s)", *otelEndpoint, *otelService)
	}
	defer func() { _ = otelShutdown(context.Background()) }()

	// F11.10 — bootstrap admin if no users exist
	if !policy.Production() {
		bootstrap := func() error {
			if *insecureDev {
				return auth.Bootstrap(database)
			}
			return auth.BootstrapConfigured(database, envOr("REGENTE_BOOTSTRAP_USER", "admin"), os.Getenv("REGENTE_BOOTSTRAP_PASSWORD"))
		}
		if err := bootstrap(); err != nil {
			log.Fatalf("auth bootstrap: %v", err)
		}
	}
	_ = auth.PurgeExpiredSessions(database)

	// H3 — secrets manager. Ordem de resolução do PAT/webhook secret:
	//   1. flag/env explícito (-github-token / GITHUB_TOKEN, -github-webhook-secret)
	//   2. secrets provider (REGENTE_SECRET_<KEY> ou -secrets-file)  ← tira do DB em claro
	//   3. settings DB (persistido via UI; compat com o fluxo atual)
	secretStore := secrets.Default(*secretsFile)
	log.Printf("[secrets] provider chain: %s", secretStore.Name())

	effectiveToken := *ghToken
	if effectiveToken == "" {
		if v, ok := secretStore.Get("github_token"); ok {
			effectiveToken = v
			log.Printf("[secrets] github_token resolvido via provider")
		}
	}
	if effectiveToken == "" {
		var saved string
		if err := database.QueryRow(`SELECT value FROM settings WHERE key='github_token'`).Scan(&saved); err == nil && saved != "" {
			effectiveToken = saved
			log.Printf("[git] PAT loaded from settings (token via UI)")
		}
	}
	// P13 — webhook secret: flag/env > secrets provider > settings.
	effectiveWebhookSecret := *ghWebhookSec
	if effectiveWebhookSecret == "" {
		if v, ok := secretStore.Get("webhook_secret"); ok {
			effectiveWebhookSecret = v
			log.Printf("[secrets] webhook_secret resolvido via provider")
		}
	}
	if effectiveWebhookSecret == "" {
		var saved string
		if err := database.QueryRow(`SELECT value FROM settings WHERE key='webhook_secret'`).Scan(&saved); err == nil && saved != "" {
			effectiveWebhookSecret = saved
			log.Printf("[github] webhook secret loaded from settings")
		}
	}

	store := storage.NewFileStore(*workspace, *gitEnable)

	// === F13 GitOps boot ===
	var (
		gitOps   *storage.GitOps
		ghClient *storage.GitHubClient
		prWriter *storage.PRWriter
	)
	writeMode := storage.ParseWriteMode(*gitWriteMode)

	if *gitSource != "" {
		gitOps = storage.NewGitOps(*workspace, *gitSource, *gitBranch)
		gitOps.BindDefinitionStore(store)
		gitOps.InjectToken(effectiveToken)
		logSource := *gitSource // safe to log (no token)
		log.Printf("[git] source=%s branch=%s — ensuring clone...", logSource, *gitBranch)
		// O boot NÃO é fatal: um repo/PAT errado derrubava o processo, e com
		// Restart=always isso vira crash-loop — o operador fica sem UI justamente
		// na tela onde arrumaria a configuração. Aqui o server sobe, o motivo
		// aparece em /api/git/status e uma goroutine tenta de novo até conseguir.
		if err := gitOps.EnsureClone(); err != nil {
			log.Printf("[git] WARNING: workspace not synced: %v", err)
			log.Printf("[git] the server is UP and the UI is reachable. Retrying in the background (a transient failure recovers on its own; a PAT saved in Settings -> GitHub applies immediately). Wrong repository? sudo regente-configure (it restarts the service). The daily is skipped until then")
			go retryGitClone(gitOps)
		} else {
			st := gitOps.Status()
			log.Printf("[git] ready: %s@%s (last sync %s)", st.Branch, st.ShortSHA, st.LastSync.Format("15:04:05"))
		}
	} else {
		log.Printf("[git] offline mode (no -git-source): definitions are read from %s only. Point it at your own workspace repo to enable GitOps", *workspace)
	}
	// Ensure definitions dir exists after clone (or when git is off)
	if err := os.MkdirAll(*workspace+"/definitions", 0o755); err != nil {
		log.Fatalf("workspace init: %v", err)
	}

	if *ghRepo != "" {
		gh, err := storage.NewGitHubClient(effectiveToken, *ghRepo, effectiveWebhookSecret)
		if err != nil {
			// Erro de digitação em REGENTE_GIT_REPO (ex.: a URL inteira em vez de
			// owner/name) não derruba o server: só desliga push/PR/webhook.
			log.Printf("[github] WARNING: invalid -github-repo/REGENTE_GIT_REPO %q: %v — push/PR and the webhook stay OFF (expected format: owner/name)", *ghRepo, err)
		} else {
			ghClient = gh
		}
	}
	if ghClient != nil {
		gh := ghClient
		// Authoritative auth status:
		//  - explicit env/flag PAT (HasToken) enables both push AND PR/API ops.
		//  - embedded creds in source URL only enable push (clone/fetch).
		//  - neither = read-only.
		authMode := "none"
		switch {
		case gh.HasToken():
			authMode = "env-token"
		case gitOps != nil && gitOps.HasEmbeddedToken():
			authMode = "embedded-in-url"
		}
		log.Printf("[github] repo=%s/%s auth=%s webhook=%v", gh.Owner(), gh.Repo(), authMode, effectiveWebhookSecret != "")
	}

	if writeMode == storage.WriteModePRRequired {
		if gitOps == nil || ghClient == nil || !ghClient.HasToken() {
			log.Fatalf("[git] write-mode=pr-required requires -git-source, -github-repo and -github-token (env GITHUB_TOKEN)")
		}
		prWriter = &storage.PRWriter{
			Git:    gitOps,
			GH:     ghClient,
			Store:  store,
			Mode:   writeMode,
			Author: "regente",
		}
		log.Printf("[git] write-mode=pr-required (every save will open a PR)")
	} else {
		log.Printf("[git] write-mode=direct (saves write to disk; PR mode disabled)")
	}

	// Etapa 3+4+5 (2026-04-26) — Design SessionManager
	// Cada session vira clone Git efêmero em ./sessions/<sid>/.
	// Sem GitOps configurado, sessions ficam desligadas (UI degrada gracefully).
	var sessionMgr *storage.SessionManager
	if gitOps != nil {
		if *sessionsDir == "" {
			*sessionsDir = filepath.Join(filepath.Dir(filepath.Clean(*workspace)), "sessions")
		}
		if err := storage.CheckSessionDirectory(*sessionsDir); err != nil {
			log.Fatalf("[design] session storage unavailable: %v; set REGENTE_SESSIONS_DIR to a writable volume", err)
		}
		sessionMgr = storage.NewSessionManager(*sessionsDir, *gitSource, *gitBranch, effectiveToken, ghClient, database)
		if err := sessionMgr.Restore(); err != nil {
			log.Printf("[design] restore warning: %v", err)
		}
		log.Printf("[design] sessions enabled (root=%s, source=%s)", *sessionsDir, *gitSource)
		sessionMgr.StartGC(
			time.Duration(*designSessionTTLMin)*time.Minute,
			time.Duration(*designSessionGCTickMin)*time.Minute,
		)
	} else {
		log.Printf("[design] sessions disabled (no GitOps)")
	}

	h := hub.New()

	// R5 — bus: local (hub por-processo, default) ou distribuído via NATS (opt-in).
	// No modo distribuído, eventos web fazem fan-out entre nós e o dispatch é roteado
	// ao nó dono do agent — então o failover do líder não estranda agentes.
	var theBus scheduler.Bus = h
	var remotePresence api.RemotePresence // R5 — frota cross-nó na tela de Agentes; nil = single-node
	if strings.EqualFold(*busMode, "nats") {
		tr, err := bus.DialNATS(*natsURL)
		if err != nil {
			log.Fatalf("[bus] NATS connection failed: %v", err)
		}
		dbus := bus.NewDistributed(*nodeID, h, tr)
		if err := dbus.Start(); err != nil {
			log.Fatalf("[bus] distributed start: %v", err)
		}
		defer dbus.Stop()
		theBus = dbus
		remotePresence = dbus
		log.Printf("[bus] distributed via NATS url=%s node=%s", *natsURL, *nodeID)
	} else {
		log.Printf("[bus] local (per-process hub)")
	}

	sched := scheduler.New(store, database, theBus, time.Duration(*tickMs)*time.Millisecond)
	if *incrementalScheduler {
		sched.EnableIncremental()
	}
	sched.DemoMode = *demoMode
	sched.RuntimePolicy = policy
	sched.ExecutionPolicyPath = *executionPolicy
	sched.JobSecretsFile = *jobSecrets
	if policy.Durable() {
		sched.AttachDurable(execution.New(database, sched.Now))
	}
	if *demoMode {
		log.Printf("[scheduler] DEMO MODE — no agent online, jobs are mock-finalized OK (do not use in production)")
	}

	// SERVER-AGENT — o agente padrão EMBUTIDO: todo server executa jobs HTTP/REST
	// sozinho (quem quer disparar uma API dispara direto do SERVER-AGENT), sem
	// regente-agent externo. Registrado no hub como agente normal: aparece na
	// tela de Agentes e é pinável no Design. Não sobe em demo-mode (lá tudo é
	// mock — um agente real executaria HTTP de verdade no playground).
	if !policy.Durable() && *serverAgent && !*demoMode {
		serveragent.StartScoped(h, database, policy.Environment, func(id string, st domain.InstanceStatus, exit int, out string) {
			sched.FinishInstance(id, st, exit, out)
		})
		log.Printf("[agent] SERVER-AGENT embutido registrado (capabilities: HTTP/REST)")
	} else if !*serverAgent {
		log.Printf("[agent] SERVER-AGENT embutido DESLIGADO (-server-agent=false)")
	}

	// Opção B (2026-04-26) — daily lê definitions de Git fresh.
	// Sem GitOps atachado, daily cai pro modo legado (lê só do disco local).
	if gitOps != nil {
		sched.AttachGit(gitOps)
		log.Printf("[scheduler] daily-source=git (Option B — fetch+reset before each daily)")
	} else {
		log.Printf("[scheduler] daily-source=local (no GitOps)")
	}

	// === Bloco 2 — Control-M parity engines ===
	calStore := storage.NewCalendarStore(*workspace)
	sched.AttachCalendars(calStore)
	resTracker := scheduler.NewResourceTracker()
	// Registry de capacidade DURÁVEL: recarrega o que o operador configurou no
	// painel Recursos (tabela `resources`) — sem isto, restart zerava as quotas do
	// ambiente. Antes do RebuildResourcesFromRunning (que só reconstrói o USO).
	if err := resTracker.LoadFromDB(database); err != nil {
		log.Printf("[quotas] registry load failed: %v", err)
	}
	sched.AttachResources(resTracker)
	sched.AttachConditions(scheduler.NewConditionEngine(database))
	sched.AttachSLA(scheduler.NewSLAEngine(database, h))
	alertEngine := scheduler.NewAlertEngine(database, h)
	alertEngine.SeedDefaults()
	sched.AttachAlerts(alertEngine)
	if varStore, err := storage.NewVariableStore(database); err != nil {
		log.Printf("[bloco2] variables: %v (continuing without globals)", err)
	} else {
		sched.AttachVariables(varStore)
	}
	log.Printf("[bloco2] calendars/resources/conditions/sla/variables engines attached")
	log.Printf("[alerts] engine attached (Phase 8)")

	definitionsStarted := time.Now()
	log.Printf("[definitions] initializing snapshot (timeout=%s)", *definitionsBuildTimeout)
	if err := store.StartDefinitionCacheWithTimeout(ctx, *definitionsReconcileInterval, *definitionsBuildTimeout); err != nil {
		log.Fatalf("[definitions] snapshot initialization: %v", err)
	}
	log.Printf("[definitions] snapshot ready in %s", time.Since(definitionsStarted).Round(time.Millisecond))
	if *auditSIEMURL != "" {
		go (&audit.Exporter{DB: database, URL: *auditSIEMURL, Token: auditToken, BatchSize: *auditBatchSize}).Run(ctx)
	}

	// G1 — leader election. Postgres: advisory lock (vários nós, 1 líder).
	// SQLite/nó único: sempre líder.
	if dialect == db.Postgres {
		elector := leader.NewPgAdvisory(database.Raw(), leader.DefaultAdvisoryKey, 5*time.Second)
		elector.Start(ctx)
		sched.AttachLeader(elector)
		log.Printf("[ha] leader election: %s", elector.Describe())
	} else {
		sched.AttachLeader(leader.SingleNode{})
		log.Printf("[ha] leader election: %s", leader.SingleNode{}.Describe())
	}

	// R7 — auto-SLO do control plane: o servidor vigia a própria saúde e alerta pelos
	// mesmos canais (Slack/webhook/e-mail/PagerDuty). Só o líder publica; DB caído é logado.
	if *selfmon {
		mon := scheduler.NewControlPlaneMonitor(
			alertEngine, sched.LastTick, sched.IsLeader,
			func(c context.Context) error { return database.PingContext(c) },
			func() int { return len(h.OnlineAgents()) },
			time.Duration(*selfmonInterval)*time.Second,
			time.Duration(*selfmonTickStale)*time.Second,
		)
		mon.SetAgentAdmissions(sched.AgentAdmissions)
		mon.Start(ctx)
		log.Printf("[selfmon] R7 control-plane monitor ON (interval=%ds, tick-stale=%ds)", *selfmonInterval, *selfmonTickStale)
	} else {
		log.Printf("[selfmon] R7 control-plane monitor OFF (-selfmon=false)")
	}

	// Enterprise/HA — quotas (F15) são in-memory e vivem no líder. Após restart/
	// failover, reconstrói o uso a partir das instances RUNNING (estado durável)
	// para não furar a capacidade ao retomar o dispatch.
	if n, err := sched.RebuildResourcesFromRunning(); err != nil {
		log.Printf("[quotas] tracker rebuild failed: %v", err)
	} else if n > 0 {
		log.Printf("[quotas] tracker rebuilt: %d RUNNING instances re-registered", n)
	}

	// Unificação de dependências → pool de condições (2026-07-17): backfill
	// one-time para instances ordenadas antes do upgrade (pai já OK ⇒ semeia a
	// condição sintetizada; guardado por meta_flags).
	sched.MigrateConditionsUnify()

	// M1 (schemaV18): backfill one-time das colunas congeladas do Monitoring
	// (label/job_type/conds/…) a partir do definition_snapshot + congelamento
	// da união produtor nos snapshots em voo. Guardado por meta_flags.
	sched.MigrateMonitoringSnapshot()

	// F15 (schemaV19): backfill one-time da coluna `resources` congelada a partir
	// do definition_snapshot — entrada do card WAIT RESOURCE. Guardado por meta_flags.
	sched.MigrateResourcesSnapshot()

	// CL (schemaV21): backfill one-time da coluna `cond_logic` congelada — entrada
	// das linhas OR do grafo (CL-4). Guardado por meta_flags.
	sched.MigrateCondLogicSnapshot()
	if policy.Durable() {
		allowSSH := !policy.Production() || policy.ControlPlane == "http-ssh"
		if err := sched.StartDurableInternal(ctx, h, filepath.Join(*workspace, "runtime"), *nodeID, version, *serverAgent, allowSSH); err != nil {
			log.Fatalf("[execution] durable internal worker: %v", err)
		}
	}

	// Enterprise/Operação — reconciler de drift GitOps (opt-in). O git-poll já
	// auto-sincroniza; este fecha o lado OPERACIONAL: quando runtime≠Git, alerta
	// pelos MESMOS canais do R7 (Slack/PagerDuty/…), e o modo "sync" reconcilia
	// sozinho (útil quando o git-poll está desligado). Só o líder reconcilia.
	if gitOps != nil && *driftReconcileSec > 0 {
		rec := scheduler.NewDriftReconciler(
			func() (bool, string, error) { d, err := gitOps.CheckDrift(); return d, gitOps.Status().RemoteSHA, err },
			func() error {
				if e := gitOps.SyncFromRemote(); e != nil {
					return e
				}
				sched.ReloadDefs()
				return nil
			},
			sched.IsLeader,
			func(remoteSHA, detail string) {
				alertEngine.FireSystem("git-drift", "Workspace drifted from Git", "warning",
					"Runtime diverged from the repository (remote "+remoteSHA+"). "+detail, int64(*driftReconcileSec)*1000)
			},
			*driftReconcileMode,
			time.Duration(*driftReconcileSec)*time.Second,
		)
		rec.Start(ctx)
		log.Printf("[reconciler] drift GitOps ON (interval=%ds, mode=%s)", *driftReconcileSec, *driftReconcileMode)
	}

	// Fase 1/2 (serverless) — modo de scheduler + papel do processo.
	//   -role=all|api|scheduler   (REGENTE_ROLE)   — quais responsabilidades este nó assume
	//   -scheduler=internal|external (REGENTE_SCHEDULER) — ticker em goroutine vs cron externo
	// Defaults (all+internal) = daemon clássico, comportamento idêntico ao anterior.
	var schedulerDone chan struct{}
	runsScheduler := *role == "all" || *role == "scheduler"
	switch {
	case !runsScheduler:
		log.Printf("[scheduler] role=%s — this node does NOT run scheduling (serves the API only)", *role)
	case *schedulerMode == "external":
		// Sem ticker interno: defs carregadas no boot; cron externo bate em
		// POST /api/scheduler/tick para dirigir daily+dispatch (scale-to-zero).
		sched.ReloadDefs()
		// ARCH-3 — no serverless não há líder de longa duração segurando o
		// dispatch; dois containers podem receber tick ao mesmo tempo. Liga o
		// advisory lock POR-TICK (Postgres) pra serializar ticks sobrepostos. É
		// higiene (o claim atômico já garante corretude); no-op fora do Postgres.
		sched.EnableTickLock()
		log.Printf("[scheduler] mode=external — no internal ticker; drive it via POST /api/scheduler/tick (+/scheduler/daily)")
	default:
		// Antes de aceitar trabalho, validar a fila local e o recibo no banco.
		if err := sched.StartEventQueue(); err != nil {
			log.Fatalf("[scheduler] cannot open instance event queue: %v", err)
		}
		schedulerDone = make(chan struct{})
		go func() {
			defer close(schedulerDone)
			sched.Run(ctx)
		}()
		log.Printf("[scheduler] mode=internal — ticker every %s", time.Duration(*tickMs)*time.Millisecond)
	}

	// F13.1 — polling opcional
	if gitOps != nil && *gitPollSec > 0 {
		log.Printf("[git] polling every %ds", *gitPollSec)
		api.StartGitPolling(ctx, gitOps, *gitPollSec, func() {
			sched.ReloadDefs()
			theBus.BroadcastWeb("definition.changed", map[string]string{"reason": "git-poll"})
			theBus.BroadcastWeb("folder.changed", map[string]string{"reason": "git-poll"})
		}, theBus)
	}

	// A falha do IdP preserva a política; somente hybrid mantém senha normal.
	var oidcProvider *oidc.Provider
	if mode == "oidc" || mode == "hybrid" {
		cfg := oidc.Config{
			Issuer:       *oidcIssuer,
			ClientID:     *oidcClientID,
			ClientSecret: secretStore.GetOr("oidc_client_secret", *oidcClientSecret),
			RedirectURL:  *oidcRedirectURL,
			DefaultRole:  *oidcDefaultRole,
		}
		if !cfg.Enabled() || !auth.Role(cfg.DefaultRole).Valid() {
			log.Fatal("[auth] incomplete OIDC configuration or invalid initial role")
		}
		p, err := oidc.Discover(ctx, cfg)
		if err != nil {
			log.Printf("[auth] OIDC unavailable; policy remains %s; fix provider and restart: %v", mode, err)
		} else {
			oidcProvider = p
			log.Printf("[auth] SSO/OIDC active: issuer=%s client=%s", *oidcIssuer, *oidcClientID)
		}
	} else {
		log.Printf("[auth] mode=local (admin/password)")
	}

	// Segurança — sink de auditoria p/ SIEM (sempre JSON em stderr; POST se -audit-siem-url).
	auditSink := audit.New("")
	if *auditSIEMURL != "" {
		log.Printf("[audit] SIEM export -> %s", *auditSIEMURL)
	}

	// REGENTE_TOKEN é admin-equivalente (bypassa o login). Se ficou no valor de
	// exemplo, avisa alto e claro: é o erro de segurança mais fácil de cometer
	// numa instalação nova, e o único jeito de o operador perceber é no log.
	if !policy.Production() {
		switch strings.TrimSpace(*apiToken) {
		case "dev-token", "change-me":
			log.Printf("[security] WARNING: REGENTE_TOKEN is still the example value (%q). It is ADMIN-EQUIVALENT and bypasses the login — anyone who reaches this port owns this Regente. Remove the legacy token and configure production; see docs/safe-bootstrap.md", *apiToken)
		}

	}
	// Segurança — de quem o server aceita X-Forwarded-For/X-Real-IP. Config
	// ERRADA aqui é falha de segurança (audit forjável), então não cai em
	// default silencioso: valor inválido derruba o boot.

	router := api.NewRouter(api.Config{
		RuntimePolicy: policy,
		ExecutionLab:  *executionLab,
		Store:         store,
		DB:            database,
		Hub:           h,
		Events:        theBus,
		Scheduler:     sched,
		Token:         *apiToken,
		Git:           gitOps,
		GitHub:        ghClient,
		PRWriter:      prWriter,
		WriteMode:     writeMode,
		Sessions:      sessionMgr,
		OIDC:          oidcProvider,
		AuthMode:      mode,
		EmergencyUser: *emergencyUser,
		AppURL:        *appURL,
		Audit:         auditSink,
		SPADir:        *spaDir,
		DocsDir:       *docsDir,
		Presence:      remotePresence,
		NodeID:        *nodeID,
		Version:       version,

		TrustedProxies: trustedProxies,
	})

	// Administração local (socket 0600): só com o papel que serve a API e fora
	// dos modos one-shot. Falha ao abrir não derruba o server — é um atalho de
	// operação, não parte do contrato de execução.
	if *adminSocket != "" {
		if err := api.ServeLocalAdmin(ctx, *adminSocket, api.LocalAdminHandler(database, sched.DurableEngine)); err != nil {
			log.Printf("[admin] local admin socket disabled: %v", err)
		} else {
			log.Printf("[admin] local admin socket on %s (root and the service user only)", *adminSocket)
		}
	}

	if *spaDir != "" {
		log.Printf("[spa] servindo o frontend de %s (single-origin: UI+API+WS na porta %s)", *spaDir, *addr)
	}
	if *docsDir != "" {
		log.Printf("[docs] servindo o site de docs de %s em /docs", *docsDir)
	}

	// Segurança — TLS/mTLS opcional. Sem -tls-cert segue em HTTP plano.

	// I1 — otelhttp instrumenta todas as rotas (latência/status por endpoint).
	srv := &http.Server{Addr: *addr, Handler: otelhttp.NewHandler(router, "regente-server"), ReadHeaderTimeout: 10 * time.Second}
	if tlsCfg != nil {
		srv.TLSConfig = tlsCfg
	}

	go func() {
		gitState := "off"
		if gitOps != nil {
			gitState = fmt.Sprintf("on(mode=%s)", string(writeMode))
		} else if *gitEnable {
			gitState = "local-commit"
		}
		scheme := "http"
		if tlsCfg != nil {
			scheme = "https"
			if mtlsOn {
				scheme = "https+mTLS"
			}
		}
		log.Printf("regente-server %s listening on %s [%s] (workspace=%s, db=%s, gitops=%s)", version, *addr, scheme, *workspace, db.RedactDSN(*dbPath), gitState)
		var err error
		if tlsCfg != nil {
			err = srv.ListenAndServeTLS("", "") // certs já no TLSConfig
		} else {
			err = srv.ListenAndServe()
		}
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("http: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Println("shutting down...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
	// Primeiro terminar o tick e persistir seus eventos pendentes.
	sched.BeginStop()
	cancel()
	if schedulerDone != nil {
		<-schedulerDone
	}
	sched.Stop()
}

// retryGitClone — o workspace não sincronizou no boot (repo errado, PAT ausente,
// rede fora). Em vez de derrubar o processo, tentamos de novo em background com
// backoff até 5 min. O operador conserta a config pela UI/regente-configure e o
// GitOps se liga sozinho, sem reiniciar o serviço.
func retryGitClone(g *storage.GitOps) {
	delay := 15 * time.Second
	const maxDelay = 5 * time.Minute
	for {
		time.Sleep(delay)
		if err := g.EnsureClone(); err != nil {
			log.Printf("[git] still not synced (%v) — next attempt in %s", err, delay)
			if delay < maxDelay {
				delay *= 2
				if delay > maxDelay {
					delay = maxDelay
				}
			}
			continue
		}
		st := g.Status()
		log.Printf("[git] recovered: %s@%s — GitOps is live (no restart needed)", st.Branch, st.ShortSHA)
		return
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// intEnvOr — como envOr, mas para flags numéricas (valor inválido cai no default).
func intEnvOr(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

// defaultNodeID — id do nó para presence/routing (R5); usa o hostname da máquina.
func defaultNodeID() string {
	if h, err := os.Hostname(); err == nil && h != "" {
		return h
	}
	return "regente-1"
}
