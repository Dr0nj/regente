# 🎼 Regente — Roadmap

> **07/11/2026 — PRIORIDADE IMEDIATA: estabilizar 28.800 jobs/dia.**
> A trilha **PERF-00–06** abaixo precede novas funcionalidades e expansão de escala.
> Plano corrigido: [implementação urgente de capacidade e recuperação](plans/2026-11-07-capacidade-recuperacao.md).
> Publicação deste planejamento não significa implementação, release ou aceite na VPS.

> **03/11/2026 — Kubernetes: EM DESENVOLVIMENTO E TESTES.** Instalador,
> imagens e receitas permanecem experimentais, sem aceite produtivo na VPS.
> As qualificações locais registradas abaixo não alteram esse status. Após o
> incremento de onboarding, a prioridade passa aos testes funcionais e à busca
> de bugs da instalação nativa do servidor Linux na VPS.

> **Fonte única de status (single source of truth) E tracking de tudo que foi entregue.**
> Este arquivo é a verdade sobre "o que já foi feito / o que falta" — e o §✅ Entregue é
> detalhado o suficiente pra cada tópico virar **doc/feature** depois. O README é só
> **apresentação de produto** (conceito, capacidades, guias) e aponta pra cá; não repete
> roadmap. Se algo divergir, ESTE arquivo vence.
>
> **Estrutura:** [§🔜 Backlog](#-backlog-o-que-falta) = o que falta (a lista que a gente faz
> crescer) · [§✅ Entregue](#-entregue-tracking-por-tópico) = tudo pronto, por tópico ·
> [§📜 Changelog de entregas](#-changelog-de-entregas) = o mesmo em ordem cronológica, com o porquê.
>
> ⛔ **REGRA DE STATUS.** A **§🔜 Backlog** é o **ÚNICO registro do que está aberto** — nada
> de pendente pode existir só numa seção de baixo. As seções marcadas *SPEC/histórico* (visão de
> produto, features avançadas) descrevem o *racional*, não o status: se divergirem da §Backlog,
> a §Backlog vence. Ao **entregar** um item: tire a linha do §Backlog, escreva o tópico detalhado
> no §Entregue e some uma linha no §Changelog. Ao **abrir** um item novo: só adicione no §Backlog.
> Sem barras de progresso nem porcentagens — de propósito (confundem mais do que ajudam).
>
> Documento vivo · revisão **2026-11-02** — o marco de manutenção de **2026-07-30**
> descreve as trilhas originais. O ciclo enterprise iniciado em setembro está ativo:
> I04/I05/I06/I07/I08/I09/I10/I11/I12/I13/I14/I15/I16, E04 e DOC-01–DOC-14 entregues; I17 segue na §Backlog. Manutenção histórica
> não cancela incrementos explicitamente solicitados nem significa homologação produtiva.
> Estratégia de arquitetura em [`architecture-future.md`](architecture-future.md);
> apresentação de produto no [`../README.md`](../README.md).

## 📊 Visão geral

> Sem barras de progresso ou porcentagens — de propósito: cada trilha ou está **Entregue**
> (com tudo detalhado em §✅ Entregue, tópico a tópico, pra depois virar doc/feature) ou tem
> itens no **Backlog** (§🔜 Backlog, a lista que a gente vai fazendo crescer). O que não está
> em nenhum dos dois não é escopo ainda.

**Trilhas ENTREGUES** (detalhe em [§✅ Entregue](#-entregue-tracking-por-tópico)):

- **Núcleo / enterprise clássico** — GitOps, daily imutável, dependências com condições, Force Order, executores.
- **Identidade visual / UI** — logo próprio, topbar premium, 17 temas (13 escuros + 4 claros), login, sidebars flutuantes, canvas.
- **Alerting** — motor de regras + routing multi-canal por regra + cooldown + ciclo de vida.
- **Resiliência operacional (R1–R7)** — supervisão, panic-recovery, health real, DR/backup, auto-SLO.
- **Serverless portátil** — gatilho externo, transporte plugável (long-poll · SSE · NATS), WASM, adapters de nuvem, lock-por-tick, gatilho de daily dedicado.
- **Enterprise readiness** — Postgres/HA, segurança (RBAC/SSO/mTLS/SIEM), operação, qualidade, backlog E1–E6.
- **Materialização, consulta e UI em escala (histórico)** — relatos P1/P2/P3 de junho/julho de 2026 sobre até 1M registros; não homologam 1M execuções/dia. [Proveniência e limites](capacity-guarantees.md).
- **Aprofundamento enterprise** — lifecycle da daily, On-Do, cyclic, CONFIRM, DATABASE, `%%` vars, CTM-1/2/3.
- **Condições AND/OR (CL-1…CL-6)** — lógica booleana DNF na entrada (grupos E/OU + operador de topo), token `$TIME` (fallback "condição OU horário"), editor no drawer, linhas OR no canvas, imutabilidade M1 (`cond_logic` schemaV21). Tema Condições 100%.
- **Diferenciais além do modelo clássico** — Explain/Diff/Blast/Dry Run/Neighborhood/RCA/Event log/NL-query + D-1…D-15.
- **Jobs as code (modo CODE)** — editor YAML do working set no Design + CODE-1 (guia do schema, lint ao vivo).
- **Agent-native (MCP)** — servidor stdio com **11 read + 11 write** gated (MCP-1 fechado 2026-07-08).
- **Features avançadas (ADV-1..8)** — schema por jobType, multi-ambiente, What-If/Stats, MFT, archives/retention, CLI/SDK, site de docs, executores AWS Batch/Glue/Step.
- **Contrato de API (OpenAPI)** — API-1: spec curada escrita à mão + viewer self-contained em `/api-docs`, embutidos no binário.
- **Higiene react-hooks (catraca RH-1..4)** — o app passou site-a-site pelas 4 regras react-hooks/react-refresh: mecânico consertado (immutability da sidebar, refs de resizable/espelho-de-câmera, A1/A2/A3 das cargas iniciais) + deliberado ANOTADO com motivo (câmera, autosave/invariante 4, resets on-dep-change do drawer M1); as 4 regras subiram pra `error` → `npm run lint` (gate CI) bloqueia violação nova. **38→0 warnings** (2026-07-21).
- **Idioma — produto e documentação 100% em inglês (I18N-1..7)** — SPA, mensagens do server, CLI, output do agente, o contrato **OpenAPI** público (+ viewer `/api-docs`), os scripts de instalação/operação e a **documentação publicada** (READMEs + `docs/*.md`) passaram a falar só inglês; termos canônicos do domínio (Schedule · On/Do · ODAT · Force Order · Set OK…) e identificadores de máquina ficaram intactos. Comentário de código, mensagem de commit e o `roadmap.md` seguem em pt-BR. A doc virou **site estático publicado** (https://dr0nj.github.io/regente/) que também abre offline do `docs/site/` commitado, com a **referência de API** self-contained junto. Entregue 2026-07-24 (produto) e 2026-07-27 (docs).
- **Output × Logs (OL-1..OL-4)** — o **sysout da EXECUÇÃO** saiu da trilha de auditoria: tabela própria `instance_output` **por tentativa** (schemaV22), API `/instances/{id}/output` (live-tail), **aba Output ao vivo** com seletor de tentativa (retry deixa de perder o sysout da tentativa falha), e evento **`wait` edge-triggered** na timeline (a espera vira história consultável). O feed/export de auditoria deixam de vazar sysout. Paridade enterprise clássica. Entregue 2026-07-22.

- **Revisão técnica REV-01–05** — concluída nas releases v0.2.60–v0.2.62; publicação, CI e limites detalhados em §✅ Entregue.
- **Kubernetes-01–05** — implantação híbrida qualificada no laboratório local: baseline, célula HTTP, ponte SSH, migração gradual e pod por execução. AWS, HA, capacidade produtiva e aceite humano I17 permanecem fora dessa qualificação.

- **Fase Z — divulgação** — artefatos entregues 2026-07-13/28 (`docs/case-study.md` + os 4 posts) e **publicação FEITA em 2026-07-29** (artigo + post do perfil pessoal). Trilha fechada.

**Itens ainda ABERTOS** (detalhe em [§🔜 Backlog](#-backlog-o-que-falta)).
A política de manutenção de 30/07 refere-se às trilhas antigas abaixo; a fila
enterprise de setembro e a remediação documental têm escopo e aceite próprios:

- **EC-00–EC-07 / GLUE-02–03** — compatibilidade enterprise iniciada em 30/10; inventário, plano de revisão e composição AAPI plana entregues, com conversão/semântica e demais gates ainda abertos. AWS GLUE-03 adiada.
- **I17 / EC-05 humano** — preparação técnica entregue; piloto real e aceite independente adiados pelo usuário.
- **Fase V / V6** — **V1–V5 entregues** (install single-origin 3-formas · bundle+one-liner · config guiada · hospedagem enterprise nginx+TLS · agente sandbox). O deploy "1 caixa" 24/7 está pronto ponta a ponta; **V6** (docker-compose) era opcional desde 2026-07-11 e agora está **congelado**.
- **V-LIVE-TEST / LT-3..LT-11** — campanha de teste da instância 24/7, **amarrada à vida do VPS** (é custo de mantê-lo no ar, não trabalho de produto).
- **AI-1 (`AI_AGENT`)** — visão futura, nunca committada; **congelada**.

> ✅ **Validação em infra real — trilha FECHADA (2026-07-11):** os dois resíduos (secrets via provider · SSH
> agente como serviço) foram validados AO VIVO. Detalhe em [§🧪 Validação em infra real](#-validação-em-infra-real).

> 🏁 **Marco histórico (2026-06-24):** fechamento das trilhas estruturais originais.
> P1 reportou materialização de 1M em ~17s; P2 summary/page em 51ms/18ms **a 100k**;
> P3 reportou UI sobre 1M registros semeados. Logs originais e manifesto completo
> não foram recuperados nesta revisão. Não é homologação de execuções/dia nem
> capacidade no VPS instalado posteriormente. [Inventário](capacity-guarantees.md).

Legenda: ✅ pronto · 🟡 em andamento · ⬜ a fazer · ⭐ recomendado · 🔴 prioridade

---

## 🔜 Backlog (o que falta)

### PERF — limites e aceite operacional após a entrega local

Implementação PERF-00–05, campanha PERF-06 no envelope medido e issue #39
concluídas localmente; evidências e histórico em §✅ Entregue. Escopo de publicação
confirmado pelo usuário em 12/11: entregar com o limite medido, sem aguardar 1M/dia.

- **Escala acima de 100 mil/dia:** 250 mil/dia excedeu ACK/outbox; 1 milhão/dia
  não executado. Exige novo desenvolvimento e qualificação, sem reduzir budgets.
- **VPS:** implantação controlada, perfil vivo e comparação operacional ainda
  pendentes; o laboratório local não mede a CPU da VPS nem encerra esse aceite.
- **Diagnóstico ao vivo na VPS (13/11) — correções entregues, aceite em medição:**
  perfil de CPU e banco reais mostraram o scheduler parado numa consulta que
  varria o histórico a cada tick (14,3 s para 4 linhas), git poll e digest lendo
  28,8 mil arquivos com o sistema ocioso, e a UI congelada numa normalização
  O(n²) de condições. Schema 34 (índices parciais), poll e digest por mudança,
  compressão na origem, contrapressão no WebSocket e na tela. Causas, medições e
  o que continua aberto em [performance-recovery](performance-recovery.md#production-diagnosis-of-2026-11-13)
  e [frontend-performance](frontend-performance.md#large-dailies-measured-browser-behaviour-2026-11-13).
  **Não qualifica 1M/dia:** a UI ainda recebe a diária inteira, a auditoria divide
  o banco operacional e o steal de CPU do host segue sem causa provada.
- **Boot de 28 min por verificação integral da auditoria (13/11) — corrigido:**
  o boot passa a verificar só o trecho posterior a um checkpoint local assinado
  (`-audit-startup-verify=incremental`, default); o restante é reverificado em
  segundo plano e um banco atrás do checkpoint é recusado. Detalhe e o que muda
  na garantia em [failure-resistant-audit](failure-resistant-audit.md#startup-verification).
- **Incidente de inicialização (13/11):** recuperação da VPS após repetição de
  verificação integral da auditoria seguida de timeout de 30s nas definições;
  medir novamente disponibilidade, filas e CPU após o hotfix. Aceite operacional
  permanece aberto até essa verificação.

### Onboarding Linux — incremento em validação (03/11/2026)

Remoção do roteamento/bloqueio por ambiente, compatibilidade dos agentes existentes,
layout compacto por dependências e explicação de condições no Set OK implementados.
Testes locais e publicação do incremento em acompanhamento. A validação funcional
na VPS continua aberta até atualizar e verificar jobs/condições na nova versão.


### Prioridade operacional — servidor Linux na VPS (03/11/2026)

Retomar os testes funcionais da instalação nativa Linux, reproduzir bugs na VPS
e registrar evidência de cada correção. Kubernetes permanece **EM DESENVOLVIMENTO
E TESTES**, com evolução pausada por decisão do mantenedor após o incremento de
onboarding. O instalador possui qualificação local; aceite na VPS, operação
continuada e renovação completa de PKI ainda não estão qualificados.

> **Pergunta "o que falta?" → responde AQUI e só aqui.** Esta lista contém **TODO** item
> em aberto do projeto: se não está abaixo, está **entregue** (§✅ Entregue) ou nunca foi
> escopo. Cada item tem um **ID estável** e um **ponteiro `→ §…`** pra spec. É a área que a
> gente vai **fazendo crescer** — quando um item fecha, ele sai daqui e vira um tópico
> detalhado em §✅ Entregue (+ linha no changelog). As caixinhas espalhadas nas seções de
> baixo **não valem** como status (ver ⛔ REGRA DE STATUS no topo).

### Compatibilidade enterprise — ciclo autorizado em 30/10/2026

Trilha originada na avaliação de 21 sugestões enterprise de 30/10/2026 e incorporada
ao roadmap em `1a88f9e`, após autorização. Já existia antes da análise técnica de
01/11/2026 que originou REV-01–05; suas pendências não são resíduos daquela revisão.

Plano sanitizado, sem inventários ou referências de organizações: [contrato e critérios](enterprise-compatibility.md). Implementação por incrementos; nenhum item abaixo equivale a homologação produtiva.

- **EC-00 — contrato/corpus:** exemplos inteiramente sintéticos, fontes e versões explícitas, cobertura de parsing separada de semântica e execução. Fixar versão alvo antes de prometer equivalência.
- **EC-01 — importação AAPI offline:** inventário, plano de revisão EC-01b e composição explícita plana EC-01c em `server/cmd/inventoryaapi`; conversão executável, composição hierárquica, resolução de herança e cobertura semântica ainda pendentes. Nada executável enquanto houver perda material ou comportamento desconhecido.
- **EC-02 — planejamento:** variáveis por folder/data e pools, eventos Add/Wait/Delete, calendários importados, ciclos e locks compartilhados/exclusivos; preservar dependências externas.
- **EC-03 — observação/shadow:** snapshots e diagnóstico/diff externos antes de conector autorizado; nenhuma execução, notificação ou escrita operacional; divergências e inconclusivos separados.
- **EC-04 — operação:** Connection Profiles, Vault/Secrets Manager, grupos de agentes, políticas configuráveis, alertas correlacionados por tentativa e extração de output; homologação de IdP/RBAC/auditoria e proxy de saída.
- **EC-05 — piloto de execução:** subconjunto compatível autorizado, dono/janela/rollback e ausência de execução concorrente entre plataformas; aceite humano I17 preservado.
- **EC-06 — adapters:** SOAP com resultado funcional, DataStage por operação/retorno, transferência/watchers com retomada e Windows serviço/RunAs; qualificação independente por adapter.
- **EC-07 — uso/custo:** ledger auditável de ordens/tentativas/reruns e agregações diárias/mensais/trimestrais por dimensões configuráveis; custo estimado separado de cobrança contratual.
- **GLUE-02 — execução durável e segura:** identidade persistida de JobRun, observação após restart, submissão ambígua sem replay, cancelamento contextual, credenciais temporárias e política de rede/segredos. Não habilitar adapter em política restrita antes desse gate.
- **GLUE-03 — homologação AWS futura:** IAM, região, runtime, rede e custos em ambiente autorizado. **Adiada: não há conta paga de teste; nenhuma chamada real ou recurso AWS no CI.** Mocks não encerram este item.

Ordem: EC-00/EC-01 → EC-02 → EC-03 → fundação operacional/piloto; adapters por valor. Glue avança localmente em incrementos sem custo de nuvem.

### Base empresarial e identidade — ciclo iniciado em 2026-09-10

- **I17 — recuperação e piloto operacional:** preparação técnica autorizada em 14/10/2026: ensaio integrado de snapshot anterior a efeito/checkpoint, restore coerente e [runbook/dossiê](operational-recovery-pilot.md). **Etapa operacional com segundo mantenedor humano e piloto real adiada pelo usuário em 14/10/2026.** Ambiente/janela, metas aceitas e aceite independente serão definidos na retomada. Publicação da preparação técnica não conclui I17; CI não substitui esse aceite.

Escopo ativo deste ciclo: separar credenciais humanas de execução e preparar as
próximas garantias. Não representa homologação empresarial completa.

### 🧰 Modo manutenção *(decidido em 2026-07-30)*

> **Decisão histórica de 2026-07-30**, preservada abaixo no contexto da época.
> O ciclo enterprise de setembro e os incrementos DOC solicitados posteriormente
> são fila ativa com aceite próprio. O texto histórico não altera o status atual.

**A decisão.** Todas as trilhas estruturais estão entregues e a Fase Z (publicação) fechou em
2026-07-29. O que sobrou aberto — V6, LT-3..LT-11, AI-1 — não muda o que o projeto **prova**
pra quem chega nele. O sinal de aposentadoria de um roadmap não é "o código acabou": é **mais
engenharia parar de mudar a história que o projeto conta**, e esse ponto foi cruzado. O gargalo
hoje é distribuição, não build: o artigo saiu em 2026-07-29 e rendeu 17 leituras, 0 star, 0
seguidor. Continuar codando aqui seria confundir o confortável com o útil.

**O piso (isto continua sendo feito).**

- CI verde na `main` — `staticcheck` + `npm run lint` seguem como gate.
- Dependência com CVE. O `.github/dependabot.yml` (mensal, agrupado) transforma isso em uma
  revisão por mês; patch de segurança chega fora do calendário pelo *Dependabot security updates*
  — **ligado de verdade em 2026-07-30** (`vulnerability-alerts` + `automated-security-fixes`
  estavam DESLIGADOS quando esta seção foi escrita, ver changelog).
- **Falha de segurança no código PRÓPRIO** que exponha credencial, fure autenticação ou corrompa
  a trilha de auditoria. Acrescentado em 2026-07-30, quando o piso original (só "CVE em
  dependência") não cobriu o `middleware.RealIP` — um GHSA que chegou POR uma dependência mas
  cuja correção era no nosso código. Mesma lógica do CVE: não é feature, é dívida que só piora,
  e o achado é pontual. ⚠️ **Isto não é porta pra UX**: mensagem confusa, dev-mode que engana e
  "ficou feio" continuam congelados — o critério é exposição de credencial / autenticação /
  auditoria, não desconforto.
- Issue ou PR de terceiro **respondida** — é a única coisa aqui que tem outra pessoa do outro lado.
- Bug que quebre o caminho de instalação do README (`curl | bash` → primeiro job rodando). É a
  primeira impressão; se ela quebra, o projeto inteiro deixa de provar o que provava.

**Congelado (não se faz sem puxada externa).** V6 (compose/Knative) · AI-1 (`AI_AGENT`) ·
qualquer paridade nova com orquestrador clássico · tema, UI, refactor por gosto. "Puxada externa"
= issue de alguém real, adoção, ou uma conversa concreta que dependa daquilo. Vontade não conta.

**LT-3..LT-11 estão amarrados à vida do VPS.** A campanha só existe porque existe uma instância
24/7 pra apodrecer; ela é o **custo** de manter `regentehub.com` no ar, não trabalho de produto.
Se o VPS for desligado na revisão, a campanha morre junto. Até lá vale rodar os que protegem a
instância viva quando o `live-check.sh` acusar (LT-5 reboot · LT-7 restore · LT-11 PAT/GitHub) —
e o LT-4 (virada do dia em produção) tem valor **narrativo**, não de engenharia: é a semântica
mais difícil do produto rodando pela primeira vez fora de teste, o que rende texto.

**Revisão marcada: 2026-09-30.** Critérios escritos ANTES, pra decisão não virar humor do dia:

| Sinal em 30/09 | Leitura | Ação |
|---|---|---|
| Alguém de fora instalou / abriu issue / deu star fora da rede | Existe puxada real | Investir **reativamente**, escopado nessa puxada |
| Apareceu em entrevista ou conversa e abriu porta | O ativo já pagou | Nada a fazer — mantém o piso |
| Silêncio nas duas frentes | É peça de portfólio, não produto | Mantém o piso, **desliga o VPS**, encerra LT-* |

**O VPS é o único item com custo recorrente.** Ele só se justifica enquanto for demo viva pra
onde se aponta alguém. Se em 30/09 ninguém foi apontado pra lá, desliga — o `curl | bash` prova
a mesma coisa sem mensalidade.

**Fora de escopo, explicitamente:** propor o Regente como substituto de orquestrador em ambiente
corporativo. Bus factor 1 em esteira crítica, e o autor vira fornecedor da própria avaliação
técnica (+ risco de cessão de PI). O que o projeto rende profissionalmente é **conhecimento de
domínio**, não o binário.

### 🚀 Fase V — Self-hosting em VPS de caixa única (24/7)

> **Cenário-alvo (pedido 2026-07-11):** subir um VPS Linux (ex.: Hostinger), rodar
> `install`, apontar pro GitHub, e ter **UI + API + agente numa origem só**, com estado
> (jobs, users, config) **persistindo a reboot/update**. Etapa 2 = **link público** pros
> amigos testarem com contas próprias. O código já faz **tudo isso** — falta só a **cola
> de empacotamento**. Cada item aponta a peça que já existe e o que falta plugar.

> ✅ **V1·V2·V3·V4·V5 ENTREGUES (2026-07-11)** — install serve a UI single-origin (3 formas
> via `WITH_UI`), bundle nas Releases + one-liner, config guiada (`regente-configure`),
> hospedagem enterprise (nginx+TLS+domínio) e **agente sandbox** (container Docker isolado,
> systemd) pra Etapa 2 — tudo em `deploy/vps/` + `server/deploy/`. Detalhe no §Entregue
> "📦 Self-hosting em VPS" + changelog. **Resta só V6** (opcional).

- [ ] **V6** *(opcional — decidido NÃO ser o caminho padrão, 2026-07-11)* — **`docker-compose.yml` de caixa única.** **Contexto da decisão:** o alvo é um público estilo enterprise clássico que muitas vezes **não conhece Docker**; o caminho amistoso é o **nativo** (binário + serviço), já entregue ponta-a-ponta (server systemd/one-liner + agentes self-contained Linux/macOS/Windows). Compose **reintroduz Docker como dependência dura** de tudo — o oposto de amistoso pra esse público. **Só faz sentido** como opção *avançada* pra quem já é container-native e quer o stack inteiro (server+Postgres+NATS+sandbox) como um arquivo, com portabilidade/HA. **Não é build alvo agora**; fica documentado como "avançado" se/quando surgir esse público.

> **Persistência a reboot/update — já é realidade (R4):** SQLite em `/var/lib/regente` (ou
> Postgres), users/sessions/settings/PAT na DB, migrations no boot (`db.Migrate`),
> `Restart=always` + `rolling-upgrade.sh`. VPS derruba/sobe/atualiza sem perder estado.
> **Nada disso está no backlog** — os V* acima são só empacotamento/UX de instalação.

### 🏁 Fase Z — ÚLTIMO gate
- [x] **Z (artefatos)** — Case study técnico + post LinkedIn — **ENTREGUES (2026-07-13):**
  [`docs/case-study.md`](case-study.md) (problema → apostas de arquitetura → semântica
  enterprise clássico → escala 1M validada → lições) e [`docs/linkedin-post.md`](linkedin-post.md)
  (post pronto pra colar: versão principal + curta + notas de publicação).
  **Revisado 2026-07-21:** versões **PT + EN** (principal e curta), teaser do `AI_AGENT`
  sempre como ROADMAP (nunca como entregue), texto alinhado ao modelo vivo (carry-over
  por ODAT · condições AND/OR) e nota perfil-pessoal × company page.
  **Revisado 2026-07-28** (auditoria a pedido do usuário, "confere o case study pra
  postar"): o texto não tinha **um único link clicável** (o rodapé usava link relativo,
  que no LinkedIn vira texto morto) e ignorava as duas entregas mais recentes. Agora:
  TL;DR abre pelo número (1M jobs/dia num VPS de US$5), assume que o projeto é **solo**
  e leva repositório + site; §7 ganhou o **licenciamento Apache 2.0** com o argumento de
  jurídico corporativo; §8 virou **a primeira instalação REAL** (VPS pago, domínio, TLS —
  instalação limpa e nove furos mesmo assim, três narrados) e rendeu a **7ª lição, "o que
  o teste não roda, apodrece"**; §9 (`AI_AGENT`, não entregue) cortada pela metade pra não
  parecer vaporware; números recontados (**460 testes em 103 arquivos**). Os 4 posts
  também: mesma correção de números, parágrafo do VPS real, Apache 2.0 — e o `AI_AGENT`
  encurtado porque o EN tinha passado de **3.057 caracteres**, acima do teto de 3.000 do
  feed (agora PT 2.850 · EN 2.924). **Gotcha que vale pra qualquer publicação: o LinkedIn
  não interpreta markdown em lugar nenhum** — `##`, `**`, crase e `-` colam literais no
  editor de artigo E no post, então o texto tem que ir limpo e o Heading é aplicado à mão.
  Prints do produto capturados pra acompanhar (dia batch de 16 jobs em 4 folders, com
  OK/FAIL/WAIT COND/WAIT AGENT/CONFIRM/HELD na mesma tela, o "Why not?" com root cause,
  o pool de condições, tema claro e a referência de API) + capa 1920×1080 do artigo.
- [x] **Z (publicação)** — **FEITO PELO USUÁRIO em 2026-07-29**: artigo publicado no
  LinkedIn + post do **perfil pessoal** com o link do artigo no 1º comentário e os prints
  do produto. Era o último item que dependia de ação humana — **a Fase Z fecha aqui**.
  O que a preparação ensinou, e que vale registrar porque não estava em lugar nenhum:
  **(1)** o LinkedIn **não interpreta markdown em superfície nenhuma** (`##`, `**`, crase
  e `-` colam literais no editor de artigo E no post), então o texto vai limpo e o Heading
  é aplicado à mão — daí a rotina de gerar `.txt` sem sintaxe ao lado do `.md`; **(2)**
  post do feed tem **teto de 3.000 caracteres** e a versão EN tinha estourado (3.057) sem
  ninguém medir; **(3)** link no CORPO do post derruba alcance (vai no 1º comentário), mas
  **dentro do artigo é normal** — e era justamente ali que o case study não tinha nenhum,
  porque usava link relativo de markdown; **(4)** o post **não é resumo do artigo**: as
  primeiras versões repetiam a lista de features e não sobrava motivo pra clicar — a
  versão publicada é convite, não vitrine, sem números e sem preço. Os 2 posts da company
  page (2026-07) não contavam — página nova não tem alcance orgânico.

### 🔬 Campanha de teste na instância VIVA (V-LIVE-TEST)

> Aberta em 2026-07-29, depois de fechar a publicação. Premissa herdada do §V-LIVE:
> **o que o teste não roda, apodrece** — e o `smoke-install.sh` prova a instalação num
> container efêmero e para aí. Uma instância 24/7 falha por coisas que container nenhum
> vive: o certificado que vence em 60 dias, o disco que enche em três semanas, o tick que
> parou às 4 da manhã, o backup que ninguém tentou restaurar.

**Já automatizado (2026-07-29):**

- [x] **LT-1 · WebSocket pela borda entrou no smoke.** O bloco de borda testava só HTTP
  comum — e HTTP comum atravessa um proxy mal configurado sem reclamar. Se o
  `map $http_upgrade` ou a `location /ws/` saírem do lugar, `/health`, `/` e `/api`
  continuam **200** e a UI carrega, loga, desenha o board e **nunca mais atualiza**: o
  sintoma que chega no operador é "parece travado", não "está quebrado", que é o mais caro
  de atribuir. `curl` não fala WebSocket, mas o handshake é HTTP — mandando os cabeçalhos
  de upgrade, um circuito são responde **101 Switching Protocols**, e depois do 101 a
  conexão fica aberta (o timeout do curl é esperado; o veredito está no cabeçalho já
  recebido). Testa **direto no server E pela borda**, porque sem essa separação o FAIL
  manda caçar no lugar errado. Validado antes de commitar: 101 com token, **401** sem
  token e **400** com token mas sem os cabeçalhos de upgrade — esse último prova que a
  asserção falha de verdade quando a borda come o header, em vez de passar sempre.
- [x] **LT-2 · `scripts/live-check.sh`** — diagnóstico da máquina viva, **só leitura**
  (não reinicia serviço, não escreve no banco, não toca na config; o backup vai pra um
  tmp e é apagado). Cobre: unit ativa **e habilitada no boot** + `NRestarts` (crash-loop
  mascarado pelo `Restart=always` parece "de pé"); `/health`+`/livez`+`/readyz`; última
  daily × relógio do server (tick parado é a falha mais silenciosa que existe — a API
  responde, a UI abre, e nada é despachado); agentes online; GitOps sem erro; pela borda
  HTTPS + **redirect obrigatório da :80** (200 em claro = TLS decorativo) + o **upgrade do
  WS pelo TLS** + dias até o cert vencer; disco/tamanho do banco; **backup online +
  `PRAGMA integrity_check` + contagem de linhas** (backup que ninguém tentou abrir não é
  backup); erros do journal nas últimas 24h. Com `--deep`, roda também
  `certbot renew --dry-run` — a renovação é o único passo do TLS que ninguém exercita, e
  ela falha calada 60 dias depois de tudo estar funcionando.

**Pendente — só a instância viva prova (ordem de risco × tempo até descobrir):**

- [ ] **LT-3 · Criar job pela API, do PC do usuário contra o servidor.** É o primeiro
  teste "de fora": atravessa DNS + TLS + borda + auth com um cliente que não é a SPA.
  Cobrir o ciclo inteiro — criar, ver materializar na daily seguinte, forçar, acompanhar
  o Output, e conferir se o job nasceu **no Git** (o publish é commit+push) e não só no
  banco. **Combinado com o usuário em 2026-07-29.**
- [ ] **LT-4 · A virada do dia em produção.** Carry-over atravessando a meia-noite de
  verdade, com job RUNNING e com NOTOK não tratado. É a semântica mais difícil do produto
  e nunca rodou fora de teste. Não dá pra apressar: instrumentar e olhar no dia seguinte.
- [ ] **LT-5 · Reboot do VPS.** Tudo volta sozinho? Unit habilitada, banco íntegro, agente
  reconectando, e a daily **não** re-carimbando um dia já processado.
- [ ] **LT-6 · Retry durável atravessando restart.** A promessa é justamente sobreviver a
  deploy; num systemd real nunca foi provada.
- [ ] **LT-7 · Drill de RESTORE.** O `live-check` prova que o backup abre íntegro; falta
  subir uma instância a partir dele e conferir que o dia volta igual.
- [ ] **LT-8 · Agente remoto numa segunda máquina**, pela internet: reconexão depois de
  queda de rede e o job pinado esperando em **WAIT AGENT** em vez de migrar sozinho.
- [ ] **LT-9 · Retenção/GC e crescimento de disco** — só aparece depois de dias
  acumulando; o `live-check` dá a série, falta a leitura ao longo do tempo.
- [ ] **LT-10 · Alerta chegando num canal real** e a **quick action assinada** funcionando
  a partir do e-mail, com token expirado incluído no teste.
- [ ] **LT-11 · PAT expirando / GitHub fora do ar** — o retry 15s→5min e o badge, com o
  serviço seguindo de pé e o dia corrente intacto.

### 🔮 Visão futura (avaliar PÓS-testes, não committado)

> Ideias registradas para **avaliação posterior**, depois de estabilizar/testar o core em
> uso real. NÃO são compromisso de build — entram aqui pra não se perder e pra decidir com
> calma se/quando valem. Cada uma vira item de trabalho de verdade só depois de um "vai".

#### 🤖 AI_AGENT — jobs de IA com LLM LOCAL no host do agente (spec v2, 2026-07-21)

- [ ] **AI-1 — JobType `AI_AGENT`: análise por LLM local, isolada, auditável — SEM tools.**

  **Posicionamento (o porquê de mercado).** O público-alvo do Regente é o mundo
  enterprise clássico: bancos, seguradoras, utilities — ambientes **regulados** onde sysout,
  logs e dados de host **não podem sair do perímetro** (LGPD/Bacen/auditoria). Todo
  scheduler "com IA" do mercado manda esses dados pra uma API de nuvem; o Regente
  faz o INVERSO: **a LLM roda no MESMO host do agente** (Ollama/llama.cpp/vLLM),
  o dado nunca viaja, e o server só recebe o que já recebe de qualquer COMMAND —
  o sysout final. *"Seus dados não saem da sua máquina"* é a frase de venda, e é
  literal. Provider remoto (endpoint OpenAI-compatível ou Anthropic) fica como
  OPÇÃO explícita pra quem pode e quer — nunca o default.

  **Decisão de arquitetura — o job roda NO AGENTE, não no server:**
  1. **Localidade do dado:** o agente já tem acesso legítimo ao host (é ele que roda
     os COMMANDs); a LLM local analisa ali mesmo e devolve só o veredito.
  2. **Localidade do modelo/GPU:** quem dimensiona o host do agente dimensiona a
     inferência; o server (caixa pequena, HA) não vira refém de GPU.
  3. **Zero superfície nova:** agente segue outbound-only (NAT-friendly);
     `AI_AGENT` é só mais uma **capability** no roteamento que já existe (igual
     COMMAND/SSH — inclusive pinagem por agente e por `environment`/ADV-2).

  **Governança de graça (o que nenhum concorrente tem pronto):** o prompt é parte
  da definition → **congela no `definition_snapshot` (M1)** — o prompt EXATO que
  rodou é imutável por ordem, pra sempre, auditável; Confirm (approval gate),
  conditions/On-Do/SLA/Explain/Blast Radius, RBAC por folder e audit trail já
  funcionam sem uma linha nova, porque `AI_AGENT` é um jobType como outro qualquer.

  **Isolamento de segurança (obrigatório, não opcional):**
  - **Sandbox efêmero por execução** — reusa o sandbox V5 (`deploy/vps/`):
    container `cap-drop=ALL`, usuário não-root, `no-new-privileges`, FS read-only
    (+ /tmp efêmero), limites de CPU/RAM e `timeout` duro (Cancel normal mata).
  - **Egress NEGADO por padrão:** a rede do sandbox só alcança o endpoint da LLM
    (loopback do host). Provider remoto exige allowlist explícita na config do
    AGENTE (decisão de quem opera o host, não de quem escreve o job).
  - **Secrets (H3) nunca entram em prompt:** `%%SECRET` é RECUSADO no publish de
    jobs `AI_AGENT` (gate ADV-1) — segredo em contexto de LLM é vazamento.
  - **Postura anti prompt-injection:** logs/sysout/arquivos analisados são DADO,
    nunca instrução — e na AI-1 isso é garantido por construção: **sem tools, a
    LLM não tem como agir**; o pior caso de um prompt injetado é um relatório
    errado, nunca um comando executado.
  - **Output com contrato:** `outputSchema` (JSON Schema) validado no agente;
    resposta inválida = **NOTOK** com motivo (nunca "OK no chute"); o campo
    `status` do JSON deriva o resultado (`healthy`→OK etc.) e os demais campos
    viram variáveis `%%SET` pros sucessores.
  - **Determinismo operacional:** `temperature: 0` default; audit grava modelo +
    hash do prompt renderizado + hash da resposta bruta (re-execução comparável).

  **Exemplo (RCA automático de falha — o caso que vende):**

  ```yaml
  id: RCA-CARGA-NOTURNA
  label: RCA automático da carga
  jobType: AI_AGENT
  agent: agente-batch-01          # roda ONDE a LLM local está
  provider: ollama                # default local; openai-compat/anthropic = opt-in
  model: llama3.1:8b
  endpoint: http://127.0.0.1:11434
  temperature: 0
  timeout: 5m
  maxTokens: 4096
  prompt: |
    Analise o sysout e o exit code do job %%FAILED_JOB e o histórico das
    últimas execuções. Classifique a causa-raiz (dado | infra | código |
    dependência) e recomende a ação (rerun | esperar | acionar time X).
  outputSchema:
    status: [ok, attention, critical]
    rootCause: string
    recommendation: string
  ```
  Ligação com o que já existe: uma ação On-Do `run-job` no NOTOK de qualquer job
  dispara o RCA; o relatório aparece no sysout do drawer; `%%SET rootCause` fica
  disponível pra condição/ação seguinte. **Shadow por natureza**: a AI-1 só
  observa e escreve relatório — confiança primeiro, ação depois.

  **Escopo AI-1 (mínimo vendável, seguro por construção):**
  - jobType `AI_AGENT` no `typeschema.go` (campos acima) + capability no agente.
  - Runner no agente: renderiza o prompt (variáveis %%), chama o endpoint local,
    valida o schema, devolve sysout+exitCode — dentro do sandbox, sem rede além
    do endpoint. **SEM tools nesta fase** (superfície de ataque = zero).
  - Casos prontos de fábrica: RCA de NOTOK (via On-Do) · health check/triagem ·
    sumário do dia (enriquece o daily report).

  **Fases seguintes (cada uma só depois da anterior provar valor):**
  - **AI-2 — tools em whitelist + Confirm:** contrato tipado por tool, cada
    execução = linha de audit; qualquer tool de ESCRITA exige `confirm: true`
    (o gate Confirm que já existe). É aqui que "recomendar rerun" vira "fazer
    rerun com aprovação".
  - **AI-3 — multi-step + memória entre execuções** (contexto do histórico da
    definition, deduplicação de diagnóstico).
  - **AI-4 — múltiplos agentes num job / orquestração de especialistas.**

  **Dependências:** core estável (✔ hoje) · sandbox V5 (✔) · H3 secrets (✔) ·
  gate ADV-1 no publish (✔). Falta só o runner e o schema — a fundação já existe.

  **Riscos e mitigação:**
  - **Alucinação →** AI-1 é análise-only (relatório errado ≠ ação errada);
    `outputSchema` estrito; temperature 0; ação real só na AI-2 com Confirm.
  - **Custo/hardware →** modelo local pequeno (3–8B) resolve RCA/triagem; quem
    não tem GPU usa CPU (llama.cpp) ou opt-in de provider remoto.
  - **Vazamento →** LLM local por default + egress negado + `%%SECRET` recusado
    + prompt/resposta auditados. O caminho de vazar é o que NÃO existe.

---

# ✅ Entregue *(tracking por tópico)*

- **Armazenamento, schema 35** — plano compartilhado por conteúdo e revisão verificada, compressão sem alterar assinaturas, recibos esparsos no coletor e retirada em lotes dos corpos de transporte concluídos. A bancada de retenção não qualifica a execução de 1 milhão de jobs/dia.

### PERF e issue #39 — implementação e qualificação local concluídas (12/11/2026)

**Publicação confirmada em 13/11:** conjunto publicado na release **v0.2.70**,
commit `f3d5455`, com CI `43326780873` e release `43332191451` aprovadas.
Esse resultado não encerra o aceite operacional da VPS registrado no backlog.

**Recuperação de inicialização (13/11):** orçamento de construção de definições
configurável (default 5min), reconciliação com pausa após o scan e profiler
administrativo disponível antes da verificação da auditoria. Logs distinguem
verificação integral e carregamento das definições. Timeout, cancelamento e
conteúdo inconsistente continuam impedindo publicação parcial; a auditoria
integral continua obrigatória. Testes Linux de concorrência, boot produtivo,
validação de parâmetros e recuperação após timeout aprovados.

Código integrado em `9cbd6a3` (tag local `perf-final-20261112`), incluindo toda a
branch `codex/issue-39-canvas`. Worktrees limpos. [Evidências versionadas](evidence/perf-2026-11-12.json).
Publicação autorizada com o envelope medido; CI/release remotas ainda pendentes.

- **PERF-00–04:** perfis/métricas administrativos, índice/cache compartilhado de
  definições, reservas e recibos duráveis, exportação de prefixos em lote,
  scheduler incremental/reconciliação, redução de escritas/locks sem efeito e
  alternância de resultados/entregas no agente. Durabilidade e limites preservados.
- **PERF-05:** diário `ed8db69403bc` no SHA `8a7140a`: 86.400 s, 28.800 definições,
  46.077 instâncias/53.276 tentativas, virada e recuperação. **O diário pertence
  a esse SHA anterior.** Versão final `9cbd6a3`: full `a10dc4c27545` aprovado em
  958,605 s, 45 testes browser sem skip/flaky, integração `94a907bd131f`, instalação
  systemd/reboot/upgrade/mTLS/coletor e regressão de 600 s `7293fa43ccbc` aprovados.
- **PERF-06:** campanha final `d3c5f1569f62`, 4 CPU/8 GiB no runner, PostgreSQL em
  volume separado sem limite próprio de CPU/RAM e 128+64 slots. 100 mil/dia passou
  300 s e recuperação de 1.800 s (3.305 instâncias/3.820 tentativas); ACK p99 normal
  1,199 s, ready-to-start 1,226 s, outbox máxima 1,029 s. **Taxa ofertada sintética,
  não 100 mil execuções observadas nem garantia produtiva.** 250 mil reprovou aos
  45,104 s (ACK p99 5,506 s, outbox 5,411 s); 1 milhão não executado. Fechamento
  da campanha no limite medido conforme decisão do usuário; expansão permanece backlog.
- **Issue #39:** minimapa operacional, folders/densidade/status/seleção, teclado,
  resize e viewport por rAF; zoom principal 5%–400%, cards compactos e blocos
  sólidos até 25% (inclui 17%). Modelo completo preservado, sem novo cap/Dagre no pan.
  Build/lint/browser finais aprovados. Fechamento remoto acompanha o push.

**12/11 — correção do smoke Linux de upgrade legado:** CI `43321083252`
aprovou os oito gates full, mas o smoke adicional com `--previous-bundle v0.2.47`
falhou no login/rotação: o banco independente antigo cria admin/admin, enquanto o
teste reutilizava a senha aleatória do bootstrap novo. O smoke local anterior não
incluiu esse bundle antigo, lacuna agora coberta. Fixture seleciona a credencial
somente após verificar o bundle fixo e interrompe imediatamente antes de conversão
em caso de falha. Autenticação do produto não alterada. Smoke completo com o
bundle v0.2.47 passou: histórico/configuração/credenciais preservados, protocolo 2,
mTLS, limites/egress e recuperação do coletor. Nova CI/release aguardam publicação
deste patch; nenhum limite de capacidade foi relaxado.

Os registros cronológicos abaixo são histórico, não substituem o status final acima.

#### Histórico da implementação PERF (07–12/11/2026)

Status dos incrementos permanece somente neste Backlog; o plano vinculado contém
contratos, sequência, evidências e critérios de aceite. A carga diária de 28.800
jobs é o primeiro alvo real. Um milhão de execuções/dia continua não qualificado.

| ID | Prioridade / ordem | Entrega pendente | Gate para conclusão |
|---|---|---|---|
| PERF-00 | P0, iniciar imediatamente | Baseline Go, pprof administrativo, métricas por etapa, diagnóstico operacional real | Perfis comparáveis e separação de CPU/steal, admissão/conclusão e readiness; sem expor dados sensíveis |
| PERF-01 | P0, primeiro incremento | Índice de múltiplos produtores e snapshot compartilhado por geração consistente | Equivalência semântica, invalidação local, concorrência, cancelamento e ausência de publicação regressiva; reconexão não reconstrói grafo |
| PERF-02 | P0, recuperação prioritária | ACK/result e auditoria atômicos ou recuperáveis pela identidade durável existente; capacidade reservada para conclusão | Fila cheia, retries e crash points não geram sucesso persistido convertido em 503 por auditoria HTTP nem novas intenções ilimitadas |
| PERF-03 | P0, após contrato PERF-02 | Exportação em lotes duráveis com confirmação de prefixo contíguo | Perda de ACK, reinício, deduplicação, lacunas e integridade da cadeia; drenagem superior à produção no ensaio definido |
| PERF-04 | P1, após estabilidade PERF-01–03 | Scheduler incremental sobre snapshots de instâncias e reconciliação limitada | Eventos por condição/horário/agente/recurso, recuperação de eventos perdidos e paridade de despacho |
| PERF-05 | P0 transversal, fecha após PERF-04 | Qualificação integrada com 28.800 jobs e implantação nativa controlada | Um ciclo diário completo incluindo virada, falhas e recuperação; CPU/latência/filas comparadas com baseline |
| PERF-06 | P2, depois de PERF-05 | Escala progressiva de 100 mil até 1 milhão de execuções/dia | Ensaio integrado por patamar, pico e hardware explícitos; nenhum aceite baseado apenas em inserção de registros |

**Sequência ASAP:** PERF-00 acompanha todos os incrementos; entregar PERF-01,
PERF-02 e PERF-03 em mudanças revisáveis e qualificadas, sem aguardar a reescrita do
scheduler. PERF-02 pode ser investigado enquanto PERF-01 é validado. PERF-05 começa
na primeira correção e acompanha cada implantação. Escala e novas funcionalidades
não têm precedência sobre recuperação. Detalhes e testes no [plano](plans/2026-11-07-capacidade-recuperacao.md).

**07/11 — PERF-01 em implementação, primeiro incremento:** normalização agora
indexa produtores por base da condição, preservando ordem, múltiplos produtores,
ações set-condition e referência de data do consumidor. Inclui comparação
diferencial com o algoritmo anterior em 100 cenários determinísticos, duas
passagens, e benchmark de 28.800 jobs. Medição local inicial: 10,05 ms por
normalização (média de cinco iterações; Windows/i7; sem leitura de YAML/rede).
Cache compartilhado, invalidação externa/coordenada, WebSocket sem reconstrução,
perfil vivo, publicação/release e aceite na VPS continuam abertos; este incremento
não encerra PERF-01 nem corrige a fila de auditoria.

**09/11 — implementação local de PERF-00–04 e harness PERF-05/06, em validação:**
pprof opt-in em loopback; métricas por etapa; snapshot compartilhado com leitura
isolada, invalidação coordenada e reconciliação por conteúdo; ACK/result/output sem
amplificação de intenções HTTP; reservas transacionais de auditoria (schema 33);
exportação/coletor em lotes com ACK de prefixo; scheduler incremental opt-in com
notificações duráveis, fila deduplicada, timers e reconciliação keyset limitada.
Defaults preservam exportação de um registro e scheduler completo para rollout
comparável. O [runbook](performance-recovery.md) documenta flags, migração e limites.

Validação Windows/SQLite: suíte completa de server+agent passou (965 testes/subtestes,
62 skips de gates externos), staticcheck dos dois módulos passou, paridade da suíte
inteira do scheduler com incremental ligado passou. Testes adicionais cobrem
migração 32→33 com trabalho em voo, rollback de reserva/estado/evidência, fila cheia,
recibo perdido/restart com agente real, ACL, leitores concorrentes e ACK de lote
inválido. PostgreSQL/Linux, race, smoke instalado, comparação de perfis vivos e
ensaio diário ainda precisam de execução; não considerar os skips como aprovação.

Microbenchmark em Windows/amd64, i7-13700KF, 28.800 WAITING bloqueadas por confirmação:
244,95 ms/ciclo completo versus 1,12 ms/ciclo incremental aquecido (3 iterações;
185,96 MB versus 4.301 bytes alocados por ciclo). Mede quiescência em SQLite,
sem despacho/efeitos, não CPU da VPS nem throughput produtivo. View hash quente de
28.800 definitions: 0,392 ms, 240 bytes, 5 alocações (10 iterações; sem HTTP/ACL SQL).

O harness `scripts/capacity.py --perf-day` exige 24h reais, virada de ODAT e 28.800
definições distintas efetivamente executadas antes dos patamares maiores. Inclui
fan-out/cadeias curtas, agentes reais, efeitos COMMAND/HTTP, retry/output, dez
reconexões simultâneas, CPU/heap profiles e amostras de steal separadas. Fixtures de
linhas históricas não contam como execuções. O teste ainda não foi executado;
**PERF-00–06 permanecem abertos e não houve push deste conjunto local**. Falta
homologar topologia real e a implantação controlada; 1 milhão/dia segue sem aceite.

**10/11 — validação local adicional:** contratos de migração 32→33, transações de
auditoria e reenvio/ACK parcial de lotes passaram contra PostgreSQL 17.6 real,
isolado em container descartável. Gates de receitas e site versionado passaram.
Detector de corridas passou em storage/audit/execution no Linux; 33 testes de
scripts passaram sem skips no Linux. A suíte incremental e os contratos PostgreSQL
do scheduler passaram após corrigir o desempate por criação entre candidatos com
o mesmo horário. O harness ganhou comparação explícita full/single versus
incremental/batch e leitura limitada da cauda do journal, evitando carregá-lo
inteiro na memória ao final de 24h. Ainda não equivale à suíte Linux integral,
smoke de instalação ou ensaio diário. Checkpoint local precede esses gates; nenhum push autorizado antes de terminar a
trilha local solicitada.

**10/11 — gate Linux completo e falha real no ensaio integrado:** checkpoint
`ca2b4d1` passou `verify.py --full` (server/agent, race, web, browser, integração
PostgreSQL/NATS/OIDC e demos). A primeira comparação do checkpoint `c2899b0`
falhou: eventos de 28.800 fixtures terminais atrasaram o consumidor novo até o
timeout de recuperação. Correção local restringe triggers a entradas/saídas de
WAITING/RUNNING; teste garante candidato novo no primeiro tick apesar do histórico.
Outra correção preserva o cache no sync Git sem alteração de HEAD/arquivos
rastreados; mudanças remotas e reset de edição local continuam invalidados.
Essas correções precisam de nova comparação; o gate diário e rollout seguem abertos.

**10/11 — [PERF-04] concorrência e [PERF-05] instalação nativa:** suíte completa
do scheduler com `-race` passou no checkpoint `7b09619` (355,48 s); o teste de
convergência tem prazo de correção separado dos limites de latência do laboratório.
Smoke `--build` em Ubuntu/systemd passou: instalação, configuração inválida,
reboot, execução real, nginx/WebSocket, upgrade local preservando estado, células
isoladas/mTLS e coletor independente com interrupção/retomada sem lacuna. Isso não
certifica atualização de release assinada nem implantação na VPS. Evidências
locais: `perf-linux-scheduler-race-complete.log` e `perf-linux-native-install.log`.
Os logs do laboratório agora identificam [PERF-05]/[PERF-06]. Nenhum push.

**10/11 — [PERF-05] comparação curta aprovada e [PERF-01] novo custo identificado:**
ensaio `29e9e16a6010`, checkout limpo `8fd9110`, runner Linux limitado a 4 CPUs/8 GiB,
PostgreSQL real em tmpfs e agentes com 8+4 slots. Ambos os modos passaram 300 s, 163
instâncias/188 tentativas cada, efeitos e ledger verificados. CPU total reportada
do processo: 57,74 s full/single versus 29,70 s incremental/batch (−48,6%); pico RSS
372,3 versus 258,8 MiB; p99 elegível→started 3,165 versus 2,803 s. Mesmo cache/schema
33 nos dois modos; não compara binário antigo nem comprova CPU da VPS/24h. A falha
anterior com 4+1 slots permanece preservada. Evidências locais exportadas para
`outputs/regente-perf-local/comparison-29e9e16a6010/capacity.json`.

O perfil revelou cópia de todo o catálogo na autorização de cada Force Order
(38,6% das amostras CPU do primeiro intervalo no handler). Correção adicional
consulta índice por ID da revisão, mantém ACL por folder e copia somente o job.
Layout dos tipos mutáveis fica reutilizável para as cópias completas. Testes de
isolamento/tipos, atualização/exclusão do índice, ACL/404 e suítes completas de
storage/API passaram no Windows. Microbenchmark local: cópia de 28.800 definições
52,48→23,57 ms; busca isolada de um job 1,56 µs/2.720 bytes. Essa correção passou
`verify.py --full` em checkout limpo `955f5da` (oito gates, evidência
`verify-00061974cb15`), incluindo race, browser, PostgreSQL/NATS/OIDC e demos.
Smoke instalado `--build` também passou em `9bdb3bc`, com o mesmo runtime corrigido.
Ensaio diário/escala/rollout seguem abertos.

**10/11 — [PERF-05] comparação em volume aprovada:** `7bf37ead74ed`, checkout
limpo `9bdb3bc`, mesmos 8+4 slots e 300 s por modo, 163 instâncias/188 tentativas
em cada um. CPU do processo 40,09 s full/single versus 16,48 s incremental/batch
(−58,9%); pico RSS 380,5→342,5 MiB; p99 elegível→started 4,859→3,103 s. Ambos
passaram todos os limites, com efeitos e ledger verificados. Leituras REST e
reconexões também passaram, sem alegação de melhora em todos os percentis.
PostgreSQL confirmado em volume exclusivo, sem limite Docker próprio de CPU/RAM;
runner limitado a 4 CPUs/8 GiB. Evidência `comparison-7bf37ead74ed/capacity.json` e
inspeção separada `comparison-7bf37ead74ed-postgres-mount.json`, em
`outputs/regente-perf-local`. Não misturar com a rodada anterior em tmpfs.
Gate em execução: `--perf-day --fast-slots 128 --slow-slots 64`, dois agentes e limites
de concorrência explícitos para acomodar os patamares maiores; configuração
distinta da comparação 8+4. Não são 192 CPUs. Nenhum aceite de 24h/1 milhão ainda.

**10/11 — [PERF-00/05] análise de evidências e preparação operacional:**
`scripts/perf_report.py` resume JSONL em streaming, separa CPU do processo de steal,
expõe lacunas/resets/amostras indisponíveis e preserva veredito do runner sem
conceder aceite próprio. Sete testes de contrato e os dez testes do verificador
passaram; o gate runner passa a incluir o analisador. Runbook detalha rollout
systemd por etapa e reversão de flags sem downgrade do schema. A revisão PERF-04
explicita custo de reconciliação por densidade e o limite da ordenação por lote;
throughput não substitui aceite de recuperação/global FIFO.

Ensaio diário `8950f1b43692`, binário/checkpoint `149d9f5`, preservado sem alterações:
às 4.186 s de medição, 836 amostras, maior intervalo 5,02 s, nenhum reset CPU,
CPU média amostrada 0,0456 core, pico RSS servidor 356 MiB, backlog auditoria máximo
30 e final zero; maior atraso auditoria 1 s. É progresso parcial, não aceite.
Precisa de PC/Docker ativos até o término; previsão inicial 11/11 13:54 BRT para
24h, mais escala/recuperação. Nenhum push enquanto a trilha local estiver pendente.

Preparação do gate diário: o grafo sintético passa a declarar `keepActive=2`,
também registrado no relatório. Assim, admissões WAITING atravessam a virada por
configuração explícita; não se altera a regra produtiva de expiração com zero.
O ensaio de capacidade passa a usar Compose próprio com volume Docker descartável
para o PostgreSQL, em vez do tmpfs da integração curta. Nova comparação deve
registrar essa mudança de armazenamento; resultados antigos não são misturados.
Os limites do runner não incluem o PostgreSQL separado (sem limite Docker
explícito de CPU/RAM nesses ensaios); o relatório passa a inspecionar e registrar
mount/limites reais do banco, com espera por saúde antes do seed.

**11/11 — [PERF-05] rodada diária reprovada e diagnóstico preservado:**
`8950f1b43692`/`149d9f5` encerrou após 44.901,507 s (12h28m21s), às ~02h23 BRT,
por outbox 6,378 s > orçamento 5 s. Não houve execução dos patamares superiores.
23.963 instâncias/27.706 tentativas; 23.958 definições distintas. Virada ODAT,
recuperação da pausa, efeitos sem perda/duplicação no laboratório e ledger passaram.
CPU média amostrada 0,04824 core; pico RSS 396,4 MiB. Na amostra de falha, espera
de I/O do host ~42,9%, completed-tick age 6,86 s e CPU servidor +0,04 s em ~5 s.
É evidência de espera de I/O concomitante, não prova de qual disco/operação a causou.
Artefatos preservados em `outputs/regente-perf-local/day-8950f1b43692-final`.

Correções locais em validação: agente confirma o aceite no ciclo de recebimento,
drena no máximo 32 mensagens por tick mantendo limites de journal/concorrência e
a autorização durável antes do efeito; índice parcial evita varrer tombstones
concluídos na fila pendente sem removê-los. Runner captura PSI/cgroup, espera de
transações PostgreSQL sem SQL/segredos e pilhas do servidor em alertas de latência;
limites de reprovação permanecem intactos. `--perf-check --tier-seconds 600` testa
virada em cinco minutos e recuperação, **sem qualificar 24h nem patamares maiores**.
Tests do journal e contratos Python passaram; ensaio real curto/full ainda pendentes.
Não houve reinício de 24h nem push. Avisar janela de energia antes da nova rodada.

**11/11 — [PERF-05] regressão curta aprovada:** `d4ef17342005`, checkout limpo
`9c3191b`, 600 s com PostgreSQL em volume e 128+64 slots. Catálogo de 28.800;
311 definições distintas executadas, 316 instâncias/365 tentativas. Virada ODAT,
pausa de 5 s detectada, recuperação, identidade/retry/condições, efeitos e ledger
passaram. ACK p99 1,015 s; ready-to-start p99 1,035 s; maior outbox normal 0,913 s;
lag de auditoria 1 s; pico RSS servidor 339,4 MiB. Nenhum erro de requisição.
Leitura de definições p99 144,5 ms; 200 reconexões p99 51,6 ms. Não reproduziu o
pico anterior de I/O e não identifica sua origem. Evidências preservadas em
`outputs/regente-perf-local/check-d4ef17342005-final`. Não qualifica 24h ou escala.
Conjunto com issue #39 integrado à main local; full Linux e smoke serão repetidos
antes da nova medição diária. Nenhum push.

**11/11 — [PERF-05] conjunto integrado aprovado nos gates locais:** checkout
limpo `8a7140a` passou os oito gates de `verify.sh --full` em 716 s, incluindo
race de server/agent, lint/build, browser completo, PostgreSQL/NATS/OIDC e demos.
Evidência `verify-c7f9c7212fd3`; integração `33031a412084`. Smoke nativo `--build`
no mesmo commit passou instalação, reboot, upgrade, células mTLS e recuperação
do coletor sem lacunas. Evidências copiadas para `outputs/regente-perf-local`.
Nova medição diária preparada após encerrar os testes pesados, mantendo 128+64
slots, PostgreSQL em volume e todos os limites. Janela informada: 11/11 ~09h55
até 12/11 ~11h BRT, incluindo escala/recuperação; exige PC/Docker ativos. Registro
ativo em `outputs/regente-perf-local/active-run.json`. Ainda sem aceite diário,
sem implantação na VPS e sem push. Matriz adicional Node/Windows pertence à CI.

**12/11 — [PERF-05/06] rodada encerrada; diário aprovado, limite de escala encontrado:**
`ed8db69403bc`, checkout limpo `8a7140a`, terminou às 10h37 BRT. O diário passou
86.400 s, todas as 28.800 definições, 46.077 instâncias/53.276 tentativas, virada,
pausa/recuperação e verificações de efeitos/recibos/ledger. CPU média amostrada
0,05087 core; pico RSS servidor 401,5 MiB; ACK p99 normal 1,053 s;
ready-to-start p99 1,133 s; maior outbox 1,731 s e lag auditoria 1,4 s.

Patamar de taxa 100 mil/dia passou 300 s (559 instâncias/645 tentativas) e soak
com falha/recuperação de 1.800 s (3.306 instâncias/3.821 tentativas). **Não são
100 mil execuções observadas nem 24h nesse patamar.** Patamar 250 mil/dia falhou
aos 20,067 s por ACK p99 e idade da outbox; relatório final ACK p99 8,097 s e
outbox 7,283 s, ambos acima de 5 s. Um milhão/dia não executado. `status=passed`
do runner significa envelope sintético encontrado em 100 mil/dia, não aprovação
de todos os patamares. PERF-06 permanece aberto; aceite na VPS também.

Diagnósticos em 10/20 s capturaram espera PostgreSQL por `WalSync`, locks de
transação/tupla e `DataFileRead`, sem espera por conexão no pool nem OOM. Esses
instantâneos orientam a investigação; não isolam ainda o custo dominante.
Próximo passo: reproduzir o patamar curto e medir o caminho de entrega/ACK,
contenção e commits duráveis antes de corrigir e repetir a escala. Não reduzir
limites nem desativar durabilidade para aprovar. Nenhum novo ensaio iniciado.
Evidências finais preservadas em `outputs/regente-perf-local/day-ed8db69403bc-final`;
PC/Docker liberados da exigência de permanecer ligados. Publicação retida até
concluir a trilha local solicitada; nenhum push.

**12/11 — [PERF-06] correção de locks em validação:** PostgreSQL usa `FOR UPDATE`
para os locks de auditoria, fila e ordem, sem UPDATE fictício que cria versões
mortas; ordem global dos locks e commits síncronos preservados, SQLite inalterado.
Teste PG verifica exclusão contra readers/writers concorrentes, CTID estável em
transação sem mutação e integridade da auditoria após a liberação. Harness aceita
`--perf-tier` para regressão isolada, explicitamente sem aceite diário/escala.
Regressões e medição do patamar reprovado ainda em andamento; não há push/release.

**12/11 — [PERF-06] lock isolado insuficiente; telemetria em validação:**
`797e7e0e4cc0`/`a4fa74a` repetiu a reprovação em 250 mil/dia. A troca de locks
passou contratos de DB/execução/scheduler/API, mas não resolve sozinha o gargalo.
Novo incremento limita regravações idênticas de presença/last-used/capacidade a
aproximadamente uma por segundo; mudanças de slots, disponibilidade e metadata
continuam imediatas. Autenticação/revogação são consultadas em toda chamada,
sem cache de autorização. Teste SQLite/PG conta escritas e prova renovação,
mudança imediata e revogação. Medição comparável ainda pendente.

**12/11 — [PERF-06] entrega intercalada e filtro de avaliações sem efeito:**
`f50eb458e763`/`b20d6dd` ainda reprovou 250 mil/dia (ACK p99 7,674 s).
Diagnóstico instrumentado `3a9b8cc022e3` confirmou até 2,864 s drenando pendências
antes do próximo poll; requisições POST individuais ficaram abaixo de 96 ms.
O agente agora intercala pendências e novas entregas e consulta COUNT pelo índice,
sem reler envelopes/sysout de toda a fila para cada poll. Race/journal aprovados.
Regressão exploratória `9ea313f352e9` reduziu ACK p99 para 5,983 s, mas ainda
reprovou: não é aceite de escala. Scheduler agora pré-filtra ações/SLA por prazo
e alertas de lentidão por histórico/regra antes de adquirir locks de escrita;
revalidação transacional preservada. Contratos SQLite/PG de ações/SLA passaram.
Medição conjunta `fa98b77f6bf8` reprovou aos 40,095 s: ACK p99 5,613 s,
outbox 5,517 s; efeitos/recibos/ledger corretos. Checkpoints exploratórios com
mudanças locais identificadas. Em 12/11 o usuário definiu publicar após validar
a versão final, documentando o limite medido, sem reter a release até 1 milhão/dia.
Validação final completa e repetição do envelope/recuperação pendentes; sem push.
Nenhum novo ensaio de 24h. O diário anterior pertence exclusivamente a `8a7140a`.

#### Histórico do canvas / issue #39 — minimapa operacional e zoom ampliado (10/11/2026)

**Implementado e validado localmente em 11/11; publicação aguarda a trilha PERF.**
Trabalho na branch `codex/issue-39-canvas`; checkout/binário do ensaio diário preservados.
Issue: <https://github.com/Dr0nj/regente/issues/39>.

Implementado: zoom principal **5%–400%**, percentual e Fit; detalhes acima de 55%,
modo compacto até 55% e blocos de status sólidos até 25% (inclui a referência de
17%). Dimensões/posições e conexões preservadas. Cor compartilhada entre cards e
mapa, fundo discreto no detalhe, textos neutros, seleção/relações destacadas e
animação desativada quando oculta. Running ciano nesse par de superfícies segue a
issue; outros indicadores existentes continuam com seus tokens anteriores.

Minimapa: modelo derivado sem Dagre, folders com contagens/cores estáveis, duas
grades de densidade, destaque de falha minoritária e execução, LOD independente,
conexões agregadas/individuais, seleção existente, arrasto da viewport por rAF,
clique/foco, Fit/Center, recolhimento persistente, teclado, legenda e tooltips.
Sem cap ou remoção de jobs do modelo lógico. Métricas de build/patch/raster/viewport
mais atraso estimado do ponteiro. Guia: [navegação do canvas](canvas-navigation.md).

**Validação já executada:** TypeScript sem emissão/incremental; ESLint dos arquivos
alterados e testes; **17 testes puros** novos (incluindo 5.000 marcadores, cores,
coordenadas/resize/drag, identidade incremental, substituição/remoção de jobs,
regiões da mesma folder, troca de topologia, rajadas de status e atalhos/resize) + **3 regressões existentes**
de status/recursos/seleção passaram. Em 11/11, **build completo, lint sem avisos e
4 cenários de browser passaram**: massa de 5.100 jobs, virtualização/foco, rajadas
de status, zoom 17%/100%, limites 5%/400%, minimapa independente, drag real, teclado,
resize, persistência e contraste mínimo 4,5:1. Capturas claro/escuro em 17% e
detalhe em 100% revisadas visualmente. Pan não reconstrói layout/modelo/raster.

**10/11 — acessibilidade adiantada:** alça de resize agora é botão focável (24px),
setas ajustam tamanho, Shift amplia o passo e Home restaura; arrasto usa captura
de ponteiro/rAF e cancela no unmount, sem listeners globais sobrando. Shift+setas
no mapa move a câmera principal; atalhos Ctrl/Command/Alt do browser preservados.
Legenda inclui todos os estados, relaciona botão/conteúdo para leitor de tela e
fecha com Escape devolvendo foco. Gestos de ponteiros diferentes não se misturam.
Quatro testes puros de controles passaram. Browser preparado também para teclado,
foco, persistência após reload, limites 5%/400% e contraste do nome (4,5:1) em dois
temas; esses cenários **não foram executados durante a medição diária**.

**11/11 — correções confirmadas no browser:** folders estreitas mantêm rótulo e
foco acessível; navegação pelo mapa preserva o zoom imediatamente, sem uma
animação disputar a próxima interação. Testes pesados ocorreram depois do fim
do ensaio diário reprovado, sem contaminar a medição.

**Para concluir:** publicar somente após o aceite da trilha PERF local; então
fechar a issue. Conjunto integrado aprovado no full Linux de 11/11.

### REV-02 / REV-04 / REV-05 — entregues na v0.2.62, 02/11/2026

- **REV-02:** daemon sem bearer/senha conhecidos por padrão; bootstrap explícito preserva
  contas existentes; `-init-config` cria arquivo privado com senha aleatória de 192 bits,
  `-config-env` valida permissões e precedência. Instaladores Linux/Windows usam o
  fluxo seguro em instalações novas e preservam configuração existente. Fixture
  `admin/admin` só por opção explícita e loopback; bind development público recusado
  antes do DB. Serviços development expostos precisam conversão deliberada. Guias,
  `.env.example` e exemplos de containers reconciliados; Knative legado identificado
  como referência histórica. Ver [bootstrap](safe-bootstrap.md).
- **REV-04:** descritores offline reais server/schema/agent/protocol/journal e checker
  com hashes, matriz positiva/negativa obrigatória no runner; handshake incompatível
  recusado antes de reconciliação/registro. Migração, journal e agentes reais exercitados
  nos testes existentes. Ensaio Linux/SQLite recuperou DB, drafts, commit, identidade,
  journal, configuração e chave; snapshot antigo e chave ausente recusados; efeito
  sintético ocorreu uma vez. Sem promessa de rolling misto ou homologação humana.
  Ver [upgrade](upgrades.md#executable-runtime-admission-rev-04).
- **REV-05:** autenticação leve antes de carregar console/portal; Settings permanece
  sob demanda. Login carregou 670542→246102 bytes JS (−63,3%); portal 670542→254842 bytes.
  Navegação pós-login paga o carregamento adiado; não declarar melhora universal de
  latência. Medição repetível e orçamento browser <350 KB para login, com teste de cache
  de identidade forjado e isolamento de chunks. Ver [medição](frontend-performance.md).

Provas locais: suíte Go/vet, bootstrap real/ACL Windows e permissões Unix, matriz,
31 testes Python Linux, recuperação sintética, nove cenários browser sem falhas/skips,
demo nativa com COMMAND real, frontend lint/build e docs. Smoke Docker/systemd real
aprovado após restauração do Docker: instalação limpa, reboot, upgrade, execução
durável, células I13 e coletor I14.

Publicação confirmada na [v0.2.62](https://github.com/Dr0nj/regente/releases/tag/v0.2.62),
com tag no SHA exato `539e6135c2605ebe9ee1d3084fd8c9b963dae5b9` e 20 assets não vazios.
[CI 41489620445](https://github.com/Dr0nj/regente/actions/runs/41489620445) aprovado na
tentativa 2: full Linux e capacity/soak aprovados; o rerun dirigido ao job Windows
passou nas duas demos e no teste SSH. A primeira tentativa ficou sem saída do
COMMAND por 45 segundos; código e timeout não mudaram e a causa raiz não foi
comprovada. [Release 41497561298](https://github.com/Dr0nj/regente/actions/runs/41497561298)
aprovada, incluindo inventário autenticado, instalação systemd e cinco plataformas
nativas; `source-ci-proof` passou para o mesmo SHA, CI e tentativa 2. Os jobs de
receitas/verificação pulados na release reutilizam o CI validado.

REV-01–05 estão entregues. Homologação de efeitos externos e recuperação real
permanece em I17/EC-05, com aceite humano adiado; nenhuma destas provas certifica
AWS, HA ou capacidade produtiva universal. A matriz por adapter continua com
receipt, incerteza, reconciliação e perda de rede como critérios; GLUE-02/03
mantêm seus limites.


### REV-01 — dependências npm e contrato de compatibilidade (01/11/2026)

Entregue em 599dea6/v0.2.61, após Vite8.3.5/Zod4.6.7 no incremento anterior. Minimatch11.0.1 aplicado apenas aos três consumidores/versionamentos inspecionados, ESLint10.11.0 fixado e contrato obrigatório de lint real TS/TSX/ignore/erros. Auditoria npm completa sem advisories no lockfile revisado; isso não encerra alertas de outros ecossistemas nem autoriza upgrades automáticos sem revalidar overrides. [Escopo e retirada](../app/README.md#security-overrides-in-the-lint-toolchain).

CI41368809558 e Release41372197150 aprovados, três mínimos Node, full Linux, oito cenários browser sem skips/flaky, carga sintética e soak, instalação systemd e cinco plataformas nativas. Tag v0.2.61 aponta para599dea65ee6e70dd880cb3750f1d6f2bc69d9c7a,20assets, source-ci-proof passed. Não equivale a homologação produtiva; tier100000 não qualificado. Naquela release o bootstrap completo ainda era REV-02; foi entregue na v0.2.62 acima.


### REV-03 — coerência documental da revisão técnica (01/11/2026)

Entregue em bcd5913/v0.2.60. Arquitetura histórica distingue guards de scheduling do runtime durável v2; guias de execução/produção corrigidos para schema32 conforme constantes do banco. Documentação preserva limites de efeitos externos, HA e piloto, sem promessa universal de exactly-once. Site regenerado/verificado e CI/release vinculados ao SHA. O parecer externo foi corrigido separadamente, preservando o original na memória privada da revisão.


### EC-01c — composição explícita de arquivos AAPI (31/10/2026)

Manifesto Regente `regente-aapi-composition/v1`, opt-in `-compose` com `-plan`, para folders planos e jobs nomeados. Todas as associações são declaradas: sem inferência por diretório ou .folder.json. Rejeita schema desconhecido, duplicatas, paths inválidos, arquivos ausentes/não declarados, reuso de fonte, colisões e conteúdo já composto. Preserva inventários individuais, hashes de fontes/manifesto e bindings source→pointer do documento virtual; bloco When/Variables e demais restrições continuam no plano. Sem mutação de fontes, escrita de workspace, execução ou acesso cloud. Testes sintéticos cobrem atomicidade, determinismo e propagação de bloqueios. Não é convenção nativa BMC nem prova de equivalência runtime; composição hierárquica e conversão executável continuam no backlog. [Contrato e exemplo](enterprise-compatibility.md#explicit-split-file-composition-ec-01c).


### EC-01b — plano de conversão AAPI para revisão (30/10/2026)

Contrato `regente-aapi-review/9.0.22.100/v1`, referências BMC versionadas e corpus sintético. Flag `-plan` preserva hierarquia/pointers, nomes repetidos em arrays e propaga bloqueios de folder/root aos filhos. Proposta de ação COMMAND literal apenas quando nenhum campo material está sem mapeamento; RunAs, Host, variáveis, calendário, eventos, Dummy e tipos desconhecidos bloqueiam. Layout ambíguo bloqueia o documento; diretórios não inferem composição. Contagens distinguem objetos reconhecidos, candidatos de ação e bloqueados. Saída não executável, separada de JobDefinition/YAML; candidatos ainda exigem gates de schedule, identidade/política e equivalência. Modo padrão de inventário continua omitindo valores; modo plan contém comandos privados. [Uso e limites](enterprise-compatibility.md#conversion-review-plan-ec-01b). EC-00/EC-01 completos seguem abertos.


### EC-01a / GLUE-01 — inventário offline e contrato local (30/10/2026)

- Inventário AAPI JSON independente do importador XML: arquivos e diretórios, `.folder.json`, arrays, todos os campos com JSON Pointer e SHA-256. Rejeita duplicatas, trailing JSON, excesso de tamanho/profundidade e links simbólicos. Sem conversão, composição/herança ou jobs executáveis; EC-00/EC-01 continuam abertos.
- Glue existente: EXPIRED terminal, WAITING não terminal, resposta ambígua sem nova submissão e reconhecimento de BatchStopJobRun por job/run; HTTP200 com erros não confirma parada. Testes locais com HTTP fake, sem AWS paga. GLUE-02/03 permanecem abertos.
- [Contrato, uso, fontes e limites](enterprise-compatibility.md). Relatórios reais são privados, não anonimizados. Corpus público sintético; nenhuma referência organizacional incorporada.


### Kubernetes-01–05 — conclusão do escopo local

As cinco etapas estão entregues e qualificadas no laboratório local; a última
qualificação foi concluída em 29/10/2026. Kubernetes-05 foi publicada na
[v0.2.56](https://github.com/Dr0nj/regente/releases/tag/v0.2.56), tag no SHA
`b5428bfef83e50bf4a68ab86245ff71ac11f24f7`, em 30/10/2026. As entregas detalhadas
abaixo preservam a data e os limites de cada ensaio; etapas posteriores não
ampliam retroativamente as garantias dos anteriores.

Não há etapa local Kubernetes-01–05 aberta. AWS/EC2, HA, capacidade produtiva,
segurança de CNI/admission em produção e piloto humano I17 exigem qualificação
própria. O init de firewall local exige exceção de segurança e não atende Pod
Security Restricted; não é um desenho homologado de segurança produtiva.

### Kubernetes-05 — pod por execução local (29/10/2026)

Agente v2 exige política local com API/CA/token projetado, namespace/ServiceAccount, imagens por digest, comandos e recursos fixados. Intenção precede o único POST; executionId/fence, JobUID e PodUID ficam no journal. Restart retoma somente observação autorizada; objeto ausente, identidade alterada ou recibo inconclusivo gera UNCERTAIN sem recriação. Pod não-root/RO/caps0/sem credencial, init de firewall confiável e quota em namespace dedicado; não é perfil Pod Security Restricted.

Dezesseis ordens sintéticas e quatorze Jobs na [qualificação](evidence/kubernetes-05-local.json): sucesso/exit7, isolamento, crash do controlador preservando Job/pod, cancelamento, deadline do pod, acesso API revogado/restaurado, perda de pod e pausa do nó isolado, política/RBAC negativos e retry configurado com execuções distintas. Histórico de falha inicial do deadline do Job e correções do harness preservado. Limpeza ACK+retenção/UID/tombstone e rotação de token testadas com journal real/API TLS controlada; sem alegar espera real de uma hora ou streaming de logs. [Limites e operação](../deploy/kubernetes/JOB-CELL.md); não prova exactly-once, AWS, HA ou frota produtiva.

### Kubernetes-04 — migração gradual local (29/10/2026)

[Runbook e laboratório](../deploy/kubernetes/MIGRATION.md): dois jobs sintéticos usam os mesmos scripts/dados via COMMAND na origem e SSH_REMOTE na ponte. Bloqueio de novas ordens por Confirm em produtor isolado, drenagem e cancelamento de snapshot pendente; canário, ampliação e rollback em novas ordens preservam snapshots anteriores. UNCERTAIN impede troca/retirada até observação independente e resolução auditada, sem rerun. Origem parada, journal preservado com zero entradas/chunks sem ACK, credencial revogada (204 antes/401 depois); ambos jobs remotos e agente não migrado aprovados após retirada. Quatorze ordens, doze efeitos no destino (seis por job), doze OK/um CANCELLED/um NOTOK resolvido. Oito testes de guard integram o runner. [Evidência segmentada](evidence/kubernetes-04-local.json) preserva falhas do harness e retomadas sem repetir efeitos. Confirm não é lock distribuído; sidecar local não homologa retirada em VM, frota produtiva, AWS ou HA. Kubernetes-05 foi concluído posteriormente; ver entrega acima.

### Kubernetes-03 — ponte SSH local (23/10/2026)

[Contrato e laboratório](../deploy/kubernetes/SSH-BRIDGE.md): SSH_REMOTE no agente v2 em pod, destino Linux/sshd sem Regente, targeting explícito e SSH legado preservado. Política local limita host/porta/CIDR/usuário/comando/chaves; host key obrigatória. Sucesso, stdout/stderr/exit7, coexistência COMMAND, egress negado, revogação e host key errada qualificados. Cancelamento/deadline/queda do pod mantêm UNCERTAIN com um efeito e sem replay; resolução só após observação remota. Editor Chromium/TLS salvou tipo, trust e agente ponte. [Evidência](evidence/kubernetes-03-local.json). Sem promessa de kill remoto, exatamente uma vez, AWS, migração produtiva ou pods por execução.

### Kubernetes-02 — célula HTTP no pod e coexistência local (22/10/2026)

[Célula reproduzível](../deploy/kubernetes/HTTP-CELL.md): StatefulSet de um dono, PVC para journal, identidade/certificado/token próprios, agente não-root/read-only/caps0/sem ServiceAccount token. Init configura firewall de egress no namespace do pod; teste direto contra destino alcançável de outro pod comprovou bloqueio real. HTTP/TLS via Service e COMMAND externo coexistem com targeting explícito; host/porta/CIDR/metadata negados, segredo por referência e resultado redigido. Rotação drenada por Secret+substituição preservou journal; queda abrupta pelo runtime seguida de remoção normal preservou UNCERTAIN, mesma execução e um único efeito, sem replay. Primeiro ensaio de interrupção graciosa e sua expectativa incorreta permanecem registrados; crash corrigido validado separadamente. [Evidência](evidence/kubernetes-02-local.json). Qualificação local, sem AWS/HA/failover de nó/capacidade produtiva, PID limit ou admission policy; rotação não é hot reload. Kubernetes-04/05 foram concluídos posteriormente; ver entregas acima.

### Kubernetes-01 — baseline local com agente externo (21/10/2026)

[Laboratório reproduzível](../deploy/kubernetes/README.md): imagem backend+SPA, manifests kind, PostgreSQL/workspace em PVCs, production/durable/deny, TLS/mTLS, agente externo não-root e journal persistente. Dez efeitos únicos, dispatch p95 1,483s; falha/retry/cancelamento, reconciliação após troca de backend, crash com incerteza preservada, restore isolado de 15 instâncias em 49,665s e upgrade/rollback no mesmo schema32. Readiness503 durante perda do banco; certificado obrigatório e rotação/revogação ociosa verificados. Qualificação complementar concluída22/10: harness integral em ambiente novo; Chromium/TLS/login/WS e ACL; matriz viewer/operator/admin; rotação em voo sem reinício nem repetição; journal sem escrita recusado e recuperação com efeito único. [Evidência](evidence/kubernetes-01-local.json). Limites cloud/HA/capacidade não são homologados por esse ensaio local. Não homologa AWS, HA, VM/systemd, capacidade produtiva ou I17 humano.


## I15 — Publicação verificável (2026-10-13)

Release v0.2.48 / fonte 93e33d0: full de oito gates, race nos dois módulos,
305 testes/subtestes de integração e oito cenários browser sem skips/flaky,
receitas, capacidade/soak e instalação autenticada no mesmo SHA. Manifesto Sigstore
vincula identidade, workflow, ref, SHA e 17 payloads; SBOM SPDX e 20 assets publicados.
Adulteração de manifesto/pacote recusada antes de uso; verificador Windows real.
Upgrade drenado v0.2.47→v0.2.48, cinco plataformas nativas e schema 32 [32,32].
Main sem proteção/rulesets na inspeção; DAG de release é o gate efetivo.
Sem promessa N/N−1, frota ou homologação produtiva.
[Contrato](authenticated-releases.md) · [Evidência](evidence/i15-i16-93e33d0.json).

## I16 — Capacidade e progresso medidos (2026-10-13)

Tick tentado separado de ciclo concluído, cinco estágios de latência, espera
elegível, filas/outbox/auditoria/DB/agentes e probe externo com efeito/receipt.
Perfil v2 nominal de 10 mil ordens/dia: pico 4×, soak de 30 minutos, 332 instâncias/379 tentativas,
ACK p99 de 2,002 s e elegível→início p99 de 3,017 s,
sem efeito ausente/duplicado no laboratório. Pausa detectada com readyz saudável,
progresso restaurado em 3,263 s. O degrau de 100 mil excedeu o orçamento;
1 milhão não foi executado. Exportação medida de 8,013 s para 1,026 s com 8 ACKs,
drenagem limitada a 100 ACKs por tick.
Não certifica 24 horas, HA/NATS/mTLS em carga, SLO mensal nem piloto I17.
[Perfil](capacity.md) · [Evidência](evidence/i15-i16-93e33d0.json).


## I14 — Auditoria resistente a falhas (2026-10-03)

- Schema32 acrescenta ledger assinado Ed25519 e outbox própria. Mutação do DB, trilha e entrega nascem no mesmo commit; falha ou backlog cheio recusa commit. Exec/RETURNING/prepared são cobertos, lotes agregados e sem SQL/segredos/output na exportação.
- Ator/rota/correlação e IDs limitados; API registra intenção antes de efeitos e negações antes da resposta. Credenciais Git/webhook e capacidades só mudam memória após commit. Git/filesystem têm admissão e receipts reconciliáveis, não atomicidade com DB.
- Coletor HTTPS independente com chave pública e UID/volume próprios; append+fsync antes de ACK por stream/seq/hash. Retry/dedupe após receipt perdido, dead-letter sem saltar lacunas e recovery administrativo auditado. Capacidade de segurança/acesso/controle separada de execução/telemetria; métricas de pendências/lag/dead-letter.
- 305 testes/subtestes de integração obrigatórios SQLite/PG, oito gates full, seis jobs e oito browser sem skip/flaky no SHA e76b5ce. Storage recusado, fila cheia, segredo, adulteração, snapshot concorrente e restore; binários reais com outage+SIGKILL retomaram dez registros por backend sem lacuna/duplicação, e pg_dump/pg_restore conferiu checkpoint independente. Smoke systemd provou UIDs/permissões/TLS/outage/crash. [Contrato](failure-resistant-audit.md) · [Evidência](evidence/i14-e76b5ce.json).
- Retenção mandatória indefinida; pruning/rotação não implementados. Exportador atual 1 registro/s e serialização dos commits são limites para medir em I16. Assinatura não protege host/chave comprometidos; rollback completo precisa checkpoint independente. Drain [32,32], sem N/N−1. I15–I17 continuam abertos; não qualifica piloto produtivo.

## I13 — Secrets, mTLS e células de execução restritas (2026-10-02)

- Schema 31 liga credencial de máquina ao SHA256 da leaf e mantém claims imutáveis. TLS real no agente, revalidação da CA/validade/binding por request e em canais ativos, rotação/revogação; navegador/probes não exigem certificado de máquina. Proxy headers não provam identidade.
- Provider local de arquivos protegidos por job/ambiente, referências no Git/snapshot/journal, resolução em cópia de memória após autorização durável, TTL0/sem cache stale, rotação e redaction antes da persistência. HTTP/REST apenas; valores de 8–4096 bytes. Não inclui cloud secret manager nem scrub retroativo de literal legado.
- Egress HTTP host/porta/CIDR, todos os IPs DNS validados e dial pinado, sem proxy/redirect e com metadados sensíveis negados. SSH interno exige host key estrita e elimina hooks/proxy/config local; demais adapters sem guard são recusados.
- Installer Linux/systemd publicado cria células HTTP/REST e COMMAND/SCRIPT em usuários distintos, configs protegidas, volumes delimitados, sem capabilities/privilégios novos, CPU/RAM/tasks e egress deny-all. COMMAND é domínio de confiança próprio, não sandbox para código hostil; sem acesso aos secrets da célula HTTP e sem credencial herdada no processo filho.
- CI full com oito gates e matriz de seis jobs no SHA e5bb974, 280 testes/subtestes de integração obrigatórios SQLite/PostgreSQL e oito browser sem skips/flaky. Agente binário real e instalação systemd provaram rotação sem restart, outage sem efeito, ausência de raw secret, revogação, UID/volumes/limites e destino independente realmente bloqueado pelo host. [Contrato](execution-security.md) · [Evidência](evidence/i13-e5bb974.json).
- Perfil exige cgroup BPF funcionando. Redaction exata não protege contra endpoint malicioso; shell remoto tem outra fronteira. Upgrade drenado [31,31], sem N/N−1. I14–I17 continuam abertos; capacidade, DR geral e piloto produtivo não são qualificados por I13.

## I12 — Drafts compartilhados, CAS e recuperação de Design (2026-10-01)

- Schema30 guarda base/HEAD Git, working files, folders/layout e undo como revisões de snapshot em SQLite/PostgreSQL. Clone local é cache privado reconstruível; ausência de disco em outro nó nunca apaga a sessão compartilhada. Native go-git preserva o runtime sem Git CLI.
- Propriedade explícita, intervenção administrativa auditada e ACL atual em leitura/escrita/publicação. If-Match obrigatório em forms/delete/folders/layout/CODE/bulk/Mass Update/undo/publish/discard; CAS, conteúdo e auditoria confirmam juntos antes de responder sucesso. Publicação verifica diff real, além das folders declaradas.
- Browser ordena requests por draft, não avança revisão de edição em polling e bloqueia gravações stale mantendo texto não aplicado; reload é explícito. Undo compartilhado sobrevive troca de nó/restart. Bootstrap fresh DB concorrente e retomada de metadata após login corrigidos por logs/trace reais.
- Commit preparado é durável antes do push. Retry reutiliza SHA, reconhece ancestrais remotos, recupera PR por branch única e conserva recibo depois de fechar. Conflito de base preserva original e exige revisão numa sessão nova; resultado remoto incerto continua protegido, sem force/rebase automático.
- Legado é verificado por source/base/objetos/caminhos e reconstrução antes de importar; originais/missing metadata retidos. Export/import administrativo valida checksum e cria novo ID. Backup DB inclui conteúdo e recibos; restore DB-only preserva edição real sem clone original.
- Full CI8gates e matriz6jobs aprovados no SHA 650e7ed: 269 testes/subtestes obrigatórios, SQLite/PostgreSQL reais, nós A/B separados, restart sem cache, concorrência, conflitos Git/PR/recibo, legado e restore. Oito browser sem skips/flaky. [Contrato](shared-drafts.md) · [Evidência](evidence/i12-650e7ed.json).
- Snapshot completo limitado a16MiB comprimido/64MiB expandido, sem retenção automática ou alegação de throughput. PostgreSQL é o backend entre hosts; SQLite é recuperação/concorrência em um host. I13–I17 permanecem abertos; partição/capacidade/DR/piloto gerais não são homologados por este incremento.

## I11 — Quotas e liderança consistentes no HA durável (2026-10-01)

- Schema29 identifica o dono executionId de cada reserva, publica termo/backend de liderança e capacidade/presença autenticada do agente. Quota, reserva, admissão e conclusão usam transações compartilhadas; caches não autorizam execução.
- Advisory lock de sessão e termo verificado em pg_locks bloqueiam decisão do líder obsoleto. FOR SHARE mantém a ordem entre transações autorizadas e publicação do termo sucessor. Daily/carry, admission e claims de pós-ações usam o gate; followers recebem resultados e ações humanas autenticadas.
- Reconciliação verifica snapshots e restaura reserva faltante; divergência bloqueia e hold órfão/incerto é conservado. Retry conhecido transfere dono atomicamente; recibo antigo não libera nova tentativa. Quota reduzida não cancela efeito em curso; Run Now conserva bypass explícito sem ultrapassar limites de agente.
- Agent protocol2 anuncia slots/pending/available em qualquer nó, inclusive follower; presença stale em15s. Fila considera elegíveis por scheduled_at/created_at/id; sem promessa de fairness ponderada ou starvation universal. Explain/API refletem o banco. [Contrato e upgrade](ha-resources.md).
- CI [36868662449](https://github.com/Dr0nj/regente/actions/runs/36868662449), head f95f856: seis jobs SUCCESS, oito gates full em540,167s;243 testes de integração em240,056s; sete browser sem skips/flaky. PostgreSQL real prova concorrência, termo obsoleto e espera do commit. Dois servers/agente no follower: quota1, redução0, DB/NATS interrompidos, líder SIGKILL, mesma identidade e duas ações isoladas contadas uma vez cada. [Evidência](evidence/i11-f95f856.json).
- Patch gRPC1.83.2 da PR27 incorporado conforme piso de manutenção de dependência com alerta. I12–I17 continuam abertos; sem homologação geral de partição, capacidade, DR ou piloto.


## Compatibilidade do grupo npm e lint (2026-10-01)

Atualizações do grupo app-npm incorporadas com TypeScript~6.0.3 dentro do peer >=4.8.4 <6.1.0 de typescript-eslint. Lockfile regenerado de instalação limpa, mantendo bindings Linux/macOS/Windows e o range Node20.19/22.13/24. ESLint atualizado expôs duas inicializações descartadas: removidas sem mudar valores finais ou caminhos da UI. npm ci --engine-strict, lint e build passaram localmente; CI completo e matriz verificam browser e demos. Dependabot ignora TypeScript>=6.1 enquanto o peer do lint exige <6.1; rever esse limite ao atualizar o lint.



## Toolchain Go1.26 e dependências alinhadas (2026-10-01)

O grupo server-go requer Go1.26. Módulos server/agent e workspace alinhados em1.26.0; CI, integração, doc-recipes, Pages, release e builders OCI usam1.26; pré-requisitos de source/demo/verificação atualizados. go mod tidy standalone e go work sync reconciliam o grafo compartilhado de journal. Staticcheck2026.1 fixado por suporte oficial Go1.26, sem desabilitar regras. Build/vet/regressão completa server+agent e staticcheck passaram localmente; CI completo cobre SQLite/PostgreSQL, browser e demos. Sem migração de schema ou mudança das garantias de execução.


## I09/I10 — Journal, runtime e efeitos duráveis; E04 fechado (2026-09-30)

- Implementação `c0193ef`, head validado `4358047`: schema28 liga a ordem real à tentativa com fencing, dispatch outbox e journal v2. [Journal](adr-i09-agent-journal.md) · [Operação e atualização](durable-execution.md).
- Agente persiste aceite, marcador de início, chunks e resultado antes de ACK/efeito. Reenvia com identidade estável, deduplica dispatch e conserva tombstones. WAL/FULL, lock do sistema operacional, versionamento, corrupção/disco fail-closed, limites de fila/concorrência e compactação apenas confirmada.
- Resultado, histórico, variáveis locais, condições e intenções On/Do no mesmo commit; pós-ações externas com identidade, geração e estado recuperáveis. Receipt perdido ou lease vencida conserva UNCERTAIN e nunca autoriza repetir o efeito automaticamente. Retry/rerun preservam gerações monotônicas; quotas persistentes, carry e relatório respeitam incerteza.
- API/SDK/CLI e aba Execution mostram identidade, agente, aceite, contato, sysout e razão. Resolução exige fence/generation atuais, evidência de parada, motivo e idempotency key; decisão/ator auditados, RBAC por folder e CAS concorrente. Cancel confirmado conserva sysout e exitCode=-1, sem retry automático nem rollback remoto.
- SERVER-AGENT HTTP/REST e OpenSSH usam o mesmo journal/receipt sob node ID estável. Production exige protocolo2; development legado continua explícito. Instaladores selecionam v2/journal persistente, protegem credenciais e reiniciam serviço no upgrade; banco durável não volta ao modo legado.
- CI `36794665074`: seis jobs SUCCESS, oito gates full PASS em493,985s;225 testes de integração em214,059s; I09/I10 SQLite/PostgreSQL, nove cenários runtime PG, API/CLI/RBAC e OpenSSH real. Sete browser sem skip/flaky. Processo real SIGKILL do servidor nos dois bancos: resultado permaneceu no journal, mesma identidade/uma tentativa, efeito contado uma vez e condição recuperada. [Evidência](evidence/i09-i10-4358047.json).
- **E04 fechado no contrato integrado I08–I10.** Entrega com repetição controlada/deduplicação não equivale a exactly-once externo. HA distribuído, DR/capacidade empresarial e piloto permanecem I11–I17; storage compartilhado/efêmero e efeito remoto após cancel requerem as verificações documentadas.

## I08 — Tentativas duráveis no laboratório do servidor (2026-09-30)

- Core `460a7ec`, head validado `7a6f522`: schema27 com ordens isoladas, execução, fencing/lease, outbox, output e eventos. [ADR/contrato](adr-i08-attempts.md).
- Tentativa, geração atual, evento e intenção de dispatch no mesmo commit. Claim/reenvio com identidade estável, ACK durável, limite global de tentativas não terminais, cancel reservado e métricas.
- Resultado/output validam agente autenticado + executionId + fence; CAS e checksum reconhecem duplicatas sem alterar tentativa atual. Sequência e limite de output persistem no restart.
- Cancel antes de delivery é definitivo; após possível entrega fica pendente/incerto. Lease vencida/retry esgotado não autoriza nova execução; retry/rerun somente após terminal comprovado.
- API administrativa isolada e HTTP machine v2 com handshake/capability EXECUTION_V2; flag opt-in development, production rejeita. Runtime/agente v1 e condições/On-Do legados preservados.
- CI `36768683576`: seis jobs SUCCESS; oito gates full PASS em 469,012s; integração com 186 testes em 181,685s, I08 SQLite/PostgreSQL; seis cenários browser sem skip/flaky. Processo real termina sem Close após intent/claim e recupera identidade/outbox/lease. [Evidência](evidence/i08-7a6f522.json).
- **Fronteira histórica do I08:** laboratório apenas. Journal, runtime e efeitos foram integrados em I09/I10, fechando E04 (ver entrega acima). Sem homologação de HA/DR/capacidade.

## I07 — Daily com checkpoint e fonte imutável (2026-09-30)

- Implementação `748c47b`: schema26 com ciclo, SHA alvo, plano/checksum, contagens e checkpoint duráveis. [Contrato](daily-recovery.md).
- Chunks de até 5.000 com ordem/evento/ledger/checkpoint no mesmo commit; carry atômico; reconciliação antes de completed; resume idempotente após falha/restart, sem usar publicação posterior.
- Fonte Git lida do commit imutável; ledger permite Force Order e Delete sem duplicação por recovery. Daily incompleta bloqueia execução inclusive Run Now. Corrupção/checksum/ausência de snapshot verificado bloqueiam runtime/Explain/On-Do/saídas de condições sem fallback vivo. Legado não recebe plano inventado.
- API/UI exibem estado e retomada; auto recovery antes da próxima daily. Report/retention respeitam conclusão. Upgrade SQLite/PostgreSQL documentado.
- CI `36757784228`: seis jobs SUCCESS, oito gates full PASS em 479,737s; integração SQLite/PostgreSQL 183 testes em 179,660s, I07 nos dois backends; seis cenários browser sem skip/flaky. [Evidência](evidence/i07-748c47b.json).
- Plano inteiro em JSON/memória: chunks não homologam capacidade. I08–I17 seguem abertos.

## I06 — Relógio e data de negócio (2026-09-30)

- Implementação `ff34705`: relógio injetável, zona IANA e rollover diário; padrão UTC/00:00 sem dependência do fuso do host. [Contrato](business-time.md).
- Ordens congelam zona e rollover. Daily/Force Order, janelas noturnas, DST, cyclic/retry, carry, forecast/What-If, SLA, defaults da API e Monitoring compartilham o contrato e preservam ODAT.
- Ordens legadas sem contexto temporal e com janela ficam bloqueadas até reordenação; instantes já persistidos permanecem válidos. A documentação descreve a atualização.
- CI `36712249168`: seis jobs aprovados; full com oito gates em 387,619s; integração SQLite/Postgres com 180 testes em 153,717s; cinco cenários de browser sem skips ou flakiness. [Evidência](evidence/i06-ff34705.json).
- I07–I17 permanecem abertos: esta entrega não homologa durabilidade, HA ou capacidade empresarial.

## I05 — Perfil produtivo explícito (2026-09-29)

Implementação `238b2b2`, ajuste de teste `efaf9a6`: [perfil e conversão](production-profile.md).
[CI da implementação](https://github.com/Dr0nj/regente/actions/runs/36637981599)
e [evidência](evidence/i05-efaf9a6.json). Seis jobs SUCCESS; full com oito gates PASS
e identidade produtiva verificada em SQLite/Postgres.

- Validação antes de serviços: ambiente/rede explícitos, token administrativo
  legado e demo recusados; local/hybrid/oidc preservam a escolha de SSO.
- Bootstrap sem admin/admin, política de senha e diagnóstico sem ecoar segredos.
  Conversão exige drenar RUNNING, revoga sessões e vincula banco ao ambiente;
  reinício sem profile/environment coerentes é recusado.
- Execução no control plane desabilitada por padrão; http e http-ssh são opt-ins.
  Scheduler, Run Now, Force e retry respeitam ambiente/política; Explain mostra
  CONFIGURATION_BLOCKED, preservando snapshots. SERVER-AGENT tem escopo estrito.
- Credenciais de máquina vazias/de outro ambiente recusadas em WS/poll/SSE;
  criação/rotação e settings reservados protegidos. Matriz SQLite/Postgres.
- Instalação limpa, conversão e restart ensaiados com binário real; smoke da
  release ampliado para conversão/upgrade do serviço systemd instalado.
- Guia, exemplo de configuração, guard do configurador e site a 23 páginas.
  Não equivale a deploy produtivo nem fecha I13, HA ou capacidade.

## DOC-E — Verificação explícita e fechamento da auditoria (2026-09-28)

**DOC-11 entregue; 14/14 achados D01–D14 resolvidos.** Implementação
`d1b92dc`, [CI 36472050622](https://github.com/Dr0nj/regente/actions/runs/36472050622)
SUCCESS nos seis jobs. [Evidência e revisão por achado](evidence/doc-e-d1b92dc.json).
[Plano executado e critérios](plans/documentation-remediation-2026-09-21.md).

- Quick/default lista cobertura omitida; full Linux/amd64 exige oito gates e
  falha com pré-requisito ausente, comando não-zero ou evidência incompleta.
  CI usa o mesmo runner, com matriz Node/Windows adicional explícita.
- Build/vet/test, staticcheck, lint/build, schema/engines/contratos, docsite,
  browser, integração PostgreSQL/NATS/OIDC/recuperação e demos exercitados.
- Docsite -check valida fontes/âncoras e compara todo o site gerado em diretório
  isolado, sem reparar o checkout. Negativos de schema, links, HTML e gates
  alteram somente fixtures. Estado operacional/artefatos não entram como fontes.
- Full: oito gates PASS, checkout limpo, 412.862s; quatro cenários browser
  sem skip/flaky; integração real em 158.382s. Draft completo preservado e
  controle DB-only negativo em SQLite/PostgreSQL. Site a 22 páginas.
- Revisão cruzada A–E confirma recuperação, identidade, receitas, auth,
  cancelamento, rerun, garantias e status coerentes com evidência/código.
  Não houve nova garantia de durabilidade/HA/capacidade. I05–I17 continuam abertos.
- Scripts/CI mudaram: promoção à main usa release normal, com integração e
  smoke systemd próprios. Sem implantação em instalação produtiva.

## DOC-D — Garantias públicas, evidência e status (2026-09-28)

**DOC-10/DOC-13 entregues.** Implementação `37ca611`,
[CI 36428970774](https://github.com/Dr0nj/regente/actions/runs/36428970774)
SUCCESS nos nove jobs. [Evidência versionada](evidence/doc-d-37ca611.json).

- DOC-10: [inventário de capacidade/HA](capacity-guarantees.md) separa criação de
  instâncias, consulta/UI e execução. Relatos de junho/julho mantidos com fonte,
  perfil conhecido e metadados ausentes explícitos; nenhuma nova medição inventada.
  Claim, ACK durável, fencing, liderança e recuperação têm limites distintos.
  README, case studies EN/PT, arquitetura, operações, SLOs e rascunhos locais
  reconciliados; nenhum post externo editado.
- DOC-13: manutenção/feature-complete limitados às trilhas históricas de julho;
  I04 entregue em setembro, I05–I17 ainda abertos. README aponta ao status único.
- Validação local: docsite/scheduler/API/leader PASS; 35 Markdown e 21 páginas,
  links locais/âncoras sem erro, geração isolada sem diferenças e diff check limpo.
  CI inclui servidor/agente, lint/build/browser, integração real PostgreSQL/NATS/OIDC,
  Node mínimos e PowerShell Linux/Windows.
- Escopo exclusivamente documental: sem mudança de runtime, deploy produtivo ou
  homologação de carga/partição. `[no release]` dispensa binário novo. Treze dos
  14 achados resolvidos; DOC-11/E e I05–I17 permanecem abertos.

## DOC-C — Autenticação e contratos de ciclo de vida (2026-09-27)

**DOC-07/DOC-08/DOC-09 entregues.** Implementação `94c120d`,
[CI 36359957411](https://github.com/Dr0nj/regente/actions/runs/36359957411)
com **nove jobs aprovados**, incluindo browser local/hybrid/oidc e integração
PostgreSQL/NATS/OIDC. [Evidência sanitizada](evidence/doc-c-94c120d.json).

- DOC-07: OpenAPI/READMEs/auth/MCP distinguem cookie HttpOnly+CSRF, bearer API
  não-browser e credencial de máquina, rotas públicas, modos e event-ticket.
  O token estático não contorna oidc. A security da spec permanece explicitamente
  curada para integração bearer, sem transformar a SPA inteira em API estável.
- DOC-08: RUNNING → NOTOK/-1 sem retry, sinal best-effort e alertas/On-Do;
  WAITING/HELD → CANCELLED; terminal → 409. API/MCP/README não prometem ACK de kill.
  Testes reais de API, encaminhamento MCP e efeitos do scheduler cobrem a matriz.
  Lookup de ID inexistente segue retornando 500 no gate ACL: limite documentado,
  não normalização de erros ou mudança de semântica neste incremento.
- DOC-09: C3/C4 e exemplos explicam consumo condicionado a out-remove, pool
  remanescente e ação de outros atores. Rerun não revoga pool nem reseta filhos;
  snapshot M1 preservado. Case study EN/PT, OpenAPI e MCP reconciliados.
  Cinco cenários de HTTP+pool+Explain complementam as regressões de condições.
- Validação independente OpenAPI corrigiu também flow-map com vírgula sem aspas
  no campo q; guard focado impede regressão. Scheduler/API antes/depois,
  MCP/docsite e go vet PASS. Site com 20 páginas regenerado, sem links quebrados ou
  divergência de geração; CI completo verde.

Sem mudança de runtime, de protocolo de cancelamento, de autenticação ou do
pool. Sem deploy produtivo. Onze achados resolvidos; restam DOC-10/13 (D) e
DOC-11 (E). Capacidades I05–I17 permanecem separadas.

## DOC-B — Bootstrap, identidade e demo reproduzíveis (2026-09-22)

**DOC-03/DOC-04/DOC-05/DOC-12/DOC-14 entregues.** Implementação `c658b49`,
guards finais `877e5ca`; [CI 35671539235](https://github.com/Dr0nj/regente/actions/runs/35671539235)
com **nove jobs aprovados**, incluindo server/agent/app/browser, integração,
Node mínimos e launcher PowerShell em Linux e Windows.
[Evidência sanitizada](evidence/doc-b-877e5ca.json).

- DOC-03: app/server/demo não orientam token humano no agente. Launcher emite
  principal com ID/ambiente/capacidades, espera presença autenticada, e smoke
  prova COMMAND/output/atribuição e recusa de token admin, claims divergentes e
  revogado. Sem túnel automático; DB/workspace/processos/container próprios,
  timeout, cleanup restrito e guard de porta ocupada com causa exata.
- DOC-04: @origin chega ao build, não apenas npm ci; exemplos POSIX/PowerShell,
  README/deploy/mensagem do instalador alinhados. Browser contra Go confirma
  /api/auth/config na mesma origem, além dos testes de sessão existentes.
- DOC-05: engines package/lock/docs `^20.19.0 || ^22.13.0 || >=24`, incluindo
  requisito mais restrito do ESLint. Instalação engine-strict, lint e build nos
  mínimos 20.19.0/22.13.0/24.0.0 aprovados; CI/release usam Node 24. Check compara
  toda a toolchain lockada e rejeita fixtures com requisito abaixo do necessário.
  Nenhuma dependência foi atualizada.
- DOC-12: origem Git, branch, owner/repo e credencial protegida explícitos;
  -github-repo sozinho não ativa sync. Smoke offline e origem local sintética
  exercitam carregamento e execução sem tocar workspace Git remoto real.
- DOC-14: removida recomendação inviável --network none em demo/VPS e saída do
  script. Canal de controle e jobs compartilham rede; isolamento fino não foi
  implementado nem declarado entregue. Docker não é garantia contra código hostil.

Limites: Windows valida PowerShell 5.1 com agente nativo apenas para echo sintético;
Linux valida PowerShell com agente Docker real. Não equivale a executar Docker
Desktop no Windows. Dados privados não são artifacts; somente JSON sanitizado.
Gates reutilizados em CI e release; site regenerado. Sem deploy produtivo e sem
encerrar capacidades I05–I17. Restam seis DOC nas etapas C/D/E.

## DOC-A — Upgrade, recuperação e contrato de schema (2026-09-21)

**DOC-01/DOC-02/DOC-06 fechados.** Matriz explícita de compatibilidade e recuperação
em [upgrades.md](upgrades.md); README/guias deixam de prometer downgrade por cópia
de binário ou rolling upgrade irrestrito. O atualizador aponta o procedimento e
declara snapshot de DB apenas. O ensaio de drain recusa binários diferentes e
DB não reconhecido como descartável, controla somente seus próprios PIDs e falha
se probes/transferência não passam. Não certifica compatibilidade entre releases.

[DR](dr-backup.md) inventaria DB, drafts, workspace e configuração, com ordem de
restauração e layout do working directory. Restore SQLite recusa alvo/WAL/SHM
existentes; PG restaura em transação com erro fatal, sem limpar objetos existentes.
Banco isolado + tar + reinício real preservaram conteúdo não publicado e dirty
status em **SQLite e PostgreSQL**; o controle DB-only não recuperou arquivos ausentes.
Isso não implementa durabilidade distribuída nem fecha os itens enterprise.

Runbook/ADR reconciliados com faixa corrente; `TestMigrationRunbookContract` compara
texto, constantes e banco migrado e rejeita fixtures ausentes/duplicadas/defasadas.
Sem migração nova. CI de implementação **35639790032**, commit **af75c51**, aprovado:
server/agent, lint/build/browser, testes de segurança dos scripts e integração real
PostgreSQL/NATS/OIDC/recuperação. [Evidência](evidence/doc-a-af75c51.json).
Site regenerado pelo gerador. Próxima etapa documental: B; sem deploy em produção.

## I04 — Autorização de eventos web (2026-09-17)

Cada mensagem usa sessão, papel e ACL atual do servidor. Payloads por instância
respeitam folder/ambiente; exclusões preservam escopo interno, lotes não expõem
agregados cruzados e settings não carregam segredos. Workspace invalida somente
a visão autorizada; eventos desconhecidos falham fechado. API e Git poller usam
o barramento distribuído. Troca de ACL é atômica; revogação fecha canais em ambos
os nós e a UI reconecta com ticket novo e papel atualizado.

CI **35258039494** verde em **b6db081**: server/agent, lint/build, quatro E2Es
Chromium, SQLite/PostgreSQL, NATS real, Origin, payloads recebidos, mensagens em
fila, revogação/reconexão e race detector. Baseline sintética **173,118s**.
A corrida do helper após o handshake foi corrigida com barreira ping/pong;
dez repetições locais passaram. Evidência: `docs/evidence/i04-b6db081.json`.
Contrato e upgrade: [web-events.md](web-events.md).

Sem alteração de schema; todos os nós precisam atualização. Environment apenas
restringe a subscription; a ACL humana existente permanece por folder. Eventos
continuam best-effort, sem replay. Sem deploy ou homologação de capacidade.

## I03 — Autenticação híbrida e sessões OIDC (2026-09-15)

Modos explícitos local (default, senha), hybrid (senha+SSO) e oidc (SSO obrigatório).
Produto atende pessoas e empresas; falha do IdP não altera política. Identidade
por issuer+subject, verificação OIDC completa com PKCE/nonce/state single-use,
sessões hash e cookies HttpOnly/CSRF, tickets WS breves com revogação, linking
auditável, disable e emergência segregada opt-in. UI, API/CLI e guia de upgrade
integrados. Schema 25 preserva contas/senhas, revoga sessões humanas antigas e
exige linking assistido de contas federadas legadas.

CI **34970031606** verde em **3945518**: server/agent, lint/build, E2E Chromium
nos três modos, SQLite/PostgreSQL e Keycloak reais, dois nós, restore v22→25.
Baseline **88,723s**, três jobs concluídos; revogação cross-node **1,010s**.
Nove E2Es locais passaram após corrigir a corrida de reload durante troca de senha.
Evidência: `docs/evidence/i03-3945518.json`. Guia: `docs/authentication.md`.

Sessão federada até cinco minutos; grupos/papéis reconciliados explicitamente.
Autorização de payloads por folder entregue separadamente em I04. Sem deploy ou homologação de capacidade.

## I02 — Identidade vinculada e ciclo de vida de credenciais (2026-09-11)

Principal de máquina imutável por agentId, ambiente e capacidades. Credencial
aleatória de 256 bits, apenas SHA-256 no banco, segredo exibido uma vez, expiração
obrigatória e rotação transacional com janela limitada. Schema 24 aposenta os
segredos legados e preserva metadata para reemissão explícita; atualização dos
dois binários e backup prévio obrigatórios. API e Settings > Agents adaptados.

WS, HTTP long-poll e SSE usam Authorization Bearer; credenciais em URL recusadas.
Claims alterados são negados. Ambiente vazio só permite jobs sem ambiente;
capabilities também são validadas em jobs pinados. Output/resultado exigem uma
instância RUNNING atribuída ao principal. A atribuição é persistida antes de
expor o dispatch local/NATS. Desconexão antiga não remove a nova sessão.

Revogação/expiração/rotação revalidadas em todos os nós pelo banco compartilhado,
com ciclo de 1s e query limitada. Conexões abertas nos três transportes encerram
na meta laboratorial de 5s, sem depender de notificação NATS.

Evidência: CI 34629928244, SHA ba12019, checkout limpo, server/agent/app e integração
verdes. Matriz SQLite/Postgres com dois nós: troca de ID/env/caps, atribuição,
hash, escopo imutável, rotação com janela e revogação/expiração de WS/poll/SSE.
Cluster real com dois processos de servidor e dois agentes executou 3 jobs;
revogação emitida no nó B encerrou conexão no A em 1,017s. Laboratório 87,956s;
restore v22→24 preservou as quatro entidades (credencial como registro aposentado),
restore atual preservou 3 ordens. Sem claim de capacidade ou SLA empresarial.

Limite: atribuição da instância atual; fencing por executionId, efeitos tardios
entre tentativas e entrega durável foram integrados em I08–I10 (ver entregas acima). Revogar acesso não desfaz
efeitos de comandos já iniciados. Guia: [agent-identity.md](agent-identity.md).
[Relatório por SHA](evidence/i02-ba12019.json).

## I00/I01 — Baseline reproduzível e migrações seguras (2026-09-11)

**I00 concluído:** laboratório descartável Linux/amd64 com PostgreSQL, NATS e
Keycloak HTTPS, dois processos de servidor e dois agentes reais. Imagens fixadas
por digest, portas efêmeras em loopback e configuração sintética isolada. Fixtures
congeladas do schema v22, credencial, draft, daily parcial, job longo e efeitos
idempotente/não idempotente. Runbook com inventário de cenários, matriz de
compatibilidade, perfil sintético, metas de engenharia e responsabilidade de
aprovação do piloto. CI falha por dependência ausente, Skip ou evidência incompleta;
publicação da release depende do gate de integração do ref selecionado.

**I01 concluído:** transação por migration, lock SQLite BEGIN IMMEDIATE e advisory
lock transacional PostgreSQL, releitura do histórico sob lock, SHA-256 e origem
applied/legacy-adopted. Histórico divergente, incompleto ou futuro bloqueia startup.
Schema de runtime [23,23], upgrade conhecido antes do scheduler, modo -migrate-only
e timeout configurável. Adoção legada não finge prova retroativa; v23 parcialmente
aplicada pelo runner antigo exige recuperação explícita para não duplicar backfill.
Expand/contract e recuperação por backup documentados; sem downgrade destrutivo.

**Evidência:** CI 34588148310 no SHA 7d24f9e passou server, agent, app e integração.
SQLite/Postgres: concorrência, falha entre instruções, morte de processo, checksum,
upgrade legado e restore verdes. OIDC real passou; 3 jobs concluíram nos 2 agentes,
com presença entre nós e reinício preservando ordens. Restore v22→v23 preservou as
4 entidades da fixture; binário real recusou schema futuro antes de criar workspace.
O laboratório completo levou 111,455s nesse runner; isso não é medição de capacidade.

Fontes: [runbook](integration-baseline.md), [ADR](adr/001-safe-migrations.md) e
[relatório por SHA](evidence/i00-i01-7d24f9e.json).
I02 estava parcial nesta entrega; foi concluído no tópico acima. Homologação de
carga crítica, soak e durabilidade de tentativas continuam em seus gates.

## I02a — Credencial própria em todos os transportes de agente (2026-09-10)

Implementado neste incremento: WS, HTTP long-poll, SSE,
resultado e output autenticam exclusivamente contra agent_tokens. Sessões humanas
e bearer administrativo não atravessam esse gate. O agente deixou de assumir
credencial de desenvolvimento quando a configuração está vazia.

Validação: regressão negativa reproduzida antes do patch e verde depois; tokens
próprios preservam conexão WS/ping, SSE, poll, output e resultado. Suíte Go completa,
build/vet e baseline lint/build do app passaram. O smoke de instalação foi adaptado
para emitir token próprio e é gate obrigatório da release no GitHub; a tentativa
local foi impedida pela falha de inicialização do Docker Desktop.
Nesta entrega I02a não houve migração e tokens permaneceram válidos. A entrega
I02/schema 24 acima exige reemissão explícita.
Guia de atualização: [agent-authentication.md](agent-authentication.md).

I02 foi concluído no tópico acima. Este incremento histórico I02a não incluía
vínculo/revogação; fencing de tentativa e homologação HA continuam pendentes.


> Tudo que já foi construído e validado, agrupado por trilha e **detalhado o suficiente pra
> virar doc/feature depois**. Quando um item do Backlog fecha, o detalhe vem pra cá. Para a
> ordem cronológica (por data/commit), ver o [§📜 Changelog de entregas](#-changelog-de-entregas)
> no fim. Convenção: `✅` entregue · `◑` parcial (o resto está no Backlog) · `○` opt-in futuro.

## 🟢 Fundação — *pronta*

```
✅ GitOps (Publish · webhook · drift · deep-links · PAT via UI)
✅ Paridade enterprise clássica (calendars · resources · conditions · vars · SLA · forecast)
✅ Daily imutável · dependências com condições · Force Order
✅ Executores: COMMAND · SCRIPT · HTTP · SSH agentless · WASM · targeting por agente
✅ Stream stdout/stderr · retry de execution · /metrics Prometheus
✅ Auth por agente (token dedicado, além do token global) + gestão de tokens na UI
✅ Agente instalável como serviço (systemd Linux · launchd macOS · Tarefa Agendada Windows) —
   instaladores AMISTOSOS self-contained (baixam o binário) e interativos (perguntam servidor+token):
   install-agent.sh (Linux/macOS) · install-agent-windows.ps1; modo silencioso p/ frota
✅ Webhook secret (HMAC do GitHub) configurável em runtime pela UI
✅ Token do GitHub (PAT) configurável pela UI, persistido server-side (sem env obrigatória)
```

## 🗓️ DAY-1 — o dia de negócio vira na daily, não à meia-noite *(2026-07-31)*

> **A regra, em uma frase:** entre o `daily_at` de D e o `daily_at` de D+1, o dia é **D**. Se o
> operador configura a daily às 15:00, o dia 30 vai das 15:00 do dia 30 às 14:59 do dia 31 — e
> tudo que acontece nessa janela (ordem forçada, Order Force, report, o que a tela pede) é do
> dia 30. Com o default `daily_at=00:00` isso é idêntico à data-calendário, então instalação
> existente não sente a mudança.

```
✅ Scheduler.BusinessDate(t) — data de negócio de um instante, ancorada em daily_at
✅ TodayDate() = BusinessDate(NowLocal()) — a data que TODA ordem nova recebe
✅ autoDailyIfDue compara pela data de negócio (passar da meia-noite não materializa nada)
✅ carry-over: timestamp cru (finished/started) datado pela MESMA régua — vida de
   keepActive/NOTOK/HELD inalterada (era o risco real da mudança)
✅ defaults de ?date= (instances · events · forecast · diff · dry-run) e retenção do
   archiveGC pela data de negócio; AddDays() anda em DIÁRIAS, não em 24h de relógio
✅ SPA para de calcular "hoje": /api/daily/status publica a data de negócio em
   setBusinessDate() e todayOrderDate() devolve o dia do SERVER
✅ virada com a aba aberta: daily.started + _connected ressincronizam a data ANTES do
   refresh, e um watchdog de 60s cobre o evento perdido
✅ 6 testes de regressão (day1_test.go) com server em UTC e negócio em -03
```

## 📏 ST-1 — Statistics honesta: a EXECUÇÃO virou registro próprio *(2026-08-05)*

> **O achado (auditoria pedida pelo usuário):** job de 2 minutos exatos exibia `avg 10min` e
> `max 98min` na aba Statistics. A duração era derivada de `finished_at − started_at` da
> **instance** — e esse par não delimita uma execução: quem o move não é só o job. Um **Set OK**
> num WAITING que já tentou (o retry agendado zera o `finished_at`) carimba `finished_at=AGORA`
> sobre um `started_at` de horas atrás, e aquilo entrava na estatística como "esta run durou 98
> minutos". No mesmo balaio: retry e cyclic sobrescrevem os timestamps a cada tentativa/volta (as
> anteriores somem da amostra) e um Set OK em quem **nunca rodou** contava como "run". Com o
> watchdog de RUNNING em 15 min, aliás, nenhuma execução real chega a 98 minutos — o número só
> podia vir de fora da execução.

```
✅ instance_runs (schemaV23) — 1 linha por EXECUÇÃO REAL: abre no claim WAITING→RUNNING
   (a mesma transição que carimba started_at), fecha no fim da TENTATIVA (FinishInstance,
   inclusive quando o retry re-arma) e some se o claim é revertido por falta de agente
✅ regra do operador: começou = entrou em RUNNING; ficar em WAIT não conta. Set OK/cancel de
   quem não está rodando não abre nem fecha execução (e não vira "run" na contagem)
✅ Statistics, PerfForecast (p50/p90/próxima) e MTTR do analytics medem sobre instance_runs —
   min/avg/max deixam de somar espera e ação de operador
✅ aba Statistics ganha LAST RUNS: as 10 últimas execuções com início, fim, tempo de execução e
   status (+ exit code no NOTOK, marca de tentativa no retry) — paridade com a lista do
   orquestrador enterprise clássico; "This run" passa a mostrar a duração da execução
✅ card do Monitoring lê "início–fim" quando a run terminou (só o início enquanto roda), e o
   fim viaja NO evento de término — a caixinha não espera o próximo GET cheio
✅ backfill na migration (uma execução por instance que chegou a rodar) — histórico existente
   não desaparece da aba; archiveGC leva as execuções junto com a daily arquivada
✅ 6 testes novos (runs_test.go), com a regressão do caso auditado, + Recent/ordem em jobstats
```

## 🎨 Identidade visual / UI

```
✅ Logo R próprio (branco, vetorial, transparente) — topbar, favicon e login
✅ Topbar premium flutuante — segmented ‹ DESIGN · MONITORING › com chevrons + neon por tema
✅ Cluster de ações — alertas (sino) · configurações/conta (engrenagem) · tela cheia (monitor) · avatar
✅ Tela de login com o logotipo (paleta dark blue neon)
✅ Sidebars flutuantes + janela de info do job dockada (mesmo estilo do ACTIVE JOBS)
✅ ACTIVE JOBS COLAPSÁVEL (2026-08-07) — o painel encolhe para um TRILHO de 44px no canto e volta
   com um clique. `useResizablePanel` ganhou `railWidth` (opcional; ausente = painel não colapsa) e
   passou a devolver `collapsed`/`toggleCollapsed`, com o estado persistido em
   `<storageKey>.collapsed`. A largura expandida NÃO é tocada pelo colapso — reabrir devolve os
   px que o operador tinha arrastado. O trilho não é decoração: mantém o total do dia (abreviado
   PRA BAIXO, `fmtCompact` — inflar contagem visível seria mentir sobre o dia) e os 4 status, e
   clicar num status reabre o painel JÁ FILTRADO. O trilho continua sendo o overlay
   `data-canvas-inset="left"` (só que com 44px), então a centralização do canvas segue honesta sem
   ninguém avisar a câmera — e a câmera NÃO se move sozinha ao colapsar (quem move a câmera é o
   usuário). **GOTCHA da virtualização:** no trilho o scroller nem existe; sem `railed` nas deps, o
   efeito do `ResizeObserver` rodaria uma única vez (montagem já colapsada = ref nula) e a lista
   reabriria presa no `viewH` default, virtualizando por uma altura inventada — o efeito de medida
   E o de paginação (`ensureRange`) passaram a depender do colapso. Validado ao vivo nos 4 caminhos:
   colapsar/expandir, montar já colapsado + expandir (scroller re-medido em 450px, não nos 600 do
   default), largura custom 520px preservada no ciclo, e clique no status reabrindo filtrado.
✅ Diálogos padronizados (✕ + Cancelar/Salvar via classes compartilhadas); Control Panel (ex enterprise clássico)
✅ Pan travado (Monitoring E Design) — entra ancorado um pouco abaixo do topo (TOP_ANCHOR=88, igual ao
   "Organizar", padrão pedido nos 2 modos). Monitoring: livre pros lados/cima, nunca abaixo do topo.
   Design (2026-06-29): BOUNDED na caixa dos jobs da folder + margem → só puxa pros lados quando os jobs
   passam da tela, com LIMITE pra não "se perder" no vazio. `panExtent`/`TOP_ANCHOR` em V2Preview.
✅ 17 temas (com swatch de cores) — 13 escuros (Escuro · Verde Amarelo · Amarelo Ouro · Verde Mata ·
   Azul Neon · Azul Escuro · Rosa · Violeta · Vermelho · Laranja · Cinza · Bege Escuro · Marrom) +
   4 CLAROS (Claro · Branco Azul · Sépia · Cinza Claro), fundo off-white e texto escuro. Os claros
   sobrescrevem também os tokens Tailwind `--color-*` (body + canvas do React Flow leem esses) e usam
   `color-scheme: light`; o logo branco vira silhueta escura via `.app-logo` (topbar/portal; login segue escuro)
✅ Selo ✓/✗ da condição nas edges do grafo tematizado (2026-07-29) — era hex chumbado em
   `edgeStyleForState`, virava quadrado quase preto sobre o canvas dos 4 temas claros. Agora sai de
   `--v2-edge-{ok,blocked,idle}[-label|-bg]`, DERIVADOS por `color-mix()` dos `--v2-status-*` + fundo
   (tema novo herda o selo certo sem repetir hex); os claros reabrem só esses tokens e invertem o selo
✅ Configurações em sub-abas (Geral · Temas); borda neon nos diálogos
✅ Minimap de navegação — ver "Minimap REVISTO" abaixo (superou este protótipo)
✅ Aba Schedule do job redesenhada (2026-06-29) — `ScheduleEditor`: (1) SAÍRAM "dia útil" e "regra avançada"
   da frequência (dia útil depende de feriados/calendário de cada lugar; o Regente não adivinha) → ficam só
   daily/weekly/monthly; (2) os CALENDÁRIOS entraram na própria aba (fundiu a aba "Calendars" separada) e
   trabalham JUNTO com as regras como include/exclude, cada calendário anexado já mostra a tradução do que ele
   faz (ex.: "seg–sex, menos 3 feriados"); (3) PREVIEW = gist em linguagem natural + **CALENDÁRIO REAL** estilo
   clássico "View Scheduling" (12 mini-meses, seletor de ano) onde os dias DESTACADOS são EXATAMENTE os que o
   job roda — vindos do backend `POST /api/schedule/preview` → `Scheduler.SchedulePreview` → `IsScheduledOn`
   (a MESMA regra da daily, fonte única; destacado=roda, apagado=não roda). 4 testes Go + endpoint validado
   ao vivo. Aba "Calendars" do drawer removida. (browser-mode sem server: mostra aviso, calendário exato exige server.)
✅ Janela de info do job (drawer do Monitoring) REDESENHADA (ENTREGUE 2026-07-09) — de 2 abas
   (details/log) para 8 abas nomeadas em inglês com botões em **pill de luxo** tematizados
   (`.v2-tabrail`/`.v2-tab` em tokens.css, trilho com scroll + fade nas bordas): **General**
   (job details com Application placeholder · Description · Timeline · **Parameters** — variáveis
   snapshotadas ∪ localVars F18 · Execution config) · **Output** · **Logs** (intacto) ·
   **Statistics** (métricas da run + histórico de duração) · **Schedule** (tradução READ-ONLY do
   schedule de desenho: frequência/dias/meses/roll/janela/cyclic/keep-active/calendars) ·
   **Dependencies** (depends-on/triggers + recursos F15 + conditions IN/OUT F16 + SLA F19 +
   sub-workflow F17) · **Neighborhood** (vizinhança ±raio + blast) · **Why not?** (Explain/RCA).
   Habilitou-se o dado que faltava: o `ServerApiAdapter` DROPAVA `description`/`resources`/
   `conditionsIn·Out`/`variables`(F18)/`environment`/`sla`/`subWorkflow` no `toWeb` — passou a
   carregá-los E round-tripar no `toServer` (fix de perda silenciosa: editar+salvar no Design um
   job importado apagava esses campos). Também corrigido `--v2-bg-deep` (token inexistente →
   `--v2-bg-canvas`). Validado AO VIVO (as 8 abas renderizando com def+instance semeadas; zero
   erro de console). PENDENTE (próximo passo): editor de Parameters/Description/Application no
   Design — hoje Monitoring mostra read-only (a instance é imutável).
   **Follow-up 2026-07-14 (report do usuário):** em server mode a seção Action mostrava "No action
   configured" (a lista `/api/instances` não carrega a action por escala) e o Output despejava o JSON
   cru do agente. Novo `GET /api/instances/{id}` expõe `label`/`jobType`/`actionConfig` da
   `definition_snapshot` (a foto que o dispatch executa); o drawer busca o detalhe ao abrir e a aba
   Output virou um sysout (Command da ordem + saída do agente + aviso de saída vazia + Exit code com
   cor + Agent). Detalhe na linha do §Changelog.
✅ Design: LISTA de labels dos jobs da folder (ENTREGUE 2026-07-01) — a aba Folders da `DesignSidebarV2`
   lista os jobs de cada folder aberta como linhas clicáveis (`JobRow`, hover destaca) que navegam/
   centralizam o canvas no nó (`onJobClick`→`focusNode`), pra localização rápida sem caçar nó por nó.
✅ Highlight NEON do(s) job(s) selecionado(s) (ENTREGUE 2026-07-08) — selecionar 1 ou N jobs acende cada card
   com borda + halo neon na cor do tema (`--v2-accent-brand`/`--v2-accent-glow` no `JobNodeV2` quando `selected`),
   em Design E Monitoring. O "azulzão tipo Windows" da multi-seleção (o bounding box `.react-flow__nodesselection-rect`
   do ReactFlow) foi neutralizado (transparente, sem borda) e o rubber-band (Shift+arrasto) tematizado. A seleção
   PERSISTE entre rebuilds do canvas (tick do Monitoring / drawer do Design): `displayNodes` reaplica `selected` a
   partir do `selectedIds` sobre o prop controlado — o highlight não pisca mais nem some. Câmera intocada ao selecionar.
✅ Seletor de folder do Design REDESENHADO (ENTREGUE 2026-06-30) — removido o botão flutuante "open/create
   folder" (FolderOpener deletado). O botão único "FOLDERS" abre o modal (FolderManagerDialog) que agora
   CONTROLA TUDO: criar nova folder ("+ New folder", força PR no Publish via design-session), abrir/fechar
   uma OU VÁRIAS folders no canvas (multi-select via toggle "Open/Close in design" → activeFolders, badge
   OPEN + borda destacada), além de visibilidade/rename/archive/delete já existentes. Semântica de
   design-session+PR preservada (open/create routam pelo V2Preview.addFolder; close só tira da visão).
   BUG corrigido junto: o snapshot do Monitoring perdia o nome da folder quando o job era apagado do Design.
   Causa: `server-instance-store.toWeb` hardcodava `team: undefined` e o canvas recuperava a folder da
   definition VIVA (`inst.team || def.team`) — def deletada ⇒ lane "—" sem nome. Fix: a instância carrega o
   `team` congelado que o server já grava no INSERT (a API /api/instances já devolvia); apagar/mover job no
   Design não reescreve mais a daily corrente.
   ✅ PASSO 2 (2026-06-30, commit `c5e3db2`): redesign visual "Luxury Dashboard" (a partir de mock HTML do
      usuário) — fundo ultra-dark × accent do tema, títulos SERIF (novo token `--v2-font-serif` = Playfair,
      Inter+Playfair no index.html), cards de "ativo serializado" (ID REG-xxxx + LED Active/Idle + badge
      OPEN), hover que eleva, MULTI-SELEÇÃO com action bar flutuante (Abrir/Fechar/Arquivar/Excluir em lote),
      stats macro REAIS no topo (total/jobs/abertas/arquivadas). 100% theme-driven (o "dourado" = accent do
      tema; NADA hardcoded → 13 temas funcionam). Validação visual no lab do usuário.
✅ Layout de jobs — grade pros SOLTOS, fluxo pros DEPENDENTES (por folder). (Override por folder ✅ UI-3 2026-07-09.)
   ✅ FASE 1 (ENTREGUE 2026-06-25): `layoutFolderInner` particiona conectados (dagre TB, intacto) vs soltos
      (GRADE com wrap: 10 cols, 11º→linha2/colA; alargamento cols=max(10,ceil(N/30)) após 30 linhas). Contrato
      InnerLayout inalterado. Math validada (n=12→11º em linha2/colA; n=600→20cols/30linhas). Defaults
      LAYOUT_COLUMNS=10 / LAYOUT_MAX_ROWS=30 hardcoded. (lib/layout.ts = dead code, mesmo bug, p/ limpar.)
   ✅ FASE 2 (ENTREGUE 2026-06-25): `columns`/`maxRows` configuráveis em Settings (aba Geral › Visualização,
      via localStorage + evento `regente:layout-changed` → re-layouta na hora). Threaded por LayoutConfig em
      layoutFolderInner/composeColumns/build*Canvas.
   ✅ FASE 2b — OVERRIDE POR FOLDER (ENTREGUE 2026-07-09, UI-3): `layout:{columns,maxRows}` no stub
      `.regente-folder.yaml` (viaja com o workspace Git, não é pref de browser); `PUT /api/folders/{name}/layout`
      + GET /api/folders devolve; front resolve `override ?? global` em composeColumns (Monitoring E Design);
      editor no card do FolderManager (ícone ⊞, vazio = herda, badge "⊞ 4×·"); broadcast folder.changed
      re-grida AO VIVO. Ver changelog.
   ✅ FASE 3 (ENTREGUE 2026-06-25): minimap já reflete a grade (NavMinimap desenha por node.position) + botão
      "Organizar" na topbar (fitView re-enquadra; layout já auto-aplica, nós não persistem drag).
   ── (spec original abaixo) ──
   Hoje o dagre TB
   (`layoutFolderInner` no V2Preview) já posiciona DEPENDENTES certo: A na linha 1, B e C lado a lado na
   linha 2, cadeia A→B→C em 3 linhas. O problema é só com SOLTOS (sem aresta interna): o dagre joga todos no
   rank 0 → uma fila horizontal infinita. Regras (escopo POR FOLDER — a decisão de uma folder não mexe nas
   outras):
   • DEPENDENTES → mantêm o dagre TB (top-down, irmãos lado a lado). Nada muda.
   • SOLTOS → GRADE com wrap: até `columns` por linha, depois quebra pra baixo. 11º solo → linha 2 col A.
   • ALARGAMENTO: `columns` é cap SOFT; ao passar de `maxRows` linhas, cresce colunas em vez de altura →
     `effectiveCols = max(columns, ceil(qtdSoltos / maxRows))`. Não vira nem fileira única nem ribbon altíssima.
   • Layout: zona de FLUXOS (componentes conectados, dagre) em cima · GRADE de soltos embaixo (gap entre elas).
   • Parâmetros em Settings (default global + override por folder): `columns` (default 10) · `maxRows`
     (default 30 — análise: 50 vira ~6000px de scroll; 30 mantém usável e só alarga após ~300 soltos numa
     folder, raro). Range sugerido columns 4–20.
   Vale pro Monitoring e Design. Plano de implementação detalhado: ver docs/plano-layout-jobs.md.
✅ Minimap REVISTO (ENTREGUE 2026-07-01) — `NavMinimap` reescrito: desenha só os jobs em QUADRADINHOS
   (proporção do card, por `node.position`) em vez de bolinhas + RETÂNGULO do viewport (área visível, via
   `useStore` transform/width/height) refletindo a tela; escala estável top-left; clique navega. Opt-in em Settings.
✅ Cap de 2000 do Monitoring legado é POUCO + ENGANA (ENTREGUE 2026-07-09, UI-1) — a sidebar ACTIVE JOBS
   virou VIRTUALIZADA DUAL-MODE e mostra o DIA INTEIRO (validado AO VIVO @1.000.000): dia ≤ cap = dados
   locais como sempre (DOM enxuto); dia > cap = windowed server-driven (summary → folders/contagens REAIS;
   `/api/instances/page` ganhou `offset` p/ random-access no salto de scrollbar; placeholders + fetch por
   janela; filtro/busca reescopados NO server; altura >12M px comprimida por fator — 1M×30px estoura o teto
   do browser). Header = "N de <total real do /summary>", nunca truncado disfarçado; aviso "grafo: primeiros
   <cap>" + botão ViewPoint; clique em row fora do espelho puxa a instance (drawer abre); cap do CANVAS
   configurável em Settings (500–5000, teto do parseLimit) com re-fetch ao vivo. Ver changelog.
✅ Aba de AGENTES (em Settings/Config) — visão e CONTROLE da frota.
   ✅ LISTA CONSOLIDADA (ENTREGUE 2026-06-25): aba "Agentes" com a frota online + offline (last-seen) +
      CONTADOR ("N de M online"); cada agente reporta metadata no handshake (os/arch/host/versão/started);
      migration v6 enriquece a tabela `agents`; `GET /api/agents` = online (verdade do hub) + DB. CLIQUE →
      MODAL de detalhe (SO/arch, host, versão, UPTIME, conectado há, 1ª vez visto, último sinal, capabilities).
      Auto-refresh 5s. Gestão de tokens junto. `AgentsManager.tsx`. 2 testes + validado ao vivo (2 agentes
      reais → offline com last-seen ao matar).
   ✅ PING ATIVO (ENTREGUE 2026-06-25): round-trip ping/pong pelo /ws/agent (server manda {event:ping,pingId},
      agente responde {event:pong}); `POST /api/agents/{id}/ping` → {online, ok, latencyMs, error} (timeout 5s);
      `pingRegistry` correlaciona o pong; botão "ping" por agente + "ping todos" na UI, chip com latência/timeout/
      offline. 1 teste (WS real in-process) + validado ao vivo (agente real → ok; inexistente → offline).
   ✅ CROSS-NÓ (multi-node R5) — ENTREGUE 2026-07-03: a frota reflete o CLUSTER inteiro, não só este nó.
      `bus.Distributed.RemoteAgents()` expõe a presença R5 (agents vistos em outros nós, com TTL); `GET
      /api/agents` faz a UNIÃO hub-local ∪ presença-remota → um agent conectado no node-2 aparece ONLINE
      (campo `node` = nó dono) em vez de fantasma offline, e `local` diz se é pingável daqui (só o do próprio
      nó). Agent remoto sem linha no DB deste nó ainda entra na frota. Config `Presence`/`NodeID` (nil =
      single-node, comportamento idêntico ao anterior). UI: chip "⇄ node" no agent remoto + linha "Nó" no
      detalhe; "ping" só nos locais. 1 teste (`TestAgents_CrossNodePresence`, presença mockada sem NATS).
```

## 🧹 Higiene de código — catraca react-hooks (RH-1..4, 2026-07-21)

> A auditoria (levas 1/2, `e24f4c7`/`85b74d6`) tinha rebaixado 4 regras do set novo
> do `eslint-plugin-react-hooks`/`react-refresh` pra `warn` (38 warnings). Esta trilha
> NÃO foi "zerar warning": foi a **catraca** — consertar o mecânico, **anotar o
> deliberado com motivo na linha**, e subir as 4 regras pra `error` pra código novo
> nunca mais reintroduzir violação. **Invariante:** 100% refactor interno, zero mudança
> no que o usuário vê (câmera, cards/linhas do canvas, sidebar windowed, autosave,
> imutabilidade M1, delays/pollings — tudo idêntico).

```
✅ RH-1 — Deliberados anotados + 2 triviais consertados (commit 1f5fde8):
   · useCanvasCamera.ts: 3 espelhos de ref p/ listener nativo + limpeza do foco pendente
     ANOTADOS (câmera só escreve via apply(); refs são parte da trava de extent); @144
     virou o padrão que a regra aceita (ref.current == null).
   · MonitoringSidebarV2 (reset windowed), useOrchestratorData (leitura inicial pós-
     subscribe), V2Preview ×4 (lifecycle de session P2/P7/P8), ControlMPanel (forecast
     1× no mount), only-export-components ×3 (Toast/OnDoEditor/resizable) — ANOTADOS.
   · CONSERTADOS: MonitoringSidebarV2 immutability (useMemo de offsets vira for simples
     sem mutar acumulador em .map()); resizable refs (widthRef→useEffect).
✅ RH-2 — Família "loading/reset síncrono antes de fetch async" (1 commit por arquivo):
   · Descoberta: a regra flagra a CHAMADA de qualquer função que seta state no corpo do
     efeito — extrair função async-only só resolve dentro de escopo async aninhado (IIFE).
   · CONSERTADOS (provadamente equivalentes): PortalView + V2Preview (authChecked A1 —
     estado inicial em vez de set síncrono); UsersDialog + FolderManagerDialog (A2 —
     carga async-only no mount via IIFE, reset síncrono fica nos handlers); ScaleMonitor
     loadSummary (sem set síncrono → IIFE); ForecastPanel (A3 — loaded/pf derivados por
     defId, imune a resposta atrasada).
   · ANOTADOS: DryRunModal, SchedulePreviewCalendar (debounce+reqId), ScaleMonitor openFolder.
   · Follow-up CONSERTADO (commit b33356a, validado AO VIVO — server+SPA+DB semeada, drawer
     troca instance sem leak): orderDetail (invariante-5), StatsTab e RCAPanel viraram estado
     derivado A3 ({forId,data} por id). Só NeighborhoodTab fica anotado (estado de UI real:
     opened/radius que load(1) reseta na troca).
✅ RH-3 — JobConfigDrawer (autosave, invariante 4 — commit d4e3999 + follow-up c45d314):
   · CONSERTADOS: autoSaveRef.current → useEffect; e o snapshot vivo **liveRef → useEffect**
     (sem deps, após o efeito de reset) — VALIDADO com a bateria de autosave AO VIVO (Design
     com bare-git: editar→trocar→reabrir · editar→fechar→reabrir · job novo sem Save
     descartado · A/B distintos sem frankenstein — idêntico à baseline anotada).
   · ANOTADOS de propósito (não são reset-de-mount): reset de formulário na troca de job (@171,
     key-remount perderia largura/scroll), auto-sugestão de agente (@236) e reset de githubUrl (@245).
✅ RH-4 — A CATRACA (eslint.config.js): as 4 regras (set-state-in-effect, refs,
   immutability, only-export-components) sobem pra 'error'. `npx eslint .` = 0 erros /
   0 warnings; `npm run lint` (gate CI) passa a BLOQUEAR qualquer violação nova — toda
   exceção futura tem que ser um disable ANOTADO com motivo, nunca warn silencioso.
   Bônus: com as regras verdes o app fica elegível ao React Compiler (auto-memo).
```

## 🧾 Output × Logs — sysout na aba certa (OL-1..OL-4, 2026-07-22)

> **Paridade enterprise clássica:** **Output = sysout da EXECUÇÃO** (o que o processo escreveu,
> ao vivo, por tentativa) · **Log = jornal do AGENDAMENTO** (o que o scheduler fez:
> ordered → wait → submitted → started → retry → finished + ações de operador/On-Do).
> Antes, o sysout virava evento `kind=output` na MESMA tabela da auditoria
> (`instance_events`): vazava pro feed cross-instance e pro export SIEM, e o retry
> perdia o sysout da tentativa falha. O gatilho foi um teste AO VIVO com job SCRIPT
> (~5 min de stdout) que caiu TODO na aba Logs enquanto a aba Output ficou vazia.

```
✅ OL-1 — Armazenamento separado (schemaV22). Nova tabela `instance_output(id,
   instance_id, attempt, ts, chunk)`: os chunks do agente (WS `output` /
   `POST /api/agent/output`) e do SSH server-side passam a APPENDar ali (não viram mais
   evento). `id` é o seq monotônico dentro da tentativa; `attempt` separa cada tentativa
   → o retry (P15) deixa de perder o sysout da tentativa falha. `FinishInstance` segue
   consolidando o texto final em `instances.output` (compat). Retenção PRÓPRIA
   (`output_retention_days`, GC em lotes junto do auditGC) + CAP por instance
   (`outputMaxBytes`, 5 MiB) com UMA linha de aviso e descarte do resto. Protocolo do
   agente NÃO mudou — só o destino do chunk no server (`scheduler/output.go`). O sysout
   morre junto com a ordem no delete e no archiveGC. Chunk gravado verbatim → o concat
   reproduz o stream fielmente.
✅ OL-2 — API do sysout: `GET /api/instances/{id}/output?attempt=N` →
   `{attempts, attempt, text, complete, exitCode?}`. RUNNING serve o concat dos chunks
   (live-tail); terminada, o consolidado; fallback pro `instances.output` em runs
   ANTIGAS sem chunks (migração não destrutiva). `GET /instances/{id}/events`,
   `/api/events` e o export SIEM passam a EXCLUIR `kind=output` por default
   (`?include=output` mantém o histórico legado legível — `includesOutput`).
✅ OL-3 — UI: a aba Output virou o LIVE-TAIL (`ServerOutputTab`). Poll de 3s enquanto
   RUNNING, auto-scroll "grudado" no fim (solta ao rolar pra cima), seletor de tentativa
   quando `attempts>1` (mostra o sysout de tentativas anteriores que a OL-1 preservou);
   mantém os blocos Command e Result. Local mode segue lendo o snapshot (`LocalOutputTab`).
   A aba Logs mostra SÓ o jornal de agendamento.
✅ OL-4 — a timeline conta a ESPERA (`maybeEmitWait`, EDGE-TRIGGERED, nunca por tick).
   No gate do tick, quando o motivo-bloqueador primário MUDA (dedup por instance em
   `waitReason`), grava um evento `kind=wait` com o detail do Blocker: "aguardando
   condição X", "recurso Y em uso", "agente offline", "fora da janela", "aguardando
   Confirm". `startInstance` limpa o dedup ao sair do WAITING. O "por que demorou" vira
   HISTÓRIA consultável, não só o estado presente do Explain. Cor `wait` no LogPanel.
   Testes: append por tentativa/retry, cap+aviso, retenção, wait edge-triggered
   (`scheduler/output_test.go`) + API per-attempt/fallback/exclusão-do-legado
   (`api/instance_output_test.go`). CI verde (staticcheck · `npm run lint` · build).
```

## 🌐 Idioma — produto 100% em inglês (i18n, 2026-07-24)

> **Regra:** tudo que o USUÁRIO lê é inglês; tudo que o DESENVOLVEDOR lê segue em pt-BR.
> Comentário de código, mensagem de commit e docs do repo **não** mudam.

```
✅ I18N-1 — SPA: rótulos, abas, validações, toasts, popovers de ajuda ("?"), editor
   de Schedule (Mon–Sun/Jan–Dec, From/To, locale en-GB), temas (nomes/descrições) e o
   guia do dialeto YAML do modo Code (`code-schema.ts`, ~650 linhas reescritas).
✅ I18N-2 — Server: erros de validação e de política que sobem pra UI, `typeschema.go`
   (summary + desc de TODOS os jobTypes), Explain (blockers/summaries), RCA, bulk,
   alertas do control plane (selfmon), rótulos de escopo de condição (static/daily) e
   o catálogo de ferramentas MCP.
✅ I18N-3 — CLI e agente: help das flags, usage e saída de `regente`/`regente-server`;
   output dos jobs do agente (mft/file-watch/timeouts/truncamento); CLIs de apoio
   (`importctm` com relatório e `# TODO-import`, `docsite`, `seed`).
✅ I18N-4 — Contrato público: `openapi.yaml` reescrito em inglês (info/tags/summaries/
   descriptions/schemas) + viewer `/api-docs` (`apidocs.html`, `lang=en`).
✅ I18N-5 — Scripts de instalação e operação (o que o OPERADOR vê): one-liner
   `install.sh`, installers de server/agente (Linux/macOS/Windows), `regente-configure`,
   backup/restore/rolling-upgrade/chaos-ha, enable-tls, sandbox-agent, host-demo, verify.

NÃO traduzidos DE PROPÓSITO:
  · termos canônicos do domínio — Schedule · On/Do · OK/NOTOK · ODAT · carry-over ·
    Force Order · Run Now · Set OK · Hold/Release · WAIT_AGENT/WAIT_COND/…
  · identificadores de MÁQUINA — ids de tema (viram seletor CSS `data-theme` +
    localStorage), motivos de carry, `GateKind`, nomes de jobType, tokens de condição.
  · sinônimos PT do parser de NL-query (`api/query.go`): são tokens de ENTRADA —
    a resposta já sai em inglês.

✅ I18N-6 — DOCUMENTAÇÃO PÚBLICA em inglês + empacotada (2026-07-27). READMEs
   (raiz, server, agent, app, deploy/, deploy/vps/, deploy/demo/, server/deploy/,
   cmd/regente, cmd/importctm) e os docs publicados; `operacao.md` →
   `operations.md` e `arquitetura-futuro.md` → `architecture-future.md` (refs
   reescritas no código, docs e workflows). O README raiz foi AUDITADO, não só
   traduzido — ver o changelog. `roadmap.md` (este arquivo) fica em pt-BR e FORA
   do site: é documento de trabalho nosso (`skipDoc` no docsite, junto de
   linkedin-post, case-study PT e os planos internos).
✅ I18N-7 — o site abre sem subir nada (2026-07-27). `docs/site/` saiu do
   .gitignore e é build VERSIONADO (clona/baixa → abre o index.html), com passo
   no CI que regenera e falha se defasar; o docsite emite também a referência de
   API (`api.html` = o viewer do /api-docs com a spec INJETADA, porque fetch é
   bloqueado em file://; Try-it e campo de token somem no modo estático).
   Publicado no GitHub Pages: **https://dr0nj.github.io/regente/**.
```

## 🔔 Alerting

```
✅ Motor de regras (falha · lentidão · retries · taxa · falhas consecutivas)
✅ Tela de alertas (sino + badge + ack) · toast em tempo real · dual-mode
✅ Routing externo  → Slack · webhook · e-mail (SMTP) · PagerDuty Events API
✅ Routing por regra na UI (canais selecionáveis por regra; fallback → todos)
✅ Cooldown por (regra×job) — rajada não perde erro; só re-disparo do mesmo job agrupa
✅ Ciclo de vida — rerun/Set OK marcam o alerta como tratado; re-falha gera alerta novo
```

---

## ✅ Resiliência operacional *(trilha COMPLETA — R1–R7)*

> **Contexto.** O Regente blinda *estado e correção* (estado durável externo, daily
> idempotente, claim atômico, leader election, watchdog de stuck, retry persistido,
> snapshot imutável) — matar o processo **não perde nada**. O gap é **liveness do
> processo**: o servidor é tratado como se nunca fosse morrer. Um orquestrador crítico
> tem que assumir morte e recuperar estado. Esta trilha histórica implementou mecanismos
> de supervisão/recuperação; não prova zero perda/duplicação de efeitos. Ver
> [limites atuais e evidência](capacity-guarantees.md).

```
✅ Estado durável (SQLite/Postgres) · daily idempotente · claim atômico
✅ Leader election (advisory lock, failover ~1s) · watchdog stuck-running (15min)
✅ Retry persistido (attempts na DB) · daily fail-safe (adia se git sync falha)
─────────────────────────────────────────────────────────────────────────────
✅ R1 · Server supervisionado          → systemd Restart=always + Windows Service +
        livenessProbe no Knative + server/deploy/ — ENTREGUE
✅ R2 · Panic-recovery + watchdog tick → recover() no dispatch/Tick/retry + idade do
        último tick em /metrics e /livez — ENTREGUE (testes)
✅ R3 · Health real                    → /readyz (ping DB = gate; líder + tick + último daily informativos),
        distinto de /livez; readinessProbe do Knative aponta aqui — ENTREGUE (testes)
✅ R4 · Config persiste no restart      → settings no DB durável (PG externo / volume p/ SQLite) + checklist
        em docs/dr-backup.md; teste TestSettings_SurviveRestart — ENTREGUE
✅ R6 · DR/backup (G3)                  → backup ONLINE portátil (`-backup` = VACUUM INTO no SQLite, in-process)
        + scripts backup.sh/restore.sh (pg_dump p/ PG) + runbook docs/dr-backup.md (PITR via WAL/gerenciado),
        validado e2e — ENTREGUE (testes)
✅ R7 · Auto-SLO do control plane      → monitor (`-selfmon`) alerta tick parado · DB inacessível · leader
        flapping · frota de agentes ↓ pelos MESMOS canais das regras (só o líder publica); gauge
        regente_is_leader em /metrics — ENTREGUE (testes + e2e)
```

## ☁️ Serverless portátil *(sem lock-in)*

```
✅ Fase 1 · gatilho externo   → Tick() · -scheduler=external · deploy/ (Knative) ✔e2e em container
✅ Fase 2 · transporte         → Bus + HTTP long-poll (-transport=http) + **SSE (-transport=sse, ARCH-4)**
✅ Fase 3 · executor WASM      → wazero, pure-Go, sandbox WASI
─────────────────────────────────────────────────────────────────
✅ R5 · NATS + hub distribuído (-bus=nats)  → fan-out web + presença + dispatch roteado ao nó dono;
        VALIDADO 2-nós real (2026-06-22): job forçado no nó sem agente → roteado e executado
✅ OpenTelemetry (I1) — tracing OTLP/HTTP opt-in (-otel-endpoint); otelhttp + spans no scheduler
✅ Adapters de nuvem por capability  → k8s Jobs ✔ (`-caps K8S`, jobType `K8S_JOB`) **VALIDADO em cluster REAL**
        (kind v1.36, 2026-06-23: Job real criado → kubelet rodou busybox → succeeded/failed lidos de volta;
        prova nos pod logs) · AWS Lambda ✔ (`LAMBDA`, Invoke API + SigV4 stdlib) · GCP Cloud Run Jobs ✔
        (`GCP_RUN`, Run Admin API v2 + Bearer) · AWS Batch/Glue/Step (ADV-8) — AWS/GCP com código + e2e mock
        (httptest); validação em conta paga FORA DE ESCOPO por decisão (não vamos por cartão), o mesmo seam por
        capability já provado real no k8s
✅ ARCH-3 · lock-por-tick      → guarda de ticks SOBREPOSTOS no serverless: camada em-processo (atomic, sempre) +
        advisory lock cross-processo no Postgres (opt-in via -scheduler=external, chave distinta da liderança).
        Serializa ticks; claim protege a transição no banco, sem ACK/fencing/recuperação durável. Ver ADR §4.
✅ ARCH-5 · gatilho de daily dedicado → POST /api/scheduler/daily (leader-gated, idempotente): um cron DIÁRIO
        separado do tick de dispatch materializa a diária, em vez de cada tick checar. Ver §4 do ADR.

🚫 ADOÇÃO DE BIBLIOTECAS RECUSADA HISTORICAMENTE (não equivale a fechar requisitos):
   • Temporal/Restate — decisão de manter o core próprio; claim não fornece retomada segura pós-crash.
   • River/SKIP LOCKED — adoção não escolhida; o relato de 1M mede materialização, não dispatch.
   ACK, fencing, recuperação e qualificação HA seguem na fila enterprise de setembro.
```

## 🏢 Enterprise readiness

> Inventário das implementações históricas de junho/julho. Não representa
> homologação produtiva completa; I06–I17 permanecem na §Backlog. Materialização,
> consulta e UI têm [limites e proveniência próprios](capacity-guarantees.md).

```
✅ Escala     → Postgres plugável + migrations ✔ · stateless (estado durável externo; só o líder agenda) ·
                 **materialização de 1M registros** (relato P1: lote, ~17s) ✓ · **read-path paginado/filtrado** (P2: /page +
                 /summary + `team` na instance, RBAC por conjunto — 51ms/18ms @100k) ✓ · **UI por ViewPoint
                 server-driven** (P3: ScaleMonitor, VALIDADO AO VIVO @1M) ✓ — ver §Escala enterprise
✅ HA         → leader election (advisory lock) ✔failover · hub distribuído (R5) ✔ · backup/DR (R6) ✔ ·
                 **quotas sobrevivem a failover** (RebuildResourcesFromRunning reconstrói o tracker do RUNNING)
✅ Segurança  → secrets · SSO/OIDC opt-in · RBAC/ACL (roles + por-folder) · mTLS opt-in (`-tls-client-ca`,
                 verifica cert; e2e handshake) · audit→SIEM (eventos JSON em stderr + POST `-audit-siem-url`)
                 · **SSO e2e VALIDADO com Keycloak REAL** (2026-06-23: Authorization Code ponta-a-ponta →
                 user provisionado → sessão federada autentica a API)
✅ Operação   → OpenTelemetry ✔ (opt-in OTLP) · **zero-downtime VALIDADO** (rolling-upgrade.sh: novo sobe
                 follower → drena o líder → assume em ~4s, API nunca cai) · **multi-ambiente** (deployment por
                 branch+DB+env_label; `regente_env_info` no /metrics) · **quotas** (F15 + rebuild HA) — docs/operations.md
✅ Qualidade  → E2E HTTP ✔ · chaos/HA ✔ (chaos-ha.sh + validado) · SLOs ✔ (docs/slos.md) · **carga REAL ✔**
                 (`hey` contra o binário: /readyz 50k reqs/100conc → 11.6k req/s · /metrics 7.9k req/s · 0 erros)
                 · **reconciler de drift** (`-drift-reconcile-sec`: líder alerta pelos canais do R7 ou auto-sync)
```

## 📈 Escala enterprise (100k–1M jobs/dia)

> **Registro histórico P1/P2/P3 e UI-1, junho/julho de 2026.** O título original
> foi preservado para continuidade. Os números abaixo medem materialização,
> consulta e UI; não homologam execuções/dia. Ver [proveniência, ambiente conhecido
> e artefatos ausentes](capacity-guarantees.md). Não foram reproduzidos nesta revisão.

> O orquestrador enterprise clássico roda rotineiramente 100k–1M+ jobs/dia; se a UI/engine engasga em 10k, nenhum
> cliente grande adota. O estado durável (linhas) escala trivialmente — o que precisa escalar é
> o **caminho de leitura/escrita**, que foi escrito assumindo "o dia inteiro cabe na memória e
> numa tela". Three fases:

```
✅ P1 · WRITE PATH (materialização) — VALIDADO até 1M (2026-06-23)
        Antes: O(N) round-trips (COUNT por def + INSERT autocommit por linha + evento por instance) → 8.8s/10k.
        Agora: existência set-based (1 query) + gating em memória + INSERT em LOTE por transação com prepared
        stmts (chunk de 5k, 1 commit/chunk). → 10k=182ms · 100k=1.7s · 1M=17.4s (~57k inst/s).
✅ P2 · READ PATH (API) — VALIDADO (2026-06-23). Antes: /api/instances devolvia o DIA INTEIRO num array +
        CanReadFolder POR LINHA p/ não-admin. Agora: coluna `team` denormalizada na instance (migration v4 +
        índices) → filtro server-side (folder/status/busca) + **paginação por cursor** (/api/instances/page,
        keyset estável scheduled_at,id) + **contadores agregados** (/api/instances/summary, GROUP BY) + **RBAC
        por CONJUNTO** (FilterReadableFolders uma vez, não por linha). Bench @100k: **summary 51ms · page(500)
        18ms** vs full-fetch do dia inteiro 491ms (e payload 500 linhas, não 100k). TestReadPath_Scale + 4 testes.
✅ P3 · UI por VIEWPOINT server-driven — VALIDADO AO VIVO com **1.000.000 jobs** (2026-06-24). Componente
        ScaleMonitor (toggle "ViewPoint" na topbar): dashboard do /summary (1M + por-status instantâneo) +
        lista de 200 folders (byFolder) + tabela VIRTUALIZADA por folder via /page (cursor). Nunca baixa o dia
        inteiro: abrir uma folder = 1ª página em ~39ms; DOM cai de 36.777→932 nós (legado capado + não montado
        sob o ViewPoint). O canvas legado (ReactFlow) ganhou cap de 2.000 (`LEGACY_CAP`) p/ nunca travar.
        ✅ Sidebar ACTIVE JOBS legada VIRTUALIZADA (UI-1, 2026-07-09): dual-mode windowed sobre summary/page
        (+`offset` p/ random-access), re-validada AO VIVO @1M — 37 rows no DOM, total real no header, cap do
        canvas configurável. Ver changelog.
```

## 🎛️ Aprofundamento enterprise *(trilha fechada — 2026-07-06)*

```
✅ Ciclo de vida da daily (carry-over / Keep Active) — RUNNING/HELD atravessam a virada;
   NOTOK não-tratado persiste +1 diária (ou N via schedule.keepActive); order_date avança
   mantendo id/status/histórico; idempotente. Migration v5.
✅ Actions / On-Do (On/Do clássico) — motor nas 4 dimensões (result/exit/attempt/runtime) + 4 ações
   (notify/set-condition/run-job/set-ok), idempotência por ledger (migration v7). UI: aba On/Do no drawer.
   `on: exit` (2026-07-23) casa pelo EXIT CODE — lista/faixa/comparação ("1,2,3"·"1-4"·">=8"·"!=0",
   COMPSTAT do modelo clássico); com `set-ok` = "trate estes códigos como sucesso".
✅ Daily server-side configurável — settings.daily_at (HH:MM, sem restart) + GET /api/daily/status.
✅ WAIT EVENT — sucessor de job falho/rodando fica WAITING (não é mais auto-cancelado); rerun/Set OK destravam.
✅ Consumo PERMANENTE no OK (2026-07-14) — rerun de consumidor que terminou OK entra em WAIT EVENT (lápide de
   claim; evento gasto não volta ao pool); bypass do Run Now não é pegajoso (rerun zera forced). SPEC ÚNICA da
   semântica de condições/eventos: docs/conditions-events.md (LER antes de mexer nessa área).
✅ Linhas de dependência POR PAR (2026-07-14) — com várias cópias do mesmo job (Order Force/rerun), cada cópia
   do pai ganha linha pra cada cópia do filho; verde ✓ só no par produtor→consumidor REAL (API depsClaims com a
   instance produtora), cinza neutro fora do par, vermelho ✗ se aquela cópia falhou e o consumidor segue órfão.
✅ Editor de Conditions (F16) no Design — aba Dependências ganhou Entrada/Saída＋/Saída− com vocabulário do
   escopo (datalist) e referência cruzada de quem cria/consome cada nome; hint no On/Do set-condition.
✅ WAIT AGENT — sem agente, o job nem é reivindicado (zero churn/flicker); card azul claro; conectou → dispatch.
✅ Variáveis %% (AutoEdit) — %%ODATE/RUNDATE/JOBNAME… interpoladas nos params; def.variables + globais F18.
✅ FILE_WATCH — executor no agente (poll do arquivo + tamanho estável + timeout); capability própria.
✅ Calendários + shift (roll) — schedule.shift next/prev-businessday na fonte única IsScheduledOn.
✅ Condition vazia = on-success (fix de segurança semântico no edgeState).
✅ Cyclic runtime — job OK re-arma a instance +intervalMin (cycleRuns/cyclicMaxRuns/windowTo); NOTOK não cicla.
✅ CONFIRM (Wait for confirmation) — gate WAIT_CONFIRM; nem o Force bypassa; confirmed sobrevive ao rerun (BUG-2).
✅ Job DATABASE — SQL em Postgres/MySQL/SQLite pelo agente, drivers pure-Go (sem CGO/JDBC).
✅ SET de var em runtime — %%SET NOME=VALOR no output → VariableStore global; cálculo de datas %%ODATE±N/±NB.
✅ WINDOW_CLOSED — WAITING depois de windowTo (não submete mais no dia).
✅ ViewPoints salvos (filtros nomeados do Monitoring) + dashboards de presets do /summary.
✅ CTM-1 %%SETLOCAL — var com escopo LOCAL por instance (local_vars JSON, migration v10, aplicada antes do retry;
   precedência Runtime > Local > Definition > Global; sobrevive a rerun/ciclo, nunca vaza).
✅ CTM-2 tokens nativos de data — %%EOM/BOM/EOY/BOY/NEXTBD/PREVBD/FIRSTBD/LASTBD do ODATE, cientes do calendar
   do job e componíveis com offset (%%EOM-1B).
✅ CTM-3 Mass Update / Find & Update RICO — critério (ids/folder/jobType/regex/campo-vazio) → operação
   (set-field/find-replace/add-remove de action/upstream/variable/condition) → preview com diff por job →
   apply transacional por item → undo por session (pilha cap 10). Schedule.Description adicionado ao Go.
✅ Cancel = KILL de RUNNING + Set OK direto na espera (2026-07-22) — a ação Cancel deixa de existir em WAITING e
   vira o KILL de um job RUNNING: um frame "cancel" pelo MESMO canal de dispatch (ws/http/sse + SERVER-AGENT)
   ABORTA o processo em execução (exec.CommandContext no agente) e o job finaliza NOTOK/exit -1 SEM auto-retry —
   kill manual não é falha orgânica, mas alertas e On-Do (result NOTOK) disparam. Guard idempotente no
   FinishInstance ignora o resultado que o agente ainda mande depois (não ressuscita o estado nem re-arma retry).
   Em paralelo, um job WAITING não tem mais Cancel e ganha Set OK direto (o SetOK do server já aceitava WAITING).
   Vale nas 3 superfícies de ação (drawer, menu de contexto do canvas, barra de ação em massa).
   FIX (6dc7c76): o KILL derruba a ÁRVORE do processo, não só o shell — Setpgid + kill do process
   group no Unix (o filho órfão não sobrevive segurando o pipe) + cmd.WaitDelay de backstop. Antes o
   `sh -c "..."` deixava o comando filho vivo e o cmd.Wait() pendurava (job agent da CI Linux ficava
   vermelho determinístico em TestRunCommand_CancelAbortsProcess; no Windows passava porque cmdlet roda
   dentro do PowerShell).
```

## 🤖 Agent-native (MCP)

```
✅ Servidor MCP (server/cmd/mcp, stdio JSON-RPC, pure-Go) — fachada sobre a REST; validado por
   pipe JSON-RPC como o Claude Desktop faz.
✅ Tools READ (11): daily_summary · forecast · list_instances · explain_job · blast_radius ·
   job_neighborhood · root_cause · diff_daily · dry_run · event_log · query (NL-query).
✅ Tools WRITE (11, gated por -allow-writes + aprovação do cliente, todas destructiveHint) — MCP-1
   FECHADO (2026-07-08): hold · release · cancel · confirm · rerun · set_ok · force_order ·
   pause_folder · resume_folder · bulk_action · ingest_event. Cada uma é fachada de 1 endpoint REST
   já existente (writeID p/ as unitárias; strSlice p/ ids[]/conditions[]; gate central). Doc: docs/mcp.md.
```

## 📡 Contrato de API / OpenAPI *(trilha fechada — API-1 em 2026-07-10)*

> O contrato **curado** da superfície de integração — as rotas que um sistema EXTERNO realmente
> chama — servido pelo próprio binário. A condição de timing do API-1 (integrador real OU Fase Z)
> disparou pela via (b): backlog reduzido a VAL-1/2 + Z, e a spec é peça da Fase Z.

```
✅ Spec openapi.yaml ESCRITA À MÃO (server/internal/api/openapi.yaml, go:embed) — 22 operações em
   20 rotas, SÓ a superfície de integração (a mesma do SDK pkg/client/ADV-6): sistema (/health ·
   /livez · /readyz · /metrics) · query composta D-5 + NL-query · lifecycle completo (hold/release/
   cancel/rerun/set-ok/confirm) + force · ingest D-3 + external events · daily status/report E5 ·
   forecast F21 + range CTM-6 · jobtypes ADV-1 · archives ADV-5 (admin) · quick-actions HMAC D-15 ·
   scheduler/tick (serverless). NÃO documenta os ~137 handlers internos da SPA — de propósito.
✅ Viewer /api-docs embutido no binário (apidocs.html, zero flag, zero CDN, single-origin) — o
   "Swagger UI" da casa, JS vanilla no espírito do docsite ADV-7: nav por tag, schemas em árvore,
   RBAC por operação (x-permission), curl gerado, e TRY-IT real (Bearer no localStorage, fetch
   same-origin). /api-docs/openapi.yaml (fonte) e /api-docs/openapi.json (Postman/codegen).
✅ Conversão YAML→JSON node-a-node (yamlNodeJSON) preservando a ORDEM curada dos paths/campos —
   encoding/json de map ordenaria alfabeticamente e embaralharia a apresentação do contrato.
✅ Teste que trava spec×router (apidocs_test.go): toda operação da spec TEM que existir no chi
   (método+path via chi.Walk) — renomeou rota, o teste quebra; + JSON válido/ordenado + rotas
   públicas servindo (viewer/yaml/json/redirect) + guard de zero referência a CDN no viewer.
✅ Decisões honradas da spec original: verbo QUERY fora da spec (OpenAPI 3.0 não modela; as formas
   POST gêmeas documentadas), NADA de swaggo full-annotation, corpos de erro text/plain documentados
   como são, contrato do ingest com applied:[]|false (duplicate) validado ao vivo contra o server.
```

## 🌟 Diferenciais além do modelo clássico *(trilha fechada — leva 1: 2026-07-03 · leva 2 D-1..D-15: 2026-07-08)*

> Onde o Regente **passa** o orquestrador clássico. Todos read-only-aditivos ou opt-in — nenhum toca o
> tick/dispatch/gating sem passar pela fonte única do gateInstance.

**Leva 1 — observabilidade (substratos do MCP):**
```
✅ Explain "por que não rodou?" — motor determinístico (sem IA): WAIT_WINDOW/DEP/CONDITION/RESOURCE/AGENT/
   CONFIRM/WINDOW_CLOSED, construído como FONTE ÚNICA do gating (o mesmo avaliador do tick). GET /explain.
✅ Diff de Daily — compara 2 order_date via snapshots congelados (commit_sha + definition_snapshot); diff
   por-campo; fast-path same-commit. GET /api/daily/diff.
✅ Blast Radius — "se eu cancelar/segurar X agora?": BFS reverso de deps (downstream/SLA/folders/cascata),
   só o raio (barato a 1M). GET /api/instances/{id}/blast-radius.
✅ Dry Run — simula a daily de qualquer data sem materializar (RUN/WAIT/BLOCKED/NOT_SCHEDULED + razão);
   reusa IsScheduledOn. GET /api/daily/dryrun.
✅ Job Neighborhood — grafo local (ancestrais + descendentes até N saltos, status por instance).
✅ RCA — sobe a cadeia de upstreams falhos e aponta a raiz que caiu por conta própria.
✅ Event log CQRS-lite — read-model cross-instance sobre instance_events (feed/auditoria do dia, cursor keyset).
✅ NL-query — parser de intenção determinístico PT/EN (summary/list/count/explain) → consulta estruturada.
```

**Leva 2 — orquestração híbrida, DevEx, enterprise, "wow" (D-1..D-15):**
```
✅ D-1  Human-in-the-loop + long-running — retryDelayMin agenda o retry via scheduled_at DURÁVEL (sobrevive a
        restart/virada da daily; carryDecision trata WAITING-com-attempts>1 como NOTOK-em-tratamento). Compõe
        com Confirm/keepActive p/ "aprovação manual + retry após 3 dias". (scheduler.maybeRetry/carryOver)
✅ D-2  Pause/resume de WORKFLOW com estado preservado — POST /api/folders/{name}/pause|resume: HOLD GERAL
        (2026-07-16) — a pausa segura o dia INTEIRO da folder: qualquer status exceto RUNNING/HELD (não só
        WAITING), carry-over incluso; held_from_status (schemaV16) congela o status original e o resume
        restaura CADA UM ao que era (não WAITING cego). SET-BASED (1 UPDATE + INSERT…SELECT de eventos numa
        tx); attempts/cycle_runs/scheduled_at/confirmed intactos; RUNNING não é pausável; carry-over persiste
        HELD entre diárias. (api/workflow.go)
        + hold_scope (schemaV14): a pausa marca 'folder' e o resume só destrava o que a folder segurou —
        hold INDIVIDUAL não pode ser liberado 1-a-1 (409/UI desabilitada), só pelo Retomar da folder; a UI
        põe cadeado ÂMBAR nos jobs+folder (vs violeta do hold individual) e reflete o estado dos botões.
✅ D-2b Hold geral + Delete de instance (2026-07-16) — Hold individual/bulk também vale pra qualquer status
        exceto RUNNING (Release restaura o congelado; "Release (volta a X)" na UI). DELETE /api/instances/{id}
        + ação bulk "delete" (o "Delete job" clássico): remove a ordem da tela/state store, SÓ com o job em HOLD
        (fluxo Hold→Delete; RUNNING nunca). Claims via SettleDepClaims: consumo OK (mesmo sob hold) segue
        gasto (invariante 2); reserva devolve ao pool (R4). Spec: docs/conditions-events.md §Hold GERAL+Delete.
✅ D-3  Event-driven confiável — POST /api/events/ingest: evento externo IDEMPOTENTE (dedupe pela PK id do
        emissor, migration v13) seta conditions e/ou force-ordena e cutuca o tick (sem polling); payload +
        applied persistidos p/ forense. (api/ingest.go, external_events)
✅ D-4  Performance forecasting — GET /api/analytics/forecast: p50/p90 + tendência (regressão linear) +
        previsão + ETA do RUNNING, por histórico OK; /api/analytics/durations dá p50/def p/ a Timeline.
        Front: ForecastPanel (sparkline SVG puro no drawer). (scheduler/perfforecast.go)
✅ D-5  Query estruturada composta e tipada — POST /api/instances/query (ranges de data, IN de folders/
        statuses, flags forced/carried/late, groupBy, keyset cursor; parse estrito → 400) + o método HTTP
        QUERY (draft IETF, safe+idempotente com body) na MESMA handler. (api/instquery.go)
✅ D-6  Schedule as Code — modo CODE no Design (v1) + DSL Go pkg/jobdsl (builder fluente → YAML byte-compatível
        com o workspace, Validate(), output determinístico, golden/example test).
✅ D-7  Testing framework — regente test <job.yaml|ws>: parse estrito + validação + grafo (deps órfãs/ciclos)
        + policy + SIMULAÇÃO com o engine REAL (scheduler.DryRun); exit 1 no CI, -json. (server/cmd/regente)
✅ D-8  Local dev mode — regente dev daily: server local descartável (SQLite temp, demo-mode, daily no boot).
✅ D-9  Multi-environment promotion Git-native — regente promote -from -to: snapshot da origem SUBSTITUI o
        destino (definitions+calendars+policies.yaml; add/update/delete, não merge), diff/-dry-run, commit+push.
✅ D-10 Policy as Code — pkg/policy lê policies.yaml da raiz do workspace (requireSLA/Retries/Description/
        Calendar/idPattern/allowedJobTypes/maxRetries/forbidDryRun; error|warn|off; exemptFolders); gate do
        publish (422) e do regente test; feedback no modo CODE; GET /api/policy. Política quebrada BLOQUEIA.
✅ D-11 Chaos engineering — POST /api/instances/{id}/inject-failure: falha sintética pelo FinishInstance REAL
        (retry/On-Do/alerting reagem como numa falha orgânica); botão 💥 Chaos no drawer. (scheduler/chaos.go)
✅ D-12 Visual Schedule Editor — Timeline (Gantt) da daily: barras reais (started→finished/agora) e previstas
        (p50 histórico, hachura), régua 00–24h, linha do agora; overlay no Monitoring (cap 400 linhas).
✅ D-13 Templates reutilizáveis — job_templates (CRUD, migration v13) + "☆ Template" no drawer (salva a FORMA,
        descarta id/team/upstream) + aba Templates na palette (instancia job novo). (api/wow.go)
✅ D-14 Self-Service Portal — def.selfService + rota /portal (mobile-friendly): só jobs expostos, botão Rodar,
        gate próprio (qualquer logado; opt-in versionado no YAML; job não-exposto = 404, não vaza catálogo).
✅ D-15 Mobile-friendly alerts — quick-actions assinadas (HMAC-SHA256, escopo instance+action+exp, TTL 24h,
        allowlist sem cancel) anexadas aos alertas Slack/webhook; rota pública GET/POST /qa/{token} (GET
        confirma, POST executa). (internal/quickaction)
```

## 💻 Jobs as code (modo CODE no Design) — trilha fechada (CODE-1 em 2026-07-09)

```
✅ Botão CODE no Design → o palco vira editor YAML do working set da session.
✅ GET/POST /api/design/sessions/{sid}/code — multi-doc no dialeto do workspace, parse ESTRITO (KnownFields),
   plano creates/updates/deletes/unchanged, dry-run (Validar), delete-por-ausência gated (allowDelete).
✅ CodeModeView — highlight YAML por regex, zero dependência nova; escopo com chave estável.
✅ CODE-1 (ENTREGUE 2026-07-09, escopo decidido pelo usuário — "mata o CODE-1, tira o Matrix, linha luxo"):
   • RESKIN LUXO — a estética Matrix (digital rain, verde fósforo #00ff41) foi aposentada; o modo código
     entrou na linha luxo do Regente (título serif itálico, accent do TEMA em tudo, zero cor hardcoded de
     chrome; botão CODE da topbar no padrão do toggle ViewPoint).
   • GUIA DO SCHEMA — painel FIXO à esquerda (redimensionável) com TODAS as tags do dialeto YAML
     (code-schema.ts espelha domain.JobDefinition: id·label·team·jobType(13 tipos + WASM/K8S/GCP_RUN)·
     schedule(17 sub-tags)·params por tipo·upstream·retries·retryDelayMin·timeout·dryRun·confirm·
     selfService·environment·agentId·calendars·resources·conditionsIn/OutAdd/OutRemove·variables(tokens
     %%ODATE/EOM/…·%%SET/%%SETLOCAL)·sla·subWorkflow·actions On/Do), árvore collapsible ▸/▾ TUDO
     recolhido por padrão, formas aceitáveis explicadas, exemplos clique-pra-copiar, filtro por texto.
   • LINT AO VIVO — pausa de digitação (900ms) → dry-run no server (o MESMO validador do Aplicar: parse
     estrito + plano) → veredito no rodapé fixo, sem toast; typo de campo acusado na hora.
   • ERGONOMIA — Tab indenta / Shift+Tab desindenta / Enter mantém indentação (+2 após "chave:").
   ✗ DESCARTADO por decisão de escopo (item morto; se voltar, abre ID novo): editor Monaco/CodeMirror
     (dependência pesada × padrão zero-dep), diff lado-a-lado, split view canvas↔code, tabs por job,
     snippets, import/export de arquivo, git blame inline, modo código no Monitoring.
```

---

## 🧪 Validação em infra real

Gate antes de contar como *production-ready*. **F1 e G1 validados em 2026-06-18**
contra Postgres 16 real (Docker); **os dois últimos resíduos (secrets · SSH/serviço) fecharam em 2026-07-11**:

```
✅ F1 Postgres    → server -db-driver postgres contra PG 16 real: migrations v1-3,
                    seed, alerts, CRUD round-trip e leader election OK (2026-06-18)
✅ G1 HA          → 2 nós no mesmo PG → 1 líder único (sem split-brain); kill do
                    líder → failover ~1s (advisory lock auto-liberado) (2026-06-18)
✅ R1/R2          → supervisor (server/deploy/) + panic-recovery/watchdog ENTREGUES (testes unit)
✅ R5 NATS        → 2 nós + NATS reais (2026-06-22): job forçado no nó SEM agente → roteado via
                    NATS ao nó dono e executado (exitCode=0), sem estrandar agente
✅ R3 /readyz   → endpoint de readiness (ping DB = gate; líder/tick/último daily informativos) + testes (2026-06-23)
✅ Chaos/HA 2-nós real (2026-06-23) → 2 nós no MESMO PG (r3test): 1 líder único · matar o líder →
                    follower assume em ~4s (advisory lock) · DB parado → /readyz 503 (gate) e o processo
                    SEGUE vivo/ticando (livez≠readyz) · DB volta → 200 sozinho (~1s) · restart do nó morto
                    (R1) → rejoin como follower, sem split-brain
✅ R6/R4 backup+restart (2026-06-23) → `-backup` (VACUUM INTO) gerou snapshot; reabrir o snapshot devolveu
                    env_label=PROD-DR (config sobrevive a backup/restore E a restart) · scripts backup.sh/
                    restore.sh + runbook docs/dr-backup.md
✅ R7 auto-SLO (2026-06-23) → tick forçado a parar (modo external, limiar 3s) → monitor disparou alerta
                    control-plane "Scheduler tick parado" (critical) persistido em /api/alerts em ~6s
✅ k8s adapter REAL (2026-06-23) → cluster kind v1.36 real: adapter `K8S_JOB` criou um Job de verdade →
                    kubelet rodou busybox (pod log "hello-from-regente") → succeeded; Job de `exit 7` → failed;
                    token inválido → erro na criação. Teste: agent/k8s_integration_test.go (env-gated)
✅ H1 SSO/OIDC REAL (2026-06-23) → Keycloak 26 real (realm regente, client confidencial): Authorization Code
                    ponta-a-ponta (/oidc/login → authorize → login form → callback → troca code→token→userinfo)
                    → user 'thiago' provisionado (LoginFederated) → #token no SPA → sessão autentica a API.
                    Teste: server/internal/api/oidc_integration_test.go (env-gated)
✅ Carga REAL (2026-06-23) → `hey` contra o binário compilado (TCP real, não in-process): /readyz 50k reqs /
                    100 conc → 11.6k req/s, p99 34ms, 0 erros · /metrics 30k → 7.9k req/s, 0 erros
✅ Zero-downtime REAL (2026-06-23) → rolling-upgrade.sh contra PG real: nó novo sobe follower → READY →
                    drena o líder → novo assume em ~4s, /livez do novo NUNCA caiu (API disponível na troca)
✅ Escala write-path (2026-06-23) → RunDaily materializa em LOTE (existência set-based + insert por transação
                    com prepared stmts): **10k em 182ms · 100k em 1.7s · 1M em 17.4s** (~57k inst/s, SQLite gravando
                    instances+eventos). Antes (autocommit por linha + COUNT por def): 8.8s/10k (~15min p/ 1M).
                    Idempotente — TestScale_RunDaily10k + TestScale_BenchmarkN (env REGENTE_SCALE_N)
✅ Quotas HA (2026-06-23) → RebuildResourcesFromRunning reconstrói o tracker a partir das instances RUNNING →
                    novo líder não fura a capacidade ao retomar o dispatch — TestQuotas_RebuildFromRunning
✅ MCP agent-native (2026-06-24) → binário regente-mcp REAL dirigido por pipe JSON-RPC (como o Claude
                    Desktop faz) contra server real: initialize ecoou protocolVersion 2025-06-18; tools/list
                    devolveu as 6 read tools (writes ocultos sem -allow-writes); daily_summary e explain_job
                    relegaram a verdade do engine (runnable=false, WAIT_CONDITION BATCH_OK). 7 testes
✅ Dry Run (2026-06-24) → server REAL: workspace com 5 jobs, GET /api/daily/dryrun?date=2026-12-25 →
                    run=1 (root) · wait=1 (child, depois de root) · blocked=2 (orphan: condition NEVERSET;
                    blocked_dep: depende de day15 não-agendado) · notScheduled=1 (day15, job de dia-15), com
                    razão em cada; sem materializar nada. 3 testes
✅ Blast Radius (2026-06-24) → server REAL: workspace A→B→C + A→D(always), A travado por janela →
                    GET /api/instances/A-*/blast-radius devolveu downstream=2 (B/PAGAMENTOS d1, C/RISCO d2
                    com SLA), slaAtRisk=1, teamsAffected=2, maxDepth=2; D (aresta always) excluído. 4 testes
✅ Diff de Daily (2026-06-24) → server REAL: 2 dailies semeadas (commits aaaaaaa→bbbbbbb) → GET /api/daily/diff
                    devolveu added=[new] · removed=[gone] · unchanged=[keep] · changed=[sched (schedule
                    06:00→07:00), dep (upstream x→y)] com diff por-campo exato; counts exatos. 4 testes
✅ Explain "por que não rodou" (2026-06-24) → server REAL: job (workspace def) esperando condition
                    'FECHAMENTO_OK' + recurso db (quer 2, cap 1) → GET /explain listou os 2 bloqueios
                    (WAIT_CONDITION + WAIT_RESOURCE, runnable=false); setou a condition + subiu a capacidade
                    → runnable=true, blockers vazios. tick e Explain concordam (fonte única). 21 testes
✅ Ciclo de vida da daily / carry-over (2026-06-24) → server REAL contra DB de disco semeado: ontem
                    (2026-06-23) com 40 jobs → a virada (auto-daily) trouxe os 15 abertos (5 RUNNING + 5 NOTOK
                    + 5 HELD) para hoje com carriedFrom=2026-06-23; OK(15)+WAITING(10) ficaram; carry-over
                    rodou 1× apesar de N ticks (idempotente). Migration v5 aplicou no DB existente. 11 testes
✅ Secrets (2026-07-11) → server REAL (4 boots + unit): -secrets-file (FileProvider) E REGENTE_SECRET_* (EnvProvider)
                    resolvem github_token E webhook_secret no boot ([secrets] ...resolvido via provider; auth=env-token
                    webhook=true). MESMO DB, sem provider/flag/env → auth=none webhook=false: o segredo do provider
                    NUNCA persiste no settings em claro. flag/env explícito > provider (com -secrets-file presente, o
                    provider não é consultado). go test ./internal/secrets verde (precedência env>file + fallback).
✅ SSH · serviço (2026-07-11) → agente instalado como serviço systemd REAL: install-linux.sh + regente-agent.service
                    num container jrei/systemd-ubuntu → systemctl active(running), enabled no boot; kill -9 do PID →
                    systemd respawn (NRestarts=1, Restart=always) e reconnect no journal. Host com sshd REAL (OpenSSH
                    linuxserver): o agente-systemd fez SFTP de verdade (exitCode=0) com checksum fim-a-fim + host-key
                    pinning (ECDSA SHA256:CH3D…) → arquivo aterrissou em /config/incoming do sshd. Um 2º agente (host
                    Windows) provou o round-trip: upload OK (sha256 do container == origem), download OK (bytes
                    idênticos) e 2 pins ERRADOS → NOTOK (pinning barra o handshake). Ressalva honesta: a Task Windows
                    SYSTEM/boot (install-windows.ps1) exige admin — não registrável nesta sessão sem elevação; o ramo
                    systemd do gate "systemd / Task Windows" (que é ou-um-ou-outro) fecha por inteiro.
```

> 📌 **Nota (persistência de config no restart):** verificar/garantir que **descer e subir o
> servidor** (restart, container efêmero, failover HA) **não perde as configurações de runtime**
> — GitHub token, webhook secret e label de ambiente (hoje em `settings`/SQLite). Cobrir: DB/estado
> fora do container efêmero, backup/migração da tabela `settings`, e checklist de upgrade
> zero-downtime. Liga-se a R1/R4 (supervisor + persistência) e R6 (DR/backup).

> Reprodução F1+G1: `docker run -d --name regente-pg -e POSTGRES_USER=regente
> -e POSTGRES_PASSWORD=regente -e POSTGRES_DB=regente_test -p 5432:5432 postgres:16-alpine`;
> `REGENTE_TEST_PG_DSN=postgres://regente:regente@localhost:5432/regente_test?sslmode=disable
> go test ./internal/db -run Postgres -v`; subir 2 servers (`-db-driver postgres -db <dsn>`,
> portas distintas) → só 1 loga "assumi a liderança"; matar o líder → o outro assume em ~1s.

> Reprodução R5 (sem Docker): `go install github.com/nats-io/nats-server/v2@latest`; `nats-server -p 4222`;
> 2 servers `-bus=nats -nats-url nats://localhost:4222` em portas/`-node-id` distintos; agente conectado
> SÓ no nó A; force um COMMAND no nó B (sem agente) → evento `dispatched to agent:<id>` no nó B e
> `done exitCode=0` no log do agente (rodou no nó A). Persistência do resultado cross-nó requer o MESMO
> Postgres nos 2 nós (com SQLite separado, o resultado volta pro nó do agente — esperado).

---

## 🚀 Features avançadas — ADV-1..ADV-8 *(trilha FECHADA 2026-07-10)*

```
✅ ADV-1 — Schema DEDICADO por jobType (fonte única declarativa)
   • domain/typeschema.go: registry com os 14 tipos (COMMAND/SCRIPT/SSH/HTTP/DATABASE/FILE_WATCH/
     FILE_TRANSFER/LAMBDA/BATCH/GLUE/STEP_FUNCTION/WASM/K8S/GCP_RUN) — campos, obrigatórios,
     kinds (string/int/bool/map/array/enum/scalar/intlist/json), enums, ALIASES de tipo (REST→HTTP,
     DB→DATABASE, …) e de campo (functionName→function) e regras cross-field (WASM path|url).
     Campo DESCONHECIDO = erro citando o typo e os aceitos.
     [WAIT, CHOICE e PARALLEL removidos em 2026-07-22 — os 3 "gate types" agentless nunca
      tiveram executor real; ver §Changelog.]
   • Validação em DUAS forças: DRAFT (save de session/jobs-as-code/bulk/massupdate — kinds+enums+
     campo desconhecido na hora, SEM cobrar obrigatórios: card recém-criado da palette não tem
     command/url ainda) × STRICT (publish + write direto + CLI test — obrigatórios cobrados; o
     publish devolve 422 estruturado listando job a job o que falta).
   • GET /api/jobtypes — catálogo read-only do registry (base p/ SDK/docs ADV-6/7).
   • DESALINHAMENTOS REAIS que o registry expôs e foram corrigidos nos executores: LAMBDA validava
     functionName mas o agente lia function (aceitos os dois, nos dois lados); payload da UI (objeto)
     era DESCARTADO pelo agente (agora string OU objeto); expectStatus escalar (200) e CSV da UI
     ("200,204") eram ignorados (agora int|lista|CSV); SSH port numérica era dropada; K8S insecureTLS
     aceita bool. Guia do CODE (code-schema.ts) atualizada — WASM/K8S/GCP_RUN ganharam card dedicado.
✅ ADV-2 — Multi-ambiente/multi-site: def.environment (F20) finalmente ROTEIA
   • hub.EnvMatch (regra única): lado sem label = coringa; ambos com label = tem que bater
     (case-insensitive). Setup sem -env segue idêntico; isolamento estrito = rotular os agentes.
   • Agente ganhou flag -env (REGENTE_AGENT_ENV) nos DOIS transportes (WS query + HTTP long-poll);
     PickAgent/HasAgent/Dispatch filtram por env; agente PINADO em env conflitante NÃO conta
     (misconfiguração ⇒ WAIT_AGENT com o motivo no Explain: "agente X está noutro ambiente").
   • Presença R5 (bus NATS) propaga o env — roteamento por ambiente vale CROSS-NÓ.
   • Visibilidade: /api/agents devolve environment (runtime, só online); chip ◉ env na tela de
     Agentes + linha no modal. Relaciona D-9 (promote Dev→Staging→Prod) e env_label do server (F20).
✅ ADV-3 — What-If / Statistics (completa o D-4 Forecast)
   • What-If: POST /api/whatif {date?, changes:[{defId, delayMin?, durationMs?, fail?, skip?}]} —
     scheduler/whatif.go projeta a diária DUAS vezes (baseline × cenário), função PURA no ethos do
     Forecast: elegibilidade pela MESMA IsScheduledOn, durações REAIS (p50 DayDurations → sla →
     5min), deps com a semântica do engine (AND por aresta; on-failure DESTRAVA recovery no cenário
     de falha; skip/bloqueio propagam rio abaixo), SLA deadline comparado nos dois mundos.
     Report: rows impactados-primeiro + summary (impacted/blocked/newSlaBreaches/makespan Δ).
   • WhatIfPanel no Monitoring (botão ao lado da Timeline): builder "E se <job> atrasar N min /
     durar N min / falhar / não rodar" → tabela baseline→cenário com Δ, efeito e SLA. Read-only.
   • Statistics: GET /api/analytics/jobstats?defId= (scheduler/jobstats.go) — janela das últimas
     200 execuções terminadas: runs/ok/notok, successRate, min/avg/p50/p90/max (SÓ sobre OK, como o
     D-4) e última execução. Aba Stats do drawer ganhou "Run statistics" acima do histórico D-4.
   • Testes: whatif_test.go (delay propaga, fail bloqueia+destrava recovery, skip, SLA novo,
     no-op) + jobstats_test.go + hub_env_test.go + bus env routing + typeschema_test.go.
✅ ADV-4 — MFT: jobType FILE_TRANSFER nativo (alias MFT), executado pelo agente
   • agent/filetransfer.go: transfere entre LOCAL, SFTP e S3, combináveis à vontade em src/dst
     (local→sftp, s3→local, sftp→sftp entre hosts…). SFTP = pkg/sftp + x/crypto (pure-Go, padrão
     do projeto); S3 = SigV4 da stdlib REUSANDO os primitivos do aws.go do Lambda — variante
     sigv4HeadersHash assina TAMBÉM x-amz-content-sha256 (o S3 exige, o Lambda dispensa) e o PUT
     é streaming com UNSIGNED-PAYLOAD (não carrega o arquivo em memória pra hashear).
   • Semântica do MFT clássico: glob (*.csv) na ORIGEM local/sftp (múltiplos arquivos exigem
     destino diretório/prefixo com / final) · escrita ATÔMICA .part+rename (um FILE_WATCH com
     stableSec do outro lado nunca vê arquivo parcial; PUT S3 já é atômico) · checksum=true relê
     o DESTINO e compara SHA-256 fim-a-fim · deleteSource=true = move (só após transferir+verificar)
     · overwrite=false falha se o destino existe · mkdirs cria diretórios que faltam · timeout do
     job corta a transferência no meio (deadlineReader — sem goroutine órfã copiando gigabytes).
   • Credenciais: sftp por userinfo da URL, param password ou keyPath (+ hostKeyFingerprint
     "SHA256:..." pinna o host; vazio aceita qualquer); S3 por params ou envs AWS_* do agente,
     s3Endpoint override p/ MinIO/testes (path-style).
   • Espelhos: typeschema.go (14 campos, DRAFT×STRICT), caps default do agente
     (+FILE_TRANSFER,MFT), palette+JobConfigDrawer+editor visual (BoolSelect novo)+guia do CODE+
     ACTION_VERB/FIELDS do drawer do Monitoring+engine local de demo.
   • Testes: filetransfer_test.go — local single+checksum+atomicidade, glob→dir+deleteSource,
     overwrite=false, multi-exige-diretório, origem inexistente, params faltando, backend sftp
     REAL in-process (sftp.NewServer sobre net.Pipe; skip no Windows, roda na CI ubuntu), fake S3
     httptest validando SigV4+x-amz-content-sha256 (upload+download+delete objeto), glob rejeitado
     em s3, sem credencial. VALIDADO E2E AO VIVO: server GitOps bare + agente real + preview —
     palette→editor→publish (YAML no Git com os params)→force→agente transferiu 2 arquivos via
     glob com sha256✓ e a instance fechou OK no board.

✅ ADV-5 — Archives / Retention (relaciona E2)
   • scheduler/archivegc.go: GC pós-daily no líder (irmão do auditGC E2 — mesma janela, mesmo
     racional síncrono em lotes) dirigido por settings.instance_retention_days (0/vazio =
     infinito, default; inválido desliga e loga).
   • Dailies além da retenção são ARQUIVADAS antes de deletar: NDJSON por order_date
     (instances-YYYY-MM-DD.ndjson) em settings.archive_dir (default ./archive), uma linha por
     instance com TODAS as colunas (SELECT * dinâmico — migration nova NUNCA dropa campo do
     archive); escrita atômica .part+rename (padrão MFT); archive existente nunca é
     sobrescrito (re-archive vai pro sufixo -N). Depois deleta em lotes (archiveGCBatch) as
     instances + instance_events do dia (senão viram órfãos eternos com audit_retention
     infinito) + conditions/daily_runs do dia. Dia com RUNNING é pulado (cinto+suspensório —
     o carry-over já move as vivas pra frente); catch-up cap de 30 dias por rodada.
   • Corte pela data de NEGÓCIO (E1 NowLocal); order_date TEXT compara lexicográfico nos
     2 dialetos (SQLite e Postgres).
   • API: GET /api/archive (dia/bytes/mtime) + GET /api/archive/{file} (download streaming
     NDJSON) — admin-only como /audit/export (archive carrega output de TODAS as folders);
     nome validado por regex (zero path traversal).
   • UI: campos "Retenção de instances (dias)" + "Diretório de archives" no SettingsDialog
     (PUT /api/settings já audita a mudança via E2).
   • Testes: archivegc_test.go (default infinito · arquiva+deleta com batch=1 · RUNNING pula
     · nunca sobrescreve · setting inválido desliga) + archive_test.go (lista/baixa · 400
     traversal/404 · admin-only 403).

✅ ADV-6 — CLI / SDK
   • SDK Go pkg/client: fachada HAND-WRITTEN da superfície CURADA de integração (a mesma
     lista do API-1, não os ~137 handlers da SPA): QueryInstances (D-5 composto), Action
     hold/release/cancel/rerun/set-ok/confirm (lista validada no client), ForceOrder,
     Ingest (D-3 idempotente), DailyStatus/DailyReport (E5), JobTypes (ADV-1),
     Archives/DownloadArchive (ADV-5), Health, e Get() como escape hatch read-only.
     Bearer token; erros carregam HTTP status + corpo; zero dependências.
   • CLI: `regente ops <instances|action|force|ingest|daily|archives|jobtypes>` no MESMO
     binário DevEx (test/dev/promote → agora também OPERA o server vivo), construído 100%
     sobre o SDK — o CLI não fala HTTP direto, o SDK é a fonte única do transporte.
     Conexão -server/-token ou envs REGENTE_SERVER/REGENTE_TOKEN; -json pra CI/scripts;
     tabelas tabwriter pra humano; reorderArgs (gotcha do flag package) reusado.
   • Testes: client_test.go — transporte (bearer/JSON/erro com mensagem), query, ações
     curadas, ingest, daily status, archives list+download, contra server fake httptest.

✅ ADV-7 — Site de docs (docs-as-code)
   • cmd/docsite: gerador estático — README do monorepo + READMEs de componentes de 1º nível
     + docs/*.md viram um site SELF-CONTAINED (CSS dark inline com o accent do produto,
     ZERO CDN, ZERO JS) com nav lateral ordenada (knownOrder + alfabético), links .md→.html
     reescritos resolvendo o caminho RELATIVO da página de origem (../README.md de uma
     subpágina → index.html), âncoras preservadas, imagens locais copiadas pro site.
     goldmark GFM + WithUnsafe (os READMEs usam HTML cru). Decisão: NÃO existe conteúdo
     próprio do site — o markdown do repo é a fonte única; regenerar é o fluxo inteiro.
   • Server: flag -docs-dir (env REGENTE_DOCS_DIR) serve o site em /docs single-origin,
     registrado ANTES do NotFound do SPA (senão o fallback engoliria), sem fallback SPA
     (docs não têm roteamento client-side), traversal contido. Mesmo padrão do -spa-dir.
   • Bônus de construir o site: EXPÔS um fence ``` não fechado na seção UI deste roadmap —
     o arquivo renderizava quebrado até no GitHub (metade do changelog virava <pre>); corrigido.
   • Testes: main_test.go do gerador (coleta, links, âncoras, assets, nav ativa,
     self-contained) + docs_test.go da rota (/docs/ index, 404 sem fallback, traversal,
     sem flag = 404). Validado AO VIVO no preview: nav, tabela do changelog, zero href .md.

✅ ADV-8 — Executores AWS extras: BATCH · GLUE · STEP_FUNCTION
   • agent/awsjobs.go: os três no MESMO seam do LAMBDA — SigV4 da stdlib (aws.go), sem
     aws-sdk-go; contrato submit→poll→terminal com cadência awsPollEvery e, no TIMEOUT do
     job, stop BEST-EFFORT pra não deixar trabalho órfão rodando na nuvem (TerminateJob /
     BatchStopJobRun / StopExecution) — mesmo espírito do deadlineReader do MFT.
   • BATCH = SubmitJob REST-JSON /v1/submitjob + poll DescribeJobs (containerOverrides:
     command split por espaços + environment ordenado; parameters; jobName default
     regente-<unix>; FAILED com exitCode 0 — container morto por fora — NUNCA vira OK).
     GLUE = StartJobRun/GetJobRun aws-json 1.1 via X-Amz-Target (arguments coagidos pra
     string, workerType/numberOfWorkers; FAILED/ERROR/TIMEOUT/STOPPED = NOTOK com
     ErrorMessage). STEP_FUNCTION = StartExecution/DescribeExecution aws-json 1.0 (input
     string OU objeto — mesma dualidade do payload do LAMBDA; SUCCEEDED traz o output
     truncado; FAILED/TIMED_OUT/ABORTED com error+cause).
   • Espelhos completos: registry ADV-1 ganhou aliases AWS_BATCH/AWS_GLUE/STEP_FUNCTIONS +
     campos region/accessKeyId/secretAccessKey/sessionToken/endpoint (default envs AWS_* do
     agente, igual LAMBDA) + jobName/parameters (BATCH) e name (SFN); guia do CODE
     (code-schema.ts) atualizado; Row "Region" nos 3 editores visuais; dispatch do agente
     com aliases. Caps OPT-IN (-caps BATCH,GLUE,STEP_FUNCTION) como todo executor cloud.
   • Validação em conta AWS paga fora de escopo POR DECISÃO (mantida): cobertura por fakes
     httptest que validam a ASSINATURA (escopo /batch|glue|states/aws4_request), o
     protocolo (path REST · X-Amz-Target · content-type 1.0/1.1) e a máquina de estados do
     poll — 12 testes novos em awsjobs_test.go (sucesso multi-poll com transições emitidas,
     falha com motivo, timeout→stop enviado, params faltando, dispatch por alias).
```

## 📦 Self-hosting em VPS de caixa única (Fase V — em progresso)

> Empacotamento do deploy "1 caixa" 24/7 num VPS Linux. As peças de runtime já existiam
> (SQLite durável, SPA single-origin via `-spa-dir`, users/RBAC, TLS por flag, agente-como-
> serviço); esta trilha entrega a **cola de instalação**. **V1+V2 entregues**; **V3–V6 no §Backlog**.

```
✅ V1 · UI no mesmo install (single-origin)
       server/deploy/install-linux.sh detecta a SPA buildada ($SPA_DIR ou ../app/dist —
       mesmo layout no checkout de código e no bundle de release), instala em
       /var/lib/regente/app e injeta REGENTE_SPA_DIR no /etc/regente/server.env
       (idempotente). Server passa a servir UI+API+WS numa origem só; front resolve
       @origin→window.location.origin (funciona atrás de qualquer domínio/túnel).
       server.env.example ganhou REGENTE_SPA_DIR. Degrada pra API-only se não houver SPA.
✅ V2 · Binário de server nas Releases + one-liner de instalação
       release.yml: job `spa` builda a UI 1× (@origin) → artifact; job `build` (+linux/arm64)
       monta bundle "caixa única" regente-server_linux_<arch>.tar.gz (binário + app/dist +
       deploy/, layout espelhando o repo) + anexa binários crus. install.sh (raiz, atachado
       ao release) = bootstrap `curl … | sudo bash`: detecta arch, baixa+extrai o bundle,
       delega pro install-linux.sh. Zero Go/Node no VPS. Três formas documentadas no README
       (só server via WITH_UI=0 · server+UI · server+agente).
✅ V3 · Config guiada (server/deploy/configure.sh → `sudo regente-configure`)
       assistente interativo que pergunta REGENTE_TOKEN (gera forte por default), GitHub
       PAT (via secrets provider, fora da DB) + repo do workspace, e domínio; faz upsert
       idempotente no server.env e oferece restart. Instalado pelo install-linux.sh.
✅ V4 · HTTPS estável / hospedagem enterprise (deploy/vps/)
       nginx reverse proxy terminando TLS na borda + domínio real + Let's Encrypt (certbot
       --nginx, renovação automática), tudo systemd — o server fica no loopback 127.0.0.1:8080.
       nginx-regente.conf trata WebSocket (/ws/) e SSE/long-poll (/api/agent/, buffering off)
       + headers de borda (HSTS/nosniff/referrer/frame) + X-Forwarded-* p/ IP real na auditoria.
       enable-tls.sh = 1 comando (DOMAIN/EMAIL). README mapeia o endurecimento que o Regente
       JÁ tem (OIDC SSO · SIEM · mTLS agente · RBAC/ACL · secrets provider · HA Postgres).
✅ V5 · Agente sandbox no VPS (deploy/vps/sandbox-agent.sh + regente-agent-sandbox.service)
       porta Linux do host-demo.ps1: jobs COMMAND/SCRIPT dos amigos rodam DENTRO de um
       container Docker isolado (cap-drop ALL, no-new-privileges, limites CPU/RAM/PID, sem
       mounts do host), supervisionado por systemd (Restart=always). Reusa o Dockerfile.agent
       (Go builda dentro do Docker). Etapa 2 = agente sandbox + contas operator/viewer.
─────────────────────────────────────────────────────────────────────────────
⬜ V6 · docker-compose de caixa única (opcional; alvo é systemd) → §Backlog
```

### 🧯 V-AUDIT — a instalação vista por quem NUNCA viu o Regente (2026-07-27)

> Auditoria pedida pelo usuário ("com as info que estão lá eu consigo instalar de forma
> fácil sendo leigo o Regente em um servidor?"). A resposta era **não**: o caminho "fácil"
> (release) dava 404 em TODOS os arquivos e o de código-fonte entregava server sem UI.
> O workspace GitOps apontava pro lab do autor — **cada instalação tem o SEU repo**.

```
✅ VA-1 · Release não sai mais pela metade — release.yml reestruturado: os 5 alvos viram
       artifacts e um job `publish` ÚNICO monta tudo (antes 5 jobs chamavam
       action-gh-release em paralelo contra a MESMA release → a v0.1.0 saiu com 6 assets,
       sem install.sh, sem os installers de agente e sem os bundles .tar.gz). Passo
       `Verify the release payload` FALHA antes de publicar se faltar qualquer arquivo
       que o README promete, gera SHA256SUMS, e workflow_dispatch republica uma tag.
✅ VA-2 · Install do código-fonte voltou a instalar a UI — SPA_SRC só procurava
       $HERE/../app/dist (layout do BUNDLE); no checkout o app está em ../../app/dist,
       então caía silenciosamente em API-only. Agora procura nos dois + aceita SPA_DIR.
✅ VA-3 · Zero default do lab — `-git-source`/`-github-repo` nasciam apontando pro
       Dr0nj/regente-workspace (404 pra terceiros) no BINÁRIO, no server.env.example, no
       configure.sh e no host-demo.ps1. Default agora é vazio = offline; o repo é
       perguntado, validado (owner/name) e é sempre O DO OPERADOR.
✅ VA-4 · Repo VAZIO é o caminho normal — EnsureClone trata ErrEmptyRemoteRepository
       fazendo o bootstrap (init + definitions/.gitkeep + .gitignore + README + commit +
       push): "crie um repositório vazio no GitHub" virou instrução suficiente. Também
       ADOTA um workspace que já tem conteúdo quando o remote está vazio (migração
       offline→GitOps) e segue a branch default do repo quando a pedida não existe
       (repo com `master`), em vez de morrer com "reference not found".
✅ VA-5 · Boot deixou de ser fatal — repo/PAT errado dava log.Fatalf e, com
       Restart=always, CRASH-LOOP: o operador ficava sem UI justamente onde arrumaria a
       config. Agora sobe, expõe o motivo em /api/git/status (`error`) e no badge
       (⚠ not connected), e um retry com backoff (15s→5min) reconecta sozinho. Só a
       daily é pulada até lá. `-github-repo` inválido também virou aviso, não fatal.
✅ VA-6 · Retry que REALMENTE recupera (achado rodando o server de verdade): o próprio
       server cria <workspace>/definitions no boot, e o guard de "not empty" passava a
       barrar todas as tentativas seguintes — recuperar exigia rm -rf manual. IsEmpty
       passou a ignorar diretórios vazios.
✅ VA-7 · UX de instalação — install-linux.sh faz health check e imprime os próximos
       passos NA ORDEM (configure → restart → FIREWALL → abrir a URL, com o IP real);
       installers de agente normalizam a URL (http://host:8080 → ws://host:8080/ws/agent),
       guardam o token em EnvironmentFile 0600 (era visível no `ps`) e conferem se o
       serviço ficou de pé; configure.sh mostra se o GitOps conectou de verdade.
✅ VA-8 · README com o que faltava pro leigo: pré-requisitos (máquina/porta/repo+PAT),
       "Before you start", primeiro job em 4 passos, tabela de troubleshooting e a
       correção de que só server/deploy e agent/deploy têm install-windows.ps1.
✅ VA-9 · VALIDAÇÃO em VPS de mentira (container systemd, Ubuntu 22.04) rodando o
       release PUBLICADO — e ela achou 2 bugs que a suíte não pegava:
       (a) clone que falha no TRANSPORTE (repo/PAT errado sobre HTTPS) deixa um .git
           PARCIAL para trás → todo EnsureClone seguinte cai no ramo IsRepo e a
           instalação NUNCA mais se recupera, nem com a config corrigida (só rm -rf).
           Falha de clone agora limpa o workspace (só se chega ali com ele vazio).
       (b) com esse .git meio-inicializado (zero commits) + remote vazio, o "publish"
           empurrava NADA — go-git não erra ao dar push de branch inexistente — e o
           fetch seguinte reclamava "empty" para sempre. Agora: sem commit na branch,
           faz o bootstrap; e pushLocked falha explicitamente se não há o que enviar.
       Também: `regente-configure` morria no EOF do stdin (set -e) DEPOIS de gravar a
       config e ANTES de avisar do restart.
✅ VA-10 · Repo POPULADO (migração) validado em container — pergunta do usuário: "numa
       migração vão querer apontar pro GitHub que já havia sido usado, isso é aceitável?".
       É: máquina NOVA (DB e workspace zerados) + repo de uma instalação anterior → clone →
       daily materializou os 2 jobs → agente instalado da release → AMBOS rodaram OK, com a
       condição extracao-TO-carga produzida e o dependente liberado; a folder e o override
       de grade do .regente-folder.yaml vieram junto. Sub-casos provados: trocar de repo
       A→B (o disco fica só com o B, sem resto do A), repo com branch `master` enquanto a
       config pede `main` (segue a default do repositório) e offline-primeiro + repo
       populado (recusa preservando os DOIS lados). Só a MENSAGEM dessa recusa era um beco
       sem saída ("Move files away or rm -rf") → reescrita com as duas saídas concretas
       (mv + restart, ou publicar o disco / apontar pra repo vazio) e validada seguindo-a
       ao pé da letra: recupera, e o trabalho offline fica em workspace.local-backup.
       Probe do remote que FALHA ganhou mensagem própria — "não sei" nunca vira "vazio"
       (adotar o disco ali poderia sobrescrever um repo cheio no primeiro push). README
       ganhou o parágrafo do repo já existente, incluindo o que NÃO vem do Git
       (users/tokens/histórico moram na DB → docs/dr-backup.md).
✅ VA-11 · RELEASE A CADA PUSH na main, com PORTÃO de instalação (decisão do
       usuário: "não é melhor sempre fazer um release quando mexermos?"). O que
       está na main e não está numa release NÃO EXISTE pra quem instala — o
       README manda baixar de releases/latest. Publicar sempre só é seguro com
       o portão, porque a v0.2.0 passou em build/vet/test/staticcheck/lint e
       ainda assim travava a instalação. Peças: `scripts/smoke-install.sh` +
       `scripts/smoke/` (Dockerfile Ubuntu+systemd próprio, sem imagem de
       terceiros na CI) instalam o artefato num systemd DE VERDADE e rodam 25
       asserções — instalar do bundle · config quebrada sem crash-loop e sem
       .git parcial · repo vazio · repo já usado (migração) · agente com URL da
       UI normalizada e token 0600 · job executando OK com output · reboot
       preservando serviço/DB/UI/workspace. No release.yml virou o job `smoke`,
       entre `build` e `publish`: falhou, não publica. Job `version` calcula o
       próximo patch (tag manual vX.Y.Z segue valendo pra minor/major; o
       marcador de pular vai no ASSUNTO do commit) e `concurrency` serializa.
       GOTCHA achado na estreia: procurar o marcador na mensagem INTEIRA fez o
       primeiro commit da regra — que explicava o marcador no corpo — pular a
       própria release. Agora só o assunto conta.
       Rodando local (`--build`) o smoke também achou: o installer de agente DO
       CÓDIGO-FONTE ainda passava o token na linha de comando (visível no `ps`)
       enquanto o da release já usava EnvironmentFile 0600 — corrigido, agora
       os dois caminhos endurecem igual.
```

> **Provado nesse container** (release v0.2.0 baixada do GitHub, nada preparado à mão):
> one-liner instala e o health responde · repo inexistente → serviço **active, NRestarts=0**
> (o binário da v0.1.0, mesma config, sai com exit 1 = crash-loop) · repo VAZIO → bootstrap
> + push · `docker restart` (reboot) → serviço sobe sozinho, workspace/DB/UI intactos ·
> `install-agent.sh` com `http://host:8080` vira `ws://host:8080/ws/agent`, token em
> `EnvironmentFile` 0600, agente **online** na frota · job commitado no workspace + Order
> Force → **agente executa, OK, exit 0**, output correto na API.


> **Releases:** `v0.2.0` = a primeira COMPLETA (16 assets). `v0.2.1` = fix do VA-9, revalidada em
> container NOVO do zero: install pelo one-liner → repo errado (serviço no ar, **sem `.git` parcial**)
> → config corrigida → **bootstrap sozinho**, sem `rm -rf` e sem restart manual extra.

### 🌍 V-LIVE — a primeira instalação REAL num VPS público (2026-07-28)

> Não foi container nem simulação: VPS pago de verdade, Ubuntu 24.04, domínio próprio
> (`regentehub.com`), DNS no registrador, TLS do Let's Encrypt. **A instalação em si passou
> limpa** — o que quebrou estava todo FORA da fronteira do `scripts/smoke-install.sh`, que
> prova install + `regente-configure` + persistência e não tocava em (a) borda nginx/TLS/DNS,
> (b) entrada COLADA num terminal e (c) o primeiro dia de operação. Essa é a lição-mãe, e é a
> mesma da auditoria do "Try it in 5 minutes": **o que o teste não roda, apodrece**.

```
✅ VL-1 · deploy/vps EXISTE na máquina — o deploy/vps/README.md mandava
       `cp deploy/vps/nginx-regente.conf …` num caminho que NÃO existe depois do caminho
       recomendado: o install.sh baixa o bundle num `mktemp -d` com `trap rm` e apaga tudo
       ao sair, e o bundle nem levava a pasta. Agora `release.yml` empacota `deploy/vps` e o
       install-linux.sh instala em **/var/lib/regente/deploy/vps** (procura nos dois layouts,
       igual à SPA); o README usa `VPS=/var/lib/regente/deploy/vps` e explica os dois casos.
✅ VL-2 · Bracketed paste não corrompe mais o PAT — colar num terminal nesse modo entrega
       `\e[200~<texto>\e[201~` ao `read`, e com `-s` (silencioso) NADA disso aparece. O valor
       ia pro server.env com o escape junto, o **systemd descartava a linha inteira** do
       EnvironmentFile e o sintoma final era `git clone: authentication required: Repository
       not found.` — três saltos longe da causa e com cara de permissão do GitHub.
       `configure.sh` agora desliga o modo, LIMPA marcadores/CR/controle de TODAS as
       respostas (`clean()`), avisa quando o PAT não parece um token do GitHub, normaliza
       domínio colado como URL, e `set_env` RECUSA gravar caractere de controle.
✅ VL-3 · Erro de GitOps separa "sem token" de "sem permissão" — o GitHub responde 404
       "Repository not found" a repo PRIVADO sem auth (nem confirma que existe). `authHint()`
       enriquece: sem token, diz que não há NENHUM e onde configurar (Settings → GitHub, sem
       restart); com token, manda conferir validade/escopo no repo.
✅ VL-4 · Daily com ZERO definitions não carimba mais o dia — a daily correu às 21:33, ANTES
       do GitOps conectar (workspace vazio), materializou 0 instances e **marcou
       `daily_runs`**. Dali em diante o dia estava "processado": nem com o clone pronto o
       board voltava, só com `POST /api/daily/run` manual. O sintoma que chega no operador é
       "instalei e subiu sem job nenhum". Agora conjunto vazio = **não marca**, loga 1× por
       data e o próximo tick materializa sozinho. O **carry-over continua rodando** (instance
       que atravessa a virada não depende de haver definition carregada) e os GCs, que são
       janela "1×/dia logo após a daily", saem antes pra não rodarem a cada tick. 2 testes.
✅ VL-5 · Instalador para de recomendar HTTP na internet — os "próximos passos" mandavam
       `ufw allow 8080/tcp` + `open http://IP:8080` com admin/admin, ou seja, senha e
       REGENTE_TOKEN em texto claro. Agora o passo 3 é **túnel SSH**
       (`ssh -L 18080:127.0.0.1:8080`), o 4 é o link público com TLS, e abrir a porta virou
       último recurso — com `ufw allow OpenSSH` na MESMA linha, porque `ufw enable` sem isso
       tranca o operador fora da máquina.
✅ VL-6 · IP impresso é o PÚBLICO — era `hostname -I | awk '{print $1}'`, o PRIMEIRO endereço
       da lista. Nessa caixa veio `179.198.102.161 172.17.0.1 2a02:…`; com a docker0 na
       frente o instalador mandaria abrir `http://172.17.0.1:8080`. Filtra loopback/link-local
       /RFC1918/IPv6 e, sem nenhum público (NAT), imprime `<server-ip>` em vez de inventar.
✅ VL-7 · Doc: DNS ANTES do certbot, loopback como passo, e o quadro Git×DB — a validação do
       Let's Encrypt busca `http://$DOMAIN/.well-known/…`, então domínio ainda apontando pra
       página de estacionamento do registrador faz a emissão falhar com uma mensagem que NÃO
       menciona DNS. O README da borda ganhou o passo 1 com `getent hosts` obrigatório, o
       `REGENTE_ADDR=127.0.0.1:8080` promovido de nota de rodapé a passo numerado, e o
       README raiz ganhou a tabela **o que vem do Git × o que vive no banco** (jobs voltam;
       usuários, tokens de agente e histórico não) + a distinção definition × instance, que
       são exatamente as duas surpresas de quem instala pela primeira vez.
✅ VL-8 · O smoke passou a cobrir a borda — `scripts/smoke/` sobe **nginx de verdade** no
       container, aplica o `nginx-regente.conf`, e prova o circuito com Host forjado:
       `nginx -t` aceita · health 200 pelo proxy · UI 200 em `/` · API autenticada 200
       (Authorization repassado) · headers de hardening presentes · e a asserção que teria
       pego o VL-1 no dia: `deploy/vps` instalado. TLS/DNS ficam de fora por dependerem de
       rede externa. `--build` espelha o `release.yml` (empacota `deploy/vps`).
✅ VL-9 · UPGRADE de verdade — reinstalar por cima é o caminho de atualização que o README
       manda usar, e ele NÃO atualizava: `systemctl enable --now` só INICIA unit parada; numa
       unit já ativa o start é no-op, então o binário novo ia pro disco e o processo ANTIGO
       seguia rodando. O operador reinstalava, via tudo "ok" e nada mudava. Agora o installer
       detecta o serviço vivo ANTES de tocar em nada (guarda o MainPID), **restarta**, imprime
       `UPGRADED in place` + `Process replaced: PID a -> b` (a prova de que a versão nova está
       no ar) e um resumo do que foi preservado × substituído — em vez dos "próximos passos"
       de instalação nova, que viravam ruído. Se o PID não mudar, AVISA e manda restartar.
       README ganhou a seção **Upgrading a running installation** (tabela mantido × trocado,
       migrações no boot, agentes são binários separados, zero-downtime só com N nós+Postgres).
       Smoke reinstala por cima e prova: upgrade reconhecido · PID trocado · health 200 ·
       server.env intacto · banco preservado · deploy/vps ainda instalado.
✅ VL-10 · VERSÃO visível no rodapé da UI (pedido do usuário: "uma versão no Regente na UI,
       refletindo o release, pra gente saber se realmente atualizou") — fecha o par com o
       VL-9: o instalador prova a troca no MOMENTO do upgrade, isto prova DEPOIS, a qualquer
       hora, sem SSH. `var version` no `main.go` injetada por `-ldflags "-X main.version=<tag>"`
       (release.yml usa `needs.version.outputs.tag`; build do fonte fica **"dev"**, que é
       honesto — não há release por trás). Três superfícies: log de boot, **`regente-server
       -version`** (responde antes de abrir banco/porta, então roda numa caixa com o serviço
       de pé) e **`GET /api/version`**, que é o que o rodapé lê. O endpoint fica ATRÁS da
       autenticação de propósito: dizer a versão exata a um anônimo entrega a lista de CVEs
       aplicáveis junto, e o `/health` (público) não precisa disso. **GOTCHA que só apareceu
       no browser:** buscar no mount devolvia VAZIO — o V2Preview monta com a tela de login
       por cima e o `/api` responde 401 a quem ainda não entrou; o efeito passou a depender
       de um booleano derivado do estado de auth (`me` troca de identidade a cada refetch e
       re-dispararia o efeito à toa). Validado AO VIVO: server local com
       `-X main.version=v9.9.9-local` → rodapé em `build v9.9.9-local`. Smoke builda com
       `smoke-test` e prova a cadeia inteira (ldflags → binário → API → `-version` batendo
       com a API).
```

> **Bug de brinde, achado lendo o próprio `configure.sh`:** a checagem final casava com
> `*'"error"'*`, mas a chave `error` vem **sempre** no JSON do `/api/git/status` (vazia quando
> está tudo bem) — então o script diria "GitOps NOT connected" até no caminho feliz. O que
> separa os dois casos é o VALOR (`"error":""`). Corrigido.

> **Validado:** `bash scripts/smoke-install.sh --build` verde de ponta a ponta, com a seção
> nova da borda (7 asserções) — mais suíte do server, `go vet` e staticcheck limpos.

## 📜 Changelog de entregas

- **2026-12-30 — Retenção e retomada:** planos idênticos compartilham conteúdo comprimido. Índices de entrega cobrem só pendências. Coletor suporta conversão verificada para blocos Zstandard. O histórico assinado permanece integral.

- **2026-11-13 — recuperação de startup PERF:** remove o orçamento fixo de 30s
  das definições no servidor, permite ajustar timeout/cadência e diagnosticar o
  boot por profiler loopback. Não pula verificação da trilha de auditoria.
  Publicação anterior PERF + issue #39 confirmada na v0.2.70; aceite da VPS
  continua separado no backlog.

- **2026-11-12 — PERF + issue #39 prontos para publicação:** conjunto `9cbd6a3`, full/native/virada/recuperação aprovados; envelope sintético final 100 mil/dia, 250 mil reprovado e 1M não qualificado. Diário anterior vinculado a `8a7140a`; zoom 5%–400% e minimapa integrados. [Evidências](evidence/perf-2026-11-12.json).

### 04/11/2026 — Canvas hierárquico

Design e Monitoring passam a usar layout Dagre em camadas por folder: 100 px
entre jobs, 80 px entre níveis, 20 px de padding e 16 px de folga nas conexões.
Raízes no topo, ciclos agrupados, ordenação estável e alinhamento de bifurcações
/convergências. Detalhes e limites em [layout de jobs](plano-layout-jobs.md).


- **2026-11-02 — REV-02/04/05 publicados:** v0.2.62 no SHA `539e613`, 20 assets; CI tentativa 2/full/capacity e release aprovados, source-ci-proof conferido. Bootstrap privado, matriz executável e carregamento por autenticação/rota entregues; causa raiz da primeira falha Windows não comprovada. REV-01–05 concluídos, I17/EC-05 humano adiados.

- **2026-11-02 — conciliação do roadmap:** status final da revisão e Kubernetes-01–05 alinhado às evidências; entregas retiradas do backlog e origem dos ECs explicitada. Nenhuma ampliação de homologação.

- **2026-11-01 — REV-01:** v0.2.61 conclui correção npm/minimatch com overrides delimitados, contrato obrigatório de lint e CI/release aprovados no SHA exato.

- **2026-11-01 — REV-03 / REV-02 inicial:** v0.2.60 alinha documentação v2/schema32, adota loopback nos defaults e corrige Vite/Zod; bootstrap completo e minimatch seguem com status próprio no backlog.

- **2026-10-31 — EC-01c:** manifesto explícito para composição AAPI plana, rastreabilidade por fonte e bloqueio de colisões/omissões; saída continua somente revisão.

- **2026-10-30 — EC-01b:** plano AAPI versionado para revisão de conversão, bloqueios herdados e testes sintéticos; nenhuma definição executável ou composição implícita.

- **2026-10-30 — EC-01a / GLUE-01:** roadmap enterprise sanitizado, inventário estrutural AAPI sem execução e correções de estados/parada Glue verificáveis localmente; conversão semântica, durabilidade e homologação cloud continuam separadas.

- **2026-10-29 — Kubernetes-05 local:** pod por execução, vínculo durável, recuperação sem nova submissão, cancelamento/deadline e falhas de pod/nó/API qualificados. Publicado em 30/10 na v0.2.56; conclusão das cinco etapas locais, com limites cloud/produção preservados.

- **2026-10-29 — Kubernetes-04 local:** canário e ampliação de dois jobs para SSH_REMOTE, rollback drenado com snapshots intactos, incerteza sem replay, retirada/revogação da origem e coexistência. Journal preservado e evidência segmentada; sem homologação produtiva.

- **2026-10-23 — Kubernetes-03 local:** ponte SSH com trust e política estrita, targeting explícito, coexistência e incerteza sem replay qualificados; sem homologação AWS ou promessa de kill remoto.

- **2026-10-22 — Kubernetes-02 local:** agente HTTP no pod com journal exclusivo, firewall verificado, TLS/secrets e coexistência com COMMAND externo; perda abrupta preserva incerteza e não repete efeito.

- **2026-10-22 — Kubernetes-01 local concluído:** harness integral em namespace/PVC/identidade novos, navegador real com TLS/WS, papéis humanos, rotação durante execução e journal indisponível com recuperação. Sem soak30min nem alegação de homologação cloud.

- **2026-10-21 — Kubernetes-01 baseline local:** backend+SPA/PostgreSQL no kind e agente externo persistente; circuito curto e recuperação documentados. Corrigida dependência agent/security no Dockerfile existente. Empacotamento do laboratório não dispara soak nativo; runtime/dependências continuam sujeitos ao gate. Qualificação complementar concluída22/10 no laboratório local; Kubernetes-02–05 foram concluídos posteriormente; ver entregas acima.

- **2026-10-13 — I15/I16:** publicação autenticada v0.2.48, full/race e 22 jobs de release no SHA 93e33d0; capacidade nominal de 10 mil no perfil sintético, soak de 30 minutos, saturação de 100 mil registrada e 1 milhão não executado. I17 permanece pendente por decisão humana. [Release](https://github.com/Dr0nj/regente/releases/tag/v0.2.48) · [Evidência](evidence/i15-i16-93e33d0.json).


- **2026-10-03 — I14:** auditoria mandatória na transação, exportação assinada com ACK/outbox/retry/dedupe, coletor independente e restore verificado. Falha e backlog cheio recusam efeitos; SQLite/PG, full oito gates, oito browser e smoke instalado aprovados. [Contrato](failure-resistant-audit.md) · [Evidência](evidence/i14-e76b5ce.json). Próximo I15.

- **2026-10-02 — I13:** mTLS ligado à identidade de máquina, secrets autorizados por execução com TTL0/redaction e células Linux/systemd HTTP/COMMAND separadas com egress real. Schema 31, oito gates full, SQLite/PG, oito browser e smoke instalado aprovados. [Contrato](execution-security.md) · [Evidência](evidence/i13-e5bb974.json). Próximo I14.

- **2026-10-01 — I12:** conteúdo/undo de Design compartilhados e versionados, CAS/propriedade/ACL/auditoria, publicação recuperável e legado/export-import preservados. Schema30, full CI8gates, SQLite/PG/restore DB-only e oito browser aprovados. [Contrato](shared-drafts.md) · [Evidência](evidence/i12-650e7ed.json). I13–I17 seguem backlog.

- **2026-10-01 — I11:** reservas executionId, gate de termo PostgreSQL, capacidade compartilhada de agentes, reconciliação conservadora e Explain consistente. Migração29 e full CI com HA real aprovados; patch gRPC1.83.2. [Contrato](ha-resources.md) · [Evidência](evidence/i11-f95f856.json). I12–I17 seguem backlog.

- **2026-10-01:** Correção do PR23: grupo npm compatível com TypeScript6, lockfile limpo e lint sem bypass.

- **2026-10-01:** Correção do PR25: Go1.26 coordenado nos módulos/workspace/CI/OCI/docs, staticcheck2026.1 e grafo de dependências sincronizado.


- **2026-09-30 — I09/I10 e E04:** journal v2 e runtime real schema28, conclusão/condições atômicas, pós-ações recuperáveis, UNCERTAIN/resolução auditada, executores internos e instaladores persistentes. CI full SQLite/PostgreSQL, servidor SIGKILL e sete browser aprovados. [Contrato](durable-execution.md) · [Evidência](evidence/i09-i10-4358047.json). I11–I17 permanecem abertos.

- **2026-09-30 — I08:** contrato durável de tentativa e dispatch outbox atômica, fencing/CAS/result/output deduplicados, cancel/uncertainty/backpressure e API v2 isolada. CI full SQLite/PostgreSQL aprovado. [Contrato](adr-i08-attempts.md) · [Evidência](evidence/i08-7a6f522.json). Apenas laboratório development; I09–I17 e E04 seguem abertos.

- **2026-09-30 — I07:** daily com plano imutável, checkpoint e ledger; recuperação após falha/restart, corrupção bloqueada, status/resume API/UI, schema26. CI full SQLite/PostgreSQL e seis cenários browser aprovados. [Contrato](daily-recovery.md) · [Evidência](evidence/i07-748c47b.json). I08–I17 seguem abertos.

- **2026-09-30 — I06:** relógio/data de negócio unificados com zona/rollover congelados por ordem; API, scheduler, projeções e UI validados em SQLite/Postgres e browser. [Contrato](business-time.md) · [Evidência](evidence/i06-ff34705.json). I07–I17 seguem abertos.

- **2026-09-29 — I05:** perfil produtivo opt-in; validação de boot, credenciais e
  fronteiras de rede/ambiente; política explícita para SERVER-AGENT/SSH, inclusive
  Run Now/retry. Conversão/restart/bloqueios testados e guia publicado.
  [Evidência](evidence/i05-efaf9a6.json). I06–I17 seguem abertos.

> Entradas de junho/julho preservam o relato da época. Alegações de escala/HA
> devem ser lidas com o [inventário revisado em 28/09/2026](capacity-guarantees.md);
> marcos históricos de 100% não fecham os gates enterprise de setembro.

- **2026-09-28 — DOC-E:** DOC-11 entregue em `d1b92dc`, quick/full explícitos
  e CI compartilhado; oito gates e seis jobs aprovados no CI `36472050622`.
  Checker documental somente leitura e negativos isolados. Revisão transversal
  fecha 14/14 achados; I05–I17 permanecem abertos.
  [Evidência](evidence/doc-e-d1b92dc.json).

- **2026-09-28 — DOC-D:** DOC-10/13 entregues em `37ca611`: capacidade/HA
  delimitadas por evidência e status histórico/enterprise reconciliado. CI
  `36428970774` aprovado nos nove jobs, 21 páginas e links verificados.
  [Evidência](evidence/doc-d-37ca611.json). Só DOC-11/E resta da auditoria;
  I05–I17 não foram fechados. Entrega documental sem release binária.

- **2026-09-27 — DOC-C:** DOC-07/08/09 entregues em `94c120d`: autenticação por
  transporte/modo, cancelamento por estado/efeitos e rerun pelo pool/snapshot.
  Spec válida, regressões API/MCP/scheduler, site e links aprovados.
  [CI 36359957411](https://github.com/Dr0nj/regente/actions/runs/36359957411)
  verde nos nove jobs. Sem mudança de semântica runtime; restam três DOC em D/E.

- **2026-09-22 — DOC-B:** DOC-03/04/05/12/14 entregues: launcher autenticado e
  local por padrão, COMMAND/recusas/revogação provados, same-origin no build,
  engines incluindo lint, GitOps explícito e rede sem promessa de isolamento fino.
  CI 35671539235 / `877e5ca` verde nos nove jobs; Linux/Docker, Windows/PowerShell,
  Node mínimos e browser aprovados. Restam seis achados documentais.

- **2026-09-21 — DOC-A:** DOC-01/DOC-02/DOC-06 entregues: upgrade/rollback
  delimitados, DR completo para drafts, restore seguro em novo alvo, drain restrito
  ao mesmo binário e contrato de schema testado. CI 35639790032 aprovado com
  ensaios SQLite/PostgreSQL completos versus DB-only. Restam 11 achados documentais.

- **2026-09-17 — I04:** eventos web autorizados por sessão/papel/folder,
  projeções sem metadados cruzados, ACL atômica e fan-out distribuído.
  Reconexão e revogação entre nós verificadas no CI real e no navegador;
  race detector aprovado, contrato e guia de upgrade publicados.

- **2026-09-15 — I03:** local/hybrid/SSO obrigatório, vínculo issuer+subject,
  OIDC verificado, cookies/CSRF, tickets de evento, linking/disable/emergência e
  migração 25. CI real e navegador aprovados; guia de autenticação publicado.

- **2026-09-11 — I02:** identidade de máquina vinculada, hash/expiração/rotação,
  revogação ativa WS/poll/SSE entre nós e atribuição antes de dispatch. Schema 24
  exige reemissão legada. UI/API/CLI e guias atualizados. CI 34629928244 verde no
  SHA ba12019; PostgreSQL/SQLite e cluster real aprovados (revogação em 1,017s).

- **2026-09-11 — I00/I01:** laboratório obrigatório PG/NATS/IdP + 2 nós/2 agentes;
  migrations transacionais com lock/checksum/compatibilidade; fixtures legadas,
  testes de interrupção/restore e runbook. CI 34588148310 verde no SHA 7d24f9e;
  gate compartilhado passa a bloquear publicação de release em caso de falha.

- **2026-09-10 — I02a:** gate de máquina separado de sessões humanas/bearer administrativo
  em todos os transportes; agente exige credencial configurada; exemplos e smoke usam
  token próprio. Regressão e suíte Go verdes; artefatos passam pelo gate de smoke da release.


> Log cronológico (mais recente primeiro) de tudo que foi entregue, com o "porquê" e os
> detalhes de implementação/validação. Complementa o §✅ Entregue (que agrupa por tópico).

| Quando | O que | Detalhe |
|----|--------|---------|
| ✅ | ~~**Menu FORCE: jobs escondidos dentro da folder + filtro**~~ | **Feito (2026-08-24, no mesmo dia do Order Folder, pedido do usuário.)** O menu listava as definitions numa lista PLANA — com a folder de teste virou um scroll de 200 linhas onde "fica mt difícil achar um job". Agora é uma **árvore**: folder colapsada por default, jobs só aparecem no clique. **A linha da folder tem duas ações e nenhuma escondida em hover**: o corpo abre/fecha, o chip **ORDER** à direita ordena a folder inteira (`stopPropagation`) — ordenar continua a 1 clique, sem virar 2. **Filtro por texto** junto (só aparece com >12 jobs, senão é ruído): colapsar sozinho não resolve, porque a folder ABERTA ainda são 200 linhas. Casar com o nome do JOB filtra dentro da folder e mostra `1/200` no contador; casar com o nome da FOLDER traz a folder inteira (procurar pela folder é procurar por tudo que está nela); o que sobra vem **aberto** — deixar o resultado da busca atrás de mais um clique é o oposto de procurar. Jobs sem `team` caem num grupo "— no folder —" que não ganha o chip ORDER. **Validado com os 200 jobs:** menu fechado = 4 linhas · abrir a folder = 200 jobs · fechar = 0 · filtro `0177` = `1/200` com a folder auto-aberta · filtro `ACTIONS` casando no nome da folder = folder inteira · filtro sem match = "No job matches this filter" · chip ORDER disparando da linha COLAPSADA sem expandir. |
| ✅ | ~~**Order Folder — ordenar a folder INTEIRA na diária ativa**~~ | **Feito (2026-08-24, pedido do usuário.)** Faltava o gesto em massa do que já existia por job: colocar uma folder inteira pra rodar HOJE. Caso de uso real — folder cujo calendário não bateu, folder criada depois da daily, folder com `schedule.enabled: false`. **`POST /api/folders/{name}/order`** (writer + write na folder, nome pelo `urlName` porque o chi entrega percent-encoded) → **`Scheduler.OrderFolder`**. **Semântica = a do Order Force individual (`force_mode='order'`)**: bypassa só o AGENDAMENTO — calendário, frequência, `schedule.enabled`. Condições, agente, recursos, janela e Confirm continuam valendo, e é exatamente isso que faz a folder rodar **na ordem das dependências** em vez de disparar 200 chamadas de uma vez. **IDEMPOTENTE POR DIA:** definition que já tem instance na diária ativa é PULADA — a resposta separa `ordered` de `skipped` e a UI mostra os dois ("191 ordered · 9 already there"). Sem isso, dois cliques numa folder de 200 viravam 400 cards. **Escala:** INSERT em lote numa transação por chunk (mesmo caminho da daily, `dailyBatchChunk`) e **UM** `Tick()` no fim em vez de repetir o gate+dispatch por job — a folder de 200 do teste ordenou em **53ms**. **Bug DAY-1 fechado de passagem:** o `ForceOrder` gravava `time.Now().Format("2006-01-02")` — data de CALENDÁRIO no relógio do server —, contrariando o que o próprio `BusinessDate` documenta ("ordem forçada e Order Force pertencem ao dia D"). Com `daily_at=06:00`, um Order Force às 02:00 nascia com o order_date de AMANHÃ: **o card sumia do board sem erro nenhum**. Agora os dois caminhos usam `NowLocal()` + `BusinessDate()`. Coberto por teste que fixa o relógio em 02:00 com daily_at=06:00 e exige order_date do dia anterior nos DOIS (folder e job). **UI:** seção "Order Folder — into the active daily" no topo do menu **FORCE ▾** do Monitoring, com contagem de jobs por folder; fica acima da lista de jobs de propósito (numa folder grande a lista vira um scroll longo e a ação de folder sumiria nele). **Validado na folder de 200:** 200 ordenados do zero em 53ms · 2º clique = 0 ordenados / 200 pulados · folder fora do calendário entrando na diária ativa · folder inexistente = 400. 7 testes novos (5 no scheduler, 2 na API). |
| ✅ | ~~**Folder com 200 jobs: o canvas do Design "não arrasta" e engasga**~~ | **Feito (2026-08-24, achado na instância viva.)** O usuário carregou uma folder de teste com **200 jobs HTTP e 256 dependências aleatórias** e reportou: dá zoom, mas arrastar a tela para o lado não anda — e o que anda, anda lento. **Três causas, nenhuma delas o "peso do grafo" em si.** **(1) Zona morta de 83% da tela.** O pan custom (`useCanvasCamera.attachStage`) recusava iniciar quando o `mousedown` caía em `.react-flow__node` — regra herdada de quando o card era arrastável. Só que **nunca existiu `onNodesChange`** no `<ReactFlow>`: arrastar card nunca moveu nada (posição no Design vem do layout + grade da folder), então a regra só **engolia o gesto**. Com 9 jobs sobra fundo pra pegar; com 200, medido no pane, **os cards cobrem 83% da área visível** — 4 em cada 5 tentativas de arrastar caem no vazio funcional. Agora só o **handle** (bolinha de conexão) reserva o arrasto, e `nodesDraggable` foi desligado por ser peso morto. **(2) Sem culling.** Os **201 nós + 267 arestas** ficavam TODOS no DOM dentro de uma camada de **~15800×2150px**; cada frame de pan obrigava o browser a re-rasterizar o conjunto inteiro. Ligado `onlyRenderVisibleElements` → **5–16 nós e 14–47 arestas** no DOM. É seguro justamente por causa do `initialWidth/Height` que já estava lá (o fix dos cards sumindo): o culling precisa do retângulo ANTES da medição. **(3) Minimap re-renderizando 200 `<rect>` por frame.** O `NavMinimap` assinava `s.transform[0..2]` no corpo do componente pra desenhar UM retângulo de viewport — e como a câmera escreve o viewport a cada `mousemove`, os 200 quadradinhos eram reconciliados junto. Separado em `<ViewportRect>` (único assinante do transform) + `<JobsLayer>` memoizado. **De brinde:** o botão **Organize** existia só no Monitoring — numa folder que vira uma faixa de 16000px, ficar sem "voltar pro enquadre" é armadilha; agora vale nos dois modos. **Validado** varrendo a folder inteira nos dois modos: **0 nós com `visibility:hidden`, 0 arestas sem `path`** (a regressão clássica do ReactFlow v12), pan a partir do corpo do card funcionando e handle ainda reservado pra conexão. **Nota honesta:** a folder ficou com 15800px de largura porque o dagre abre dummy-nodes pras arestas que pulam vários ranks — artefato do DAG aleatório do teste (o rank mais cheio tem 22 jobs); um grafo real de produção é bem mais estreito. |
| ✅ | ~~**3 CVEs abertos: go-git segue symlink no worktree (high+medium) e nanoid em loop infinito (high)**~~ | **Feito (2026-08-23, manutenção — piso.)** O `git push` do fix da DSN devolveu o aviso do GitHub de 3 alertas no default branch; varridos no mesmo dia. **(1) `go-git/v5` 5.19.1 → 5.19.2** (`server/go.mod`): GHSA-hc8v-wwc9-vgxm (**high** — operações de worktree podem SEGUIR SYMLINK) e GHSA-qgq7-7hm3-q39j (medium — nome de referência malicioso modifica arquivo fora do storage de refs). **Relevante de verdade aqui, não teórico:** é exatamente a superfície que o GitOps usa — `git.PlainClone` + `repo.Worktree()` em `internal/storage/git.go` (e no `cmd/regente/promote.go`) rodando contra um repositório REMOTO, como o serviço, com o workspace em `/var/lib/regente`. Exige controle do repo de workspace (PAT comprometido, colaborador hostil) — não é acesso anônimo —, mas o efeito seria escrita fora do workspace. O bump arrastou junto `x/crypto` 0.52.0→0.53.0, `x/net` 0.55.0→0.56.0, `x/sync`, `x/sys` e `x/text`, todos transitivos do go-git. O `agent` não usa go-git, ficou de fora. **(2) `nanoid` 3.3.16 → 3.3.18** (`app/package-lock.json`): GHSA-2v37-7h3g-55p8, gerador custom entra em loop infinito com `size` zero. **Impacto real no Regente ≈ nulo** — é transitivo de build (`vite` → `postcss` → `nanoid`), não vai pro bundle servido, e o bug pede um gerador custom que o projeto não tem; o que se fecha aqui é a contagem de alertas, e vale dizer isso em vez de inflar a gravidade. **Correção de LOCKFILE, 3 linhas, sem `overrides`:** o `postcss` já pede `^3.3.x`, então `npm audit fix` resolveu dentro do range e o `package.json` não mudou — deliberadamente diferente do episódio do `brace-expansion` (2026-07-30), em que `overrides` parecia resolver e quebrava o lint. **Validação:** `npm audit` em **0 vulnerabilities**; `go build`/`go vet`/`staticcheck`/suíte inteira do server verdes; **cross-compile `GOOS=linux`**; `tsc -b`, `eslint` e `vite build` limpos. |
| ✅ | ~~**O log de boot imprimia a DSN do Postgres — senha em claro**~~ | **Feito (2026-08-23, manutenção — piso.)** A linha de boot (`server/main.go:604`) imprimia `*dbPath` cru. A flag `-db` guarda **a mesma variável** pros dois backends: com `-db-driver=sqlite` ela é o path do arquivo (inofensivo), com `postgres` é a connection string inteira — `postgres://regente:<senha>@host:5432/db`. Achado numa instalação REAL rodando em Kubernetes, onde a senha vinha de um Secret: **guardar no Secret não adianta se o processo a imprime no boot**. **Por que é sério e não cosmético:** a senha sai do domínio dos segredos e entra no domínio dos logs, que tem política de acesso muito mais frouxa (`kubectl logs`/`journalctl` é permissão banal de plantão) e ainda é agregado, replicado e retido por meses — rotacionar depois exige expurgar histórico de log. **Fix:** `db.RedactDSN` (`server/internal/db/redact.go`), único ponto por onde a variável passa antes de virar texto: forma URL → recorte **textual** do userinfo (não `u.String()`, que re-encoda o `***` como `%2A%2A%2A` e normaliza o resto — o log tem que sair igual ao que o operador configurou, menos a senha); forma keyword/value (`password=x` e `password='x y'`) por regex de uma passada; **path de arquivo sai intacto**, porque mascarar o path só cegaria o diagnóstico. ⚠ Armadilha evitada: a proposta original mandava devolver a string crua quando o parse falhasse — e é exatamente aí que ela TEM senha (o que mais quebra o parse é caractere especial não escapado); o fallback redige do `:` do userinfo até o **último** `@`, mascarando demais em vez de vazar. **Escopo confirmado:** ocorrência única — `dbPath` só aparece em 3 lugares (flag, `db.Open`, o log). O outro `log.Printf` que imprime segredo (`main.go:534`, `REGENTE_TOKEN`) só dispara nos valores de exemplo conhecidos. **Caminho de erro VERIFICADO — não era problema:** havia a suspeita de que `log.Fatalf("db open: %v", err)` vazasse pelo pgx; **não vaza**, e isso foi confirmado RODANDO o binário, não só lendo o fonte — DSN válida contra porta morta imprime `failed to connect to user=regente database=regente`, DSN malformada imprime `cannot parse postgres://regente:xxxxxx@...`, porque o `ParseConfigError.Error()` do pgx v5.10.0 passa por `redactPW` e o `parseURLSettings` desembrulha o `url.Error` justamente pra não devolver a URL crua. **Testes:** 12 casos de forma (URL com/sem senha, sem userinfo, percent-encoded, DSN inválida, keyword/value com e sem aspas, path relativo/absoluto/Windows/com pragmas, vazio) + a invariante que importa (`TestRedactDSNNuncaVazaSenha`: o segredo não sobra na saída em nenhuma forma, e o host continua visível). **Validado ao vivo:** boot real com SQLite → o path continua saindo inteiro no log (não-regressão). `go build`/`vet`/`staticcheck`/suíte do `internal/db` verdes. |
| ✅ | ~~**Atualizar era lembrar a URL do bundle — e ninguém tirava backup antes de trocar o binário**~~ | **Feito (2026-08-23, pedido do usuário: "qual esforço para empacotarmos no regente um comando de regente-update q faz o download install e restart?" + "fazer o backup mas da a opção de update sem backup").** O upgrade suportado já funcionava (reinstalar por cima: o `install-linux.sh` troca binário+UI, dá `daemon-reload`, **RESTARTA** e prova a troca pelo MainPID), mas o operador tinha de guardar a URL do release, e **nada tirava snapshot do banco antes** — migração de schema roda no boot seguinte e não tem desfazer. **`server/deploy/update.sh` → `/usr/local/bin/regente-update`** (mesmo padrão do `regente-configure`: viaja no bundle, instalado pelo `install-linux.sh`; entrou também no `cp` do `release.yml` e no espelho do `smoke-install.sh`). **Fluxo:** resolve a tag da `latest` **pelo redirect** (dá pra dizer "já está atualizado" sem baixar 40 MB) → compara com `regente-server -version` e sai sem tocar em nada se for igual (`-f` reinstala assim mesmo) → **backup online do banco** (`VACUUM INTO` no SQLite, `pg_dump -Fc` no Postgres; `--no-backup` pula, e Postgres sem `pg_dump` **aborta com instrução** em vez de atualizar às cegas) → guarda o binário anterior em `regente-server.bak` → delega pro `install-linux.sh` do bundle → imprime `vA -> vB`, o caminho do snapshot e a linha de rollback. **Dois detalhes que só aparecem em produção:** o `User=` vem da **unit instalada** (`systemctl show`), não do login de quem deu `sudo` — senão um update feito de outra conta reescreve a unit e o serviço perde o próprio `/var/lib/regente`; e o backup roda **como o usuário do serviço** (`runuser`/`su`), porque abrir o SQLite como root pode deixar `-wal`/`-shm` com dono root e quebrar a escrita **no boot seguinte**. `REGENTE_BUNDLE=<arquivo>` instala um bundle local (máquina sem internet — e é o gancho que o smoke usa). **Cobertura no portão de release** (`scripts/smoke/inside.sh`, stage2, num sistema com estado real depois do reboot): snapshot criado · binário anterior guardado · **processo trocado (39 → 211)** · health 200 · banco e workspace intactos · **no-op reconhece "already on" e NÃO reinicia** · `--no-backup` não cria snapshot. **10/10 verdes** (`smoke de instalação OK`). Fora do smoke fica só a perna do download (a release sob teste ainda não existe quando o smoke roda). Também: README (§Upgrading reescrito), `server/deploy/README.md`, `docs/site` regerado, e a string `[backup] snapshot online gravado em` — que era o último pt-BR na saída do binário — virou inglês (I18N). `go build`/`vet` verdes. |
| ✅ | ~~**Board vazio depois do login: o `_connected` ficava preso na fila de handshake do browser**~~ | **Feito (2026-08-23, reporte do usuário: "sempre q eu to na tela de login e entro ele não tem nada no canvas, aí eu tenho q apertar F5 pra aparecer").** O fix de 2026-07-01 ("board sem F5") atacou o sintoma certo pelo caminho errado: colocou TODA a recuperação pós-login em cima de um evento do WebSocket. **Medido ao vivo** (server dev com `-token` diferente do embutido no build, para o 401 pré-login ser real): `POST /api/auth/login` 200 → primeiro card no canvas **+3,2 s**, e **não veio do WS** — o socket só abriu 110 ms DEPOIS; quem encheu o board foi o retry de 5 s do store de instances, enquanto `defs`, folders, agentes, condições e alertas seguiam esperando o `_connected`. **Raiz 1 — rajada de handshakes condenados:** todo 401 chama `setAuthToken(null)` (handler de `unauthorized`), que chamava `reconnectNow()` **incondicionalmente**; na tela de login os polls (instances 5 s, resources 4 s) geraram **8 handshakes em 13 s**, todos rejeitados. Browser que vê handshake de WS falhando em série pro mesmo host passa a **ADIAR** o próximo (throttle por host, segundos → minutos) — e é nessa fila que o socket do login entra. Sem `_connected`, o único caminho de ressincronização não roda. **Raiz 2 — pós-login 100% depende do socket:** `_connected` era o gatilho ÚNICO dos seis pontos que buscam uma vez no mount (defs+publishedDefs · instances · folders/layouts · summary+sonda do cap da sidebar · pool de condições · alertas/daily/agents/env/me). **Fix:** (1) `setAuthToken` é **no-op quando o token não mudou de valor** — 401 não derruba mais o socket (2 tentativas em 24 s no mesmo teste, contra 8 em 13 s); (2) o login emite um evento **LOCAL** `_resync` (síncrono, sem socket no caminho) e os seis pontos passaram a assinar `isResyncEvent(ev)` = `_connected` ∨ `_resync`; (3) dedupe de 1 s: socket que abre logo após o login não repete a rodada inteira de GETs. **Validado ao vivo no mesmo cenário: login 200 → card no canvas em 38 ms** (de 3,2 s), sem F5 e sem rodada duplicada. `tsc`, `eslint` e `vite build` limpos. |
| ✅ | ~~**Shift na lista ACTIVE JOBS não selecionava a FAIXA**~~ | **Feito (2026-08-14, pedido do usuário: "clico no 0001, seguro o shift e clico no 0007 que é o último, aí seleciona tudo").** Shift e Ctrl faziam a mesma coisa (alternar 1 job), então montar uma seleção grande era um clique por job. Agora, **na lista**, Shift = faixa da âncora até a row clicada; **Ctrl** segue alternando e **Ctrl+Shift soma** a faixa à seleção. No **canvas nada mudou** — lá Shift continua sendo adicionar/alternar e a tecla do rubber-band do ReactFlow. A **âncora guarda posição E id**: a lista se remonta sozinha (poll de status, filtro, busca, carry-over entrando), então índice puro apontaria pra outro job — identidade que não bate mais degrada pra clique simples, e a faixa **nunca** inclui o que o operador não viu. Mesma razão pra faixa ser **dentro da folder**: cross-folder tem folder colapsada no meio e paginação independente. ⚠️ **No modo windowed** (dia acima do cap, rows por página sob demanda) uma faixa que atravessa página **nunca carregada** leva só o que está em memória — e isso **não é silencioso**: sai o toast `N of M rows selected`. Validado em rig de **600 jobs** (cap 500 → windowed): 0001→0024 na mesma página = 24; scroll longo pulando a página do meio e Shift no 0551 = **351 of 551** com toast, sem travar. Rows ganharam `userSelect:none` (senão o Shift do browser pinta seleção de texto por cima). Bulk continua com `window.confirm` contando os elegíveis, então faixa grande não vira ação em massa acidental. |
| ✅ | ~~**Seleção múltipla não aparecia na lista ACTIVE JOBS**~~ | **Feito (2026-08-14, pedido do usuário: "quando seleciono no canvas 2 jobs com control os 2 jobs ficam highlight, porém no menu lateral não").** Canvas e lista são duas superfícies da MESMA seleção (`selectedIds` do `V2Preview`, dono do highlight neon), mas a sidebar só recebia `selectedId` — o job do **drawer**, que é 1 só. Resultado: Ctrl+clique em 2 jobs acendia 2 cards e **1** row, nos dois sentidos (o clique já podia sair da própria lista, que manda `additive` desde a row-seleciona). `MonitoringSidebarV2` passou a receber **`selectedIds`** e a acender por `isSelected(id) = selectedIds.has(id) || selected === id`; o `||` mantém a row acesa quando a seleção foi limpa (pós-bulk) com o drawer ainda aberto, e é o único caminho no uso standalone do componente (sem a prop). O header ganhou o chip **`N sel`** (a partir de 2): a lista é **virtualizada**, então parte das rows acesas pode estar fora da viewport — ou fora do filtro/busca — e só o destaque não diria o tamanho da seleção. Validado no `regente dev` (4 jobs de demo) nos dois sentidos: Ctrl+clique no canvas → 2 rows com `--v2-accent-deep` + borda `--v2-accent-brand` + glow inset; Ctrl+clique na lista → 2 cards `.selected` no ReactFlow; Esc limpa a seleção e deixa acesa só a row do drawer. |
| ✅ | ~~**ACTIVE JOBS não encolhia: painel de 320px comendo o canvas o tempo todo**~~ | **Feito (2026-08-07, pedido do usuário: "fazer o active jobs ter uma opção de fazer ele se encolher para o lado ficando minimizado no canto com a opção de clicar e ele se expandir para o estado normal").** O painel já era arrastável e já persistia a largura, mas não tinha como sair da frente — num monitor pequeno os 320px (mínimo 240) ficavam permanentemente sobre o grafo. Agora colapsa para um **trilho de 44px** e volta com um clique. `useResizablePanel` ganhou **`railWidth`** (opcional; ausente = painel não colapsa, então `DesignSidebarV2` e `InstanceDetailsDrawer` seguem idênticos) e passou a devolver `collapsed`/`toggleCollapsed`, persistidos em **`<storageKey>.collapsed`**. A largura expandida fica **intacta** durante o colapso — o hook guarda `expandedWidth` separado do `width` devolvido, senão o `widthRef` do drag herdaria os 44px e reabrir jogaria o painel pro mínimo. O trilho **não é decorativo**: mostra o total do dia e os 4 status, e **clicar num status reabre o painel já filtrado** (`setFilter` + `toggleCollapsed`); os números saem do `fmtCompact`, que abrevia sempre **PRA BAIXO** (floor) porque inflar contagem visível seria mentir sobre o dia. Colapsado ele continua sendo o overlay **`data-canvas-inset="left"`**, só que com 44px — então a centralização do canvas (`useCanvasCamera.visibleInsets`, que mede o overlay por `getBoundingClientRect` na hora) segue honesta **sem ninguém precisar avisar a câmera**, e a câmera **não se move sozinha** ao colapsar (quem move a câmera é o usuário). ⚠️ **GOTCHA da virtualização, que era o único jeito real disso quebrar:** no trilho o scroller nem existe, e o efeito do `ResizeObserver` tinha deps `[]` — montar **já colapsado** (estado persistido) pegava a ref nula, retornava, e **nunca mais rodava**: ao reabrir, a lista virtualizaria pelo `viewH` default de 600px, sem observer, com a altura errada pra sempre. O efeito de medida **e** o de paginação (`ensureRange`, que sem isso buscaria páginas do server pra uma lista desmontada) passaram a depender do colapso. **Validado ao vivo** (`regente dev daily`, 4 jobs demo, SPA buildada com `VITE_REGENTE_SERVER_URL=@origin`) nos 4 caminhos: colapsar → inset medindo **44px** e `localStorage` em `"1"`; montar já colapsado + expandir → **scroller re-medido em 450px** (não os 600 do default) com as 4 rows renderizando; largura custom **520px preservada** no ciclo colapsa→expande; e clique no status **OK** do trilho reabrindo com o pill OK ativo. Zero erro de console. Sem hex novo — tudo em `--v2-*`, então os 17 temas vêm de graça. `tsc -b`, `npm run lint` e `npm run build` verdes. |
| ✅ | ~~**Statistics mentia a duração: job de 2 min com `avg 10min` / `max 98min` (ST-1)**~~ | **Feito (2026-08-05, auditoria pedida pelo usuário: "jobs que duram sempre 2 min têm avg 10~max 98m; isso provavelmente não tá certo" + "queria as últimas runs com início e fim, igual o orquestrador clássico").** **O diagnóstico:** a duração era `finished_at − started_at` da **instance** — e esse par não delimita uma execução. Quem o move não é só o job: (a) **Set OK num WAITING que já tentou** carimba `finished_at=AGORA` sobre um `started_at` de horas atrás (o retry agendado zera o `finished_at`, então o `COALESCE` do Set OK stampa o instante do clique) — o intervalo que entrava na estatística era *espera do operador*, não execução; (b) **retry e cyclic** sobrescrevem os timestamps a cada tentativa/volta, então a amostra só enxerga a ÚLTIMA e as anteriores somem; (c) **Set OK em quem nunca rodou** contava como "run" (e na taxa de sucesso) sem ter executado nada. O número denuncia a origem: com o **watchdog de RUNNING em 15 min** (`stuckRunningTimeout`), nenhuma execução real chega perto de 98 minutos — o `max` só podia vir de fora da execução. **A correção é estrutural, não um clamp:** a execução virou registro próprio, **`instance_runs` (schemaV23)** — uma linha por execução REAL, aberta no **claim `WAITING→RUNNING`** (a mesma transição que carimba `started_at`; é literalmente a régua que o usuário pediu: "início só se entrar em running, se ficar em wait não conta") e fechada no fim da **tentativa** (`FinishInstance`, ANTES do `maybeRetry` — cada tentativa é uma execução —, e `finishKilled` no cancel de um RUNNING). Claim revertido por falta de agente **apaga** a linha, junto com o `started_at` que o mesmo caminho já zerava. Ação de operador sobre quem não está rodando não abre nem fecha execução. `JobStats`, `PerfForecast` (p50/p90/próxima) e o MTTR do analytics passaram a medir sobre essa tabela; o `archiveGC` leva as execuções junto com a daily arquivada (senão órfão eterno, mesmo tratamento do `instance_output`), e a migration faz **backfill** (1 execução por instance que chegou a rodar) pra aba não nascer vazia numa instalação existente. **UI:** a aba Statistics ganhou **LAST RUNS** — as 10 últimas execuções com início, fim, tempo de execução e status (exit code no NOTOK, marca de tentativa quando é retry) —, o "This run" passou a mostrar a duração da EXECUÇÃO, e o **card do Monitoring lê "início–fim"** quando a run terminou (só o início enquanto roda). Pra caixinha não ficar com meia verdade até o próximo GET, o `finishedAt`/`startedAt` viajam **no próprio evento** `instance.changed` (o patch parcial da store aplicava só o status; o fim só aparecia num refresh cheio ou num clique — verificado ao vivo antes e depois), e sair de terminal APAGA o fim antigo, senão um rerun desenharia intervalo invertido. **Testes:** `runs_test.go` com 6 casos — ponta-a-ponta pelo `startInstance` real, 1 linha por tentativa no retry, kill fechando a execução, claim revertido sem execução aberta, "nunca rodou não é run" e a **regressão do caso auditado** (a instance fica com delta de 98 min e a Statistics reporta os 2 min da execução) — mais `Recent`/ordem/teto de 10 em `jobstats_test.go`. **Validado ao vivo** (`regente dev` demo-mode, 5 execuções na mesma ordem incluindo um NOTOK exit 137 via inject-failure): tabela renderizando as 5 linhas com início/fim/duração, `avg`/`max` presos em 1.0s, e o ciclo `WAIT AGENT → RUNNING│21:40 → OK│21:40–21:40` aparecendo na hora no card. `go vet`, staticcheck, suíte Go inteira, `tsc`, `npm run lint` e `npm run build` verdes; `GOOS=linux go build` idem. |
| ✅ | ~~**DAY-1: o dia de negócio virava à MEIA-NOITE, não na daily**~~ | **Feito (2026-07-31, o item GRAVÍSSIMO achado em produção no dia anterior — o único do backlog que nunca foi congelado.)** **O conceito, dito pelo usuário:** *"a daily vai seguindo o dia até o horário de mudança da daily; se o usuário configurar 15h da tarde, só esse horário vai virar o dia, e tudo que acontecer segue"*. Era a semântica de ODAT que o produto já prometia e que o código não implementava: `TodayDate()` era `NowLocal().Format("2006-01-02")` e a SPA usava `new Date()` do browser — **os dois viravam à meia-noite, em relógios diferentes**. Server em UTC + operador em `-03` = das 21h à meia-noite o server carimbava `D+1` e a tela pedia `D`: a ordem forçada respondia `200` e **sumia do board**. Alinhar fuso só encolhia a janela; sobrava `00:00→daily_at`, em que a data já avançou e a daily do dia novo ainda não rodou. Agora existe **`Scheduler.BusinessDate(t)`**, ancorada em `daily_at`, e `TodayDate()` é `BusinessDate(NowLocal())` — fonte ÚNICA da data de uma ordem nova. `autoDailyIfDue` passou a comparar pela data de negócio (passar da meia-noite deixa de ser evento nenhum; a daily dispara **exatamente** quando o relógio cruza o `daily_at`), e o guard de horário ficou de propósito: na janela `00:00→daily_at` ele impede que subir o server ressuscite uma diária velha. ⚠️ **O risco real da mudança era o ciclo de vida, não a data:** a idade do carry compara LABELS de `order_date` (que são datas de negócio), mas `finished_at`/`started_at` são timestamps CRUS — com `daily_at=15:00`, um NOTOK das 02:00 do dia 31 falhou no dia de negócio **30**, e datá-lo como 31 dava a ele **uma diária extra de vida**. O `dayOf` do `carryOver` passou pela mesma régua: **carry-over, HOLD, keepActive e NOTOK mantêm exatamente a vida de antes**, que era a condição posta. Também viraram data de negócio os defaults de `?date=` que ainda liam `time.Now()` (`/api/instances` — o do bug —, `/api/events`, forecast, `daily/diff`, `daily/dry-run`) e o corte do `archiveGC`; `AddDays()` anda em **diárias** sobre o label, porque somar dias a um instante e formatar depois volta a datar pela meia-noite. **Do lado da SPA, a segunda metade do bug:** `todayOrderDate()` deixou de calcular e passa a devolver o que o server publica (`GET /api/daily/status` → `setBusinessDate`), com o relógio do browser só como fallback do local mode. A virada com a aba aberta é tratada como **troca de data**: `daily.started` e `_connected` ressincronizam a data **antes** do refresh (senão o GET sai com o dia velho e o `doFetch` nem entra no ramo que limpa o dia anterior), e um watchdog de 60s cobre o evento perdido — WS caído no `daily_at` ou aba suspensa deixava o board preso no dia anterior até um F5, que é o sintoma do DAY-1 visto do outro lado. **Regressão:** `day1_test.go`, 6 testes com o server em UTC e o negócio em `America/Sao_Paulo` — o par que ninguém tinha testado. Cobrem o aceite pedido (ordem às 23:50 e ordem às 00:10 na MESMA data de negócio; a virada só no `daily_at`), a não-regressão do default `00:00`, a daily que não dispara na meia-noite, a ordem manual caindo sempre na diária corrente, e a idade do carry em dias de negócio. **3 deles ficam VERMELHOS no código anterior** (verificado revertendo o fix) — inclusive o do carry. Suíte de `scheduler` e `api`, `go vet`, `tsc` e `npm run lint` verdes. |
| ✅ | ~~**RUNNING amarelo + row da sidebar SELECIONA de verdade**~~ | **Feito (2026-07-31, dois incômodos reportados pelo usuário.)** **(1) Status RUNNING** — o card lia `RUN` (o drawer já lia `RUNNING`; a inconsistência era do card) e pintava de **azul/ciano**. Agora lê `RUNNING` e é **amarelo**. ⚠️ O token `--v2-status-running` era reusado como "azul de destaque" fora do status — severidade **info** do AlertsPanel, badge de environment do AgentsManager, número e badge `~update` do CodeModeView, valor no ControlMPanel — que virariam amarelos junto, e "info" passaria a se ler como "warning". Por isso o azul antigo de CADA tema foi preservado num token novo **`--v2-accent-info`** e esses 4 arquivos foram repontados; só o status mudou de cor. Amarelo por família de tema: **`#facc15`** nos 13 escuros (contraste 11,9–12,9 sobre a surface) e **`#8a6a00`** nos 4 claros (4,5–4,8, AA — o `#facc15` dá 1,45 sobre branco, ilegível). **(2) Seleção pela sidebar** — clicar uma row centrava a câmera e abria o drawer mas **não** alimentava o `selectedIds` (fonte única do halo neon e do que a BulkActionBar opera): o card não acendia e Shift/Ctrl na lista não montava seleção múltipla, deixando o **bulk delete inalcançável pela sidebar**. `onSelect` passou a carregar o flag `additive` e o `handleSidebarSelect` aplica a MESMA semântica do `onNodeClick` (simples troca · Shift/Ctrl alterna). **Drive-by:** `MonitoringSidebarV2.tsx` tinha um **byte NUL cru** numa chave de cache (`${folder}\0${pg}`), o que fazia toda ferramenta tratar o arquivo como binário (grep incluído); virou o escape ` `, mesmo valor de string. **Validado ao vivo** (server real + SERVER-AGENT + 4 jobs HTTP de 2 min): label `RUNNING` renderizando `rgb(250,204,21)`; **17 temas varridos no DOM** com pior contraste **4,51** e `--v2-accent-info` presente em todos; clique simples → 1 selecionado, Shift/Ctrl → 3, Ctrl no já-selecionado → remove, clique no canvas sem regressão; e o objetivo final provado ponta a ponta — selecionar 3 pela sidebar → `Hold all` → `Delete all` → instances sumiram. `tsc`, `npm run lint`, `npm run build`, suíte Go de server e agent: verdes. |
| ✅ | ~~**`GET /api/variables` devolvia valor em claro pra qualquer logado**~~ | **Feito (2026-07-31, manutenção — piso).** O `PUT` e o `DELETE` de variável sempre exigiram admin; o **`GET` não exigia nada** e devolvia `vs.List()` cru — viewer incluído lia o conteúdo de qualquer global, inclusive uma que guardasse credencial. Assimetria era descuido, não decisão: `listAgentTokens` já expõe só `substr(token,1,8)` **com** `requireAdmin`, e `settings.go` mascara as chaves de `secretSettingKeys`. Agora o valor sai só para admin; o resto recebe **nome/updatedAt/updatedBy + `••••••`**, que é o que basta pra escrever `%%NOME` num job. Máscara é marcador **fixo** de propósito — comprimento variável vazaria o tamanho do segredo. 2 testes (admin vê · operator/viewer não · contexto sem usuário mascara). Front não mudou: quem não é admin já levava 403 no `PUT`. **Este item entrou no piso pelo critério acrescentado um dia antes** ("falha de segurança no código próprio"); com o piso original — só CVE de dependência — teria ficado no backlog congelado. |
| ✅ | ~~**29 CVEs que estavam invisíveis: varredura zerada (14 críticos)**~~ | **Feito (2026-07-30, manutenção — piso).** Assim que os alertas foram ligados (linha abaixo), a varredura acusou **29 alertas abertos, 14 CRÍTICOS** — todos existiam antes e ninguém via. Distribuição: `golang.org/x/crypto` em **server E agent** (7 críticos cada, + high/medium), `google.golang.org/grpc` (high, indireto), `github.com/go-chi/chi/v5` (medium — o mesmo pacote do GHSA do RealIP), e 4 no `app` (`brace-expansion` ×2, `postcss`, `js-yaml`). Corrigido: **Go** — `x/crypto` 0.51.0→**0.52.0** no server e **0.41.0**→0.52.0 no agent (o agent estava 11 minors atrás), `grpc` 1.81.1→**1.82.1**, `chi` 5.1.0→**5.3.1** (que era o bump do PR #4, agora incorporado). **npm** — a raiz das 4 era o `minimatch@3` que o **eslint 9** arrasta; `eslint` 9.39.4→**^10.8.0** zerou as quatro de uma vez, sem migração de config. ⚠️ **Caminho que NÃO deu certo, registrado pra ninguém repetir:** pinar `brace-expansion` em `^5.0.9` via `overrides` parece resolver e **quebra o lint** — o `minimatch@3` usa a API 1.x e o eslint morre com `Oops! Something went wrong!`. As duas linhas do pacote têm correção separada (1.1.16 e 5.0.8), então override único é armadilha; o `overrides` aninhado funcionava mas virou desnecessário com o eslint 10, e foi descartado em favor do diff de **uma linha**. Validado: `go build`+`staticcheck`+suíte verdes em server e agent, **cross-compile `GOOS=linux` nos dois**, `npm audit` em **0 vulnerabilities**, `npm run lint` e `npm run build` limpos. |
| ✅ | ~~**`middleware.RealIP` fora: IP do audit deixa de ser forjável por header**~~ | **Feito (2026-07-30, manutenção — piso).** O lote mensal do Dependabot (PR #4, chi 5.1.0→5.3.1) deixou a CI vermelha não por bump quebrado, mas porque o chi **deprecou `middleware.RealIP` citando GHSA-3fxj-6jh8-hvhx · GHSA-rjr7-jggh-pgcp · GHSA-9g5q-2w5x-hmxf** — e o staticcheck (gate) barrou o SA1019. O middleware confiava em `X-Forwarded-For`/`X-Real-IP`/`True-Client-IP` viessem de ONDE viessem, e pegava a entrada **mais à esquerda** do XFF, que é justamente a que o cliente escreve. Como `clientIP()` lia o `RemoteAddr` que ele reescrevia, **qualquer um forjava a origem das tentativas de login no audit/SIEM** mandando um header. Dimensionado ANTES de consertar: `RemoteAddr` não é consumido por autorização nem por rate limit (grep — o único consumidor é o `clientIP`), então era **corrupção da trilha de auditoria, não escalada de privilégio**. Substituído por `realip.go`: header só vale se o **peer TCP for proxy confiável** (`-trusted-proxies` / `REGENTE_TRUSTED_PROXIES`, default **loopback**, que é a topologia do `deploy/vps` — nginx em 127.0.0.1), varredura do XFF da **direita pra esquerda** parando no primeiro salto não-confiável, e CIDR inválido **derruba o boot** em vez de virar default silencioso. O IP resolvido vai pro **contexto**: o `RemoteAddr` para de mentir, que era o que tornava o bug invisível. 5 testes cobrindo o caminho de ataque (header de peer não-confiável ignorado nos dois headers, XFF direita→esquerda, fallback no peer, CIDR inválido). Verificado com o chi **5.3.1 do PR #4** aplicado localmente: `staticcheck` limpo e suíte do server inteira verde → o PR destrava com um rebase. |
| ✅ | ~~**Dependabot: alertas de segurança estavam DESLIGADOS**~~ | **Feito (2026-07-30, manutenção — piso).** O §🧰 Modo manutenção afirma que "patch de segurança chega fora do calendário pelo *Dependabot security updates*" — e esse caminho **não existia**: `GET repos/Dr0nj/regente/vulnerability-alerts` respondia **404** (204 = ligado) e a API de alerts dizia `Dependabot alerts are disabled for this repository`. O `dependabot.yml` commitado em `397e097` cobre só **version updates** (o lote mensal); alerta de segurança é outro switch. Sem ele, o único CVE visível era o que calhasse de vir no lote do mês — que é literalmente como o GHSA do chi (linha acima) apareceu: por acidente. Ligados os dois: `vulnerability-alerts` (agora 204) e `automated-security-fixes` (`{"enabled":true,"paused":false}`). 0 alerta aberto na varredura inicial. |
| ✅ | ~~**Selo de condição da edge acompanha o tema**~~ | **Feito (2026-07-29, reporte do usuário: nos temas claros os marcadores das dependências viram "borrões escuros" sobre o canvas).** Os selos ✓/✗ desenhados em cima das linhas tracejadas do canvas do Monitoring nasciam de hex CHUMBADO em `edgeStyleForState` (`#052e19` verde-escuro, `#450a0a` vermelho-escuro, `#1c1917` neutro) — calibrados pro fundo preto, viravam quadrado quase preto nos 4 temas claros. Agora saem de `--v2-edge-{ok,blocked,idle}[-label\|-bg]`, DERIVADOS por `color-mix()` dos `--v2-status-*` + fundo: tema novo herda o selo certo de graça, sem repetir 3 hex tema a tema (seriam 51 linhas). Os claros reabrem SÓ esses tokens num bloco único — diluir status num canvas claro não dá contraste pra um glifo de 9px, então lá o selo INVERTE (tint pálido do status + glifo escurecido). É o mesmo padrão dos `--color-*`: tema claro tem de sobrescrever os dois sistemas. **GOTCHA que quase virou um bug fantasma:** `fill` de SVG resolve `var()`/`color-mix()` normalmente, mas `getComputedStyle().fill` devolve `color(srgb 0..1)` e não `rgb(0..255)` — o primeiro probe assumiu `rgb`, leu `#000000` em todo tema e "provou" que o `color-mix` não tinha pegado. Validado ao vivo com `regente dev daily` (workspace demo: extract→transform→publish ligados por condição, demo-mode fecha OK → edges verdes): tokens lidos do DOM nos **17 temas**, contraste glifo/selo **4,4–11,6:1** (claros 7,7–8,8:1). `.react-flow__edge-path` também saiu do `#262626` chumbado. `tsc` e `npm run lint` limpos. |
| ✅ | ~~**Versão do build no rodapé da UI (VL-10)**~~ | **Feito (2026-07-28, pedido do usuário "coloca uma versão no Regente na UI, refletindo o release, pra gente saber se realmente atualizou, de preferência no rodapé").** Fecha o par com o VL-9: o instalador prova a troca **no momento** do upgrade; isto prova **depois**, a qualquer hora, sem SSH na caixa. `var version` no `main.go` injetada por `-ldflags "-X main.version=<tag>"` no `release.yml` (build do código-fonte fica **`dev`** — honesto, não há release por trás). Três superfícies: log de boot, **`regente-server -version`** (responde ANTES de abrir banco/workspace/porta, então roda numa máquina com o serviço já de pé) e **`GET /api/version`**, que é o que o rodapé lê. O endpoint fica **atrás da autenticação** de propósito: entregar a versão exata a um anônimo é entregar a lista de CVEs aplicáveis junto, e o `/health` público não precisa disso. **GOTCHA que só o browser pegou:** buscar no mount devolvia vazio — o `V2Preview` monta com a tela de login por cima e todo `/api` responde 401 a quem ainda não entrou; o efeito passou a depender de um **booleano derivado** do estado de auth (`me` troca de identidade a cada refetch e re-dispararia o efeito à toa). Validado ao vivo (server local com `-X main.version=v9.9.9-local` → rodapé `build v9.9.9-local`, lido do DOM) e no smoke, que builda com `smoke-test` e prova a cadeia inteira: ldflags → binário → `/api/version` → `-version` batendo com a API. `tsc` e `npm run lint` limpos. |
| ✅ | ~~**Reinstalar por cima não atualizava nada (VL-9)**~~ | **Feito (2026-07-28, pergunta do usuário "só preciso usar esse comando pra atualizar o meu servidor publicado?").** A resposta honesta era **não** — e o furo era do produto: o installer terminava em `systemctl enable --now`, e o `start` de uma unit **já ativa é no-op**. O binário novo ia pro disco e o **processo antigo continuava rodando**: reinstalava, tudo dizia "ok", nada mudava. Escapou porque o smoke sempre instalava em máquina limpa, nunca **por cima**. Agora o installer detecta o serviço vivo antes de tocar em qualquer coisa (guarda o `MainPID`), **restarta**, e PROVA no output: `UPGRADED in place` + `Process replaced: PID a -> b`; se o PID não mudar, avisa e manda restartar. Saída de upgrade passou a ser um resumo do que foi **preservado × substituído** em vez dos "próximos passos" de instalação nova. README com a seção **Upgrading a running installation** (tabela mantido × trocado, migrações rodam no boot, agentes são binários separados que se atualizam sozinhos, e zero-downtime só existe com N nós + Postgres — no single-box a resposta honesta é um restart de segundos). Smoke reinstala por cima e trava as 6 asserções (upgrade reconhecido · PID trocado · health 200 · `server.env` intacto · banco preservado · `deploy/vps` ainda instalado) — verde, PID 299 → 588. |
| ✅ | ~~**Primeira instalação REAL num VPS público: 8 furos de doc/UX, todos FORA da fronteira do smoke (VL-1..VL-8)**~~ | **Feito (2026-07-28, pedido do usuário "aplica todas as melhorias" depois de subir o Regente num VPS pago com domínio próprio).** Detalhe completo em §📦 Self-hosting em VPS (V-LIVE). Resumo: **a instalação passou limpa — tudo que quebrou estava fora do que o `smoke-install.sh` cobria** (borda nginx/TLS/DNS, entrada COLADA no terminal, primeiro dia de operação). Os quatro que quebram o usuário: **(1)** `deploy/vps` não existia na máquina, e o passo 2 do próprio `deploy/vps/README.md` mandava copiar de lá — o one-liner baixa o bundle num `mktemp -d` com `trap rm`, e o bundle nem levava a pasta; agora `release.yml` empacota e o installer instala em `/var/lib/regente/deploy/vps`. **(2)** **bracketed paste** corrompia o PAT (`\e[200~…` num `read -rsp` silencioso), o systemd descartava a linha inteira do EnvironmentFile e o operador recebia `Repository not found`, que parece permissão do GitHub — `configure.sh` desliga o modo, sanitiza tudo (`clean()`) e `set_env` recusa caractere de controle. **(3)** o erro de GitOps não separava "sem token" de "sem permissão" (`authHint()`). **(4)** a **daily com ZERO definitions carimbava o dia**: rodou antes do GitOps conectar, criou 0 e travou a data — "instalei e subiu sem job nenhum"; agora não marca, loga 1× por data e o próximo tick materializa, com o **carry-over preservado** e os GCs saindo antes pra não rodarem a cada tick. Mais: **(5)** o instalador deixou de recomendar 8080 em HTTP claro (túnel SSH primeiro, `ufw allow OpenSSH` na mesma linha do `enable`), **(6)** o IP impresso passou a ser o **público** (era o primeiro de `hostname -I` — com Docker na caixa, a `docker0`), **(7)** doc com verificação de DNS **antes** do certbot, `REGENTE_ADDR=127.0.0.1` como passo numerado e a tabela **Git × banco** no README raiz, e **(8)** o smoke ganhou a seção da **borda** (nginx real no container, Host forjado, 7 asserções). De brinde, a checagem final do `configure.sh` casava com `*'"error"'*` — chave que vem **sempre** no JSON — e diria "GitOps NOT connected" até no caminho feliz. Validado com `scripts/smoke-install.sh --build` verde de ponta a ponta + suíte do server, `go vet` e staticcheck limpos. |
| ✅ | ~~**Repo público sem `LICENSE` — ninguém podia usar legalmente**~~ | **Feito (2026-07-28, `4109d74`, achado numa comparação Regente × n8n a pedido do usuário).** Não era item de backlog: o repo **nunca teve `LICENSE`**, e sem licença o direito autoral padrão vale integral — "todos os direitos reservados". Qualquer um podia **ler**, ninguém podia legalmente **usar, modificar ou redistribuir**, e jurídico de banco/seguradora (o público-alvo declarado) barra dependência sem licença antes de qualquer POC. Era o único bug de *produto* que sobrava com todas as trilhas técnicas fechadas. **Escolha: Apache 2.0** (e não MIT) pela **concessão explícita de patente** e pela **cláusula de marca §6** — é a norma do ecossistema Go/infra (Kubernetes, Prometheus) e passa em revisão jurídica corporativa sem discussão; copyleft (AGPL) foi descartado porque espanta adoção corporativa, que é exatamente o gargalo do projeto. Como o autor é **único** detentor dos direitos, relicenciar versões futuras / dual-license continua possível. Entregue: `LICENSE` com o texto **canônico baixado de apache.org** (202 linhas, copyright preenchido no apêndice) · `NOTICE` (copyright + ressalva de que a licença **não** concede nome/logo + a nota de marcas de terceiros que estava solta no rodapé do README) · README com seção *License*, item na navegação e badge · `app/package.json` com `"license"` corrigido de **`"ISC"`** (default que o `npm init` deixou) pra `Apache-2.0`, e de quebra a boilerplate do template do Vite que sobrava em `description`/`author` e o `main` apontando pro `eslint.config.js` (pacote é `private`, nada resolvia esse campo). `docs/site` regenerado — os links relativos pra `LICENSE`/`NOTICE` viram URL absoluta do GitHub via `repoLink`, porque não são páginas publicadas. `go test ./cmd/docsite/...` verde. |
| ✅ | ~~**Auditoria de doc × código: o "Try it in 5 minutes" do README não funcionava, e o site de docs publicava 404**~~ | **Feito (2026-07-28, pedido do usuário "faz uma auditoria completa no regente, principalmente nos readme e docs explicativos do github para com o código" → "fix everything").** A auditoria RODOU os comandos em vez de só ler. **(1) O primeiro comando do README morria:** `go run ./cmd/regente dev daily` sai com `workspace ./workspace has no definitions/` num clone recém-baixado — o repo não versiona workspace (`/server/workspace/` é gitignored, `git ls-files` confirma zero arquivos) — e, mesmo com workspace, `GET /` devolvia **404**: o `dev` só serve SPA com `-spa-dir` e não há SPA embutida no binário, então o "abra a URL e logue com admin/admin" era falso. Agora o `regente dev` **escreve um workspace de DEMONSTRAÇÃO** (4 jobs: cadeia extract→transform→publish ligada por condições + um HTTP solto) quando não recebe `-workspace`, **acha a UI buildada sozinho** (`app/dist` em 3 níveis, mesmo truque do install-linux.sh) e o resumo do boot diz o que está no ar — incluindo como buildar a UI quando ela não existe. README refeito com o passo do `npm run build` e a saída honesta pra quem não tem Node. Teste novo `TestDemoWorkspace_IsValidAndMaterializes` trava o dialeto (parse ESTRITO + `ValidateDefinition` + daily simulada com os 4 elegíveis). **(2) O site de docs publicava link quebrado em 6 das 13 páginas** (a index sozinha tinha 8: `deploy/vps/README.md`, `server/deploy`, `docs/roadmap.md`, o workflow…): `rewriteLinks` só reescrevia alvo que virou página e deixava o resto como caminho relativo do repo — 404 no Pages E no `docs/site/` aberto do disco (`https://dr0nj.github.io/regente/deploy/vps/README.md` → 404, verificado ao vivo). Agora alvo não-publicado vira **URL absoluta do GitHub** (`blob` p/ arquivo, `tree` p/ diretório) e o invariante tem teste (`TestBuild_NenhumaHrefRelativaQuebrada`). **(3) Doc × código reconciliado:** `server/deploy/README.md` ainda dava `…/regente-workspace.git` como default de `REGENTE_GIT_SOURCE` e usava o repo do lab no exemplo Windows (resíduo do VA-4); `deploy/demo/README.md` descrevia o GitOps hardcoded que virou `-GitRepo owner/name` (sem ele a demo é offline); `docs/mcp.md` descrevia hold/release/pause/resume no modelo PRÉ-hold-geral ("WAITING→HELD", "→WAITING") em vez do congelamento do status original; `docs/operations.md` dizia que o tracker de quotas é todo em memória (as capacidades PERSISTEM desde o schemaV20). **(4) `CLAUDE.md` reescrito** — CI descrita sem staticcheck/lint/docsite/release-a-cada-push, aviso obsoleto de "2 lints pré-existentes em V2Preview" (a catraca RH-4 deixou tudo em ZERO e as 4 regras em `error`), regra de idioma ausente, sem ponteiro pro roadmap/conditions-events como fontes da verdade, agent "single main.go" (13 jobTypes), 4 temas (17). **(5) Toolchain:** `go.work` pedia `go 1.26.2` (nasceu do `go work init` da máquina do dev) enquanto os módulos e a CI dizem 1.25 — todo job Go baixava toolchain novo em silêncio e `GOTOOLCHAIN=local` quebrava; alinhado em `1.25.0`. **(6) i18n:** `server.env.example` (o arquivo que o operador copia pra `/etc/regente/`) estava 100% em pt-BR, com uma linha corrompida ("têm default são") — traduzido; comentário do `sandbox-agent.sh` mandava pro menu "Agentes → Criar token" que não existe mais em inglês. **(7) Números do case study** recontados: ~44k Go/427 testes/97 arquivos → **~47k Go (46 879) · 456 funções de teste em 102 arquivos** (PT, EN e os 4 rascunhos do LinkedIn). Gates verdes: `go test ./server/...`, agent, staticcheck, `npm run lint`, docsite regenerado. |
| ✅ | ~~**Migração com repo POPULADO validada + release a cada push na main (VA-10/VA-11)**~~ | **Feito (2026-07-28, commits `9a6a273`, `00e3fc1` e `b183ea8`).** Detalhe completo em §📦 Self-hosting em VPS (VA-10 e VA-11): máquina nova apontada pra um repo que já tem jobs (a daily materializa, os jobs rodam), troca de repo A→B, branch `master`, mensagem acionável quando disco E repositório têm conteúdo; e a política de release — **todo push na `main` publica**, com `scripts/smoke-install.sh` (instalação num systemd real, em container) como portão, `[no release]` no ASSUNTO do commit para pular. Primeira auto-release: **v0.2.2**. (Esta linha estava faltando: os dois entraram no §Entregue sem passar pelo changelog.) |
| ✅ | ~~**Instalação validada num VPS de mentira (container systemd) contra a release publicada — e 2 bugs de recuperação corrigidos (VA-9)**~~ | **Feito (2026-07-27, pedido do usuário "consegue seguir e testar em docker?").** Container `jrei/systemd-ubuntu:22.04` (`--privileged --cgroupns=host`, systemd de verdade, porta publicada) fazendo de VPS: rodei **o comando do README**, baixando a **release v0.2.0 do GitHub**, sem preparar nada. **Funcionou:** bundle baixado, UI single-origin instalada, unit `enabled`+`active`, `Health: ok` impresso pelo próprio installer, próximos passos com o IP real. Modo **offline por default** confirmado no log (`gitops=off`) — nenhum vestígio do repo do lab — e o aviso de `REGENTE_TOKEN=change-me` apareceu. `regente-configure` rodado num **pty** (`script -qec`): rejeitou uma URL colada e re-perguntou, aceitou `owner/name`, gerou token forte. **A validação achou o que a suíte não pegava:** com o repo errado, o serviço fica **`active`, `NRestarts=0`** e o retry roda em background (o binário da **v0.1.0**, mesma config, sai com **exit 1** — o crash-loop que o VA-5 matou) — **mas** o clone que falha no TRANSPORTE (HTTPS/credencial) deixa um **`.git` parcial** no workspace, e daí todo `EnsureClone` cai no ramo `IsRepo`: a instalação **nunca mais se recuperava**, nem com a config corrigida. Pior, nesse estado (zero commits, HEAD em `master`) o caminho "remote vazio → publica o workspace local" empurrava **nada** — **go-git não erra ao dar push de uma branch inexistente** — e o `fetch` seguinte reclamava `remote repository is empty` num loop infinito (foi exatamente o que apareceu no container: 3 retries iguais). **Correções:** falha de clone agora **limpa o workspace** (só se chega ali com ele vazio, então é seguro); com `.git` sem commit na branch alvo o caminho é o **bootstrap** (init+scaffold+commit+push), não o push vazio; e `pushLocked` **falha explicitamente** quando não há ref local para enviar, em vez de fingir sucesso. **Provado no container**: instalei o binário corrigido por cima (upgrade in-place) e o estado quebrado **se recuperou sozinho no primeiro boot** (`remote is empty and the local clone has no commit on main — bootstrapping` → `ready: main@c3dd47b`), com `.gitignore`/`README.md`/`definitions/.gitkeep` publicados no repo. **Resto do circuito validado**: `docker restart` (= reboot da máquina) → serviço sobe sozinho, workspace clonado, DB (286 KB) e UI intactos, `/api/git/status` sem erro; `install-agent.sh` da release recebendo **`http://127.0.0.1:8080`** (o endereço da UI, o erro típico) gravou `ws://127.0.0.1:8080/ws/agent`, token em `/etc/regente/agent.env` **0600** e zero token no `ExecStart`, agente **online** na frota; e o circuito completo **jobs-as-code**: YAML commitado no repo de workspace → `git/sync` → `Order Force` → **o agente executou de verdade** (status **OK**, `exitCode 0`, output `instalado pelo release e rodando de verdade`). Ainda: `regente-configure` morria no EOF do stdin (`set -e`) depois de gravar a config e antes de avisar do restart — `read … \|\| true` + aviso de restart sempre impresso. **2 testes novos** (`TestEnsureClone_FailedClone_DoesNotPoisonTheWorkspace`, `TestEnsureClone_HalfInitializedRepo_EmptyRemote_Bootstraps` — este VERMELHO no código anterior). Gates verdes. **Nota honesta:** o bare local criado por `git init --bare` nasce com HEAD em `master` e o server publica `main`, então um `git clone` dele avisa "remote HEAD refers to nonexistent ref" — no GitHub isso não acontece (push numa base vazia ajusta o default branch); é limitação do protocolo, não dá pra mexer no HEAD remoto por push. |
| ✅ | ~~**Instalar sendo leigo: release quebrada, install sem UI, workspace do lab como default e boot fatal (VA-1..VA-8)**~~ | **Feito (2026-07-27, pedido do usuário "avalia o Regente e o README principal e me diz se com as info que estão lá eu consigo instalar de forma fácil sendo leigo em um servidor" → "quero que você acerte todos os problemas e aplique as melhorias").** A auditoria testou os comandos do README de verdade e o veredito foi **não**. **(1) A release era o bloqueio real:** a última era a **v0.1.0 (267 commits atrás)** e trazia 6 assets — `install.sh`, `install-agent.sh`, `install-agent-windows.ps1` e os bundles `regente-server_linux_<arch>.tar.gz` **davam 404**, ou seja, TODO o caminho "from a release (no toolchain needed)" (opções 1 e 2 + agentes Linux/macOS/Windows) estava morto. Causa provável: os **5 jobs da matriz chamavam `softprops/action-gh-release` em PARALELO contra a MESMA release**. `release.yml` reestruturado — cada alvo sobe `artifacts`, e um job **`publish` único** baixa tudo (`merge-multiple`), anexa os scripts, **verifica a lista completa de 15 arquivos e FALHA antes de publicar** se faltar algum, gera `SHA256SUMS` e publica de uma vez; `workflow_dispatch` com input `tag` permite republicar uma tag existente. Cross-compile dos 5 alvos (server+agent) validado localmente. **(2) Do código-fonte, a opção "server + UI" instalava API-only em silêncio:** `install-linux.sh` procurava a SPA só em `$HERE/../app/dist` — que é o layout do BUNDLE (`<bundle>/app/dist`); no checkout o app está na RAIZ (`$HERE/../../app/dist`), então o script avisava e seguia sem UI. Agora procura nos dois layouts, aceita `SPA_DIR` explícito e o aviso ensina as duas saídas. **(3) O workspace do LAB era default de fábrica:** `-git-source=https://github.com/Dr0nj/regente-workspace.git` e `-github-repo=Dr0nj/regente-workspace` estavam **compilados no binário** (`main.go`), além de `server.env.example`, `configure.sh` e `host-demo.ps1` — e esse repo responde **404** pra qualquer outra pessoa. Como **o repo é diferente em cada instalação**, o default virou **vazio = modo offline**; `regente-configure` pergunta, valida `owner/name` (rejeita URL colada) e aceita vazio, comentando as chaves; `install-windows.ps1` e a demo idem. **(4) Repo vazio, o caso NORMAL de instalação nova, era erro:** `EnsureClone` agora trata `transport.ErrEmptyRemoteRepository` fazendo o **bootstrap** — `PlainInit` + remote + HEAD na branch pedida + scaffold (`definitions/.gitkeep`, `.gitignore` com os artefatos SQLite, `README.md`) + commit + push —, **adota** um workspace que já tem conteúdo quando o remote está vazio (migração offline→GitOps sem perder nada) e, quando a branch pedida não existe no remote, **segue a default do repositório** avisando (repo com `master`), em vez de falhar com "reference not found". A proteção contra clobber continua valendo quando o remote TEM conteúdo. **(5) Boot fatal virava crash-loop:** `log.Fatalf("[git] EnsureClone failed")` + `Restart=always` = serviço reiniciando pra sempre e **operador sem UI justamente onde arrumaria a config**. Agora o server sobe, loga o motivo, expõe `error` no `/api/git/status` (campo novo, também no tipo `GitStatus` do SPA) e no **badge git** (estado `⚠ not connected` com o motivo + o que fazer no tooltip), e uma goroutine tenta de novo com backoff 15s→5min; a daily é pulada até conectar (comportamento que já existia). `-github-repo` malformado também deixou de ser fatal. **(6) Bug que só a validação AO VIVO pegou:** com o clone falhando, o próprio server cria `<workspace>/definitions` logo depois — e o guard "not a git repo and not empty" passava a barrar **todas** as tentativas seguintes, então o retry **nunca** recuperava (só `rm -rf` manual). `IsEmpty` passou a ignorar diretórios vazios (`WalkDir` procurando o primeiro ARQUIVO). **(7) UX dos instaladores:** `install-linux.sh` faz health check em `127.0.0.1:<porta>/health` e imprime os próximos passos **na ordem** — `regente-configure` → restart → **abrir a porta no firewall** (ufw/firewalld + o lembrete do security group da nuvem, que faltava por completo) → URL com o IP real; os instaladores de agente **normalizam a URL** (`http://host:8080` → `ws://host:8080/ws/agent`, o erro mais comum de quem cola o endereço da UI), passaram a guardar o token em **`EnvironmentFile` 0600 / `EnvironmentVariables` do plist 0600** em vez da linha de comando (era legível por qualquer usuário via `ps`) e conferem se o serviço ficou de pé, imprimindo o log se não; `configure.sh` consulta o `/api/git/status` depois do restart e diz se o GitOps conectou. **(8) README:** seção "Before you start" (máquina, porta nos DOIS firewalls, criar o repo vazio + PAT com o escopo exato), o modelo de workspace **por instalação** e a persistência em `/var/lib/regente/workspace`, "Your first job" em 4 passos, tabela de troubleshooting e a correção de que só `server/deploy` e `agent/deploy` têm `install-windows.ps1` (o `deploy/` da raiz não tem). Ainda: aviso de segurança no boot quando `REGENTE_TOKEN` continua `change-me`/`dev-token`, e uma string PT que sobrou na UI (`nenhum job com esse filtro`) traduzida. **Testes:** 6 novos em `gitops_bootstrap_test.go` (bootstrap de remote vazio + idempotência, adoção do workspace, recusa com remote populado, **recuperação depois do boot falho**, fallback de branch, erro registrado no status). **Validado AO VIVO:** server real com repo inexistente → **sobe**, `/api/git/status` traz `error: git clone: authentication required: Repository not found.`, daily pulada, badge `⚠ not connected` na UI (verificado no browser); server real contra um bare VAZIO → bootstrap + push (`.gitignore`, `README.md`, `definitions/.gitkeep` no remote) → `daily: synced workspace to 0cf48cf`. Gates verdes: `scripts/verify.sh`, staticcheck (server+agent), `tsc`+`npm run lint`, docs/site regenerado. |
| ✅ | ~~**Documentação pública em inglês + site estático com a referência de API (I18N-6/7)**~~ | **Feito (2026-07-27, pedido do usuário "docsite, o swagger, os readmes... e o readme principal tem que ser auditado; e os docs precisam ser encapsulados de forma que alguém clique no readme e abra sem subir os servidores").** O produto já falava inglês desde a I18N-1..5, mas a DOC não. **Auditoria, não só tradução:** o README raiz foi reescrito em inglês simples para quem nunca usou um orquestrador (conceito em 4 frases, "try it in 5 minutes" com `regente dev`, capacidades reagrupadas por tema) e passou a cobrir TODAS as formas de instalar que existem de fato — server headless (`WITH_UI=0`), server+UI single-origin, server+agente local, agentes remotos (Linux/macOS/Windows, release E código-fonte), VPS com nginx+TLS, Docker/Knative, demo com túnel e o `importctm`. Os READMEs de componente estavam ERRADOS além de em português: o do server dizia Go 1.23, só SQLite e caminhos `projects/Regente/`; o do agent listava 3 executores dos 14. Traduzidos também `deploy/`, `deploy/vps/`, `deploy/demo/`, `server/deploy/`, `cmd/regente` e `cmd/importctm`, mais os docs publicados (`conditions-events`, `dr-backup`, `slos`, `mcp`) com dois RENOMES — `operacao.md`→`operations.md` e `arquitetura-futuro.md`→`architecture-future.md` — e todas as referências reescritas em código, docs e workflows. Corrigida de passagem uma contradição no `conditions-events`: o rótulo da aresta OR no canvas é **"OR"**, não "OU" (o doc dizia os dois). **Este roadmap fica em pt-BR e FORA do site** (decisão do usuário: "pode deixar o roadmap como doc nossa") — `skipDoc` no docsite exclui também linkedin-post, case-study PT (a `.en` é publicada) e os planos internos. **Empacotamento:** `docs/site/` saiu do `.gitignore` e virou **build VERSIONADO** (clonar/baixar e abrir o `index.html` basta — páginas self-contained, CSS inline), com passo novo no CI (`docs site up to date`) que regenera e FALHA se o commitado defasar; o docsite passou a emitir a **referência de API** (`api.html`) = o MESMO viewer do `/api-docs` (`api.OpenAPIAssets()`) com a spec **INJETADA** num `<script type=application/json>` — `fetch` é bloqueado em `file://` e num static host não há API atrás da página — e o viewer detecta o node injetado pra esconder Try-it e campo de token; `openapi.yaml`/`.json` vão junto. **Publicado no GitHub Pages** (`.github/workflows/pages.yml`, repo tornado público pelo usuário): **https://dr0nj.github.io/regente/** e `/api.html`, republicado a cada push na main que toque doc. **GOTCHA que só a validação AO VIVO pegou:** chamar `render()` síncrono no modo estático estourava `ReferenceError: Cannot access 'opSeq' before initialization` (temporal dead zone — o `render()` usa bindings `let` declarados mais abaixo no mesmo `<script>`; o caminho do fetch nunca viu porque roda async) → `queueMicrotask`. **O teste Go NÃO pega isso** (valida HTML/JSON, não execução): verificado abrindo o `file://` no browser e contando os cards — 28 endpoints, 0 Try-it, link de volta OK; depois reconferido na URL pública. 4 testes novos no docsite (site completo, skip de doc interno, referência de API estática, repo vazio). CI verde (server+agent build/vet/**staticcheck**/test · app build+lint · docs site up to date). |
| ✅ | ~~CI vermelho: flake `TempDir RemoveAll ... directory not empty` no `TestAction_RunJob`~~ | **Feito (2026-07-27):** o job `server` do CI falhou não-deterministicamente no run 30138959766 (commit `d32d1ab`, **docs-only** — não era regressão; passou no re-run) com `TempDir RemoveAll cleanup: unlinkat /tmp/TestAction_RunJob.../001: directory not empty` + `[scheduler] emitEvent cleanup-FORCE-.../started: sql: database is closed`. **Recorrência do tempdir flake (27ad8b9, 2026-07-04) por uma porta que sobrou.** Raiz: o `ForceOrder` despachava com **`go s.startInstance(id, *def)` SOLTA** — o rastreio existia só DENTRO do `startInstance` (`wg.Add(1)` na hora de montar o dispatch), e **`Add` depois do `go` é tarde demais**: o `wg.Wait()` do `Stop()` vê o contador em zero e retorna antes da goroutine sequer começar. O claim (`UPDATE`→RUNNING), o evento `started` e — no DemoMode dos testes — o `submitted` + o mock-finish de 1s caíam então depois do `db.Close()`, com o journal do SQLite recriado no diretório que o `RemoveAll` estava apagando. Caminho exercitado pelo teste: ação On/Do **`run-job` → `ForceOrder` → dispatch**. Fix: helper **`spawnTracked(what, fn)`** no scheduler — `wg.Add` no stack do **CHAMADOR** (antes do `go`, que é o que dá o happens-before com o `Wait`), `Done`+recover dentro, e **no-op se o `Stop()` já foi pedido** (`stopping()`: não spawna goroutine que só nasceria pra morrer no primeiro `sleepOrStop`; em produção o `Stop` só roda no shutdown, depois do `srv.Shutdown` — não abrir trabalho novo ali é o comportamento correto). `ForceOrder` e o backoff de retry passaram a usá-lo. **Dois testes novos** (`forcerun_test.go`), ambos VERMELHOS no código antigo: `TestForceOrder_StopWaitsForDispatch` (bus que trava no broadcast do RUNNING — a última chamada da parte síncrona ANTES do `wg.Add` interno, exatamente a janela do vazamento — e prova que o `Stop()` não retorna com o dispatch em voo) e `TestForceOrder_AfterStop_DoesNotDispatch` (depois do `Stop` a ordem forçada nasce WAITING e nenhum `started` é emitido). **Auditoria do resto:** todo teste do pacote `scheduler` nasce do `newTestScheduler` (o único `New()` de teste), que já registra `t.Cleanup(s.Stop)` — sem outro buraco lá; no pacote `api` a mesma classe aparecia **INVERTIDA**: `wow_test`/`differentials2_test` registravam `t.Cleanup(sched.Stop)` **antes** do cleanup que fecha o DB e `t.Cleanup` é LIFO, então o `Close` rodava primeiro e o `Stop` não protegia nada — e o `TestSelfService_GateByOptIn` chega no `ForceOrder` com DemoMode ligado; ordem corrigida nos dois + `sched.Stop()` no `query_test`. **Validação:** `-run TestAction_RunJob -count=20` verde, pacote `scheduler -count=3` verde, suíte do server `-count=1` verde, `GOOS=linux go vet ./...` e staticcheck limpos (`-race` não roda no dev Windows — sem gcc). |
| ✅ | ~~**Produto 100% em inglês — SPA, server, CLI, agente, contrato OpenAPI e scripts de instalação (I18N-1..5)**~~ | **Feito (2026-07-24, pedido do usuário "o Regente mistura inglês e português; deixa ele todo em inglês").** O produto falava as duas línguas ao mesmo tempo — aba "Condições" ao lado de "Schedule", erro de validação em pt-BR num contrato OpenAPI de título português, help do CLI misturado. **Regra adotada:** tudo que o **usuário** lê é inglês; tudo que o **desenvolvedor** lê (comentário de código, mensagem de commit, docs do repo) segue em pt-BR — a convenção do CLAUDE.md não muda. **I18N-1 (SPA, ~42 arquivos):** rótulos/abas/validações/toasts, os popovers do "?" (`HelpTopic`), `ScheduleEditor` (Mon–Sun, Jan–Dec, From/To, `toLocaleTimeString("en-GB")`), `theme.ts` (nomes/descrições — os **`id`** ficaram, são seletor CSS `data-theme` + chave de localStorage), `error-format.ts` e o **guia do dialeto YAML do modo Code** (`code-schema.ts`, ~650 linhas reescritas). **I18N-2 (server, ~57 arquivos):** validação/política que sobe pra UI, `typeschema.go` (summary + desc de todos os jobTypes), `explain.go` (blockers e summaries), `rca.go`, `bulk.go`, `conditions.go` (AND/OR + escopo `static`/`daily`), alertas do control plane (`selfmon.go`), `jobdsl`, `quickaction`, `oidc`, `sectls`, `db/backup`, SDK `pkg/client` e o catálogo MCP inteiro. **I18N-3 (CLI + agente):** help das flags, usage e saída de `regente`/`regente-server`; output dos jobs do agente (`[mft] OK: %d file(s)`, `[file-watch] waiting for…`, `timed out after %ds`, truncamento por maxRows); CLIs de apoio `importctm` (flags, relatório e as anotações `# TODO-import`), `docsite` e `seed`. **I18N-4 (contrato público):** `openapi.yaml` reescrito em inglês (info/tags/summaries/descriptions/schemas — o contrato é a cara da integração) + viewer `/api-docs` (`apidocs.html`: Parameters/Body/Responses/Try it/Send, `lang=en`). **I18N-5 (operador):** one-liner `install.sh`, installers de server e agente (Linux/macOS/Windows), `regente-configure` guiado, `backup`/`restore`/`rolling-upgrade`/`chaos-ha`, `enable-tls`, `sandbox-agent`, `host-demo` e `verify.sh` — só echo/prompt/erro. **NÃO traduzido de propósito:** termos canônicos do domínio (Schedule · On/Do · OK/NOTOK · ODAT · carry-over · Force Order · Run Now · Set OK · Hold/Release · WAIT_*), identificadores de máquina (ids de tema, motivos de carry, `GateKind`, nomes de jobType, tokens de condição) e os sinônimos PT do parser de NL-query (`api/query.go` — são tokens de **entrada**; a resposta já sai em inglês). **Método:** scanner Python (`scan_pt`) que remove comentários e casa literais de string + texto JSX contra lista de palavras PT + regex de acento, rodado como critério de conclusão — varredura final do app dá 11 hits, todos falso-positivo (`example.com`, `>=8`), e o Go só acusa `github.com`. **Testes que casavam com o texto PT foram atualizados** (query/output/mcp/database/awsjobs/filetransfer/conditionlogic/condlogic_gate/importctm/apidocs/pkg-client). **Gates verdes:** server e agent `go build`+`vet`+`test`+**staticcheck**; app `vite build` + `npm run lint`; `bash -n` nos 12 scripts alterados. 3 commits em `main` (`9b111c3`, `5f2b947`, `1344405`). |
| ✅ | ~~**On/Do ganhou o 4º gatilho: `on: exit` — dispara pelo EXIT CODE (lista/faixa/comparação), paridade enterprise clássica COMPSTAT**~~ | **Feito (2026-07-23, pedido do usuário "no On/Do tem 3 opções de quando; queria opções para status — quando o job finalizar com status 1, 2 ou 3 e o exit ser esse status").** O On/Do só sabia reagir ao status TERMINAL (`result`: OK\|NOTOK), à tentativa (`attempt`) e à duração (`runtime`) — mas o status é DERIVADO do código (`exit != 0` ⇒ NOTOK), então "meu job usa 1/2/3 como aviso e 8+ como erro grave" não tinha como ser expresso: todo código não-zero virava o mesmo NOTOK. **Gatilho novo `on: exit`** com o qualificador `exitCodes`, uma espec separada por vírgula (OR entre os itens) onde cada item é um **valor** (`3`, inclusive negativo — o KILL do Cancel grava `-1`), uma **faixa** (`1-4`, e `-3--1` p/ negativos) ou uma **comparação** (`>0`, `>=8`, `<0`, `<=2`, `!=0`); espec vazia/inválida é INERTE (nunca dispara "pra tudo", mesmo contrato de `Attempt==0`/`AfterMin==0`). Decisor puro novo `matchExitSpec` (`scheduler/actions.go`), avaliado no mesmo ponto terminal do `result` (`FinishInstance` + `finishKilled`, retries já esgotados) como dimensão INDEPENDENTE — as duas regras convivem na mesma def, cada uma com sua idempotência no ledger `action_fires`. As 4 ações valem: **`exit 1,2,3` + `set-ok` é o "trate estes códigos como sucesso"** (o que o usuário pediu), `>=8` + `notify critical` separa o erro grave do aviso. Sem migração de schema (campo novo no YAML/JSON com `omitempty`). **UI:** opção "Terminar com exit code X" no seletor Quando + campo Exit codes com hint da gramática e a tradução natural por regra ("Quando o job terminar com exit code 1, 2 ou 3, marca este job como OK") — `describeExitSpec` traduz faixa/comparação; guia do modo código com a tag `exitCodes` + exemplo; **Find & Update** ganhou o gatilho e — de quebra — os qualificadores que FALTAVAM lá (`attempt`/`afterMin`: regra em massa nascia inerte). **Testes:** `TestMatchExitSpec` (28 casos da gramática) + 4 casos novos no `TestActionMatches` + `TestAction_ExitCodeSetOK` (exit 2 na lista vira OK / exit 9 fora segue NOTOK) + `TestAction_ExitCodeNotify` (result e exit disparam juntos, idempotentes). **Validado AO VIVO E2E** (server real `-git-source` em bare repo + agente real na 18711, SPA na 15173): regra montada no drawer, YAML da session gravado com `on: exit`/`exitCodes: 1,2,3`/`do: set-ok`, modo código re-parseou ESTRITO (plano "~atualizar 1" — `KnownFields` aceita a tag nova), publish direto pra main, Force Order → agente executou `exit 2` → trilha de eventos `finished status=NOTOK exit=2` → `set-ok flipped from NOTOK to OK` → `action set-ok (auto-heal)`, instance final **OK**. Gates: `go build`/`vet`/**staticcheck**/`go test ./...` + `tsc --noEmit`/`npm run lint` verdes. |
| ✅ | ~~**Job novo nasce com retries 0 (era 2)**~~ | **Feito (2026-07-23, pedido do usuário "quero que o padrão seja 0 inicial").** Job criado no Design vinha com **2 re-tentativas** que ninguém pediu: uma falha virava 3 execuções silenciosas — inseguro pro tipo de job que NÃO é idempotente (o default seguro é rodar uma vez e parar; quem quer retry liga explicitamente). **3 portas fechadas:** (1) `v2/V2Preview.tsx` — o draft do drag&drop da paleta nascia `retries: 2` (a fonte de verdade do "job novo"); (2) `v2/JobConfigDrawer.tsx` (×2, useState + o reset do efeito) — o fallback `definition.retries ?? 2` **ressuscitava o 2** em job EXISTENTE salvo com 0: o Go serializa `retries` com `omitempty`, então retries=0 volta do server **sem o campo**, e o `?? 2` transformava "o operador escolheu 0" em 2 na próxima abertura do drawer (o `toWeb` do `ServerApiAdapter` já normalizava pra 0 — o drawer é que desfazia); (3) `lib/definition-store.ts` (`nodeToDefinition`, caminho legado) por consistência. Server intocado: `domain.JobDefinition.Retries` já é `int` zero-value. **Validado AO VIVO** (server real com `-git-source` em bare repo + SPA single-origin na 18521, design session de verdade): drawer NEW JOB abre com **Retries 0**; save gravou o YAML da session **sem linha `retries:`** (= 0, omitempty) com `timeout: 300`; reabrir o job (EDIT JOB, round-trip pelo server) mostra **Retries 0** — o 2 não volta. Zero erro de console; `tsc --noEmit` + `npm run lint` (gate CI) verdes. |
| ✅ | ~~**Bug: aba General do Monitoring mostrava "agent auto" em job PINADO (lia o pin no local errado)**~~ | **Feito (2026-07-23, report do usuário "criei os jobs com o agente Dron-teste mas a aba General mostra 'agent auto'; o log do job mostra o agente certo").** Não era impressão: o dado do server estava CORRETO — a instância traz `pinnedAgent:"Dron-teste"` (nível da instância) e `snapshotDef.agentId:"Dron-teste"` (snapshot da def), por isso o scheduler roteava certo e logava `agente 'Dron-teste' offline`. **Raiz (`v2/InstanceDetailsDrawer.tsx`, `GeneralTab`):** o cálculo do agente exibido lia o pin SÓ de `definition.actionConfig._agentId` — o local do pin no modelo de **Design** (def viva). Mas o Monitoring é IMUTÁVEL e alimenta o drawer com a instância mapeada do server, onde o pin mora em **`instance.pinnedAgent`** (mapeado em `server-instance-store.ts`, e no snapshot como `snapshotDef.agentId`), NÃO em `actionConfig._agentId`. Como o job estava WAITING (sem `output.agentId` de execução ainda) e `actionConfig._agentId` vinha vazio, caía no fallback **`"auto"`** — todo job pinado aparecia como "auto" na General mesmo com o pin correto em toda a stack. **Fix:** `pinnedAgent = instance.pinnedAgent || (definition.actionConfig._agentId ?? "")` — a fonte autoritativa do Monitoring (o snapshot congelado) vence, com o local de Design como fallback pra casos de def viva; ordem final `execAgent (executor real) → instance.pinnedAgent → actionConfig._agentId → "auto"`. **Validação:** `npm run lint` (gate CI) 0 erros, `vite build` OK, bundle novo (`InstanceDetailsDrawer-*.js`) contém `e.pinnedAgent||(...actionConfig?._agentId...)`; dado confirmado ao vivo via `GET /api/instances/{id}` (pinnedAgent + snapshotDef.agentId = "Dron-teste"). `JobInstance.pinnedAgent` já existia no `orchestrator-model.ts` (sem mudança de tipo). |
| ✅ | ~~**Job type PARALLEL REMOVIDO (mesmo caso de WAIT/CHOICE) — registry 15→14 tipos**~~ | **Feito (2026-07-22, pedido do usuário "PARALLEL tb é inútil, pode tirar").** Fecha a limpeza dos 3 "gate types" agentless: PARALLEL estava no MESMO limbo de WAIT/CHOICE — declarado `Agentless:true` no schema (`domain/typeschema.go`) mas SEM executor real (o único agentless de verdade é **SSH**, via `startInstance`→`runSSH`; o `executeJob` do agente não tem `case` para gate type nenhum), então nunca rodava. **Removido:** a entrada do registry + o `Check` cross-field de branches (`typeschema.go`, comentário do campo `Agentless` ajustado — não há mais gate interno); os casos de teste PARALLEL + o threshold do catálogo (`typeschema_test.go`, 15→14); a guia do modo código (`code-schema.ts`); a paleta do Design + o ícone órfão `Layers` (`DesignSidebarV2.tsx`); o seletor de tipo (`JobConfigDrawer.tsx`); o `case` do editor de params (`JobActionConfigEditor.tsx`); a união `JobType` + o `Record` `JOB_TYPES` + o import órfão `Layers` (`job-config.ts`); e as entradas dos mapas de exibição do drawer do Monitoring (`InstanceDetailsDrawer.tsx` — que ainda carregavam WAIT/CHOICE/PARALLEL por serem `Record<string,…>`, resíduo da 1ª leva). Tipo removido vira "desconhecido" (mundo aberto, params livres) — zero quebra p/ YAML legado. **Validação:** `go build ./...` + `go vet` + `go test` (domain/scheduler/api) verdes; app `tsc -b` + `vite build` + `npm run lint` (gate CI) verdes. |
| ✅ | ~~**Job types WAIT e CHOICE REMOVIDOS (redundantes) — registry 16→15 tipos**~~ | **Feito (2026-07-22, pedido do usuário).** Os dois eram tipos "agentless" declarados no schema (`domain/typeschema.go`) mas SEM executor real: o dispatch do scheduler só roda agentless para **SSH** (`startInstance`→`runSSH`), e o `executeJob` do agente não tem `case` para nenhum deles — na prática nunca rodavam (ficariam presos em WAIT_AGENT ou "unsupported jobType"). **Racional:** **WAIT** (delay/timer) é redundante — o `schedule` já tem hora marcada (`windowFrom`/`windowTo`) e, para uma pausa arbitrária, um `COMMAND` com `sleep` é mais simples que um tipo dedicado; **CHOICE** (desvio condicional) é coberto pelas **ações On/Do** (`run-job`/`set-condition`) + condições AND/OR na entrada. **Removido:** as duas entradas do registry + o `Check` cross-field de WAIT (`typeschema.go`); os casos de teste WAIT/CHOICE (`typeschema_test.go`); a guia do modo código (`code-schema.ts`); a paleta do Design (`DesignSidebarV2.tsx` — e os ícones órfãos `Clock`/`GitFork`); o seletor de tipo (`JobConfigDrawer.tsx`); os `case` do editor de params (`JobActionConfigEditor.tsx`); a união `JobType` + o `Record` `JOB_TYPES` + imports órfãos `GitBranch`/`Clock` (`job-config.ts`). **PARALLEL foi removido logo em seguida** (linha acima — mesmo caso). Tipo removido vira "desconhecido" (mundo aberto: aceito com params livres, mas só roda se um agente anunciar a capability) — sem quebra de validação para YAML legado. **Validação:** `go build ./...` + `go vet` + `go test ./internal/domain` verdes; app `tsc -b` + `vite build` + `npm run lint` (gate CI) verdes. |
| ✅ | ~~**Cancel = KILL de um job RUNNING (aborta o processo) + Set OK direto na espera**~~ | **Feito (2026-07-22, pedido do usuário).** O modelo de ações estava trocado: um job WAITING tinha botão **Cancel** (que não faz sentido — ele só está esperando) e não tinha como ser dado por OK direto; e um job RUNNING **não tinha Cancel** — o "Cancel" antigo só marcava CANCELLED no banco, sem tocar o processo que rodava no agente. Agora: **(1) Cancel virou KILL exclusivo de RUNNING** — o server manda um frame `{"event":"cancel"}` pelo MESMO canal de dispatch (roteado ao `agent_id` que roda a instance) nos 3 transportes (ws/http-long-poll/sse) **e no SERVER-AGENT embutido**; o agente rastreia as execuções por `instanceId` (`runRegistry`) e o cancel invoca a `context.CancelFunc`, que via **`exec.CommandContext`** derruba o processo de verdade (`runCommand`/`runScript`; o timeout também passou a viver no ctx). O job finaliza **NOTOK / exit -1** com output "(cancelled by operator — process killed)" **SEM auto-retry** (kill manual não é falha orgânica — decisão do usuário; mas **alertas e On-Do result=NOTOK disparam**). **(2) Guard idempotente no `FinishInstance`** (`isInstanceTerminal`): o resultado que o agente ainda mande depois do kill é IGNORADO — não ressuscita o estado nem re-arma o retry (também blinda o chaos que derruba um RUNNING). **(3) WAITING perdeu o Cancel e ganhou Set OK direto** (o `Scheduler.SetOK` já aceitava WAITING; era só a UI que escondia). Tudo nas **3 superfícies de ação** — drawer (`InstanceDetailsDrawer`), menu de contexto do canvas e barra de ação em massa (`BulkActionBar`: Cancel-all agora = RUNNING, Set-OK-all inclui WAITING). Testes: `scheduler/cancel_test.go` (kill→NOTOK sem retry + roteamento do frame + resultado tardio ignorado + WAITING→CANCELLED + terminal rejeitado) e `agent/cancel_test.go` (o cancel aborta um `sleep 30` em ~0.3s). |  sysout da execução sai da trilha de auditoria — tabela por tentativa + API live-tail + aba Output ao vivo + evento `wait` na timeline (paridade enterprise clássica)**~~ | **Feito (2026-07-22, pedido do usuário "executa a trilha OL").** O gatilho foi um teste AO VIVO: um job SCRIPT com ~5 min de stdout jogou TODO o sysout na aba **Logs** e deixou a aba **Output** vazia — porque cada chunk virava evento `kind=output` na MESMA tabela do jornal de agendamento (`instance_events`), que também é a trilha de auditoria (vazava pro feed `/api/events` cross-instance e pro export SIEM), e o `instances.output` só era gravado UMA vez no fim (nada ao vivo; retry perdia o sysout da tentativa falha). **OL-1 (armazenamento):** nova tabela `instance_output(id, instance_id, attempt, ts, chunk)` **schemaV22** — os chunks do agente (WS `output`/`POST /api/agent/output`) e do SSH server-side passam a APPENDar ali via `INSERT…SELECT COALESCE(attempts,1)` (resolve a tentativa corrente sem round-trip extra), gravados VERBATIM (o concat reproduz o stream); `attempt` separa cada tentativa → **retry deixa de perder o sysout da falha**; `FinishInstance` segue consolidando o texto final em `instances.output` (compat). Retenção PRÓPRIA `output_retention_days` (GC em lotes junto do auditGC) + CAP por instance `outputMaxBytes`=5 MiB (in-memory best-effort, UMA linha de aviso e descarta o resto; reabre no retry/finish); sysout morre junto no delete e no archiveGC (`scheduler/output.go`). **OL-2 (API):** `GET /api/instances/{id}/output?attempt=N` → `{attempts, attempt, text, complete, exitCode?}` — RUNNING serve o concat (live-tail), terminada o consolidado, com fallback pro `instances.output` em runs antigas sem chunks; `/instances/{id}/events`, `/api/events` e o export SIEM passam a EXCLUIR `kind=output` por default (`?include=output` mantém o legado legível — migração não destrutiva). **OL-3 (UI):** a aba Output virou LIVE-TAIL (`ServerOutputTab`) — poll 3s enquanto RUNNING, auto-scroll grudado no fim (solta ao rolar pra cima), **seletor de tentativa** quando `attempts>1` (mostra o sysout preservado das tentativas anteriores); mantém Command/Result; local mode intacto (`LocalOutputTab`). **OL-4 (timeline da espera):** `maybeEmitWait` no gate do tick grava evento `kind=wait` EDGE-TRIGGERED — só quando o motivo-bloqueador primário MUDA (dedup por instance em `waitReason`, limpo no `startInstance`): "aguardando condição X", "recurso em uso", "agente offline", "fora da janela", "aguardando Confirm" → o "por que demorou" vira HISTÓRIA consultável, não só o estado presente do Explain. **Testes:** `scheduler/output_test.go` (append por tentativa/retry, cap+aviso, retenção, wait edge-triggered) + `api/instance_output_test.go` (per-attempt, fallback consolidado, exclusão do legado no events/feed) + archiveGC cobre `instance_output`. **CI verde:** server build/vet/**staticcheck**/test · agent · app `tsc -b`+`vite build`+`npm run lint`. |
| ✅ | ~~**AND/OR: atalho "OR rodar no horário" sempre visível com 1 condição (CL-2 descobrível) + rótulos do operador E/OU → AND/OR**~~ | **Feito (2026-07-21, report do usuário "não achei como fazer OR de 1 condição com o horário; o e/ou só aparece na 2ª condição").** Auditoria primeiro: o CL-2 EXISTIA e estava ligado (atalho no modo simples + ＋ horário por grupo; server 100% testado), mas as duas portas só renderizavam com `windowFrom` preenchido — e a janela nasce VAZIA por padrão, então ficavam invisíveis sem nenhuma pista (o pill E/OU dentro do grupo só aparece com 2+ membros, por definição de operador — daí o "só aparece na 2ª condição"). Fix de descobribilidade (`JobConfigDrawer.tsx`): o atalho aparece **sempre** que há UMA condição — sem janela fica esmaecido e o clique **abre a aba Horário** (guard mantido: `$TIME` sem "A partir de" é satisfeito imediatamente e anularia a condição); o ＋ horário dos grupos idem; membro ⏱ órfão de janela (apagada depois) fica ÂMBAR com aviso "satisfeito imediatamente". Rename pedido: pills E/OU → **AND/OR**, separador entre grupos idem, rótulo das linhas OR do canvas "OU" → **"OR"** (`canvas-layout.ts`, Design+Monitoring), ajuda "?" e docs (spec `conditions-events.md` + README) alinhados. Server intocado (zero mudança de semântica do gate). |
| ✅ | ~~**Fase Z — case study pronto pra ARTIGO no LinkedIn: revisão de conteúdo + versão EN**~~ | **Feito (2026-07-21, decisão do usuário "case study vai ser artigo no LinkedIn").** `docs/case-study.md` atualizado pro modelo VIVO: §3 trocou "carry-over com orçamento" (aposentado) → carry-over honesto por data de origem (ODAT) e "dependências como EVENTOS consumíveis/claims" (aposentados) → **condições explícitas num pool único com AND/OR real + `$TIME`**; lição 4 reescrita ("estado explícito", não latch/claim); **seção nova §9 AI_AGENT** (roadmap, spec pronta — LLM local no host do agente, prompt congelado no snapshot, fase 1 sem tools); **números recontados hoje**: ~44k Go (era 40,5k) · ~24k TS · **427 testes em 97 arquivos** (era 372/86) — TL;DR, §6, §11 e os 4 rascunhos de post atualizados juntos; **tabelas viraram listas** (§5/§11 — o editor de artigo do LinkedIn não renderiza tabela markdown, o doc agora cola direto). **`docs/case-study.en.md` NOVO** — tradução integral, também paste-ready (o post EN linka o artigo EN). Notas de publicação do `linkedin-post.md` e o item Z (publicação) do Backlog registram a decisão + ordem de publicação (artigos primeiro; post pessoal PT/EN com o artigo respectivo no 1º comentário). **Z (publicação) segue ABERTA** — falta publicar artigos + post do perfil pessoal. |
| ✅ | ~~**Fase Z — revisão dos rascunhos LinkedIn: PT + EN + teaser AI_AGENT**~~ | **Feito (2026-07-21, pedido do usuário após os 2 posts da company page).** `docs/linkedin-post.md` reescrito: versões **principal e curta em PT e EN**; bullet novo "Próximo no roadmap: `AI_AGENT`" (LLM local no host do agente · prompt congelado no snapshot M1 · fase 1 análise-only sem tools) SEMPRE enquadrado como roadmap — regra de honestidade anotada no topo do próprio arquivo pra nenhuma adaptação vender como entregue. Texto atualizado pro modelo VIVO: "carry-over com orçamento" (aposentado) → carry-over honesto por ODAT; "dependências como eventos consumíveis" (modelo antigo) → condições explícitas com AND/OR real e consumo. Notas de publicação ganharam a regra **perfil pessoal × company page** (a versão principal é do PERFIL — página nova não tem alcance orgânico; a página reposta + série de mini-posts) e o 1º comentário com o case study. **Z (publicação) segue ABERTA** — falta o post pessoal + decidir o destino do case study (repo público × artigo × gist). |
| ✅ | ~~**Higiene react-hooks — catraca RH-1..4 (38→0 warnings, 4 regras → `error`)**~~ | **Feito (2026-07-21, pedido do usuário "toca a trilha inteira na sequência").** A auditoria (LEVA 1/2) tinha rebaixado 4 regras do set novo react-hooks/react-refresh pra `warn` (38 warnings); a catraca passou o app site-a-site. **RH-1** (`1f5fde8`) anota os deliberados (5 da câmera em `useCanvasCamera` + reset windowed da sidebar + leitura pós-subscribe do orchestrator + 4 do lifecycle de session no V2Preview + forecast-no-mount + only-export-components ×3) e CONSERTA 2 triviais (immutability do `useMemo` de offsets da sidebar → `for` sem mutar acumulador; refs do `resizable` widthRef → useEffect). **RH-2** (1 commit por arquivo) — descoberta: a regra flagra a CHAMADA de função que seta state no efeito, então extrair função async-only só resolve dentro de escopo async aninhado (IIFE) — CONSERTA PortalView/V2Preview (authChecked A1), UsersDialog/FolderManagerDialog (A2), ScaleMonitor `loadSummary`, ForecastPanel (A3 derivado por defId, imune a resposta atrasada); ANOTA DryRunModal, SchedulePreviewCalendar (debounce+reqId), ScaleMonitor `openFolder` e os 4 do InstanceDetailsDrawer (`orderDetail` invariante-5 + Stats/RCA/Neighborhood). **RH-3** (`d4e3999`, JobConfigDrawer sozinho) CONSERTA `autoSaveRef`→useEffect e ANOTA os 5 do autosave (reset de form/agente/githubUrl + snapshot vivo `liveRef`, invariante 4 — mover exige validação ao vivo do autosave). **RH-4** sobe as 4 regras (`set-state-in-effect`/`refs`/`immutability`/`only-export-components`) pra `error` no `eslint.config.js`. **Invariante honrado:** 100% refactor interno, zero mudança no que o usuário vê (câmera/cards/sidebar/autosave/M1 idênticos) — toda exceção load-bearing é `eslint-disable` ANOTADO com motivo + "ver roadmap §RH", nunca disable seco. **Validação:** `npx eslint .` = 0 erros / 0 warnings, `npm run lint` (gate CI) verde, `tsc -b` + `vite build` limpos. **Follow-up (validação AO VIVO rodada):** `b33356a` — server+SPA+DB semeada, drawer troca instance sem leak → orderDetail/StatsTab/RCAPanel viraram estado derivado A3 (3 disables a menos); `c45d314` — bateria de autosave AO VIVO (Design com bare-git, 2 jobs) passou idêntica à baseline → o snapshot `liveRef` (invariante 4) virou useEffect (2 disables a menos). Anotações restantes (câmera, session lifecycle, NeighborhoodTab, openFolder, @171 form-reset, @236/245 auto-agente) são DELIBERADAS por spec, não resíduo. **Revisão final (auto-auditoria):** commits conferidos 1-a-1 (nenhum arquivo indevido), CI do GitHub verde nos 3 pushes, e o único gap achado — a validação do drag do resizable (receita RH-1 §8) — foi FECHADO ao vivo: arrastar handle 320→400px fluido, mouseup persistiu o valor FRESCO no localStorage (`regente.panel.monitoring.w=400`, prova de que o widthRef via useEffect não fica stale), dblclick resetou pra 320; zero erro de console. |
| ✅ | ~~**Auditoria — LEVA 2 (robustez + hygiene): rows.Err() nos 31 loops que faltavam · grupo vazio neutro no evalGroup · funções mortas do server · code-splitting 901→598 kB · poda de exports órfãos · eslint 0 erros + gate no CI**~~ | **Feito (2026-07-21, "ataca de 1~5" das pendências da auditoria).** Segunda leva sobre os itens que a LEVA 1 deixou registrados + hygiene extra. **(1) `rows.Err()` — robustez do resultado parcial silencioso:** 58 loops `for rows.Next()` tinham só 7 com check; varridos os que faltavam. Política por caminho: **ABORTA** onde parcial corromperia estado (`carryOver`/`RunDaily` → não marca `daily_runs`, retry no próximo tick; backfills `MigrateMonitoring/Resources/CondLogic/CondsUnify` → não marca a `meta_flags`, retry no próximo boot; `db.Migrate` → não re-roda migration; `VariableStore.Reload` → preserva cache; `ConditionEngine.LoadIndex` → idx nil, gate cai na consulta DIRETA em vez de ver pool VAZIO e estagnar jobs condicionais sem log). **PROPAGA erro** nos handlers de API de listagem (helper `rowsOK(w,rows)` novo → 500 em vez de 200 com lista truncada, relevante com Postgres/rede) e nos List/report do scheduler. **LOGA e segue** onde parcial é benigno (varreduras de RUNNING do SLA/actions/slowalert, export com cursor, RBAC fail-closed do `allowedTeams`). **(2) Grupo vazio NEUTRO no `evalGroup`** (`domain/conditions.go`): `EvalConditionLogic` agora filtra grupos vazios ANTES de avaliar (vazio ≠ "satisfeito"); uma lógica AND/OR congelada malformada com grupo vazio sob OR de topo NÃO dispara mais o job na hora; todos-vazios cai no AND implícito de `ConditionsIn`. Teste `TestEvalLogic_EmptyGroupIsNeutral`. **(3) Funções mortas do server removidas** (deadcode, 0 refs incl. testes): `NextEligible` (calendars), `AllSatisfied` (conditions); `Tx.Query`/`Tx.QueryRow` e `StopGC` MANTIDOS com comentário explicando por que existem (sombras de rebind por dialeto · teardown de teste anti-flake TempDir) — o deadcode do CI é informativo, não removê-los cegamente. **(4) Code-splitting do bundle** (`V2Preview` + `vite.config`): 9 views/diálogos pesados viraram `React.lazy`+`Suspense fallback={null}` (JobConfigDrawer 77 kB, InstanceDetailsDrawer 43, ControlMPanel 40, CodeModeView 39, SettingsDialog 30, FolderManagerDialog 22, AlertsPanel 19, MassUpdateDialog 15, ScaleMonitor 10) → **chunk inicial 901 kB → 598 kB** (gzip 258→185). React Flow fica no chunk principal de propósito (é o canvas das duas telas = primeiro paint); `chunkSizeWarningLimit` ajustado pra refletir esse piso. **Validado AO VIVO** (vite preview): app boota sem erro de console, e o chunk `ScaleMonitor-*.js` só carrega (200 OK) ao clicar no ViewPoint — split confirmado end-to-end. **(5) Poda de exports órfãos** (ts-prune verificado com 0 refs): 2 arquivos MORTOS inteiros (`lib/retry.ts`, `lib/types.ts`) + 15 exports do modo-local-legado (`definition-store`/`instance-store`/`scheduler-runtime`/`cron`/`git-info`/`auth-api`/`alerts-api`/`folder-api`/`design-session-api`) + 3 cascatas resolvidas (`setAlertRuleCooldown`, `createPath`, import órfão). **(6) eslint 0 ERROS** (era 38): fix real do único trivial (`TimelineView` `useState(()=>Date.now())`, regra `purity`); as regras react-hooks/react-refresh que acusam PADRÕES load-bearing (set-state-in-effect da sync/câmera, refs, immutability, only-export-components de Fast Refresh) viraram **`warn`** com justificativa no `eslint.config.js` — visíveis, não bloqueiam; `npm run lint` entrou no CI como gate ERRO-only (pega o `no-unused-vars '^_'` e qualquer regra `error` nova). **Validação:** server (`vet`+staticcheck+`go test -count=1`) · agent (idem) · app (`tsc -b`+`vite build`+`eslint` 0 erros) — tudo verde. Restam como `warn` visíveis os padrões arquiteturais (correção = projeto próprio, não auditoria). |
| ✅ | ~~**Auditoria de código — LEVA 1 (pedido do usuário): 2 bugs corrigidos ($TIME×Order Force · nil-check do GitOps.Status) + ~2.4k linhas de dead code removidas + staticcheck no CI**~~ | **Feito (2026-07-20, pedido "audita erros/dead code/bugs e aplica as melhorias").** Auditoria completa (go vet/build/testes/staticcheck/deadcode/tsc/eslint/greps) — saúde geral boa; achados aplicados: **(1) BUG `$TIME` × Order Force** (`explain.go`): o token lia `now>=scheduled_at`, mas num Order Force `scheduled_at=now` → `$TIME` verdadeiro na hora e, como a lógica com `$TIME` pula os gates 1/1a, um job "(cond) OU horário" forçado FURAVA o WindowFrom que o Order Force respeita (contradizia a entrega de 2026-07-18). Fix: trava fatorada em `orderForceWindowStart(def, orderDate)` (WindowFrom × order_date, a MESMA do gate 1a) e usada pelo `sat()` do `$TIME` quando `force_mode='order'`; comentário stale ("sem UI produzindo $TIME hoje") corrigido. Teste `TestCondLogic_Gate_TimeTokenRespectsOrderForceWindow` (antes da janela: só a condição antecipa; janela passada: roda por `$TIME`). **(2) BUG latente `GitOps.Status()`** (`storage/git.go`, staticcheck SA5011): `g.mu.Lock()` rodava ANTES do `if g == nil` — o guard de receiver nil nunca funcionaria (panic no Lock); nil-check movido pra antes. Hoje os call sites guardam por fora, mas o server SOBE com `Git=nil` sem `-git-source`. **(3) DEAD CODE do app (~2.350 linhas, resquício do modo local pré-server, 0 importadores confirmados):** removidos `v2/FolderCardsView.tsx`, `v2/OutputModal.tsx`, `lib/execution-engine.ts`, `lib/instance-executor.ts`, `lib/orchestrator-scheduler.ts`, `lib/metrics.ts`, `lib/audit.ts`, `lib/dag-validation.ts`, `lib/adapters/executor/SsmExecutorAdapter.ts` + CSS morto no `tokens.css` (`.v2-tab*`/`.v2-tabrail` das abas-pill antigas do drawer, `.v2-grain-strong`, `.v2-mono`). **(4) staticcheck ZERADO e no CI como gate** (server+agent, `go run …staticcheck@2025.1.1`): ST1013 (literais 503/409/401/403 → `http.StatusX` em `alerts.go`/`bloco2.go`/`variables.go`/testes) e U1000 (`trimSpace` morto em `session.go`); `deadcode -test` entrou como passo INFORMATIVO (pkg/ é API pública, aparece como "morto" por design). **(5) eslint:** `argsIgnorePattern:'^_'` no `no-unused-vars` (convenção `_` = intencional) — 52→39 problemas; os 39 restantes são padrões react-hooks arquiteturais (set-state-in-effect da sync de dados/câmera), documentados e fora do escopo. **Pendências CONHECIDAS não aplicadas (registradas na auditoria):** 58 loops `rows.Next()` sem `rows.Err()` (resultado parcial silencioso — relevante com Postgres/rede; ex. `LoadIndex` do pool de condições engole erro e o tick vê pool vazio sem log) e grupo vazio = "satisfeito" no `evalGroup` (lógica congelada malformada sob OR dispararia na hora). **Validação:** suítes server (`-count=1`) + agent + `go vet` + staticcheck limpos; `tsc -b` + `vite build` verdes pós-remoção. |
| ✅ | ~~**Condições AND/OR — lógica booleana na entrada do job (CL-1…CL-6). TEMA CONDIÇÕES FECHADO.**~~ | **Feito (2026-07-20, pedido do usuário "AND/OR na entrada + agrupamento; fechar isto = fechar Condições 100%").** A entrada deixou de ser um AND implícito de `ConditionsIn` e ganhou um campo OPCIONAL `ConditionLogic{Op, Groups[]}` (forma DNF: `topOp(grupoOp(membro))`). **CL-1** avaliador puro `EvalConditionLogic` (`domain/conditions.go`): `(C1∧C2)∨C3`, `(C1∨C2)∧C3`, OR = "primeiro ramo que chega dispara"; membros AVULSOS de `ConditionsIn` fora da lógica = requisito AND (a setinha "just works" num job com lógica). **CL-2** token reservado `$TIME` (satisfeito quando `now>=scheduledAt`): com 1 condição + `windowFrom`, toggle "OU no horário" cria `(C1) OU ($TIME)`; quando a lógica usa `$TIME` o **piso de janela** (`gateInstance` gates 1/1a) é desacoplado (senão o OR nunca anteciparia por condição); `windowTo` segue teto duro. **CL-3** data model + retrocompat (`ConditionLogic` nil = AND de `ConditionsIn`) + imutabilidade M1 (congela no `definition_snapshot`, o gate lê via `defForInstance`); `NormalizeConditions` garante `ConditionsIn ⊇ membros` (topologia/linhas/`conds_in` intactos). **CL-4** gate + Explain OR-aware (`RenderExpr` "aguardando (C1 E C2) OU C3 — nenhum ramo satisfeito") + **linhas OR do canvas** (`condIsAlternative`/`makeEdge(alt)`: aresta pontilhada + rótulo "OU"; Design lê a def viva, Monitoring a coluna CONGELADA `cond_logic` **schemaV21** — `frozenMonitorCols`/`MigrateCondLogicSnapshot`/`instanceRow.CondLogic`). **CL-5** editor progressivo no drawer (aba Condições → Entrada): lista plana AND por padrão, toggle **AND/OR** revela grupos (E/OU por grupo + operador de topo, `EntryConditions`/`GroupedLogicEditor`/`GroupBox`/`OpToggle`), `?` com tema "AND/OR"; round-trip no `ServerApiAdapter`. **CL-6** bateria (`domain/conditionlogic_test.go`, `scheduler/condlogic_gate_test.go`, `api/…TestList_SerializesCondLogic`), docs (`conditions-events.md` §CL) e mente ([[regente-dep-events-claims]]). **Validado ao vivo** (servidor git-backed): `(A) OU (B)` no drawer → `conditionLogic` no YAML via round-trip completo, reabre limpo (grupo vazio podado por `pruneConditionLogic`), e a **linha OR do Design** renderiza pontilhada+"OU" (baseline AND era tracejado sem rótulo). Suítes `scheduler`+`api`+`domain`+`db` + `tsc`+`vite build`+`eslint` verdes. |
| ✅ | ~~**Fim da tag "⚡FORCED": Run Now não marca nada · Order Force (colocado na mão) ganha selo 🖐 MANUAL**~~ | **Feito (2026-07-18, pedido do usuário "faz uma auditoria na tag forced inteira, vamos tirar ela — Run Now não precisa de tag; job forçado pode ficar com MANUAL e uma mãozinha").** Auditoria completa do `forced`: o flag interno (`instances.forced`/`force_mode`) é LOAD-BEARING (dirige o gate `totalBypass` do Run Now) e FICA; o que sai é a **tag visual**. O selo `⚡FORCED` acendia pros DOIS caminhos de forçar (Run Now E Order Force) porque o front só recebia `forced` (bool), sem o `force_mode`. **Novo modelo (regra do usuário):** **Run Now** (`force_mode=''`, força uma instance EXISTENTE — só nudge) → **NENHUMA tag**; **Order Force** (`force_mode='order'`, ordem NOVA colocada na mão no Design) → **selo `🖐 MANUAL`** (âmbar, mesma moldura do antigo). **Server:** `instanceRow` expõe `forceMode` (novo campo JSON), `instanceCols`+`scanInstances` lêem `COALESCE(force_mode,'')` — flui pra lista E detalhe; broadcast parcial de force já dispara refresh cheio, então a tag resolve ao vivo sem plumbing extra no WS. **Front:** `JobInstance.manualOrder` (novo, = `forceMode==='order'`; `manual` segue `!!forced` pro bypass do tick LOCAL, intocado); `JobNodeData.forced`→`manualOrder`; badge `⚡FORCED`→`🖐 MANUAL` (`JobNodeV2`), linha-de-tags/altura do card e handles agora keyed em `manualOrder||dryRun` (Run Now volta pro card base); `FolderCardsView` "· forced"→"· 🖐 manual"; drawer "Manual: yes/no"→"yes (Order Force)/no"; comentários de `job-config.ts`/`canvas-layout.ts` atualizados. **Testes:** `api/bugs_behavior_test.go::TestList_SerializesForceMode` (lista serializa `forceMode='order'` no Order Force; omite no Run Now/daily = sem selo); `TestRunNow_ClearsOrderForceMode`/`TestRerun_ClearsRunNowBypass` seguem verdes; suíte `internal/api` + `go build ./server/...` + `tsc`/`vite build` verdes. |
| ✅ | ~~**Order Force passa a RESPEITAR a janela de horário (WindowFrom/WindowTo) + job novo do Design nasce SEM horário (era 06:00)**~~ | **Feito (2026-07-18, report do usuário "janela 22:58→23:00 mas o job entrou 22:57 — a parte de horário do schedule não funciona"):** raiz DUPLA. **(1) Order Force ignorava a janela.** O gate de janela em `explain.go` ficava sob `if !r.Forced`, então TODA instance forçada pulava o `WAIT_WINDOW`/`WINDOW_CLOSED` — inclusive o **"Order Force"** do Design (`force_mode='order'`, ordem NOVA fora do agendamento), que por contrato respeita os gates de RUNTIME (condições, agente, recursos, Confirm). A janela de horário É um gate de runtime (paridade enterprise clássica: um force-order espera o "From Time" e não submete passado o "To Time"), mas estava fora dessa lista por causa do guard. Como o `ForceOrder` grava `scheduled_at = now`, o job entrava no mesmo instante da ordem (o 22:57 do report), ignorando o WindowFrom 22:58. **Fix:** guard trocado por `totalBypass := r.Forced && r.ForceMode != ForceModeOrder` — só o **"Run Now"** clássico (`force_mode=''`, bypass TOTAL por design) escapa; o Order Force volta a passar pelos 3 checks de janela. Como o `scheduled_at` do Order Force é `now` (não embute o WindowFrom como o daily via `computeScheduledAt`), foi somada a trava de início explícita **só pro Order Force** (`WindowFrom` × `order_date`), sem tocar no caminho daily/carry-over (o daily segue gatado pelo `scheduled_at`). Daily e "Run Now" **inalterados**. **(2) Job novo nascia com `runAt:"06:00"`** (`V2Preview.onDrop`) — o padrão escondia que o horário é um passo do operador e confundia o teste de janela; agora nasce **VAZIO** (`schedule:{enabled:true,frequency:"daily"}`), o operador escolhe a janela no drawer. **Testes:** `explain_test.go` novo `TestExplain_OrderForceRespectsWindow` (Order Force com janela futura → `WAIT_WINDOW`, não-runnable; "Run Now" sem force_mode → runnable mesmo com janela futura); `TestExplain_TerminalAndForced` (Run Now bypass) segue verde; suíte `internal/scheduler` inteira + `go build ./server/...` + `tsc`/`vite build` verdes. |
| ✅ | ~~**Recursos PERSISTEM no ambiente (registry durável) + janela do job 3→2 campos (A partir de / Até) com relógio do server + padrão "＋ ao lado do título" e ajuda no "?" nas Condições/Recursos + roadmap AND/OR (CL-1…6)**~~ | **Feito (2026-07-18, auditoria + reports do usuário).** **(1) AUDITORIA de recursos — metade "ambiente" NÃO persistia (bug), metade "job" já persistia.** O `ResourceTracker` (F15) era 100% em memória: `main.go` criava `NewResourceTracker()` VAZIO no boot e `setResourceCapacity` só mexia no mapa — nenhuma tabela. Reiniciar o server zerava tudo que o operador tinha configurado no painel Recursos (só o USO de RUNNING era reconstruído por `RebuildResourcesFromRunning`, e por chute `cap=qtd`). O recurso escolhido NO JOB (`def.Resources`) já era durável (YAML no workspace + snapshot da instance, schemaV19). **Fix:** `schemaV20` cria a tabela **`resources`** (name PK, capacity); `SetCapacity`/`Delete`/auto-create do `TryAcquire` gravam (upsert `INSERT OR REPLACE`, entrada no `pgConflict`); `ResourceTracker.LoadFromDB` recarrega no boot ANTES do rebuild de uso (`main.go`+`dev.go`). Teste `resources_persist_test.go` (SetCapacity + auto-create sobrevivem a "restart" = novo tracker/mesmo DB; Delete é durável). **Validado AO VIVO com restart REAL do binário:** `PUT /api/resources/SLOTS {capacity:5}` → linha `('SLOTS',5)` na tabela → **kill do server → subir de novo com o mesmo DB → `GET /api/resources` = SLOTS cap 5** (antes voltava `[]`). **(2) Janela do job: 3 campos → 2.** Saiu o "Roda às" (`runAt`) da UI; ficaram **"A partir de"** (`windowFrom`, piso de início) e **"Até"** (`windowTo`, teto). O backend já casava com essa semântica (`computeScheduledAt` prefere runAt→windowFrom; gate `WAIT_WINDOW`/`WINDOW_CLOSED` no `explain.go`) — a mudança é de UI + consolidação (edição migra runAt→windowFrom e zera runAt; `whatif.go` usa o mesmo fallback). Ambos vazios = roda assim que possível (sem cond na entrada da diária; com cond, ao ser satisfeita); só "Até" = não roda depois do horário nem se a cond chegar depois; "A partir de" = só começa depois. Como o horário é SEMPRE no fuso do server (report do usuário), o editor mostra **o relógio do server ao vivo** (`fetchDailyStatus`, "agora lá: HH:MM · tz") + os 3 comportamentos em texto; preview atualizado ("das X às Y"). **(3) Padrão "＋ ao lado do título" (regra do produto, `v2/add-toggle.ts`):** o campo de digitar condição/recurso fica ESCONDIDO até clicar no ＋ — inclusive pra PRIMEIRA linha —, deixando o workspace limpo. Aplicado no drawer do Design (Entrada/Saída＋/Saída− + bloco Recursos) e nos painéis do Monitoring (Condições e Recursos). **(4) Ajuda no "?":** toda explicação saiu do workspace pro popover "?" separado por tema (`HelpTopic`: Modelo · Entrada · Saída＋ · Saída− · Datas nas condições; um "?" âmbar próprio no bloco Recursos). **(5) Roadmap:** spec detalhada **CL-1…CL-6** (condições AND/OR — grupos DNF, "1 cond OR horário" via token `$TIME`, data model + imutabilidade, gate/Explain/linhas, UI, testes) no §Backlog, pra fechar o tema Condições 100%. **Testes:** suíte Go (db+api+scheduler) + `go vet` + `tsc -b`/`vite build` verdes. **Validado AO VIVO** (server completo :8099, bare repo local, SPA @origin, demo-mode): Schedule com 2 campos + relógio "21:37 · local do server" + preview "das 06:00 às 22:00"; aba Condições com ＋/? nos dois eixos e campos escondidos até clicar (Saída＋ vazia → ＋ revelou "nova condição…"); painel Recursos do Monitoring idem; "?" das condições com as 5 seções. |
| ✅ | ~~**Recursos/Quotas (F15) CONFIGURÁVEIS por job (aba Condições, separados das condições) + aba Recursos migrada pro Monitoring + Diff/Dry Run/Timeline/What-If migrados pro Control Panel + botão "Run Daily" removido + card WAIT RESOURCE**~~ | **Feito (2026-07-18, report do usuário: "criei o recurso SAP limite 1 no Control Panel mas não consigo escolher QUEM tem o recurso"):** o backend F15 já era completo (`TryAcquire` all-or-nothing, `Release`, `Shortfalls`, gate `WAIT_RESOURCE` no `explain.go`, round-trip do campo `resources`), mas faltava a UI de CONFIGURAÇÃO e a organização estava trocada. **(1) Configurar no job:** o `JobConfigDrawer` (Design → aba **Condições**) ganhou um bloco **RECURSOS / QUOTAS** (moldura âmbar, `ResourcesEditor`) VISUALMENTE separado do pool de condições — nome→quantidade, sugestão via `GET /api/resources` + capacidade/uso atual, hint "sem unidade livre → WAIT RESOURCE (fila); multi-recurso = tudo-ou-nada". `resources` entra no `buildDef()` (já fazia round-trip pelo `ServerApiAdapter`/`code-schema`). **(2) Aba Recursos saiu do Control Panel → Monitoring:** novo `ResourcesPanel.tsx` (irmão do `ConditionsPanel`, botão **Recursos** ao lado de Condições) — lista/ajusta-capacidade/deleta o pool ao vivo (poll 4s, sem WS de recurso). **(3) Diff/Dry Run/Timeline/What-If saíram do Monitoring → Control Panel:** os 4 viraram abas (painéis inline, sem overlay); Timeline/What-If buscam os próprios dados (`getTodayInstances`/`getDefinitions`). **(4) Botão "Run Daily" REMOVIDO:** a daily é automática (`autoDailyIfDue` roda no tick e faz catch-up se o server estava offline na virada); materializar um job criado depois é papel do Force. O `autoDailyIfDue` NÃO foi tocado; o endpoint `POST /api/daily/run` fica (CLI/MCP). **(5) Card WAIT RESOURCE (âmbar):** `schemaV19` congela `resources` na `instances` (padrão M1 — `frozenMonitorCols`/`resourcesJSON`, INSERTs de RunDaily/ForceOrder, `instanceCols`/`scanInstances`/`decodeResources`, backfill one-time `MigrateResourcesSnapshot` meta_flags `monitoring-resources-v19`); `buildMonitoringCanvas` recebe o pool de recursos e deriva `waitResource` na ORDEM dos gates (janela→confirm→cond→agente→recurso: só job já no horário, sem cond/confirm/agente pendente, com shortfall); selo "WAIT RESOURCE" no `JobNodeV2`. **NÃO** mexeu na lógica de condições (pedido explícito). **Testes:** suíte Go inteira (db+api+scheduler) + `tsc -b`/`vite build` verdes. **Validado AO VIVO** (server completo :9191, bare repo local, SPA @origin, `-scheduler=external`): jobs JOB1-SAP/JOB3-SAP com `resources:{SAP:1}` + SAP cap=0 → **ambos WAIT RESOURCE** no card, JOB2-LIVRE (sem recurso) em WAIT; a lista `/api/instances` devolveu `resources:{SAP:1}` congelado (schemaV19); Control Panel com abas Diff/Dry Run/Timeline/What-If renderizando; painel Recursos no Monitoring; toolbar sem Run Daily; drawer do Design com o bloco RECURSOS/QUOTAS (SAP cap 0 · uso 0) acima do pool de condições. |
| ✅ | ~~**M1 — Imutabilidade TOTAL do Monitoring (Active Jobs File de verdade): label/tipo/linhas/gates/condições congelados na ordem**~~ | **Feito (2026-07-18, report do usuário: "mudei nome/tipo no Design e o Monitoring mudou no F5; criei jobs novos e as condições já apareceram nos cards antigos — o card só deveria mudar se eu FORÇAR").** Contrato = Active Jobs File clássico: a instance congela TUDO que o card/lista/grafo exibem na hora da ordem; mudança no Design só entra via **Force** (ordem NOVA, as duas convivem — `job0002` + `job0002-b`) ou na **daily seguinte**. O gate de execução JÁ era snapshot (`defForInstance`); faltavam a exibição e o lado produtor das condições. **Entregue por [`docs/monitoring-immutability-plan.md`](monitoring-immutability-plan.md) (E1–E5):** **(E1)** `schemaV18` congela na `instances` `label`/`job_type`/`confirm_req`/`environment`/`pinned_agent`/`conds_in`/`conds_out_add` (JSON com sufixo `@odat/@prev/@stat`; `conds_out_add` = OutAdd ∪ ações set-condition via `producedConds`) — gravados nos INSERTs de RunDaily/ForceOrder (`frozenMonitorCols`) e expostos em `instanceCols`/`scanInstances`; backfill one-time no boot (`MigrateMonitoringSnapshot`, meta_flags `monitoring-snapshot-v18`, `monitorsnapshot.go`) preenche instances existentes do `definition_snapshot`. **(E2)** `applyConditionsOut` virou SNAPSHOT-ONLY — o OK de um job já ordenado NÃO produz condição de consumidor criado DEPOIS; a união snapshot∪def-viva (compat pré-unificação) foi congelada nos snapshots em voo uma vez no upgrade. **(E3)** `buildMonitoringCanvas` 100% instance-driven: as LINHAS derivam do matching `condsOutAdd`×`condsIn` congelados entre instances (nunca mais `def.upstream` viva), `waitConfirm`/`waitAgent`/`isWaitingOnConds` leem os campos congelados (helpers `inst*` em `conditions-model.ts`); a def viva é só fallback de instance legada. **(E4)** o drawer lê a def congelada inteira (`snapshotDef` do `GET /instances/{id}`) nas abas General/Schedule/Condições — revertida a decisão antiga "Schedule/Deps da def viva (design read-only)". **Sharp-edge achado E CORRIGIDO na validação ao vivo:** o fallback de label usava `inst.label !== definitionId` como teste de "vazio" — um label congelado legítimo IGUAL ao id (ex.: `job0002`) caía na def viva e o card mostrava o nome NOVO; fix = `toWeb` deixa label vazio pro legado e o fallback é `inst.label || def.label` nos 3 sites de enriquecimento (canvas-layout, monitoringJobs, drawer) + sidebar windowed. **Testes:** `scheduler/monitorsnapshot_test.go` (rename+tipo congelados após ordenar · Force pós-rename convive, def atual na cópia · consumidor novo → OK do pai antigo NÃO cria a condição, cópia forçada nova cria · daily seguinte pega a def nova · backfill preenche colunas, idempotente); suíte Go inteira + `tsc -b`/`vite build` verdes. **Validado AO VIVO** (server completo :18687, bare repo local, demo-mode): daily de `job0002/COMMAND`; renomeei p/ `job0002-b/SSH` + push + git-sync → **def viva SSH mas a instance/lista/drawer(snapshotDef) seguiram `job0002/COMMAND` c/ `echo pai` antigo**; Force → **duas convivem** no canvas (`job0002/COMMAND` congelada + `job0002-b/SSH` da def atual); criei `job0003` dependendo de `job0002` → **Set OK na daily antiga NÃO criou `JOB0002-TO-JOB0003`** (pool vazio), cópia forçada nova (snapshot já com a saída) **criou**; zero erro de console. |
| ✅ | ~~**ID do job derivado do Job Name (Opção A) — fim do `command-k3x9z` nas condições da setinha**~~ | **Feito (2026-07-17, report do usuário "a setinha coloca id-TO-id ilegível; quero nome único"):** avaliação primeiro (pedida sem mexer): trocar a CHAVE pro label seria a mecânica errada (label é texto livre e mutável — rename viraria WAIT COND silencioso em tudo que referencia o nome; enterprise clássico separa JOBNAME × DESCRIPTION exatamente como `id` × `label`). O que faltava era o usuário ESCOLHER/VER o id — a UI gerava `jobtype-<timestamp>` escondido (`V2Preview.onDrop`) e ele vazava pros nomes de condição `A-TO-B`. **Entregue (Opção A, `JobConfigDrawer.tsx`):** em job NOVO o **id nasce do Job Name digitado** (slug: minúsculo, sem acento via NFD, não-alfanumérico→hífen) e **segue o nome ao vivo** até o usuário editar o campo ID à mão (`idTouched`); colisão ganha sufixo numérico (`extract`, `extract-2`); campo **ID visível na aba Geral** — editável (com sanitização leve ao digitar) só em NEW, **read-only em job existente** (imutável por design); Save de job novo normaliza o slug final e **barra colisão com erro claro** (o save do server é upsert — id repetido sobrescreveria o job antigo em silêncio). Setinha entre "Extração" e "Load" agora grava `EXTRACAO-TO-LOAD`, legível como no modelo clássico. **Validado AO VIVO** (server completo em porta alta + bare repo local): "Extração FIN Diária" → id `extracao-fin-diaria` acompanhando a digitação; segundo job com o MESMO nome → `extracao-fin-diaria-2`; Save gravou o working set com o id derivado; job existente com ID travado. `tsc -b && vite build` verdes. |
| ✅ | ~~**Hardening: decode do `{name}` da rota promovido a helper compartilhado (`urlName`) e aplicado a TODOS os recursos endereçados por nome**~~ | **Feito (2026-07-17, fecha o "latente conhecido" da linha do fix de condições logo abaixo):** o decode do param `{name}` só vivia como `condName()` em `setCondition`/`unsetCondition` — o MESMO `chi.URLParam(r,"name")` sem `url.PathUnescape` seguia em calendars, resources, variables, folders (rename/delete/layout/archive/pause/resume) e templates. Hoje esses nomes são slugs sem char especial, mas o dia que um ganhasse `@`/espaço/`#` (via `encodeURIComponent` do front → `%40`/`%20`/`%23` na rota) o handler viraria **NO-OP silencioso** (HTTP 2xx, mas grava/apaga o nome errado com `%40` dentro) — o mesmo furo que travava a lixeira de condições (963b8b9). Fix: helper compartilhado **`urlName(r, "name")`** (`urlname.go`, `url.PathUnescape` idempotente com fallback no cru p/ `%` inválido) substituindo `chi.URLParam` em getCalendar/saveCalendar/deleteCalendar, setResourceCapacity/deleteResource, put/deleteVariable, renameFolder/deleteFolder/setFolderLayout/archiveFolder (`definitions.go`), folderPauseResume (`workflow.go`), deleteTemplate (`wow.go`) e o próprio set/unsetCondition (`condName` removido). Fora do escopo de propósito: params que NÃO são nome-de-recurso simples (`team`/`id` da delete de definition, `id` de instance, `defId`/`token`) seguem em `chi.URLParam`. Testes de round-trip pelo caminho encodado (`%40`+`%20`) em `urlname_test.go` p/ variables E calendars (PUT grava o nome DECODIFICADO, DELETE esvazia — provados não-vacuosos: com o decode desligado os 3 testes falham com `%40`/`%20` no nome); suíte `internal/api` inteira verde. |
| ✅ | ~~**Fix: condições com "@" no nome não podiam ser deletadas pelo painel Condições**~~ | **Feito (2026-07-17, report do usuário "tem 2 condições que não consigo deletar"):** o painel mostrava duas `DRON-JOB-0001-0001@Odate` (diárias 16 e 17/07) e a lixeira não removia. **Raiz:** o front manda o nome via `encodeURIComponent`, então `FOO@Odate` chega na rota como `FOO%40Odate`; o chi entrega o `{name}` AINDA percent-encoded e o handler não decodificava — a rota casava (**HTTP 200, toast "deletada"**), mas o `DELETE ... WHERE name='FOO%40Odate'` não batia com o `@` gravado e **0 linhas saíam** (o mesmo furo valia pro `set`: adicionar um nome com `@` gravava `%40`). Fix mínimo: helper `condName(r)` (`url.PathUnescape` do param, idempotente p/ nome sem `%`) em `setCondition`/`unsetCondition` (`bloco2.go`). As duas condições órfãs (produzidas por um job que não existe mais como def) foram removidas do pool vivo via API. Teste `conditions_urldecode_test.go` (set+unset pelo caminho encodado `%40` → grava `@` decodificado e o unset esvazia o pool); suíte `internal/api` verde. Latente conhecido: o mesmo `chi.URLParam(r,"name")` sem decode existe em calendars/resources/variables/definitions/workflow/wow (nomes hoje são slugs sem char especial). |
| ✅ | ~~**Setinha utilizável nas DUAS direções + drop no card + AUTOSAVE do drawer do Design + "?" de ajuda e campo distinto nas Condições + painel redimensionável + Slow Execution pela MÉDIA histórica**~~ | **Feito (2026-07-17, reports do usuário no dia seguinte à unificação):** **(1) Setinha de verdade** — a bolinha tinha 6px clicáveis (quase impossível iniciar/terminar o arrasto): agora o nub segue 6px mas a PEGADA é 18px, `connectionRadius=40` (ímã no drop) e fallback `onConnectEnd` — **soltar SOBRE o card do outro job liga**, sem precisar acertar o handle. Direção pela bolinha de ORIGEM: a de baixo = este job produz pro alvo (`A-TO-B`: saída＋ no pai; entrada+saída− no filho); a de **CIMA = invertida** — o job arrastado passa a DEPENDER do alvo. Campos escritos são os MESMOS dos dois caminhos (invariante 9 da spec preservada). **(2) AUTOSAVE do drawer** (a RAIZ do "liguei e a dependência sumiu"): editar um job e clicar em outro descartava tudo, e o Save de um drawer aberto **sobrescrevia** as condições recém-criadas pela setinha (snapshot congelado do clique). Agora o Design é DRAFT de verdade (commit = Publish): trocar de job/fechar o drawer salva sozinho o que estava sujo (job NOVO segue exigindo Save; delete nunca autosalva), o drawer recebe a def VIVA e **mescla por diff** as condições escritas por fora sem perder o que está sendo digitado. Validado ao vivo: setinha com o drawer aberto no destino + edição sem Save → nada se perde. **(3) UI Condições** — o textão explicativo da aba virou popover atrás de um "?" (limpa a tela pra quem já sabe usar); campo de NOVA condição visualmente distinto das existentes (fundo elevado + borda tracejada + focus accent) no drawer E no painel do Monitoring; painel Condições ganhou o resizable dos drawers (borda esquerda, 300–760px, 2× reseta, largura persistida). **(4) Slow Execution honesto** — a rule-slow largou o teto fixo de 30s: condição nova `slow_vs_average` (percentOver, default 50) = lento quando passa da **média das execuções OK anteriores** em 50% ("job de 10min alerta ao cruzar 15min"); **1ª execução nunca alerta** (sem régua); dispara **DURANTE a run** (varredura das RUNNING no tick, cache de média TTL 1min, dedupe por instance — máx. 1 alerta por run, o término não repete). Migração de boot: rule-slow com o default ANTIGO é migrada; customizada fica intocada; espelho no front (modo local + resumo no painel de regras). Testes `slowalert_test.go` (engine + fim-a-fim no scheduler + migração); suíte scheduler+api verde; validação AO VIVO em server real (setinha nas 2 direções, autosave, painel, regra seedada). |
| ✅ | ~~**UNIFICAÇÃO das dependências: tudo é CONDIÇÃO num pool único (fim dos 2 sistemas) + painel Condições no Monitoring + setinha grava condição + linhas refletem o pool + espaçamento/✓ + fix seleção de cliques rápidos**~~ | **Feito (2026-07-17, report do usuário "as conditions seguem erradas… todas as condições de dependências têm que ser uma coisa só; tanto ligando pela caixa quanto colocando na mão vão para o mesmo lugar"):** o Regente tinha DOIS sistemas deliberados (setas do grafo = eventos consumíveis `dep_events`/`dep_claims` schemaV15 × conditions nomeadas F16) — e a setinha nova NÃO criava condition nenhuma (era `upstream[]`), provando o desentendimento. **Arquitetura refeita: modelo ÚNICO estilo enterprise clássico global conditions** (spec `docs/conditions-events.md` REESCRITA, regras C1–C7). **(1) Pool único:** tabela `conditions` é o "lugar"; job declara `conditionsIn` (gate WAIT COND) · `conditionsOutAdd` (adiciona no OK/Set OK) · `conditionsOutRemove` (DELETA no OK/Set OK = consumo). A **setinha** do Design virou açúcar: ligar A→B escreve `A-TO-B` na saída＋ do pai e na **entrada + saída− (deleção automática)** do filho — digitar à mão dá no MESMO lugar. **Set OK aplica as saídas nos dois papéis** → Set OK + rerun = fica aguardando (o próprio Set OK deletou a condição do pool); rerun após NOTOK roda direto (falha não consome); a "permanência do consumo" virou consequência natural da saída− (claims/lápides APOSENTADOS — `depevents.go` deletado, tabelas v15 órfãs por compat, `SettleDepClaims`/`attachDepClaims`/`depsSatisfied`/`depsClaims` removidos de scheduler/API/front). Gate único no tick com foto do pool por ciclo (`CondIndex` — 1 query, escala preservada). **(2) `upstream[]` aposentado como mecanismo:** YAML legado é EXPANDIDO em condições explícitas no chokepoint de leitura (`domain.NormalizeConditions` em `FileStore.List`, idempotente; on-failure/on-complete viram ação On/Do set-condition no NOTOK; aresta @stat cria a PERMANENTE; espelho TS `lib/conditions-model.ts` p/ modo local), snapshots antigos expandem em memória (`ExpandSnapshotConditions` + união snapshot∪def-viva no `applyConditionsOut`), backfill one-time semeia o pool p/ pares (pai já OK, filho esperando) (`MigrateConditionsUnify`, `meta_flags` schemaV17) — e depois vira **VISÃO derivada** por name-matching (topologia p/ canvas/WhatIf/RCA; `Save` NUNCA a persiste). **(3) Painel Condições** no MONITORING ao lado do Organizar (saiu do ControlMPanel): lista o pool com data/quem/quando + deletar + adicionar (Odate com date-picker ou Stat permanente), ao vivo via WS `condition.changed` (broadcast novo em TODA mudança). **(4) Linhas do grafo = REFLEXO do pool:** verde ✓ = condição existe (ou consumidor rodou sobre ela — RUNNING/OK) · vermelho ✗ = subsequente NOTOK · cinza = não existe (não criada/consumida/deletada); card **WAIT COND** (era WAIT EVENT) pela régua do gate (`isWaitingOnConds`, todas as entradas). Drawer Design: aba "Dependências" virou **"Condições"** (3 editores com select Odate/Prev/Stat por linha + cross-ref "criada por/consumida por" + vista Depende de/Dispara derivada; upstream não é mais editável). **(5) Visual:** ranksep 28→72px (a LINHA aparece entre pai e filho — antes só o ✓ era visível) e ✓ 12→9px (selo, não tampão). **(6) Fix da seleção travada em cliques rápidos alternados:** micro-drag de clique rápido ativava a seleção INTERNA do RF (fora do `selectedIds`) e o highlight fantasma acumulava 2 nós sem ter como limpar — `selectNodesOnDrag={false}` + `displayNodes` SEMPRE mapeia `selected` booleano explícito (prop vence o store interno). **Testes:** `scheduler/conditions_unify_test.go` novo (normalização idempotente/visão derivada · fluxo feliz com consumo · rerun após OK espera × após NOTOK roda · Set OK nos 2 papéis + Set OK+rerun aguarda · deleta/adiciona no painel trava/libera · Order Force segue o pool · on-failure vira ação · backfill); `TestOdat_*`/explain/forcerun/setok/holdall reescritos pro pool; `depevents_test`/`depclaims_api_test` removidos; suíte Go inteira + `tsc -b`/`vite build` verdes. **Validado AO VIVO** (server completo :18697, bare repo local, SPA @origin, demo-mode): setinha PAI→FILHO gravou as 3 listas (YAML publicado SEM upstream, condições explícitas); Run Now no pai → `COMMAND-WLB3Q-TO-COMMAND-WNBJI@2026-07-17` no pool → linha VERDE ✓ + painel listando "por scheduler"; **deletar no painel + release do filho em hold → NÃO rodou** (WAIT COND, linha cinza, Explain "falta a condição… no pool"); adicionar no painel → rodou NA HORA e **consumiu** (pool vazio, linha verde por consumidor OK); rerun após OK → WAIT COND; Run Now no pai de novo → filho destravou sozinho; espaçamento 89px de linha visível + ✓ 9px; 14 cliques alternados com micro-drag → **1 selecionado** e pane-click limpa. |
| ✅ | ~~**Hold GERAL (todos os status + carry-over na pausa de folder) + Delete de instance (só em HOLD) + data programável nas conditions (Entrada E Saída)**~~ | **Feito (2026-07-16, pedido do usuário):** três frentes. **(1) Hold geral** — o hold (individual, bulk "Hold all" e a pausa ⏸ de folder do ACTIVE JOBS) valia só pra WAITING; agora segura **QUALQUER status exceto RUNNING** (a execução já está no agente) e o próprio HELD. Coluna nova **`held_from_status`** (schemaV16) congela o status original; **Release/Retomar restauram ELE** — segurar um OK e liberar NÃO re-executa (antes o release mandava tudo pra WAITING). A pausa de folder segura o **dia INTEIRO, carry-over incluso** (o carry avança `order_date`, então a carregada entra no WHERE do dia — era o furo: só WAITING eram pegos, o NOTOK/OK carregado ficava de fora); hold individual segue sobrevivendo ao pause/resume (`hold_scope` v14). Interações fechadas na spec: **`SettleDepClaims`** substitui o Rerun/ResetDepClaims nas ações de operador — HELD é um véu, vale o `held_from_status`: rerun/cancel/delete de um **OK segurado** tombstona os claims (consumo OK é permanente, invariante 2 — sem isso o rerun de um OK em hold devolvia o evento gasto e re-rodava na hora); e o pré-passe de claims do tick **pula HELD-de-terminal** (NOTOK segurado não disputa evento, R4). WS: broadcasts de hold/release carregam `heldFromStatus` (o espelho aplica na hora — payload parcial + refresh de cauda podiam empatar no mesmo ms com o guard anti-regressão e o rótulo ficava sem o status). **UI:** menu de contexto/drawer mostram Hold em qualquer status não-RUNNING, "Release (volta a OK/NOTOK)" quando o hold congelou um terminal, "Hold all" do BulkActionBar elegível pra tudo-menos-RUNNING/HOLD; tooltips do ⏸/▶ da folder reescritos. **(2) Delete** — `DELETE /api/instances/{id}` + ação bulk `delete` (clássico "Delete job"): remove a ordem da TELA e do state store (instance + instance_events, padrão do archiveGC; ledger `dep_events` fica). **SÓ com o job em HOLD (409 fora)** — como RUNNING não é segurável, job em execução nunca é deletável; os demais passam pelo fluxo Hold→Delete. Broadcast novo **`instance.deleted`** (o espelho do front já tinha tombstones esperando por ele) + remoção otimista no client; item "Delete" (confirm) no menu de contexto, drawer e "Delete all" no bulk bar — só visíveis em HOLD. OpenAPI + MCP (descrições hold/release/pause + enum do bulk) atualizados. **(3) Data programável nas conditions (F16)** — a aba Dependências já tinha o select Odate/Prev/Stat por ARESTA (S1); agora os editores de conditions ganham **seletor Odate/Prev/Stat POR LINHA em Entrada E Saída±** (edita o sufixo `@odat/@prev/@stat` sem digitar arroba; dedup se a variante já existe), a referência cruzada "quem cria/consome" compara pelo nome-BASE (X@prev acha quem cria X), e o "Dispara" mostra o dateRef da aresta reversa (read-only). **Spec+testes no mesmo commit** (`conditions-events.md` §Hold GERAL+Delete, R2/R4/R5 e tabela de ações reescritos): `api/holdall_delete_test.go` (release restaura por status, RUNNING 409/erro por item, pausa pega WAITING+OK+NOTOK-carried e preserva RUNNING/hold individual, delete 409 fora de HOLD + remove instance/events, claims de OK-sob-hold seguem gastos no rerun/delete, reserva devolvida) + `TestDepEvents_HeldFromTerminalDoesNotClaim`; suíte Go + `tsc`/`vite build` verdes. **Validado AO VIVO** (regente dev :18790 + server cheio :18795 com bare repo + preview :5199): hold em OK → HELD/heldFrom=OK (API e menu "Release (volta a OK)"), release → OK de volta; delete fora de HOLD 409, Hold→Delete → card some da tela SEM F5 (WS `instance.deleted`) e 404 no detalhe; pausa da folder segurou WAITING+held individual intacto e o resume restaurou cada status; editor de conditions: chip `FECHAMENTO` criado, select→Prev virou `FECHAMENTO@prev`, save+reopen round-trip ✓. |
| ✅ | ~~**ODAT: keepActive por status na virada + eventos/conditions escopados pela data de ORIGEM (odat/prev/stat) + carried agrupados na sidebar + datas nos logs**~~ | **Feito (2026-07-16, report do usuário "tem jobs do dia 14 lá com keepActive 0, hoje é 16 — e eles ficam com as dependências amarradas nos jobs do dia"):** raiz DUPLA. **(1) Carry-over não obedecia keepActive por status.** Dois furos no `carryDecision`: rerun de operador deixava `attempts>1` e o WAITING re-rodado era tratado como "retry em tratamento" (baseline NOTOK, +1 diária) — atravessava mesmo com keepActive=0; e o orçamento era por VIRADA, não por dia — com o server desligado no dia 15, 14→16 consumia 1 só. Regra reescrita em **DIAS-CALENDÁRIO** (timezone da daily): RUNNING/HELD atravessam SEMPRE · NOTOK vive `dias desde a FALHA ≤ keepActive\|1` · retry agendado (D-1: `attempts>1` **e** `started_at` preenchido — rerun de operador zera started_at e NÃO conta) segue a regra do NOTOK · WAITING (incl. aguardando CONFIRM) obedece keepActive ESTRITO ancorado no ODAT (0 = morre na 1ª virada; gap de New Day conta dias). Coluna `carry_budget` aposentada (decisão é pura por idade — sem migração). **(2) Escopo de DATA das dependências: nasce o ODAT** (ODATE clássico, `scheduler/odate.go`): o carry avança `order_date` (dia ativo) preservando a origem em `carried_from`; `ODAT = COALESCE(NULLIF(carried_from,''),order_date)` e TODO escopo de data passou a usá-lo — `emitDepEvent` publica o evento com o ODAT do produtor; o claim casa evento×consumidor pela diária resolvida do **`dateRef`** novo da aresta (`upstream[].dateRef`: **odat** default = mesma origem · **prev** = New Day anterior via `daily_runs`, fallback ODAT−1 · **stat** = qualquer, sem data); conditions F16 ganharam o sufixo **`NOME@odat/@prev/@stat`** (gate `Missing` resolve contra o ODAT; `ApplyOutcomes`/set-condition criam no ODAT do produtor, `@stat` = permanente); gate de deps consulta a cópia do pai da diária certa (índice `(def,odate)` no tick/Explain — o Explain diz "da diária YYYY-MM-DD" quando cruza data). **Front:** linhas do canvas POR PAR **da diária certa** (`parentsForEdge` — carregado do 14 conversa com o pai do 14, nunca com o fresco de hoje; prev = odate anterior; stat = todas), mesma régua no card WAIT EVENT/menus; sidebar ACTIVE JOBS **sub-agrupa os carried por data** dentro da folder (header "↩ YYYY-MM-DD · carry-over" + contagem; dia corrente fica limpo; windowed ganha chip ↩ por linha — `carriedFrom` já vinha na page API); drawer mostra **Order date = ODAT** (+ "Active day" quando carregada) e Timeline com dd/MM em timestamps fora de hoje; **aba Logs com data em TODA linha** (dd/MM HH:mm:ss.mmm); Design → Dependências ganhou o select **Odate/Prev/Stat** por aresta + hint dos sufixos nas conditions; guia CODE atualizado (`upstream.dateRef`, sufixos). Spec `docs/conditions-events.md` reescrita no mesmo commit (§Datas ODAT/PREV/STAT + §Ciclo de vida da daily + invariantes 7–8). **Testes:** `lifecycle_test.go` reescrito (carryDecision por idade em dias · gap 14→16 mata keepActive=0/NOTOK e preserva RUNNING/HELD/keepActive=2 · rerun de operador ≠ retry agendado · `TestOdat_*`: carregado NÃO clama evento do fresco (e vice-versa), dateRef prev/stat, sufixos @prev/@stat e ConditionsOut no ODAT) + `retrydelay_test` ajustado (retry real preserva started_at); suíte Go inteira + `tsc`/`vite build` verdes. **Validado AO VIVO** (server real :18831, SPA @origin, SERVER-AGENT, DB semeado com o dia 14 e daily de 15 pulada): boot carregou **4** (keep2/held/pai/filho) e deixou **fin-waiting (keepActive=0) e fin-notok NO DIA 14**; pai-14 rodou e o **filho-14 clamou (`deps:['fin-pai']`) enquanto o filho fresco ficou `deps:[]`** esperando o pai de HOJE (Explain certo); canvas com exatamente **2 linhas** (14→14 e hoje→hoje, nenhuma cruzada); sidebar com o grupo "↩ 2026-07-14 · CARRY-OVER (4)"; drawer Order date=2026-07-14/Active day=2026-07-16 e Ordered "14/07 23:59"; Logs "16/07 10:24:44 CARRIED · carry-over para 2026-07-16 (waiting-keepactive, ODAT 2026-07-14)" e "14/07 12:00 ORDERED"; Design com o select por aresta e save → YAML `dateRef: prev` no draft; zero erro de console. |
| ✅ | ~~**Job COMMAND no Monitoring: drawer → Action dizia "No action configured" (mesmo com o comando rodando) e a aba Output despejava o JSON cru `{text:"",exitCode:0,agentId}`**~~ | **Feito (2026-07-14, report do usuário "coloquei um sleep 60, os 60s rodaram, mas o job não mostra o comando e o output é um JSON"):** raiz DUPLA no caminho server→drawer: (1) a lista `/api/instances` deliberadamente NÃO carrega a action (payload de escala) e não existia detalhe por id — o `instance.actionConfig` que a aba Action lê nunca chegava em server mode; (2) o OutputTab imprimia `JSON.stringify` do envelope do agente. Fix: novo **`GET /api/instances/{id}`** devolvendo a linha completa + `label`/`jobType`/`actionConfig` extraídos da **`definition_snapshot`** — a MESMA foto que o dispatch executa (`defForInstance`), não a def viva; RBAC por folder legível (404 sem vazar existência); dep-claims por lookup pontual (não o dia inteiro); contrato no `openapi.yaml` (`InstanceDetail`) + `instance_detail_test.go` (incl. RBAC e instance sem snapshot). Front: o drawer busca o detalhe ao abrir (`fetchInstanceDetail` no runtime-bridge; local mode = no-op, a instance já nasce com o snapshot) com a cascata do dispatch (snapshot da instance > detalhe da ordem > def viva); `fetchInstanceById` (sidebar windowed) trocou o LIKE pelo GET exato; `keepDetail` preserva o enriquecimento quando lista/WS (payload pobre) sobrescrevem o espelho. Aba **Output** virou um sysout: Command congelado na ordem + saída do agente (aviso explícito quando o job não escreve nada — o caso do sleep) + Exit code com cor (só com a run TERMINADA; em RUNNING o 0 é placeholder) + Agent + Completed/Duration; shape desconhecido segue no JSON pretty; `OutputModal` (View output) idem, com rodapé "— exit code · agent"; e o `toWeb` só monta `output` quando a run ACONTECEU (WAITING não mostra mais `{}` como resultado). **Validado AO VIVO** (dev :18789 + agente REAL via ws): `sleep 5` → Action mostra o comando, Output "finished without writing to stdout/stderr" + exit 0 verde + agente; `echo` → stdout real; rerun→WS→refresh não apaga a action do espelho; sem erros de console. |
| ✅ | ~~**Trocar o Job Type no Design deixava params órfãos do tipo antigo — save 400ava ("campo desconhecido scriptPath") e o job ficava PRESO no tipo antigo**~~ | **Feito (2026-07-14, report do usuário "alterei de SCRIPT para COMMAND e o Action continuou pedindo caminho de script"):** o drawer do Design não limpava o `actionConfig` na troca de tipo — um SCRIPT→COMMAND viajava com `scriptPath`/`args` sobrando, e o schema por tipo (ADV-1) rejeita campo desconhecido **até no draft** (`ValidateDefinitionDraft`, pega typo na hora): `POST /design/sessions/{sid}/definitions` → 400 `COMMAND: campo desconhecido "scriptPath"`. O save falhava, o store continuava com o job SCRIPT e o drawer reaberto mostrava o Action de script de novo — daí a impressão de "não converteu"; só "funcionava" mexendo até o config ficar limpo. Fix no FRONT (o server está certo em rejeitar): novo `lib/jobtypes-api.ts` busca o catálogo `GET /api/jobtypes` (a MESMA fonte do validador, cacheado por sessão) e o `buildDef()` do `JobConfigDrawer` **poda** do actionConfig as chaves que o tipo escolhido não aceita — params compartilhados (`cwd`, …), aliases de campo e meta `_*` (`_agentId`) sobrevivem; tipo desconhecido pelo catálogo (mundo aberto) e local mode seguem sem poda. De quebra a poda **auto-cura** defs que já estejam sujas. Find & Update não seta jobType (só critério) e o modo CODE deve continuar acusando o campo órfão (é lint de typo) — o drawer era a única superfície. **Validado AO VIVO** (server :19870 + vite :5199, bare repo local): repro exata do 400 via API; na UI, SCRIPT→COMMAND → aba Action já mostra os campos de COMMAND → Save **200** → draft `jobType: COMMAND` só com `command` → publish **200** → YAML no Git com `params.command` e sem `scriptPath`; card do canvas vira COMMAND; `tsc` verde (erros de eslint no arquivo são pré-existentes, conferido contra o HEAD). |
| ✅ | ~~**Linhas de dependência POR PAR de instances — cópias forçadas ficavam soltas no grafo; a API não dizia QUAL cópia do pai satisfez cada consumidor**~~ | **Feito (2026-07-14, report do usuário "forcei os 0001 e ficam vários, eles não ficam presos — as linhas têm que exibir se existe dependência e o status dela"):** o builder do Monitoring guardava **UMA instance por def** (`Map<defId, JobInstance>`) — com várias cópias do mesmo job no dia (Order Force/rerun), só a última do snapshot ganhava linha; as outras cópias flutuavam sem aresta nenhuma e o dagre nem as posicionava na cadeia. Agora o mapa é **multimapa** (`Map<defId, JobInstance[]>`) e o canvas desenha **uma linha por PAR** (cada cópia do pai → cada cópia do filho: a dependência declarada existe entre todas). A cor de cada par é **claim-aware de verdade**: novo campo `depsClaims [{from, parentInstanceId}]` na API (`attachDepClaims` junta `dep_claims × dep_events` pra expor a instance produtora do evento clamado; R10: sempre `[]`, nunca null) — **verde ✓** só no par produtor→consumidor REAL; **cinza** neutro quando o par não satisfez (pendente, ou o consumidor já foi satisfeito por OUTRA cópia — inclusive pai NOTOK depois do latch: a linha verde/cinza é história, R6); **vermelho ✗** quando aquela cópia do pai falhou/cancelou e o consumidor segue órfão. O CARD (WAIT EVENT) segue **def-level** (`isDepSatisfied` agrega as cópias: um evento de QUALQUER cópia libera, R2) — `isWaitingOnDeps` mudou de assinatura pro multimapa (drawer/menus juntos). `pageInstances` também passou a anexar claims (o modo windowed pintava pelo fallback). Warning de invariante recalibrado: só acusa se NENHUMA cópia do pai explica o filho ter partido. Spec `docs/conditions-events.md` atualizada no mesmo commit (§"Linhas do Monitoring — por PAR"). **Teste novo:** `api/depclaims_api_test.go` (2 cópias OK do pai + 2 consumidores: `depsClaims` do consumidor aponta a-1 e NÃO "qualquer a"; sem claim = listas vazias, nunca null); suíte Go + `tsc` verdes. **Validado AO VIVO** (`regente dev` :8791, SPA single-origin, par DRON-JOB-0001→0002): 2× Order Force no 0001 + 2× no 0002 → **9 linhas** (3 cópias × 3 consumidores); daily 0002 verde SÓ da cópia `FORCE-…950` (o evento que ela clamou), cópia OK do 0002 verde SÓ da `FORCE-…951`, segunda cópia do 0002 em **WAIT EVENT** com as 3 linhas cinzas (sem evento livre — consumo 1:1 correto); inject-failure na 0001 da daily → linha dela pro consumidor órfão ficou **vermelha** e pros já-satisfeitos seguiu cinza neutro; zero warning de console. |
| ✅ | ~~**Consumo de evento é PERMANENTE no OK (rerun ia direto) + bypass do Run Now pegajoso + crash `blockers: null` + editor de Conditions (F16) no Design + SPEC única de condições/eventos**~~ | **Feito (2026-07-14, report do usuário "rerun no 0002 rodou, não devia"):** **(1) Rerun após OK re-rodava sem evento novo.** O modelo schemaV15 tratava rerun do consumidor como "devolve os eventos ao pool" (`ResetDepClaims` — paridade com conditions persistentes): o próprio rerun re-clamava o evento GASTO e disparava na hora. Regra corrigida (clássico *delete input conditions on OK*): **consumo materializado no OK (real ou Set OK) é PERMANENTE** — novo `RerunDepClaims` (chamado ANTES do reset de status, unitário+bulk) converte os claims de run OK em **LÁPIDE** (`consumer_instance_id` ganha sufixo `#spent@<event>`: sai do `claimsFor`/`DepsSatisfied` — a linha do novo run reseta — mas o `UNIQUE(event_id, consumer_def_id)` continua bloqueando o evento pra definition). O rerun entra em **WAIT EVENT** até o pai emitir término NOVO; rerun após NOTOK/cancel segue re-clamando o devolvido (falha não consome). Sem migração de schema. **(2) Bypass do Run Now era pegajoso:** rerun de instance com `forced=1, mode=''` herdava o bypass e re-disparava ignorando WAIT EVENT — agora o rerun **zera o forced** quando `mode=''` (cópia Order Force mantém: nunca teve janela real). **(3) Crash "Cannot read properties of null (reading 'some')" ao dar ações:** `gateInstance` devolve slice **nil** quando não há bloqueio → `Explain` de um WAITING **runnable** (janela entre a ação e o tick — exatamente "quando eu dou ações", com o drawer aberto refazendo o Explain a cada 3s) serializava `"blockers": null` → `exp.blockers.some(...)` derrubava o app inteiro no ErrorBoundary. Fix nos DOIS lados: server garante `[]` + front blinda com `?? []` (server antigo). **(4) Editor de Conditions (F16) no Design** (pedido: "cravar o set-condition do On/Do como dependência de entrada de outro job"): aba **Dependências → Conditions** com 3 editores de chips — Entrada (`conditionsIn`, gate WAIT CONDITION) · Saída＋ (`conditionsOutAdd`) · Saída− (`conditionsOutRemove`) — com **datalist do vocabulário do escopo** (nomes colhidos de conditionsIn/Out* e ações set-condition de todas as defs; vínculo é o nome exato, typo quebra) e **referência cruzada** por chip ("criada por: X" / "consumida por: Y" / "ninguém cria — evento externo?"); contador da aba soma conditions; hint no On/Do set-condition apontando o circuito; round-trip completo (estado→buildDef→adapter, que já viajava os campos). **(5) SPEC ÚNICA:** novo **`docs/conditions-events.md`** — os DOIS sistemas de dependência (eventos consumíveis das setas × conditions nomeadas), regras numeradas R1–R10, tabela ação×efeito, invariantes ("o que nunca pode voltar a acontecer"), mapa de código e checklist obrigatório antes de mexer na área — pra bug de semântica não nascer de novo por reconstrução de memória. **Testes:** `TestDepEvents_RerunConsumerAfterOKWaitsFreshEvent` (o bug do 0002) + `RerunConsumerAfterNotOKReclaims` + `RerunAfterSetOKWaitsFreshEvent` (substituem o teste da regra antiga) · `TestRerun_ClearsRunNowBypass` (Run Now zera / Order Force mantém) · `TestExplain_Runnable` endurecido (JSON `"blockers":[]`, nunca null); suíte Go inteira + `tsc` verdes. **Validado AO VIVO** (server :18777 demo + vite :5199, par 0001→0002): 0002 OK → rerun → **WAITING/WAIT EVENT** com Explain "aguardando NOVO término de '0001' — o último evento já foi consumido por uma execução OK" (6s+ de tick sem rodar) → rerun no 0001 → 0002 clamou o evento fresco e rodou; ciclo repetido 3× (lápides `#spent@1/3/6/10` no DB, contabilidade exata: 5 términos do pai = 4 gastos + 1 vivo); Set OK em WAIT EVENT segue OK na hora e rerun DEPOIS do Set OK volta a WAIT EVENT; editor de Conditions salvo e reaberto no draft com chip persistido e cross-ref ("ninguém cria esta condition no escopo"). |
| ✅ | ~~**12 bugs de comportamento (BUG-1…BUG-12): Run Now×WAIT EVENT · rerun×CONFIRM · Set OK materializa · imediatismo do tick · carry não bloqueia fresca · ações contextuais/rótulos/agente na UI · setas atrás do card**~~ | **Feito (2026-07-14):** a leva inteira de bugs reportados em 2026-07-13 (BUG-1…9) + os 3 adicionados direto no GitHub (BUG-10…12) fechou de uma vez, agrupada em 3 frentes. **Scheduler (Go):** **(BUG-1)** o Run Now sobre uma cópia criada por Order Force não limpava o `force_mode='order'` — o ramo forced do tick (`ForceMode != order`) nunca ativava e o job seguia preso em WAIT EVENT; agora `POST /instances/{id}/force` seta `force_mode=''` explícito (bypass total). **(BUG-2)** o rerun zerava `confirmed=0` de propósito ("re-exige Confirm") — invertido: **`confirmed` SOBREVIVE ao rerun** (unitário + bulk); job já confirmado re-entra direto no gating normal. **(BUG-4)** `SetOK` emitia o dep-event mas NÃO aplicava as **ConditionsOut (F16)** — extraído `applyConditionsOut` (reusado pelo FinishInstance) e chamado no Set OK: dependentes por condition destravam igual a um término OK real; rerun do produtor já re-emitia evento (schemaV15). **(BUG-3, server)** `SetOK` passou a valer para **WAITING** (job em WAIT EVENT conclui OK na hora, sem esperar o evento), com guarda de corrida (`UPDATE … AND status=?` — tick reivindicando no meio não é sobrescrito); RUNNING segue rejeitado. **(BUG-10/11)** ação que deixa job elegível AGORA passou a **cutucar o tick** em vez de esperar o próximo ciclo: rerun (unitário + bulk), Set OK, release em lote e `POST /conditions/{name}/set` (Run Now e confirm já cutucavam) — "job que recebe condição/rerun/Run Now roda na hora exata"; textos do Explain que prometiam "próximo tick" viraram "despacho imediato". **(BUG-12)** o check de existência do RunDaily ignorava carry: instance **CARREGADA (carried_from≠'') não conta mais como "já existe"** — a fresca do dia entra AO LADO da carregada (New Day clássico: NOTOK de ontem fica em tratamento, o job de hoje roda normal); idempotência preservada (só a fresca bloqueia duplicata). **UI (React):** **(BUG-3)** job em WAIT EVENT: menu de contexto e drawer **sem Cancel** e **com Set OK**; a régua é a MESMA do card (`isWaitingOnDeps` exportado do canvas-layout — claim-aware, schemaV15). **(BUG-5)** job no gate CONFIRM (card violeta): menu e drawer só oferecem **Confirm e Hold** (sem Run Now/Cancel/Skip/Set OK/Chaos). **(BUG-6)** rótulo "Confirmar" → **"Confirm"** (padrão inglês das ações). **(BUG-7)** aba **General** do drawer ganhou o campo **Agent**: executor REAL da instance (`output.agentId`) > pin da def (`_agentId`, "pinned") > "auto — picked by capability at dispatch". **(BUG-8)** o dropdown de agente do Design não escreve mais sufixo de capability depois de **SERVER-AGENT** (agentes externos seguem mostrando caps). *Nota honesta:* o fix é de RÓTULO — as capabilities do embutido seguem deliberadamente HTTP/REST (rodar COMMAND no host do control-plane é vazamento de privilégio; ver `internal/serveragent`); se a intenção for o embutido executar qualquer jobType, é mudança de produto/segurança a decidir à parte. **Canvas (BUG-9):** a raiz das setas "nascendo atrás do card" é que, com `node.handles` presente, o `parseHandles` do @xyflow/system usa **SEMPRE** a geometria estática nos rebuilds (a medição do DOM não reassume — rebuild a cada tick reseta) — e o fallback foi calibrado pro card de 55px ANTES da linha de tags própria (⚡FORCED/👻GHOST, leva de 2026-07-13) que deixa o card ~72px: a âncora de saída caía DENTRO do card. Fix: **duas variantes de handle estático** (`jobHandles(55)` base · `jobHandles(72)` tagged), escolhidas por card no builder do Monitoring (`inst.manual \|\| inst.dryRun`). **Testes novos:** `api/bugs_behavior_test.go` (Run Now limpa force_mode · rerun preserva confirmed unitário+bulk · Set OK de WAITING emite dep_event · rejeita RUNNING) + `scheduler/setok_bugs_test.go` (Set OK de WAITING/NOTOK materializa ConditionsOut + estados inválidos) + `TestCarryOver_CarriedDoesNotBlockFreshDaily` (carregada+fresca coexistem, re-rodar não cria 3ª) reescrito do teste da regra antiga; suíte Go inteira + `tsc` verdes. **Validado AO VIVO** (server :18777 demo-mode + vite :5199, workspace pai→filho/conf/solo): FILHO em WAIT EVENT → menu `Run Now·Hold·Set OK` (sem Cancel) e drawer idem; CONF violeta → menu/drawer só `Confirm·Hold`; General mostra `Agent: auto`; **Set OK no PAI WAITING → FILHO clamou (`depsSatisfied:['pai']`) e rodou sozinho em <3s**; confirm→OK→**rerun manteve `confirmed=true` e re-rodou direto** (sem voltar pro CONFIRM); **cópia Order Force presa em WAIT EVENT (Explain: "aguardando NOVO término") → Run Now → OK em <3s**; card FORCED medido 74.5px real com a seta nascendo em y=231.5 contra fundo do card em 231.3 (**na pontinha**; antes ~17px dentro) e cards base 55.5px; zero erro de console. BUG-12 validado pelo teste de unidade (virada de daily não é reproduzível ao vivo em sessão). |
| ✅ | ~~**Consumo de evento só se materializa no OK (falha/cancel devolvem a condição)**~~ | **Feito (2026-07-13, refinamento do usuário sobre o schemaV15):** a regra que faltava no modelo de eventos consumíveis — *"se o job2 rodar ok, deleta o evento; se der erro, não deleta"*. Antes o claim era latch INCONDICIONAL: o consumidor que FALHAVA ficava com o evento preso pra sempre (um clone forçado entrava em WAIT EVENT mesmo com o original NOTOK — a condição tinha sido "gasta" por uma execução que não aconteceu). Agora: **(1)** término **NOTOK terminal** (pós-retries; durante os retries o claim segue seguro) DEVOLVE os eventos clamados pro pool (`FinishInstance` → `ResetDepClaims`); **(2)** **cancel** do consumidor idem (handlers unitário + bulk — cancel do PAI segue sem tocar claim de ninguém); **(3)** o **backfill de consumo histórico** passou a contar só RUNNING/OK (`status IN` em vez de `NOT IN (WAITING,HELD)`) — senão ele entregava o evento devolvido DE VOLTA ao próprio job falho no tick seguinte; bônus: **Set OK reconsome lazy** (instance OK sem claim ganha prioridade na próxima disputa — coerente com "OK consome"). OK segue latch eterno (linha verde = história) e rerun do consumidor segue resetando (inalterados). **Teste novo** `TestDepEvents_NotOKReleasesEventBackToPool` (falha devolve → clone clama e roda sem rerun do pai → backfill não devolve ao falho) + suíte inteira verde. **Validado AO VIVO** (server real, jobs HTTP no SERVER-AGENT, sem demo-mode): JOB1 OK → JOB2 (url morta) NOTOK com `depsSatisfied` voltando a `[]` · JOB3 OK mantém `['JOB1']`; clone de JOB2 **rodou na hora** (consumiu o evento devolvido); clone de JOB3 ficou **WAITING** (OK deletou a condição); rerun de JOB1 → evento novo → só o clone pendente (JOB3-FORCE) clamou e rodou OK. Front intocado (a régua claim>já-rodou>estado-vivo já cobre: NOTOK sem claim segue com linha verde por ter rodado). |
| ✅ | ~~**Linhas de dependência sumidas atrás do fundo sólido da folder**~~ | **Feito (2026-07-13, report do usuário):** depois da leva do schemaV15, TODAS as linhas de dependência do canvas "sumiram" — pareceu regressão da semântica de claims, mas os claims estavam CERTOS (reproduzido ao vivo: daily clama o evento, cópia forçada espera término novo, 2 cópias forçadas do mesmo job disputam 1 evento e só uma fica verde). A raiz era o item (7) da mesma leva: o fundo da folder virou tinta **SÓLIDA** (composta sobre `--v2-bg-canvas` pros dots não vazarem) — e a camada de edges do React Flow pinta ABAIXO dos nós, então o retângulo opaco da lane (zIndex 0) passou a COBRIR as linhas (o quase-transparente antigo deixava ver através; DOM tinha as 4 edges com path e stroke corretos, `elementsFromPoint` no meio da linha devolvia a lane). **Fix de 1 linha:** `zIndex: 5` em `makeEdge` (canvas-layout.ts) — edges acima da lane (0), abaixo dos cards (10). **Validado AO VIVO** (server :18742 + vite :5199): linhas visíveis de novo, verde ✓ só nas instances com claim, cinza nas cópias sem evento; `tsc -b` verde. |
| ✅ | ~~**Fase Z (artefatos): case study técnico + post LinkedIn prontos**~~ | **Feito (2026-07-13):** o ÚLTIMO gate do roadmap ganhou seus artefatos. **`docs/case-study.md`** — case study completo em 10 seções: o problema (licença/lock-in/jobs fora do Git), as 4 apostas de arquitetura (Git-nativo · imutabilidade como regra de produto · monolito operável com serverless opcional · fonte única de decisão), a semântica enterprise clássico nas bordas (New Day/carry-over, dependências como EVENTOS consumíveis, force em dois gestos, retry durável), os diferenciais (Explain/What-If/MCP/DevEx CLI), a escala validada @1M (17s write · 51ms summary · 37 rows no DOM), confiabilidade, enterprise, deploy 1-caixa e 6 lições transferíveis; números REAIS medidos no repo (40,5k LOC Go · 23,9k LOC TS · 372 testes Go em 86 arquivos · 241 commits). **`docs/linkedin-post.md`** — post pronto pra colar em DUAS versões (principal ~2200 chars com hook/bullets/lição + curta) + notas de publicação (prints sugeridos, link no 1º comentário, alternativa p/ repo privado). **Honesto:** a PUBLICAÇÃO é ação manual do usuário (linha própria no §Backlog) — nenhum post foi feito por agente. |
| ✅ | ~~**Dependências como EVENTOS consumíveis (claims por instância) + SERVER-AGENT embutido + pin estrito + 4 fixes de UI**~~ | **Feito (2026-07-13, 6 reports do usuário numa leva; schemaV15):** **(1) Semântica de dependência reescrita — eventos com CONSUMO por instância.** Antes a aresta era derivada do status VIVO do pai: rerun do pai "apagava" as linhas verdes de quem já rodou, cancel pintava tudo de vermelho, e uma CÓPIA forçada de um job cuja dependência "já rodou" nascia com a condição aceita (o MESMO término satisfazia duas instances). Agora: todo término terminal (OK/NOTOK pós-retries, Set OK) publica um **evento imutável** (`dep_events`); a satisfação da aresta é um **claim/latch** do consumidor sobre um evento livre (`dep_claims`, UNIQUE(event×consumer_def) + UNIQUE(consumer×aresta)) — **um evento satisfaz NO MÁXIMO uma instance de cada definition** (a cópia forçada espera um término NOVO; Explain diz "o último evento já foi consumido por outra instance — rerun no upstream libera"), **rerun/cancel do PAI não tocam claims feitos** (a linha verde é história da instance), e **rerun do CONSUMIDOR reseta os claims dele** (eventos voltam pro pool; handlers unitário+bulk). Tick ganhou pré-passe de claims ANTES do gate de janela (a daily reserva o evento mesmo pré-horário — cópia forçada não rouba; prioridade determinística daily>forçada>horário>id); backfill lazy dá eventos implícitos a terminais pré-feature e o consumo histórico a quem já rodou (migração transparente no meio do dia). **Order Force mudou de contrato:** cria a ordem fora do AGENDAMENTO mas **respeita os gates de runtime** (deps por evento/conditions/agente/recursos/Confirm) — `force_mode='order'`; o "Run Now" (instance existente) segue bypass total (`force_mode=''`). Front: `depsSatisfied[]` viaja na API/store; a cor da linha é POR INSTÂNCIA (claim>já-rodou>estado vivo; pai OK sem claim = pendente) e o WAIT EVENT deriva da MESMA régua. **5 testes novos** (`depevents_test.go`: cenário completo do usuário · rerun/cancel do pai preservam latch · evento não consumido 2× (daily vence a forçada) · rerun do consumidor re-clama · SetOK/on-failure emitem) + suíte inteira verde. **Validado AO VIVO** (server real + SPA @origin): A OK → B OK deps:['job-a'] → force cópia → WAITING/WAIT EVENT com o Explain exato → rerun A → **claim da B original intacto** + cópia clama o evento novo e roda; cancel de A no meio → claims das duas B intactos; edges computadas verde/verde/vermelho no DOM. **(2) SERVER-AGENT embutido** (`internal/serveragent`): todo server nasce agente HTTP/REST — registra no hub (dispatchável/pinável) E na tabela `agents` (tela de Agentes/seletor), executa o espelho fiel do runREST do agente (method/url/headers/body/expectStatus) e devolve por FinishInstance; flag `-server-agent` (default ON; OFF em demo-mode). Jobs do teste ao vivo rodaram HTTP REAL nele (`agent: SERVER-AGENT`). **(3) Pin de agente ESTRITO:** `hub.Dispatch` pinado não cai mais em PickAgent (offline = DispatchNoAgent → WAIT AGENT até o agente voltar — validado ao vivo: job pinado em agente-A inexistente ficou WAITING "agente 'agente-A' offline" com SERVER-AGENT online do lado); JobConfigDrawer: job NOVO nasce PINADO por padrão no 1º agente online com a capability do jobType (usuário pode trocar; SSH fica agentless). **(4) Force não lista mais DRAFT:** com design session ativa o cache de defs é o do CLONE (session-routed) e o menu Force ▾ listava job nunca publicado; novo `publishedDefs` (sempre `/api/definitions`) alimenta Force menu/hasDefs/canvas do Monitoring/drawer/context-menu + guard com toast "publique antes de ordenar". **(5) Tags do card pra BAIXO do nome:** FORCED/GHOST numa linha própria sob o label (o nome não é mais espremido); tag ✋CONFIRM **descontinuada** (o card violeta + status "CONFIRM" já dizem — redundância). **(6) 4 bolinhas de status da topbar removidas** (ACTIVE JOBS já dá o tracking). **(7) Folder com cor SÓLIDA** (tinta composta sobre `--v2-bg-canvas` — os dots do Background ficam só FORA de folders/jobs). Suíte Go completa + `tsc`/`vite build` + eslint (zero lint novo) verdes. |
| ✅ | ~~**Erro de publish agora diz QUAL job/campo falta (era só "schema")**~~ | **Feito (2026-07-12, report do usuário):** ao publicar um job com config incompleta, o `ErrorDialog` mostrava só o título "Erro 422" e o detalhe técnico "schema" — inútil. O server SEMPRE mandou o suficiente (`{error:"schema", message:"N job(s)…", jobs:["team/id: COMMAND.command required", …]}`, gate ADV-1 do publish estrito), mas o front tinha o mesmo bug em **dois** pontos: liam o código de máquina `error` **antes** de `message` e jogavam fora a lista `jobs`. **Fix:** `extractMessage` (`error-format.ts`) passou a preferir a `message` humana e **anexar a lista** de jobs/violations com bullets (qual folder/job, qual campo obrigatório falta); `classifyError` ganhou branches dedicadas pra `error:"schema"` (título "Job(s) com configuração incompleta" + dica: COMMAND precisa de command, HTTP de url, DATABASE de driver/dsn/sql) e `error:"policy"` (publish bloqueado por `policies.yaml`); `server-client.ts` alinhado (mensagem humana antes do code no `Error.message`/logs). Só camada de apresentação — nada de validação/regra mudou. **Verificado** exercitando as funções reais com o payload exato do 422: agora renderiza título+dica+"2 job(s)…\n• marketing/nightly-etl: COMMAND.command required\n• ops/health-check: HTTP.url required"; `tsc -p tsconfig.app.json` limpo. |
| ✅ | ~~**Cadeado de HOLD por escopo (folder × individual) + Run Now para de centralizar**~~ | **Feito (2026-07-12, report do usuário):** dois pedidos sobre a pausa de folder (D-2) e o Run Now. **(1) Cadeado por escopo** — a pausa de folder e o hold individual usavam o MESMO status HELD, sem distinção: agora a instância guarda a ORIGEM do hold numa coluna nova **`hold_scope`** (schemaV14: `''` = individual, `'folder'` = segurado por uma pausa de folder). O `pauseFolder` marca `'folder'` no UPDATE em massa; o `resumeFolder` passou a escopar `AND hold_scope='folder'` (destrava SÓ o que a folder segurou — holds individuais SOBREVIVEM ao Retomar da folder); o `holdInstance` marca `''`; e o **`releaseInstance` barra o folder-held com 409** ("libere pela folder, não individualmente") — a regra pedida: *o hold dado na folder só sai na folder inteira*. O `summary` ganhou **`pausedFolders[]`** (folders com ≥1 job folder-held) pro modo windowed. **UI:** o `holdScope` viaja server→store→canvas/sidebar; **cadeado ÂMBAR** (`#f59e0b`) nos jobs segurados pela folder **e na própria folder** (faixa+ícone no header da sidebar, botões pausar/retomar em estado "pausada") vs **cadeado VIOLETA** (`#c4b5fd`) do hold individual — mesma convenção no card do canvas (`JobNodeV2`) e nas linhas da sidebar; o **Release** some/desabilita (menu de contexto + drawer) pro folder-held apontando o Retomar da folder. **(2) Run Now não centraliza mais** — o `handleRunNowInstance` (Monitoring) chamava `setPendingFocusId`, dando um "pulo" de câmera a cada Run Now; removido (só seleciona/destaca, como Hold/Release/Cancel/Confirm) — a câmera é do usuário. **Testes:** `TestFolderHold_BlocksIndividualRelease` (pause→scope='folder', release individual→409 e segue HELD, `pausedFolders=[PIX]`, resume destrava só o folder-held deixando o individual, aí o release individual funciona e `pausedFolders=[]`) + `TestFolderPauseResume_PreservesState` segue verde; `go test ./internal/api ./internal/scheduler ./internal/db` + `tsc -b` + `vite build` verdes, zero lint novo. **Validado AO VIVO E2E** (server `regente dev` :18686 com jobs runAt futuro = board WAITING estável + preview :5199): pausei PIX → 3 jobs com cadeado âmbar + folder com cadeado/estado pausado; hold individual em CORE-1 → cadeado violeta; release individual do PIX-held = **409** (curl) e item **"Release (segurado pela folder)" DISABLED** (menu) / **"Release (folder)" DISABLED** com tooltip (drawer); release do self-held CORE-1 = **200** / Release ENABLED; ▶ Retomar PIX → jobs voltam WAITING sem cadeado, folder destravada, CORE-1 segue travado (tudo AO VIVO via WS `instance.bulk`); Run Now no PIX-JOB-002 → job foi a OK (forced) com o **transform do viewport IDÊNTICO antes/depois** (`translate(6px,108px) scale(0.5)`). |
| ✅ | ~~**4 temas CLAROS (Claro · Branco Azul · Sépia · Cinza Claro)**~~ | **Feito (2026-07-11, pedido do usuário):** até então os 13 temas eram todos escuros; entraram 4 **claros** (fundo off-white, não branco puro, com texto escuro). **Como:** cada tema é um `:root[data-theme=…]` em `app/src/v2/tokens.css` que sobrescreve os `--v2-*` — mas os claros precisam sobrescrever **também** os tokens Tailwind `--color-*` (definidos em `index.css` e NUNCA tocados pelos escuros, porque todos eram escuros): o `body` lê `--color-bg-deep` e o **canvas do React Flow** lê `--color-bg-canvas` → sem isso o fundo do grafo/body ficaria preto sob um tema claro. Também setam `color-scheme: light` (controles nativos coerentes). Acentos escolhidos p/ contraste duplo: legíveis como texto branco no `.v2-btn-primary` (bg=accent) E como texto no pill ativo (`accent-deep` = tint pálido). O **logo** `/logo-r.png` é branco/transparente e sumiria no claro → classe `.app-logo` (topbar + `/portal`) recebe `filter: brightness(0)` nos temas claros; o **login segue escuro por design**, usa o logo sem a classe, não é afetado. `theme.ts` ganhou os 4 ids + swatches. **Validado AO VIVO** (vite :5199): os 4 temas resolvem canvas/body claros + `color-scheme:light`, **auditoria de contraste no chrome = 0 elementos < 3:1** nos 4, logo com `brightness(0)`, tema `escuro` inalterado (`#000`/`#0a0a0a`); `tsc -b` + `vite build` verdes. **Ressalva honesta** ([[honest-backlog]]): os badges hardcoded do `JobNodeV2` (gate ✋CONFIRM violeta e ⏳AGENT azul — sinais salientes cross-tema, projetados p/ fundo escuro) ficam com legibilidade fraca sobre card claro; não mexidos p/ não regredir os 13 escuros — refinar depois se incomodar. |
| ✅ | ~~**Instaladores amistosos do agente (Linux · macOS · Windows) + macOS launchd + V6 deprioritizado**~~ | **Feito (2026-07-11):** o agente ganhou instalação "instala e esquece" estilo enterprise clássico nos 3 sistemas, e o macOS ganhou suporte a serviço (não existia). **`agent/deploy/install-agent.sh` (Linux+macOS):** detecta OS/arch, **baixa o binário** da release, e registra serviço 24/7 — **systemd** no Linux, **launchd** (LaunchDaemon `com.regente.agent`, RunAtLoad+KeepAlive) no macOS; **interativo** (pergunta servidor+token se houver TTY) e **silencioso** por env (`SERVER=/TOKEN=`) p/ frota; unit/plist embutidos (self-contained, sem repo). **`agent/deploy/install-agent-windows.ps1`:** baixa o `.exe`, pergunta servidor+token (ou `-Server/-Token`), registra a Tarefa Agendada (SYSTEM, boot, auto-restart) — funciona via `irm | iex`, TLS1.2 forçado. Ambos anexados à release; README (Agentes) reescrito com os 3 one-liners. Nenhum precisa de Docker/Go/runtime (binário estático). `bash -n` + parse PS verdes; mapeamento de asset por OS/arch conferido. **V6 (docker-compose) DEPRIORITIZADO** (decisão): o público de orquestração enterprise muitas vezes não conhece Docker → o nativo é o caminho amistoso; compose reintroduz Docker como dependência dura, então vira só opção *avançada* futura, não build alvo. |
| ✅ | ~~**Fase V · V3 + V5 — config guiada (`regente-configure`) + agente sandbox no VPS (systemd+Docker)**~~ | **Feito (2026-07-11):** fechou o gate p/ convidar amigos e a config guiada. **V5 (`deploy/vps/sandbox-agent.sh` + `regente-agent-sandbox.service`):** porta Linux do `host-demo.ps1` — os jobs `COMMAND`/`SCRIPT` dos amigos rodam **DENTRO** de um container Docker isolado (`--cap-drop ALL`, `--security-opt no-new-privileges`, `--pids-limit`/`--memory`/`--cpus`, sem mounts do host, uid 10001), **supervisionado por systemd** (`Restart=always`, templata o caminho do docker via `__DOCKER__`); reusa o `deploy/demo/Dockerfile.agent` (Go builda DENTRO do Docker → só Docker no host, sem toolchain). Env do serviço em `/etc/regente/sandbox-agent.env` (0640). Rede ligada (jobs HTTP funcionam) com nota p/ `--network none`. **V3 (`server/deploy/configure.sh` → `sudo regente-configure`):** assistente interativo — `REGENTE_TOKEN` (gera forte, recusa `dev-token`/`change-me`), **GitHub PAT via secrets provider** (`REGENTE_SECRET_GITHUB_TOKEN`, fora da DB) + repo (`REGENTE_GIT_REPO`/`_SOURCE`), domínio (informativo p/ o passo do TLS); `set_env` faz upsert idempotente (substitui/descomenta/anexa — testado) e oferece restart; exige TTY (não via pipe); instalado pelo `install-linux.sh` como `/usr/local/bin/regente-configure` e empacotado no bundle de release. `deploy/vps/README.md` (Etapa 2) reescrito p/ o sandbox. Scripts LF+exec, `bash -n` verde. **Resta só V6** (opcional, alvo é systemd). |
| ✅ | ~~**Fase V · V4 + doc 3-formas — hospedagem enterprise (nginx+TLS+domínio, systemd) + `WITH_UI`**~~ | **Feito (2026-07-11):** fechou o HTTPS estável estilo empresa e as três formas de subir. **V4 (`deploy/vps/`):** `nginx-regente.conf` = reverse proxy que termina **TLS na borda** e faz proxy pro `regente-server` no **loopback** (127.0.0.1:8080, nunca exposto) — trata **WebSocket** (`/ws/web`+`/ws/agent` com Upgrade/Connection via `map`), **SSE/long-poll** de agente (`/api/agent/`, `proxy_buffering off` + timeout 3600s), headers de borda (HSTS/nosniff/referrer/frame) e `X-Forwarded-*` p/ o IP real cair na auditoria; `enable-tls.sh` = 1 comando (`DOMAIN`/`EMAIL` → `certbot --nginx --redirect`, renovação pelo `certbot.timer`). `deploy/vps/README.md` = guia enterprise com diagrama + passo-a-passo (DNS→server→nginx→TLS→ufw) e a tabela do endurecimento que o Regente **já tem** (OIDC SSO · SIEM · mTLS server↔agente · RBAC/ACL · secrets provider · HA Postgres · agentes outbound · token forte). **Doc 3-formas:** `install-linux.sh` ganhou `WITH_UI` (0=só API, comenta `REGENTE_SPA_DIR` idempotente; default=server+UI) e a criação do `server.env` foi movida p/ antes do bloco de UI; README raiz reescrito em **Forma 1 (só server)** · **Forma 2 (server+UI, recomendado VPS)** · **Forma 3 (server+agente)**, cada uma em release e código-fonte. Scripts LF+exec, `bash -n` verde (peguei uma apóstrofe em `${EMAIL:?…Let's…}` que quebrava o parser). **Restam V3, V5** (V5 = agente sandbox no VPS, gate real p/ convidar amigos)**, V6**. |
| ✅ | ~~**Fase V · V1+V2 — install single-origin (UI junto) + bundle nas Releases + one-liner `curl \| sudo bash`**~~ | **Feito (2026-07-11):** empacotamento do deploy "1 caixa" num VPS Linux — o core já fazia tudo, faltava a cola. **V1 (UI no mesmo install):** `server/deploy/install-linux.sh` agora detecta a SPA buildada (`$SPA_DIR` ou `../app/dist`, layout que vale pro checkout de código E pro bundle de release), copia pra `/var/lib/regente/app`, e injeta/descomenta `REGENTE_SPA_DIR` no `/etc/regente/server.env` (idempotente — testado nos 3 casos: linha comentada→descomenta · ausente→anexa · reexecução→1 linha ativa) → o server serve **UI+API+WS numa origem só** (o front já resolve `@origin`→`window.location.origin`, funciona atrás de qualquer domínio/túnel sem rebuildar). `server.env.example` ganhou a chave `REGENTE_SPA_DIR` documentada. RUN_USER passou a cair em `SUDO_USER` (roda bem via `curl | sudo bash`). Sem SPA presente, degrada pra API-only com aviso. **V2 (Releases + one-liner):** `release.yml` reescrito — job `spa` builda a UI **uma vez** (`VITE_REGENTE_SERVER_URL=@origin`, node 20) e vira artifact; o job `build` (matrix +linux/arm64) monta por arch Linux um **bundle "caixa única"** `regente-server_linux_<arch>.tar.gz` (binário + `app/dist` + `deploy/` no layout que espelha o repo) e anexa junto dos binários crus; um `install.sh` novo na raiz (also atachado ao release) é o **bootstrap** `curl -fsSL …/releases/latest/download/install.sh \| sudo bash` que detecta arch (amd64/arm64), baixa+extrai o bundle e delega pro `install-linux.sh` — **sem Go/Node no VPS**. Scripts validados com `bash -n`; YAML sem tabs. **Restam V3–V6** (bootstrap interativo · HTTPS estável · demo Linux sandbox · compose). |
| ✅ | ~~**Fix "Run Now": força a instance EXISTENTE (bypass de gates) em vez de criar um job novo**~~ | **Feito (2026-07-11, report do usuário):** o "Run Now" no Monitoring **criava uma nova ordem forçada** (`POST /api/definitions/{id}/force` → nova instance `…-FORCE-HHMMSS`) em vez de destravar o job que o operador clicou. Semântica corrigida pra bater com o clássico "Force": o **MESMO** job passa a bypassar as condições impeditivas de execução (janela/deps/conditions/recursos) e roda; **agente indisponível e Confirm NÃO são bypassados** (o tick segura até resolver) — nenhuma instance nova é criada, o snapshot imutável da ordem é preservado. **Backend:** novo `POST /api/instances/{id}/force` (writer + folder-write) que dá `UPDATE status=WAITING, forced=1, scheduled_at=now` na instance WAITING/HELD e cutuca o tick (`go Scheduler.Tick()`, leader-gated) — o ramo `forced` do `tickOnce`, que já existia e já honrava agente+Confirm, faz o resto (reuso puro, zero lógica nova de dispatch). O `POST /definitions/{id}/force` (Order Force = ordem nova) segue existindo e é o que o **Design** usa. **Front:** `forceRunInstance(id)` no `server-instance-store` + bridge no `runtime-bridge`; no `V2Preview` o item "Run Now" do menu de contexto do **Monitoring** passa a chamar `forceRunInstance(inst.id)` (Design segue em `forceInstance(def)`); no modo local o tick passou a tratar `manual` como bypass de deps (paridade com o server) + `forceRunInstance` reagenda a instância pra agora. **Testes:** `TestForceRun_ExistingInstanceBypassesDep_NoNewInstance` (WAITING preso em WAIT_DEP → force → despacha bypassando a dep, A segue RUNNING = bypass e não satisfação, **contagem de instances inalterada**) + `TestForceRun_DoesNotBypassConfirm` (confirm:true forçado segue WAITING até confirmar); suíte Go completa verde, `tsc` limpo. |
| ✅ | ~~**VAL-1 + VAL-2 (FECHA a trilha Validação em infra real): secrets via provider · SSH/agente como serviço)**~~ | **Feito (2026-07-11):** os dois últimos resíduos de validação fecharam AO VIVO — o backlog agora é só a Fase Z. **VAL-1 (secrets via provider)** — o código do H3 já existia; faltava provar em boot real. Server compilado, 4 boots + unit: **(a)** `-secrets-file` (FileProvider, JSON `{github_token,webhook_secret}`) → boot loga `[secrets] provider chain: env->file`, `github_token resolvido via provider`, `webhook_secret resolvido via provider`, `[github] auth=env-token webhook=true` **sem nenhuma flag/env**; **(b)** MESMO DB, relançado SEM provider/flag/env → `auth=none webhook=false`: o segredo do provider **NUNCA foi persistido no `settings` em claro** (prova a motivação do H3 pela via de leitura do próprio server); **(c)** `REGENTE_SECRET_GITHUB_TOKEN`/`_WEBHOOK_SECRET` (EnvProvider) → também resolve via provider; **(d)** com `-github-token` E `-secrets-file` presentes, o provider **não é consultado** (`flag/env > provider` — a precedência documentada no `main.go`). `go test ./internal/secrets` verde (env>file + GetOr fallback). **VAL-2 (SSH/agente como serviço em host com sshd)** — validado com Docker: **serviço systemd REAL** via os artefatos de deploy de verdade (`install-linux.sh` + `regente-agent.service`) num container `jrei/systemd-ubuntu` → `systemctl is-active` = **active(running)**, **enabled** no boot; `kill -9` do PID → **systemd respawn** (`NRestarts=1`, `Restart=always`) com `connected` no journal (prova a resiliência do "como serviço"). **Host com sshd REAL** = container OpenSSH (`linuxserver/openssh-server`): o **agente-systemd** (roteado por `agentId`) fez **SFTP de verdade** (`exitCode=0`) com checksum fim-a-fim + **host-key pinning** (o `x/crypto/ssh` negocia a chave **ECDSA** `SHA256:CH3D…`, não a ED25519) → o arquivo aterrissou em `/config/incoming` do sshd. Um **2º agente** (processo no host Windows) provou o **round-trip completo**: upload OK (o `sha256` DENTRO do container == origem), download OK (bytes idênticos de volta) e **2 pins ERRADOS → NOTOK** (o pinning barra o handshake — negativo tão importante quanto o positivo). **Ressalva honesta** ([[honest-backlog]]): a **Task Windows SYSTEM/boot** (`install-windows.ps1`) exige **admin** — `schtasks`/`Register-ScheduledTask` deram *Acesso negado* nesta sessão sem elevação; como o gate é "systemd **/** Task Windows" (ou-um-ou-outro), o ramo **systemd fecha por inteiro** e o script Windows fica revisado à espera de um host com privilégio. Toda a infra live (containers, network, processos) foi derrubada no fim. |
| ✅ | ~~**ARCH-3/4/5 (arredonda o serverless): lock-por-tick · transporte SSE · gatilho de daily dedicado**~~ | **Feito (2026-07-10):** varredura do `docs/` atrás de visão-de-futuro não-entregue achou o `architecture-future.md` com itens projetados que nunca viraram backlog. O usuário mandou implementar os três "próprios do core" e marcar os outros dois como decididos-não-fazer. **ARCH-3 lock-por-tick** (`scheduler/ticklock.go`) — guarda de ticks SOBREPOSTOS em duas camadas: em-processo (`atomic.Bool`, sempre — impede que os nudges `go s.Tick()` empilhem ciclos) + advisory lock cross-processo no Postgres (`pg_try_advisory_lock`, chave `RGTC` distinta da liderança `RGNT`, opt-in via `EnableTickLock()` no `-scheduler=external`). NÃO é correção (o claim atômico já garante 1 execução/instance), é higiene; o watchdog `lastTickAt` marca ANTES do guard (tick pulado ainda prova o loop vivo). **ARCH-4 transporte SSE** (`api/agent_sse.go` + `runAgentSSE` no agente, `-transport=sse`) — terceiro transporte além de WS e long-poll: stream `text/event-stream` com push IMEDIATO do dispatch (sem a janela de ~25s do poll), mesmo modelo outbound/NAT-friendly, reusa o `agentBroker`/`hub.Client` (dispatch sai por PickAgent+Send, resultados voltam pelos MESMOS POSTs /result e /output); keep-alive de 20s re-toca o broker pra não ser reaped; `handleDispatch`/`httpPost` extraídos e compartilhados com o long-poll. **ARCH-5 gatilho de daily dedicado** (`Scheduler.RunDailyIfDue()` + `POST /api/scheduler/daily`, writer-gated, leader-guarded, idempotente) — separa a cadência da daily (1×/dia) do tick de dispatch (segundos) no serverless; o Tick segue chamando `autoDailyIfDue` (backward-compat). Spec OpenAPI ganhou `/scheduler/daily`. **Validado AO VIVO** (:18490 offline): agente `-transport=sse` recebeu o dispatch de um job forçado pelo STREAM (log `dispatch→done exitCode=0`), instance OK com output `hello-from-sse`; `/scheduler/daily` respondeu 200. 6 testes Go novos (guard concorrência/nil, rota daily writer-gated, SSE streama dispatch + auth gate); suítes server+agent verdes, gofmt/vet limpos. **Decidido NÃO fazer** (menção no §Serverless): Durable execution (Temporal/Restate — contradiz single-binary/zero-infra; a corretude já vem de idempotência+claim) e Postgres-como-fila (River/SKIP LOCKED — o claim atômico já é primo disso). Reconciliado o `architecture-future.md`, que marcava NATS/hub-distribuído/adapters-de-nuvem/OTel como projetados quando já entregues. |
| ✅ | ~~**API-1 (FECHA a trilha Contrato de API): spec OpenAPI curada à mão + viewer /api-docs embutido no binário**~~ | **Feito (2026-07-10):** a condição de timing disparou — o backlog encolheu a VAL-1/2 + Z, e o API-1 sempre foi peça declarada da Fase Z; de quebra o custo caiu: a curadoria de rotas JÁ estava cristalizada no SDK `pkg/client` (ADV-6) e o padrão de servir self-contained no docsite (ADV-7). Entregue: **(1)** `openapi.yaml` escrito à mão (NÃO swaggo, decisão da spec) com **22 operações em 20 rotas** — só a superfície de integração (sistema/health·livez·readyz·metrics, query composta D-5 + NL-query, lifecycle hold/release/cancel/rerun/set-ok/confirm + force, ingest D-3 + external events, daily status/report E5, forecast F21+range, jobtypes ADV-1, archives ADV-5, quick-actions HMAC D-15, scheduler/tick) com RBAC por operação (`x-permission`), erros text/plain como são, e o verbo `QUERY` deixado FORA (OpenAPI 3.0 não modela; POST gêmeos documentados — gotcha previsto na spec). **(2)** Viewer `/api-docs` **embutido no binário via go:embed** (zero flag, sempre no ar, público como /docs) — "Swagger UI" da casa em JS vanilla zero-CDN: nav por tag, schemas em árvore com $ref resolvido, curl gerado por operação e **try-it real** (Bearer no localStorage, fetch single-origin); `/api-docs/openapi.{yaml,json}` servem o contrato cru. **(3)** Conversão YAML→JSON andando os `yaml.Node` pra **preservar a ordem curada** (json de map ordenaria alfabético). **(4)** `apidocs_test.go` trava **spec×router**: toda operação da spec tem que existir no chi (chi.Walk) — rota renomeada quebra o teste; + guard de zero CDN no viewer. Validado AO VIVO na porta 18477: viewer renderiza as 25 entradas da nav, try-it da query composta devolveu `HTTP 200 {items:[],nextCursor:""}`, e o contrato de idempotência do ingest provado na prática (1ª chamada `applied:[condition COND_API1@2026-07-10]`, retry `duplicate:true, applied:false`). Suíte inteira verde. GOTCHA YAML de flow-style documentado: `description:` com vírgula dentro de `{ }` quebra o parse — aspas simples. |
| ✅ | ~~**ADV-5..ADV-8 (FECHA a trilha Features avançadas): Archives/Retention · CLI/SDK · site de docs · executores AWS Batch/Glue/Step Functions**~~ | **Feito (2026-07-10):** as quatro últimas Features Avançadas fecharam juntas — a trilha inteira (ADV-1..8) está entregue. **ADV-5** — GC pós-daily no líder (irmão do auditGC E2) dirigido por `instance_retention_days`: dailies vencidas viram NDJSON por dia (todas as colunas, escrita atômica .part+rename, nunca sobrescreve) em `archive_dir` e saem do banco em lotes junto com events/conditions/daily_runs do dia; dia com RUNNING pula; `GET /api/archive[/file]` admin-only; campos no SettingsDialog. **ADV-6** — SDK Go `pkg/client` (fachada hand-written da superfície curada do API-1: query D-5, lifecycle, force, ingest D-3, daily E5, jobtypes ADV-1, archives ADV-5) + `regente ops` no binário DevEx, 100% sobre o SDK. **ADV-7** — `cmd/docsite` gera site estático self-contained (zero CDN/JS, goldmark GFM+unsafe, links .md→.html resolvidos por página, assets copiados) dos markdown do repo; server serve em `/docs` via `-docs-dir` (antes do NotFound do SPA); construir o site expôs fence ``` não fechado NESTE roadmap (renderizava quebrado até no GitHub) — corrigido. **ADV-8** — executores BATCH/GLUE/STEP_FUNCTION no agente, mesmo seam SigV4-stdlib do LAMBDA, submit→poll→terminal com stop best-effort no timeout (TerminateJob/BatchStopJobRun/StopExecution); registry+guia CODE+editores espelhados (aliases AWS_*); validação em conta paga fora de escopo por decisão — cobertura por fakes httptest de assinatura/protocolo/poll. Suítes server+agent+CLIs verdes, tsc+vite build ok, docs site validado ao vivo no preview. |
| ✅ | ~~**ADV-4: MFT — jobType FILE_TRANSFER nativo (local ↔ SFTP ↔ S3 pelo agente)**~~ | **Feito (2026-07-10):** o Managed File Transfer do modelo clássico virou jobType nativo. **Executor** (`agent/filetransfer.go`): `src`/`dst` aceitam caminho local, `sftp://user:pass@host:22/caminho` e `s3://bucket/chave`, combináveis à vontade (local→sftp, s3→local, sftp→sftp entre hosts diferentes); glob (`*.csv`) na origem local/sftp com destino diretório/prefixo; **escrita atômica `.part`+rename** (um FILE_WATCH com stableSec do outro lado nunca vê parcial); `checksum` relê o destino e compara SHA-256 fim-a-fim; `deleteSource` = move (só após transferir+verificar); `overwrite=false` protege destino existente; `mkdirs`; timeout do job corta a transferência no meio (deadlineReader). SFTP = `pkg/sftp`+`x/crypto` (pure-Go, zero CGO, no padrão do projeto), com senha na URL/param, `keyPath` e pin opcional `hostKeyFingerprint`; S3 = **SigV4 da stdlib reusando os primitivos do Lambda** (`aws.go`) — variante `sigv4HeadersHash` assina também `x-amz-content-sha256` (o S3 exige) e PUT streaming `UNSIGNED-PAYLOAD` (sem carregar o arquivo em memória), creds por params/envs `AWS_*`, `s3Endpoint` p/ MinIO/testes. **Espelhos completos:** schema no registry ADV-1 (`typeschema.go`, 14 campos, alias `MFT`, DRAFT×STRICT) → `GET /api/jobtypes`; caps default do agente; front = palette do Design, select do JobConfigDrawer, editor visual com `BoolSelect` novo, guia do CODE (`code-schema.ts`), Action do drawer do Monitoring (`ACTION_VERB`/`ACTION_FIELDS`), engine local de demo. **Testes:** 10 casos novos em `filetransfer_test.go` — local (checksum/atomicidade/glob→dir+deleteSource/overwrite=false/multi-exige-dir/origem inexistente), **sftp REAL in-process** (`sftp.NewServer` sobre `net.Pipe`; skip no Windows, roda na CI ubuntu) e **fake S3 httptest** que valida assinatura SigV4+`x-amz-content-sha256` (upload/download/delete, glob rejeitado, sem credencial) + casos no `typeschema_test.go`; suítes server+agent verdes, `tsc`+`vite build` ok. **Validado E2E AO VIVO** (server GitOps bare repo + agente real + preview): palette→drawer→publish (YAML no Git com os params certos)→force→agente transferiu 2 arquivos via glob com `sha256✓`, instance OK no board e output `[mft]` no drawer. GOTCHA de ambiente documentado: o WS do agente é `ws://host/ws/agent` (não `/api/agent/ws` — handshake 400 sem log no server). |
| ✅ | ~~**ADV-1 + ADV-2 + ADV-3: schema por jobType · roteamento por ambiente · What-If/Statistics**~~ | **Feito (2026-07-10):** as três primeiras Features Avançadas fecharam juntas. **ADV-1** — `domain/typeschema.go` = registry declarativo com o contrato de params dos 16 jobTypes (obrigatórios, kinds, enums, aliases de tipo E de campo, regras cross-field); validação em duas forças (DRAFT no save da session — typo/kind na hora, sem cobrar obrigatórios; STRICT no publish/write direto — 422 estruturado por job) + `GET /api/jobtypes`. Construir o registry expôs desalinhamentos REAIS validador×executor, todos corrigidos: LAMBDA `functionName`×`function` (cada lado lia um — aceitos os dois), payload objeto da UI descartado pelo agente, `expectStatus` escalar/CSV ignorado, `port` numérica do SSH dropada, `insecureTLS` só string. **ADV-2** — `def.environment` (F20, inerte desde sempre) agora ROTEIA: `hub.EnvMatch` (sem label = coringa; ambos com label = bate case-insensitive), flag `-env` no agente (WS + HTTP long-poll), PickAgent/HasAgent/Dispatch filtram, pin em env conflitante = WAIT_AGENT com motivo no Explain, presença R5 propaga env (vale cross-nó), chip ◉ na tela de Agentes. **ADV-3** — What-If: `POST /api/whatif` projeta a diária baseline×cenário (função pura estilo Forecast; mesma `IsScheduledOn`, p50 real do D-4, semântica de deps do engine — falha simulada BLOQUEIA on-success e DESTRAVA recovery on-failure) + `WhatIfPanel` no Monitoring; Statistics: `GET /api/analytics/jobstats` (runs/successRate/min/avg/p50/p90/max sobre OK + última execução) na aba Stats do drawer. Testes novos em typeschema/whatif/jobstats/hub_env/bus; suíte inteira verde (server+agent+CLIs), tsc+vite build ok. |
| ✅ | ~~**Refinamento UI: filtro do guia CODE só por TAG + cursor de pan nativo do SO**~~ | **Feito (2026-07-10, pedidos do usuário):** (1) o filtro do Guia do schema (modo CODE) casava tag+texto+formas — passou a casar **só o NOME da tag** (descendentes contam), placeholder "Filtrar por tag…". (2) Cursor do canvas: a 1ª tentativa (CSS `grab`/`grabbing`) ficou ruim de propósito documentar — grab/grabbing são **bitmaps internos do browser** (mão branca) que IGNORAM o tema de cursor do Windows, e o `cursor` no body perdia pro `pointer` dos cards. Solução final: **nada de mão no hover** (seta nativa) e, SÓ durante o arrasto, `body.canvas-panning` + regra `body.canvas-panning *{cursor:move!important}` — o **Mover NATIVO do SO** (respeita o tema de cursor do usuário, igual à transição seta→dedinho), vencendo o pointer dos cards ao atravessar folder. Um toggle de classe por pan — custo zero. Validado no preview (hover=auto, drag=move+classe, solta=limpa). |
| ✅ | ~~**CODE-1 (FECHA a trilha Jobs as code): modo código na linha LUXO (Matrix aposentado) + GUIA COMPLETA do schema + lint ao vivo**~~ | **Feito (2026-07-09):** o usuário mandou "matar o CODE-1": tirar o tema Matrix e levar o modo código pra linha luxo do Regente — e, no mesmo pedido, uma **"aba" FIXA à esquerda com TODAS as tags do YAML**. Entregue: **(1) Reskin luxo** — morreu o digital rain (canvas ~15fps), o verde fósforo #00ff41 e o "CARREGANDO O CONSTRUCTO"; o `CodeModeView` agora é linha luxo: título **serif itálico "Jobs as Code"** no accent do TEMA, fio gradiente sob o header (gesto do FolderManager), botões `.code-btn`/`.code-btn-solid` (padrão luxBtn), fundo/superfícies/tokens do tema, highlight YAML **tematizado** (chave = `--v2-accent-brand`, bool = `--v2-status-waiting`, número = `--v2-status-running`, comentário = muted; trocar o tema troca o código), caret accent; botão CODE da topbar virou `.code-toggle` no MESMO padrão do toggle ViewPoint (ativo = accent-deep + anel accent) — classes `.matrix-*` removidas do tokens.css. Zero cor de chrome hardcoded. **(2) Guia do schema (pedido do usuário)** — painel FIXO à esquerda, redimensionável (mesmo `useResizablePanel` da sidebar), com **TODAS as tags do dialeto** em árvore collapsible ▸/▾, **tudo recolhido por padrão**, cada tag com tipo/obrigatoriedade + formas aceitáveis explicadas uma a uma + exemplo YAML **clique-pra-copiar** + filtro por texto (filtro ativo força os achados abertos). Dados em `code-schema.ts`, espelho declarado do `domain/model.go` + `validate.go` + engines: id·label·team·**jobType com os 13 tipos implementados** (COMMAND/SCRIPT/SSH/HTTP/DATABASE/FILE_WATCH/LAMBDA/BATCH/GLUE/STEP_FUNCTION/WAIT/CHOICE/PARALLEL, params e obrigatórios de cada um + extras do agente WASM/K8S_JOB/GCP_RUN e aliases)·**schedule com as 17 sub-tags** (enabled/description/frequency/daysOfWeek/daysOfMonth/nthBusinessDays/monthsOfYear/advancedRule(4 regras)/shift/runAt/windowFrom·To/cyclic+intervalMin/cyclicMaxRuns/keepActive/cronExpression)·params(+`_agentId`)·upstream(4 conditions + default)·retries·retryDelayMin·timeout·dryRun·confirm·selfService·environment·agentId·calendar(legado)·calendars·resources·conditionsIn/OutAdd/OutRemove·**variables** (tokens nativos %%ODATE/ORDERDATE/RUNDATE/TIME/JOBNAME/JOBLABEL/FOLDER/INSTANCEID + %%EOM/BOM/EOY/BOY/NEXTBD/PREVBD/FIRSTBD/LASTBD, offsets ±N/±NB, %%SET/%%SETLOCAL, precedência)·sla·subWorkflow·**actions On/Do** (3 gatilhos × 4 ações, campo a campo) + entrada "— o documento" (multi-doc `---`, parse ESTRITO, delete-por-ausência, team inferível). **(3) Lint AO VIVO** — pausa de 900ms → `POST /code apply=false` (o MESMO validador do Aplicar) → rodapé fixo mostra plano/erros sem toast (`lintSeq` descarta resposta obsoleta); typo `jobტype` acusado na hora com a linha ("field not found in type domain.JobDefinition"). **(4) Ergonomia** — Tab indenta 2sp, Shift+Tab desindenta a linha, Enter mantém a indentação (+2 quando a linha abre bloco com `:`). **✗ Descartado por decisão de escopo** (item MORTO; se voltar, é ID novo): Monaco/CodeMirror (dep pesada × padrão zero-dep do projeto), diff lado-a-lado, split view canvas↔code, tabs por job, snippets, import/export, git blame, code no Monitoring read-only. **Validado AO VIVO E2E** (server GitOps em bare repo local + preview): guia nasce 100% recolhida e expande jobType→13 tipos+extras; lint pegou edição (`~atualizar 1`) e typo estrito sozinho; Aplicar persistiu (editor re-serializado do server com o valor novo, botão desarma); `.code-toggle` ativo computou accent do tema (rgb(17,199,111) + accent-deep), ZERO resquício matrix no DOM (sem canvas), zero erro de console; `tsc` + `vite build` verdes. |
| ✅ | ~~**UI-1 + UI-3 (FECHA o Refinamento UI do backlog): sidebar ACTIVE JOBS virtualizada até 1M (dual-mode windowed) + override de grade POR FOLDER (.regente-folder.yaml)**~~ | **Feito (2026-07-09):** os 2 últimos itens de Refinamento UI do §🔜 Backlog. **(1) UI-1 — a lista mostra o DIA INTEIRO, validado AO VIVO com 1.000.000 de jobs seedados** (`tools/seed -n 1000000 -folders 200`): a `MonitoringSidebarV2` foi reescrita com **virtualização real** (headers de folder + rows calculados por offset; DOM = só o visível, medido: **37 rows no DOM p/ 1M**) e ficou **DUAL-MODE** — dia ≤ cap: dados do espelho local, filtro/busca client-side, comportamento de sempre; dia > cap (decidido pelo `total` REAL do `/summary`, não pelo tamanho do espelho capado): **windowed server-driven no MESMO padrão do ScaleMonitor** — estrutura/contagens de `/api/instances/summary` (pills com números do DIA: 125.000 FAIL etc.), linhas por página de `/api/instances/page` com **`offset` NOVO no server** (random-access: salto de scrollbar pro meio do dia pede a página N direto, sem andar 3k cursores; keyset/cursor preservado e vence se ambos vierem), placeholders `···` enquanto a janela carrega, filtro por status e busca (`q`) **reescopados NO server** (viewSummary), updates ao vivo: `instance.changed` atualiza a row em cache in-place + summary re-lido com throttle 2,5s. **Altura virtual comprimida por fator acima de 12M px** (1M×30px = 30M px estoura o teto de altura do browser ~17M Firefox e a precisão float32 ~16,7M; scrollbar continua representando o total; layer sticky posiciona rows relativas ao viewport). **Contador honesto**: header = "N de <total real>" (ex.: "1.000.000 de 1.000.000"; filtrado: "125.000 de 1.000.000") — nunca número truncado disfarçado de total; + aviso "lista: dia inteiro · grafo: primeiros <cap>" com botão **ViewPoint** (abre o ScaleMonitor). **Clique em row fora do espelho** (dia > cap): `fetchInstanceById` puxa a instance pro cache pelo `q` do listInstances (match exato client-side) → o drawer abre normalmente (provado no job-0999998). **Cap do canvas virou configurável** (Settings → "Cap do grafo", `regente:legacyCap` 500–5000 = teto do parseLimit do server; default 2000): o store lê na hora do fetch e o evento `regente:layout-changed` dispara **re-fetch ao vivo** (novo `refreshInstancesFromServer` no runtime-bridge — o listener antigo só relia snapshot). O eye do FolderManager (visibleFolders) vale nos DOIS modos. **(2) UI-3 — override de `columns`/`maxRows` POR FOLDER**, persistido no stub **`.regente-folder.yaml`** (a decisão viaja com o workspace Git — versionada/PR-ável — e NÃO é pref de browser): storage ganhou `FolderLayout` + `folderMeta` (parse do stub; stub antigo só-marker segue compatível) + `SetFolderLayout` (preserva `name`, commit no mesmo caminho dos saves); `PUT /api/folders/{name}/layout` (validação 0–40/0–200, `{}` remove o override, `requireFolderWrite`, directPush + broadcast `folder.changed`) e `GET /api/folders` devolve `layout`. Front: `resolveLayout(team) = override ?? global` aplicado em `composeColumns` (**Monitoring E Design**); `V2Preview` carrega os layouts 1× e re-carrega no `folder.changed`/`_connected` → **o canvas re-grida AO VIVO** (validado: GRID 14 soltos, 10 colunas default → salvei 4 → 4×4 sem F5); editor no card do FolderManager (ícone ⊞ no hover-act: 2 inputs numéricos, **vazio = herda o global**, ambos vazios = limpa; badge **"⊞ 4×·"** no card quando há override). **Testes:** `TestFolderLayout_RoundTrip` (set→list, parcial, nil limpa, folder inexistente erra, stub não conta como job) · `TestSetFolderLayout_API` (PUT+GET, 400 fora do range, `{}` limpa) · `TestPageInstances_Offset` (offset pagina certo, além-do-fim vazio, cursor vence offset) + suíte Go completa + `tsc`/`vite build` verdes. **Validação AO VIVO completa** (server real + seed): 1M → header/aviso/pills/DOM-37-rows/scroll-meio-do-dia-carrega-a-página-certa/FAIL 125k exatos/busca "1 de 1.000.000"/drawer do job-0999998; re-seed 414 → modo local intacto ("414/414"), grade 10→4 colunas ao vivo, `.regente-folder.yaml` com `layout.columns: 4` no disco; cap 500/900 honrado no fetch inicial E no evento sem F5; zero erro de console. |
| ✅ | ~~**Refinamento UI: abas do drawer do Monitoring padronizadas com o Design + card violeta p/ "Wait for confirmation"**~~ *(rotulada "UI-3" no commit d04f0cd por engano — UI-3 do §Backlog é o override de grade por folder, entregue na linha acima)* | **Feito (2026-07-09, commit f77077e):** dois pedidos do usuário, só o VISUAL/UX (sem tocar ações/funcionamento). **(1) Padronização das abas** — as abas do `InstanceDetailsDrawer` (Monitoring) usavam pills com realce laranja (`.v2-tabrail`/`.v2-tab`/`.v2-tab-active`, o "círculo laranja"); passaram a usar o MESMO sublinhado fino do `JobConfigDrawer` (Design): inline `borderBottom:2px solid var(--v2-accent-brand)` na ativa, transparente nas outras, font mono, `borderRadius:0`, contador de deps vira ` (N)` inline. Abas e conteúdo idênticos; as classes `.v2-tab*` em `tokens.css` viraram CSS morto. **(2) Card "Confirm"** — job WAITING preso no gate clássico "Wait for confirmation" (`def.confirm && !confirmed`) agora fica **todo violeta** (`#a78bfa`: fundo `linear-gradient` composto sobre a surface + borda + glow) com **tag `✋CONFIRM`** e status lendo **"CONFIRM"**. Novo flag `JobNodeData.waitConfirm`, derivado em `canvas-layout.ts` (buildMonitoringCanvas) no MESMO padrão do `waitAgent` — lê a def viva de propósito, batendo com o gate real do server; **não fere a imutabilidade do card** (é bloqueio de execução, como waitAgent/waitEvent, não snapshot tipo dryRun). A seleção NEON continua vencendo o violeta. **Botão direito** no card ganhou **"Confirmar"** (primary, 1º item) quando o gate está ativo → `confirmInstance` (endpoint POST /instances/{id}/confirm, que já existia e é usado pelo botão do drawer); ao confirmar o card sai do violeta e o job executa. Plumbing já existia (`def.confirm`/`inst.confirmed` já chegavam no front via `ServerApiAdapter.toWeb`/`server-instance-store.toWeb`). `tsc` + `vite build` verdes; **validado AO VIVO** no preview (computed styles: aba ativa `2px solid accent`/radius 0/mono = Design; card com bg gradient violeta + borda `rgb(167,139,250)` + tag + menu "Confirmar"; e limpeza do violeta ao confirmar → job roda a OK). |
| ✅ | ~~**UI-2: drawer de detalhe do job (Monitoring) redesenhado — 2 abas → 8 abas em pill de luxo**~~ | **Feito (2026-07-09):** report do usuário — a "janelinha" que abre ao clicar num job no Monitoring (`InstanceDetailsDrawer`) tinha só 2 abas (details/log) e empilhava tudo numa coluna. Redesenhada em **8 abas nomeadas em inglês** com botões em **pill de luxo** tematizados (novas classes `.v2-tabrail`/`.v2-tab`/`.v2-tab-active` em `tokens.css`: pílulas arredondadas, `--v2-accent-deep`+glow no ativo, trilho com scroll-x e máscara de fade nas bordas, contador no pill de Dependencies): **General** (Job details — Job Name·Application[placeholder "not configured yet"]·Job Type·Folder·Environment · **Description** · **Timeline** · **Parameters** = variáveis snapshotadas na instance ∪ `localVars` F18 da def, em caixas key/value · **Execution config** = actionConfig visível) · **Output** (error + output JSON) · **Logs** (LogPanel intacto) · **Statistics** (métricas desta run + histórico de duração p50/p90/next via `/api/analytics/forecast`, com fallback sem histórico) · **Schedule** (tradução **read-only** do schedule de DESENHO: `describeFrequency` traduz daily/weekly[dias]/monthly/businessday[N-ésimo]/advanced, + meses·roll·timezone·run-at·janela from→to·cyclic·keep-active·calendars include/exclude) · **Dependencies** (Depends-on/Triggers com labels do `allDefs` + **Resources** F15 ×qtd + **Conditions** IN/OUT+/OUT− F16 + **SLA** F19 + **Sub-workflow** F17) · **Neighborhood** (`NeighborhoodPanel` auto-load ±raio + Blast) · **Why not?** (Explain + RCA; fallback claro em modo local). **Habilitou o dado que faltava** ("criamos parâmetros/recursos mas não tinha onde ver"): o `ServerApiAdapter.toWeb` **dropava** `schedule.description`/`resources`/`conditionsIn·OutAdd·OutRemove`/`variables`(F18→`localVars`)/`environment`/`sla`/`subWorkflow` — agora carrega TODOS e faz **round-trip no `toServer`** (corrige perda silenciosa: editar+salvar no Design um job vindo de YAML/import apagava esses campos). Tipos TS estendidos (`JobDefinition`). Também corrigido `--v2-bg-deep` (token que nunca existiu → transparente) para `--v2-bg-canvas`. V2Preview passa `definition`+`allDefs` ao drawer. `tsc` verde; **validado AO VIVO** (def+instance ricas semeadas: as 8 abas renderizando o conteúdo certo, pills tematizados, zero erro de console). **PENDENTE** (próximo passo, sinalizado ao usuário): editor de Parameters/Description/Application no **Design** — Monitoring é imutável, mostra read-only; Application ainda não tem campo no backend (placeholder pronto). **Follow-up mesmo dia (report do usuário):** (1) **Job Type dessincronizado** — o drawer recebia a instância CRUA (`selectedInstance`), enquanto os cards do canvas usam `instanceToMonitoring(enriched)` com fallback da def; agora o `V2Preview` enriquece a instância passada ao drawer do mesmo jeito (jobType/label/team caem pra def se vierem vazios) → drawer = card. (2) **Seção Action** (o que o job FAZ) que estava diluída no rodapé da "Execution config" virou **seção própria logo abaixo de Description**, sincronizada por jobType (mapa `ACTION_FIELDS`/`ACTION_VERB` espelhando o `JobActionConfigEditor`: COMMAND→command/cwd, HTTP→method/url/headers/body/status, DATABASE→driver/dsn/sql, SSH/SCRIPT/FILE_WATCH/LAMBDA/BATCH/GLUE/STEP_FUNCTION/WAIT/CHOICE/PARALLEL + Agent; chaves fora do schema caem em "Other" pra nada sumir). (3) auditoria: removido o campo **timezone** do Schedule (não há tz por-job no backend — só global na daily E1; era vestígio só-front) e o dump cru de actionConfig da Execution config. Validado ao vivo (3 jobs COMMAND/HTTP/DATABASE + instância de jobType vazio → tudo sincronizado). |
| ✅ | ~~**MCP-1: writes RICOS via MCP (2→11 tools de escrita) + tool `forecast` + docs**~~ | **Feito (2026-07-08):** a camada agent-native (`server/cmd/mcp`) tinha só 2 writes (rerun/set_ok); agora expõe **11 tools de escrita**, todas gated por `-allow-writes` + aprovação do cliente e marcadas `destructiveHint`, cada uma fachada de 1 endpoint REST JÁ existente (não toca o core): **unitárias** hold/release/cancel/confirm/rerun/set_ok (`POST /api/instances/{id}/…`), **force_order** (`POST /api/definitions/{id}/force` — roda uma DEFINITION agora, devolve o instanceId), **pause_folder/resume_folder** (`POST /api/folders/{name}/pause|resume` — WAITING↔HELD em massa, estado preservado), **bulk_action** (`POST /api/bulk/instances` {action, ids[]} — transacional por item, máx 500) e **ingest_event** (`POST /api/events/ingest` — seta conditions[] e/ou força um job, idempotente pelo id do emissor). Refactor pra não repetir boilerplate: `gate()` central (nega sem -allow-writes), `writeID(action)` (gate+instanceId+POST) pras 6 unitárias, `strSlice()` (aceita array JSON, []string ou CSV) pros args de lista (ids/conditions). Adicionada tb a tool de LEITURA **`forecast`** (`/api/forecast`; `days>1` → `/api/forecast/range`, a janela ≥1 semana da entrega anterior). Total: **22 tools = 11 read + 11 write** (o read já tinha crescido pros 4 diferenciais — a doc estava stale em "6 read"). **Validado AO VIVO** pelo binário real (pipe JSON-RPC): sem flag = 11 tools e todo write responde "escrita desabilitada"; com `-allow-writes` = 22 tools; cada write bate no endpoint+verbo certo (asserção por echo do método+path no mock). **7 testes Go** (novos: `TestMCP_RichWrites` cobrindo gate+endpoint+args-obrigatórios das 11 · `TestMCP_ForecastTool` days=1 vs 7; atualizado o list-test pros 11+11). `docs/mcp.md` reescrito (tabelas 11 read/11 write + exemplos de prompt de escrita) e README (bloco MCP "22 tools" + linhas novas na tabela de API: set-ok/confirm/bulk/forecast/forecast-range/pause-resume/ingest). |
| ✅ | ~~**CTM-4/5/6: baterias EXAUSTIVAS do Aprofundamento enterprise (calendários · recursos · Forecast ≥1 semana) + fix da divergência do Forecast**~~ | **Feito (2026-07-08):** fecha os 3 itens de VALIDAÇÃO residual do roadmap (as features já existiam; faltava cobrir densamente e corrigir onde o gating divergia). **Divergência achada e corrigida:** `scheduler.Forecast()` decidia elegibilidade por `Enabled` + o calendar LEGADO (`d.Calendar` via `IsEligibleDate`) e **ignorava frequência/monthsOfYear/multi-calendar/shift** — um job "só segundas" aparecia elegível TODO dia no painel de Forecast, contradizendo o que a daily de fato materializava. Agora o Forecast usa `IsScheduledOn` (a MESMA fonte única do `RunDaily`), com um `mapCalLookup` adaptando o mapa nome→calendar ao contrato do `calStore` e um `scheduleReason` explicando a ausência ao operador. **Novo capability `ForecastRange(defs, cals, from, days)`** (pure, clamp [1,366]) + rota `GET /api/forecast/range?from=&days=` (default 7) — o "≥1 semana à frente" do modelo clássico virou de verdade multi-dia, cada dia pelo gating real. **CTM-4 (calendários):** 1º dia útil (`advanced:first-businessday`, com/sem feriado deslocando) · só segundas (`weekly[mon]`) · 1º dia útil que NÃO é segunda (`first-businessday-not-monday`: julho começa qua→01, junho começa seg→02, com feriado→03) · N-ésimo dia útil (5º=07, múltiplos [1,-1]) · include/exclude/feriados no nível do `IsScheduledOn` · monthsOfYear (isolado e combinado com weekly) · **guard de divergência**: os dois caminhos de "dia útil especial" (`advanced` vs `businessday`+NthBusinessDays) têm que concordar dia-a-dia por TODO julho (first/last/penultimate). **CTM-5 (recursos):** lock exclusivo · recurso desconhecido nasce cap 1 (lock implícito) · máximo simultâneo por pool (N/N → o (N+1) entra na FILA via `Shortfalls`, a mesma função do gate `WAIT_RESOURCE`; libera → sai da fila) · quantitative multi-unidade + all-or-nothing (pedido que não cabe NÃO reserva parcial) · liberação correta multi-detentor/multi-recurso + idempotente + no-op em instance inexistente · reduzir capacidade abaixo do uso (over-subscription não altera uso, barra novos). **CTM-6 (Forecast ≥1 semana):** o fix vira regression-guard (só-segundas não é elegível no domingo) · a semana inteira batida contra um **oráculo escrito à mão** (independente do IsScheduledOn) numa carga mista (diário·monfri·mononly·firstbd·disabled) · range respeita feriado/fim-de-semana · ondas topológicas A→B→C=0/1/2 em cada dia · pico de recursos por onda mais carregada · clamps + data inválida · fronteira order-time × runtime documentada (conditions são gate de runtime — `gateInstance`, não de ordenação — então job com condition pendente AINDA aparece no forecast). **20 testes Go novos** (`internal/scheduler/ctm_batteries_test.go`) + `go vet ./...` + suíte completa do server verdes. |
| ✅ | ~~**Fix (seleção): clique 1× já seleciona + clique simples troca (single-select), fim do "2 cliques" e do acúmulo A+B**~~ | **Feito (2026-07-08):** follow-up do report do usuário logo após o highlight neon — (a) 1 clique num job NÃO acendia, só no 2º; (b) clicar no job A e depois no B deixava **os dois** highlighted (deveria trocar). Raiz: a seleção NATIVA do ReactFlow brigava com o prop `nodes` CONTROLADO (o `displayNodes` reasserta `selected` do `selectedIds`, que só era escrito pelo `onSelectionChange` do RF, com lag/eco → off-by-one + acúmulo). Fix = **onNodeClick vira AUTORITATIVO** da seleção: clique simples = seleção ÚNICA (`new Set([bare])`, troca), Shift/Ctrl/Cmd = alterna (multi, casando com o multiSelectionKeyCode e o rubber-band); lanes não selecionam. O `onSelectionChange` foi **gated** pra escrever só durante rubber-band (Shift+arrasto, marcado por `onSelectionStart`/`onSelectionEnd`) — o eco do clique não clobbera mais o selectedIds; e **`onPaneClick` limpa** a seleção ao clicar no vazio. Como o `displayNodes` já força o `selected` do RF a cada render, o estado final é sempre = selectedIds (determinístico). Validado AO VIVO (preview): 1 clique acende na hora (borda accent-brand + glow 16px), Shift+clique alterna off, clique no vazio limpa; `tsc -b` + `vite build` verdes. |
| ✅ | ~~**Refinamento UI: highlight NEON do(s) job(s) selecionado(s) (Design + Monitoring) + fim do "azulzão" de multi-seleção**~~ | **Feito (2026-07-08):** report do usuário — ao selecionar 1 job não dava pra saber QUAL estava selecionado (borda `--v2-accent-dark`, escura demais), e selecionar mais de 1 pintava um **grande retângulo azul arrastado "tipo Windows" sobre a área inteira**, não nos jobs. Três mudanças: (1) **halo NEON por card** — `JobNodeV2`, quando `selected`, ganha borda `--v2-accent-brand` + `box-shadow` de anel 1px + glow 16px na cor do tema (`--v2-accent-glow`), preservando o inset de grain; vale pra 1 ou N jobs (cada card selecionado acende sozinho) e nos DOIS modos (usam o `selected` nativo do ReactFlow). (2) **fim do "azulzão"** — o ReactFlow desenha por padrão um bounding box azul (`.react-flow__nodesselection-rect`) em volta de TODOS os nós selecionados; neutralizado em `index.css` (background transparente + `border:none` — a caixa continua existindo pra permitir arrastar o grupo junto, só fica invisível); o retângulo de rubber-band (Shift+arrasto) foi **tematizado** (`.react-flow__selection` = glow do tema + borda accent-brand) no lugar do azul cru. (3) **seleção PERSISTE entre rebuilds** (raiz descoberta na validação) — `nodes` é prop CONTROLADO e o canvas é rebuildado a cada tick do Monitoring / ao abrir o drawer no Design; a seleção interna do RF era ZERADA no rebuild (o highlight piscava e sumia). Fix: `displayNodes` reaplica `selected` a partir do `selectedIds` (fonte da verdade, alimentada pelo `onSelectionChange`) sobre `canvas.nodes` num memo leve — geometria/câmera continuam em `canvas.nodes` (selecionar **não** mexe na câmera). Validado AO VIVO (preview): card selecionado com borda `rgb(17,199,111)` + glow 16px + anel 1px, "1 SELECTED" na bulk bar, seleção sobrevive a rebuild forçado (`regente:layout-changed`), `.react-flow__nodesselection-rect` computa transparente/sem borda e `.react-flow__selection` na cor do tema; `tsc -b` verde, zero erro no console. |
| ✅ | ~~**Diferenciais além do modelo clássico — FECHA a trilha (D-1..D-15): orquestração híbrida/stateful · DevEx (DSL + `regente test`/`dev`/`promote`) · policy-as-code · chaos · "wow" (Gantt · templates · portal · quick-actions)**~~ | **Feito (2026-07-08).** Fecha os 15 diferenciais em aberto, em 3 levas, tudo com teste Go/TS + validação AO VIVO (server demo + preview). **Leva A — orquestração & enterprise (backend):** (1) **D-1 human-in-the-loop/long-running** — `def.retryDelayMin>0` agenda o retry por `scheduled_at` DURÁVEL em vez de goroutine dormindo (sobrevive a restart/deploy); o carry-over passou a tratar `WAITING com attempts>1` como NOTOK-em-tratamento (`carryDecision` ganhou o parâmetro `attempts`), então um "retry após 3 dias" atravessa as viradas da daily; compõe com Confirm/keepActive. (2) **D-2 pause/resume de WORKFLOW** — `POST /api/folders/{name}/pause|resume` (`api/workflow.go`): WAITING↔HELD em massa **set-based** (1 UPDATE + INSERT…SELECT de eventos numa transação — pausar 50k jobs não é 50k round-trips), attempts/cycle_runs/scheduled_at/confirmed **intactos** (é pausa, não reset), RUNNING não é pausável, carry-over persiste HELD entre diárias (folder pausada por dias). (3) **D-3 event-driven confiável** — `POST /api/events/ingest` (`api/ingest.go`): evento externo IDEMPOTENTE (dedupe pela PK `id` do emissor — retry at-least-once responde `duplicate:true` sem re-aplicar) seta conditions e/ou force-ordena e cutuca o tick (destrava WAIT_CONDITION sem polling); `external_events` (migration **v13**) guarda o payload + `applied` p/ forense. (4) **D-5 query estruturada** — `POST /api/instances/query` (`api/instquery.go`): filtro COMPOSTO e TIPADO (ranges de data, IN de folders/statuses, flags forced/carried/late, groupBy, keyset cursor), parse **estrito** (campo desconhecido = 400), + o método HTTP **`QUERY`** (draft IETF, safe+idempotente com body) na MESMA handler (`chi.RegisterMethod`) — a decisão de transporte registrada em 2026-06-24, agora implementada. (5) **D-10 policy-as-code** — `pkg/policy` lê `policies.yaml` da RAIZ do workspace (versionado junto dos jobs): regras requireSLA/requireRetries/requireDescription/requireCalendar/idPattern/allowedJobTypes/maxRetries/forbidDryRun, enforcement error|warn|off, exemptFolders; **gate do publish** (session valida contra o policies.yaml do PRÓPRIO clone → 422 estruturado; warn publica com warnings), feedback no modo CODE, `GET /api/policy`; política quebrada (YAML/regex inválidos) BLOQUEIA (não falha aberto). (6) **D-11 chaos** — `POST /api/instances/{id}/inject-failure` (`scheduler/chaos.go`): falha SINTÉTICA pelo `FinishInstance` REAL (retry/On-Do/alerting reagem como numa falha orgânica), só WAITING/RUNNING/HELD, evento `chaos` auditável. **Leva B — DevEx/CLI (`server/cmd/regente` + `server/pkg/jobdsl`):** (7) **D-6 schedule-as-code** — pacote `jobdsl`: builder fluente Go (`w.Folder("fin").Job(...).Command(...).After(extract).SLA(...)`) → YAML **byte-compatível** com o workspace, `Validate()` (id dup/label/dep órfã), output determinístico; golden + example test. (8) **D-7 `regente test <job.yaml|ws>`** — parse ESTRITO + validação estrutural + grafo (deps órfãs/**ciclos** por DFS) + **policy** + **simulação com o engine REAL** (reusa `scheduler.DryRun`/`IsScheduledOn` — a MESMA decisão da daily): RUN/WAIT/BLOCKED por job; exit 1 no CI, `-json`. (9) **D-8 `regente dev daily`** — server local descartável (SQLite temp, demo-mode, daily materializada no boot, engines enterprise clássico ligados) numa porta — loop editar→testar→ver rodar sem tocar produção. (10) **D-9 `regente promote -from -to`** — promoção multi-ambiente Git-NATIVA (ambientes = branches): clona o destino, faz o snapshot da origem (definitions+calendars+policies.yaml — código E política juntos) SUBSTITUIR o destino (add/update/**delete**, não merge), diff + `-dry-run`, commit+push; o server do ambiente pega pelo GitOps normal. Fix de carona: o `flag` do Go parava no 1º posicional → `-json`/`-date` após o path eram ignorados; `reorderArgs` move posicionais pro fim (flags em qualquer ordem). **Leva C — UI/wow (front + endpoints de apoio):** (11) **D-4 performance forecasting** — `scheduler/perfforecast.go` (`GET /api/analytics/forecast`): p50/p90 + tendência por regressão linear + previsão da próxima + **ETA do RUNNING**, a partir do histórico OK; `/api/analytics/durations` dá p50 por def p/ a Timeline; `ForecastPanel` desenha sparkline SVG puro no drawer (some com <2 execuções). (12) **D-12 Visual Schedule Editor** — `TimelineView`: **Gantt da daily** sobreposto ao Monitoring, uma linha por job agrupada por folder, régua 00–24h, **barras reais** (started→finished/agora) e **previstas** (p50, hachura), linha do "agora", SVG puro (cap 400 linhas). (13) **D-13 templates** — tabela `job_templates` (migration v13) + `api/wow.go` CRUD; "☆ Template" no JobConfigDrawer salva a FORMA (server descarta id/team/upstream) + aba **Templates** na palette do Design instancia um job novo a partir do molde. (14) **D-14 self-service portal** — `def.selfService:true` + rota **`/portal`** (`PortalView`, mobile-friendly): só jobs expostos, botão Rodar, gate PRÓPRIO (`api/wow.go` — qualquer logado, opt-in versionado no YAML; job não-exposto responde 404, não vaza catálogo). (15) **D-15 mobile-friendly alerts** — `pkg/quickaction`: tokens HMAC-SHA256 de escopo ÚNICO (instance+action+exp, TTL 24h, allowlist sem cancel) anexados aos alertas Slack/webhook; rota pública **`GET/POST /qa/{token}`** (`api/wow.go`) — GET mostra página de confirmação (preview de link não executa), POST executa; secret auto-gerado em settings. Validado AO VIVO: `regente test` pegou violação de policy (exit 1) + simulação 1RUN/1WAIT/1BLOCKED; ingest idempotente (applied→duplicate); QUERY verb; pause/resume; chaos (400 em OK, injected em RUNNING); self-service (lista+run, 404 no privado); quick-action (403 HTML em token ruim); forecast/durations/templates; UI com botão Timeline + Gantt (overlay 1380×747, 24h, 36 rows), botões ⏸/▶ por folder, `/portal` renderizado. **~30 testes Go/TS novos** (policy·quickaction·jobdsl·cmd/regente·scheduler retry-delay+forecast·api differentials2+wow) + `go vet ./...` + suíte completa + `tsc --noEmit` + `vite build` verdes. Com isto a trilha **Diferenciais fecha 100%** — resta só a Fase Z (divulgação). |
| ✅ | ~~**Backlog Enterprise E4+E5+E6 (FECHA a trilha E1..E6): fila assíncrona de eventos · relatório/SLO da daily · importador de orquestrador legado**~~ | **Feito (2026-07-07):** (1) **E4 fila assíncrona de eventos** — `scheduler/eventqueue.go`: canal buffered (cap 10k) + goroutine writer única que grava em LOTE (INSERT multi-values; flush a cada 250ms OU 500 eventos — espírito do insertDailyBatch); `emitEvent` vira send não-bloqueante e **fila cheia degrada pro INSERT síncrono (nunca perde)**; ordem POR INSTANCE preservada no caminho da fila (canal FIFO único + writer único); **flush final no shutdown** (Stop() drena o canal — main agora chama sched.Stop() no SIGTERM; writer rastreado por quit+wg, zero goroutine órfã = sem flake do TempDir); métrica `regente_event_queue_depth` no /metrics; **opt-in por StartEventQueue()** — ligada no modo `-scheduler=internal`, DESLIGADA no external/serverless de propósito (scale-to-zero congela o processo e mataria eventos bufferizados; síncrono é o correto lá) e nos testes (determinismo). Testes: 10k emits concorrentes → zero perdas + ordem por instance; fila-cheia determinística (canal sem writer); lotes pequenos; flush no Stop. (2) **E5 relatório/SLO da daily** — `GET /api/daily/report?date=` (`scheduler/dailyreport.go`): counts {ordered/ok/notok/waiting/running/held/cancelled/carried} em 1 query agregada + `startedAt` do daily_runs + **`lateStart`** (started_at > daily_at+5min NO relógio de negócio E1) + `closed` + failures (NOTOK, cap 100, defId/team/exitCode/finishedAt) + slaBreaches (join sla_breaches × instances do dia) + `reportSent`. **Push opcional**: setting `daily_report_channels` (CSV slack/webhook/email/pagerduty — REUSA os sinks do alerting via `FireAction`, então cai no sino da UI + canais externos) enviado quando a daily **FECHA** (zero WAITING/RUNNING; check no tick com throttle 1min, leader-only) OU no horário `daily_report_at` (fallback p/ dias que nunca fecham, ex. cyclic); **idempotente por claim** `UPDATE daily_runs SET report_sent_at WHERE report_sent_at IS NULL` (migration **v12**) — 1 envio por diária mesmo multi-nó. UI: **card compacto no topo do Monitoring** (`DailyReportCard`: pill flutuante "DAILY <date> · N ok · N notok · N abertos · ⏰ atrasada · fechada ✓ report") com os números DO ENDPOINT (não recalcula; refresh no mount + daily.started/instance.bulk + 60s; só no board clássico — ScaleMonitor tem dashboard próprio). Testes: agregado exato multi-status; lateStart na tz de SP; envio idempotente; fallback por horário. (3) **E6 importador de orquestrador legado** — binário `server/cmd/importctm` (pure-Go, zero dep nova): lê XML de export (`DEFTABLE`/`FOLDER`/`SMART_FOLDER`/`JOB`) e gera workspace local (`definitions/<folder>/<job>.yaml` no dialeto EXATO do FileStore + `calendars/*.yaml` stubs + `import-report.md`). Mapeamentos v1 TODOS documentados no README do cmd: JOBNAME→id slug · DESCRIPTION→label · PARENT_FOLDER→team · TASKTYPE Job/Command→COMMAND(CMDLINE→params.command) · Dummy→COMMAND dryRun · FileWatcher→FILE_WATCH(path) · TIMEFROM/TIMETO→runAt/windowTo · WEEKDAYS→weekly · DAYS(1,15,L)→monthly(-1) · DAYSCAL/WEEKSCAL/CONFCAL→calendars include (dedupe) + SHIFT >/< → next/prev-businessday · **INCOND→upstream quando o OUTCOND tem 1 emissor; senão conditionsIn F16 com o MESMO nome** (OUTCOND+ de cond virada aresta é omitido; SIGN "-"→conditionsOutRemove) · SHOUT OK/NOTOK→actions notify (URGENCY V/U/R→critical/warning/info) · MAXRERUN→retries · CYCLIC+INTERVAL(M/H/D)→cyclic/intervalMin · %%VARIABLE→variables. SUB_APPLICATION/DATACENTER/RUN_AS/NODEID/…→ignorados COM AVISO; **qualquer atributo desconhecido → `# TODO-import:` no YAML + coluna Pendências no relatório** (nada se perde em silêncio); `-dry-run` não escreve NADA; `-folder-filter`; NUNCA push. Golden test com fixture cobrindo cada mapeamento + dry-run + filter. **Validado AO VIVO E2E**: importctm → workspace do server offline → Run Daily ordenou os 7 jobs importados (upstream extract_fin→load_fin funcionando), /api/daily/report refletiu 9/7/2 com lateStart, push chegou 1× no sino/alert_events e reportSent travou, card na UI com os números do endpoint, `regente_event_queue_depth` no /metrics e os eventos da daily fluindo pela fila. **13 testes Go novos** (4 eventqueue · 4 dailyreport · 3 importctm+2 sub-asserts) + verify.sh (server/agent/app) verde. |
| ✅ | ~~**Backlog Enterprise E1+E2+E3: timezone da daily · auditoria (retenção+export+settings) · RBAC operacional folder-scoped**~~ | **Feito (2026-07-07):** (1) **E1 timezone da daily** — setting `daily_timezone` (nome IANA; vazio = relógio local): `autoDailyIfDue` decide `today`/horário-alvo pelo relógio de **NEGÓCIO** (`NowLocal()` = `nowFn().In(loc)`; `nowFn` injetável p/ teste), o `order_date` gravado é o dia NESSA timezone (server UTC + negócio SP cruza a meia-noite às 03:00Z), o `POST /api/daily/run` manual usa a MESMA régua (`TodayDate()`), e `GET /api/daily/status` ganhou `timezone` + `orderDate`/`serverNow` na tz de negócio. `LoadLocation` cacheado por nome (mudou o setting → recarrega sem restart; inválido loga 1× e cai no local) e base IANA **embutida no binário** (`import _ "time/tzdata"` — Windows/scratch não têm zoneinfo). UI: campo "Timezone da daily" ao lado do horário em Settings→Geral com datalist de sugestões. Validado AO VIVO: tz vazia = local (-03:00), `Pacific/Kiritimati` (UTC+14) virou `orderDate` pro dia seguinte, inválida caiu no local. (2) **E2 auditoria enterprise** — (a) trilha **PERSISTIDA**: tabela `audit_events` (migration **v11** SQLite+PG); todo `s.audit()` (login, definition.write, settings.write) grava nela além do sink SIEM; (b) **retenção**: setting `audit_retention_days` (0/vazio = infinito) → GC diário de `instance_events`+`audit_events` logo após a daily, só no líder, em lotes de 10k (`auditgc.go`; DELETE dialect-safe com corte calculado pelo PRÓPRIO banco — `datetime('now')`/`now()-make_interval` — formatos de DATETIME diferem entre SQLite e PG), síncrono de propósito (goroutine solta = flake do TempDir); (c) **audit de settings**: `PUT /api/settings` emite `settings.write` com a lista de chaves REALMENTE alteradas e `de→para` — segredos (lista única `secretSettingKeys`, a mesma do GET mascarado) aparecem só como "(alterado)"; flags sintéticas `*_set` que a UI devolve no PUT são ignoradas (não viram linha nem evento; achado na validação ao vivo) e no-op não audita; (d) **export**: `GET /api/audit/export?from=&to=&after_id=&limit=&format=jsonl` (admin-only, streaming NDJSON, teto 100k linhas/chamada) unifica as duas fontes `{cursor, source, ts, kind, actor, instanceId?, detail…}` com **cursor estável por linha** (`i:<id>`/`a:<id>` — retomar = after_id da última linha; fontes em sequência, cada uma por id; from/to dialect-safe via `tsArg`). (3) **E3 RBAC operacional** — `instanceFolder` agora resolve pela coluna **`team` snapshotada da instance** (1 SELECT; fallback def viva só p/ instances pré-v4 — antes era `Store.List()` a CADA item do bulk) e hold/release/cancel/rerun/set-ok/confirm/bulk exigem `CanWriteFolder` na folder dona além do writer role (force já exigia); job **solto** (team='') passa pelo MESMO `CanWriteFolder("")`: admin/operator irrestrito podem, user em modo ACL-restrito não (coerente com o read-path, que nem lista team='' pra ele; antes era admin-only), e o bulk reporta **403 POR ITEM** sem abortar o lote; bearer legado segue admin (bypass by design). Validado AO VIVO: operator ACL write=[FIN] → rerun FIN 200, RISCO 403 ("no write access to folder"), bulk misto ok=1/failed=1 citando a folder, admin legado 200. **11 testes Go novos** (scheduler: 5 — tz que cruza meia-noite de SP/TodayDate/fallback+cache de tz/GC com lotes/GC desligado · api: 6 — RBAC unitário+hold+bulk por item, settings sem vazar segredo+no-op+flags `_set`, export paginado+admin-only) + `scripts/verify.sh` (server build/vet/test · agent · app build) verde. |
| ✅ | ~~**Refinamento UI: câmera é do usuário (fim da centralização sozinha) + limites de pan por conteúdo**~~ | **Feito (2026-07-06):** reforma da câmera do canvas atendendo o report do usuário ("pisca/muda de posição a cada ação; rola telas de preto à toa"). Princípio (padrão Figma/tldraw): **a câmera SÓ se move por comando explícito** — arrastar/roda, clique num job da sidebar (centraliza), botão Organizar, Force (foca o job forçado); criar/abrir/fechar job, trocar de aba, mudar folders, churn de dado: **nada re-enquadra** (única exceção: 1º paint de um modo sem câmera salva, enquadrado ANTES de pintar — sem pulo perceptível; o `setTimeout(140ms)+anim` da entrada morreu). Mudanças: (1) `viewContextKey` virou **só o modo** ("design"/"monitoring") — mudar folders não mexe na câmera; (2) `handleSaveDef` NÃO reorganiza mais ao criar job novo; (3) **limites de pan derivados do CONTEÚDO** (`contentBounds` em canvas-layout = fonte única com o Organizar), extent **dinâmico** (função de zoom+pane, folgas verticais em px de TELA): Monitoring atravessa até o último job sumir "por pouco" nos lados (1 tela + `PAN_CROSS_SLACK=40`), topo = `TOP_ANCHOR+32` px de tela, fundo = último job + 200px; Design preso à caixa dos jobs ±360 (vazio = câmera TRAVADA na origem); conteúdo mais baixo que a tela = **pin vertical** (zero rolagem de preto); (4) TODO movimento (pan/wheel custom + programático) passa pelo MESMO `clampCamera` via `apply()` (caminho único de escrita), e conteúdo que muda com a câmera fora do novo limite puxa de volta com ease 200ms; (5) `remember` contínuo por movimento (remount do RF por ViewPoint/CodeMode volta exato) e **câmera de canvas vazio nunca é salva** (pagehide na tela de login / visita a Design vazio não gravam posição por cima da real); (6) `zoomOnPinch`/`zoomOnDoubleClick` nativos desligados (caminho único); `translateExtent` vira só cinto de segurança (superset no pior zoom). Sensibilidade mantida (drag 0.6 / wheel 0.35). Validado AO VIVO com server GitOps em bare repo local (15 defs/3 folders): 4 limites de drag EXATOS na fórmula em z=0.5/1.1/2 · zoom clampa 0.5–2 e re-clampa posição · folder pequena no Design = imóvel sob drag de 50k px · criar job (drop+save), drawer abrir/fechar, Run Daily com folder nova (18→22 nós), troca de aba e F5 = câmera **imóvel/restaurada exata** · sidebar-click focou respeitando o limite inferior (y=-220 = clamp exato) · 1ª entrada do Design enquadrou com fit z=0.844/topo 88px. tsc + build verdes; eslint = paridade com baseline. |
| ✅ | ~~**Jobs as code (modo CODE Matrix) + FECHAMENTO do Aprofundamento enterprise (CTM-1/2/3)**~~ | **Feito (2026-07-06):** (1) **Jobs as code** — botão **CODE** estilizado Matrix na topbar do Design (verde fósforo `#00ff41`, varredura de "chuva" animada em CSS): o palco central vira um **editor YAML do working set** da design session (`CodeModeView`, com digital rain em canvas ~15fps ao fundo, gutter de linhas, highlight YAML por regex — chave/string/número/bool/comentário/`%%TOKEN` — via `<pre>` sob textarea transparente, zero dependência nova). Server: `GET/POST /api/design/sessions/{sid}/code` (`api/code.go`) — GET serializa as defs das folders abertas como **YAML multi-doc no MESMO dialeto dos arquivos do workspace Git** (ordenado por team/id, com comentário de path por doc); POST parseia **estrito** (campo desconhecido = erro, pega typo `retires:`), team default quando a folder é única, calcula o **plano creates/updates/deletes/unchanged** (igualdade por YAML canônico; job movido de folder = Save novo + Delete antigo), `apply=false` = dry-run (botão **Validar**), `apply=true` executa **transacional por item** (semântica do bulk) com ACL por folder, e **delete-por-ausência é gated** (`allowDelete` — o front pede confirmação listando os ids). Fluxo validado **AO VIVO E2E** (server single-origin + GitOps em bare repo local): editar → Validar (3 no doc, +1 criar) → Aplicar → job novo apareceu no canvas com a dependência. Fix de robustez: escopo de folders com chave estável no `CodeModeView` (array novo por render do pai refetchava e **apagava a edição**). Aperfeiçoamentos mapeados em **CODE-1**. (2) **CTM-1 `%%SETLOCAL NOME=VALOR`** — SET de variável com escopo **LOCAL por instance** (variável local clássica): persiste em `instances.local_vars` (JSON, migration **v10** SQLite+PG), aplicado a **cada término de tentativa ANTES do retry** (tentativa falha passa estado pra próxima — diferente do `%%SET` global, terminal-only), lido na interpolação da MESMA instance (novo escopo `Local` no `VarContext`, precedência Runtime > **Local** > Definition > Global), sobrevive a rerun e voltas cyclic, **nunca vaza** pro VariableStore nem pra outro job; evento de auditoria `set-var-local`; teto 20/término. (3) **CTM-2 tokens NATIVOS de data** — `%%EOM`/`%%BOM` (último/primeiro dia do mês), `%%EOY`/`%%BOY` (do ano), `%%NEXTBD`/`%%PREVBD` (próximo/anterior dia útil), `%%FIRSTBD`/`%%LASTBD` (1º/último dia útil do mês) como **VALOR direto** derivado do ODATE (formato compacto YYYYMMDD), cientes do **calendar do job** (`ctx.BusinessDay` — feriado desloca) e compostos com o offset existente (`%%EOM-1`, `%%LASTBD-1B`, `%%NEXTBD+2B`); nome definido pelo usuário tem precedência sobre o nativo; `${var.}` também resolve. (4) **CTM-3 Mass Update / Find & Update RICO** — `POST /api/design/sessions/{sid}/massupdate` (`api/massupdate.go`): **critério** (ids da seleção do canvas ∧ folders ∧ jobType ∧ **regex sobre campo** ∧ **campo vazio**) → **operação** (set-field c/ `onlyIfEmpty` · find-replace regex em campo arbitrário **ou em todos os strings de params** · add/remove-action · add/remove-upstream (self-loop no-op, condition default on-success) · set/remove-variable · add/remove-condition-in) → `apply=false` = **PREVIEW com diff por job** (field: before → after) → apply **transacional por item** (deep-copy p/ isolamento, validate+ACL por item) → **UNDO por session** (`/massupdate/undo`, pilha in-memory cap 10, morre com publish/discard/restart). Campo `schedule.description` adicionado ao modelo Go (o front sempre enviou e o server DROPAVA — bug de perda de dados corrigido de carona; casos "descrição vazia → preencher em lote" agora funcionam). UI: botão **FIND & UPDATE** na topbar do Design (`MassUpdateDialog`: critério → operação com campos contextuais → preview tabelado → aplicar → botão ↩ Desfazer). Validado **AO VIVO E2E**: preview 4 jobs (∅→valor), apply gravou, undo restaurou ∅; regex `-fin$` + find-replace em params conferidos via API. **17 testes Go novos** (scheduler: 5 CTM-1/2 · api: 12 code+massupdate) + suítes server/api/db + `scripts/verify.sh` verdes. |
| ✅ | ~~**BUG 👻GHOST: selo do Monitoring mudava em tempo real ao publicar no Design** (imutabilidade)~~ | **Feito (2026-07-04):** o selo 👻GHOST acendia/apagava em jobs **já ordenados** ao ligar `dryRun` no Design e publicar — violação da regra de que o **Monitoring é IMUTÁVEL** (uma instância só muda numa NOVA ordem: daily/force/rerun). Raiz: era o ÚNICO atributo do card derivado da **definition VIVA** (`dryRun: !!defsById.get(inst.definitionId)?.dryRun` em `buildMonitoringCanvas`), enquanto `team` e o resto já vinham congelados na instância. Fix (mesmo padrão do `team`, schemaV4): **coluna `dry_run` snapshotada na ordem** (`schemaV9`, SQLite+PG), congelada nos DOIS INSERTs — daily batch (`insertDailyChunk`) e `ForceOrder` — a partir de `def.DryRun`; exposta na API (`instances.go`: instanceRow/instanceCols/scanInstances); carregada no `toWeb` (server-instance-store.ts); e o canvas passou a ler `!!inst.dryRun` (snapshot), NUNCA a def viva. Path local/demo já congelava certo via `createInstance`. Comentários em cada ponto explicando a invariante. Teste `TestDryRun_FrozenOnOrder_NotRewrittenByLiveDef` (mexer na def viva NÃO reescreve a instância; a próxima ordem/force sim congela o novo valor) + `go build`/`vet`/suítes scheduler·api·db + `tsc` verdes. |
| ✅ | ~~**Selo 👻GHOST no card de job dry-run** (Refinamento UI)~~ | **Feito (2026-07-04):** job com `dryRun:true` (entra na daily e "roda", mas NÃO executa — log only) agora tem selo próprio no card do Monitoring, análogo ao ⚡FORCED do Force Order. `JobNodeV2` renderiza `👻GHOST` (lavanda `#c4b5fd`) ao lado do label quando `data.dryRun`; o flag vem do **snapshot da instância** (`inst.dryRun`, coluna `dry_run` congelada na ordem — ver a linha do bug de imutabilidade acima; a versão original lia a def viva e foi corrigida). Só monitoring (como o FORCED). tsc limpo + **validado AO VIVO** (server offline demo-mode, workspace c/ 1 job normal + 1 dryRun: card PIPELINE-GHOST com 👻GHOST, PIPELINE-REAL sem; cor computada `rgb(196,181,253)` confirmada no DevTools). |
| ✅ | ~~**Cadeado no card de job em HOLD** (Refinamento UI)~~ | **Feito (2026-07-04):** job segurado manualmente por um operador (clássico "Hold") agora é sinalizado no card do Monitoring com um **cadeado sobreposto no canto superior esquerdo**, fundo transparente, sobre a barra de status. Motivação: `HOLD` colapsa para `INACTIVE` na cor de status (igual a `CANCELLED`), então "segurado" e "ocioso/cancelado" ficavam visualmente idênticos — o cadeado é o que os distingue. `JobNodeV2` renderiza o `Lock` (lucide, lavanda `#c4b5fd`, `size 11`) em `position:absolute` (top-left, `pointerEvents:none`, tooltip explicativo); a Linha 1 ganha `paddingLeft` reservado quando `held` pra o cadeado não cobrir as primeiras letras do label. O flag vem do **snapshot da instância** (`held: inst.status === "HOLD"` em `buildMonitoringCanvas`, mesmo padrão do `dryRun`/`forced`); server manda `HELD`, o store mapeia → `HOLD`. Só monitoring. tsc limpo (2×) + **validado AO VIVO** (server offline :9090, def COMMAND → Force → `POST /instances/{id}/hold`: card com cadeado em x6/y4, label começa em x27 = **sem overlap**, tooltip e cor confirmados no DevTools; convive com o ⚡FORCED no mesmo card). |
| ✅ | ~~**Dashboards prontos** (presets do /summary na UI) + **Cross-nó** (frota multi-node R5)~~ | **Feito (2026-07-03):** dois polimentos de apresentação. (1) **Dashboards prontos** — barra de presets clicáveis no ViewPoint (`ScaleMonitor`): "Visão geral" + um por estado (Rodando/Aguardando/Concluídos/**Falhas**/Em espera). **Zero backend novo** — reusa `GET /instances/summary?status=` (que já filtrava): o preset ativo reescopa o total, a lista de folders (só as que têm jobs naquele estado) e a página de jobs da folder aberta, enquanto os cards de estado continuam mostrando o dia inteiro (o "dashboard"). 2º `/summary` filtrado só quando há preset; reset volta ao global. Validado ao vivo (5k jobs seed, server:9090): "Falhas" → **625 de 5.000 em 3 folders** (APP_002/006/010, batendo o backend); "Visão geral" → 12 folders/5.000. (2) **Cross-nó (R5)** — a tela de Agentes reflete o **CLUSTER**, não só este nó: `bus.Distributed.RemoteAgents()` expõe a presença R5 (agents vistos em outros nós, com TTL) e `GET /api/agents` faz a UNIÃO hub-local ∪ presença-remota → agent conectado no node-2 aparece **online** (campo `node`) em vez de fantasma offline; `local` marca quem é pingável daqui (só o do próprio nó → botão "ping" só neles); agent remoto sem linha no DB deste nó ainda entra na frota. `Config.Presence`/`NodeID` (nil = single-node idêntico ao anterior). UI: chip "⇄ node" + linha "Nó" no detalhe. `TestAgents_CrossNodePresence` (presença mockada, sem NATS) + build/tsc/go test verdes. |
| ✅ | ~~Diferenciais: Job Neighborhood · RCA · Event log · NL-query~~ | **Feito (2026-07-03):** 4 diferenciais de observabilidade, todos **read-only e aditivos** (não tocam tick/dispatch/gating). (1) **Job Neighborhood** (`scheduler/neighborhood.go`, `GET /instances/{id}/neighborhood?radius=`): BFS bidirecional (ancestrais + descendentes até 4 saltos) com status por instance e a condição da aresta nos vizinhos diretos — "quem me trava, quem eu travo". (2) **RCA** (`scheduler/rca.go`, `GET /instances/{id}/rca`): sobe a cadeia de upstreams FALHOS (NOTOK/CANCELLED) e aponta a(s) raiz(es) que falharam por conta própria + a cadeia até elas; trata alvo-é-a-própria-raiz e job-OK-sem-causa. (3) **Event log CQRS-lite** (`api/events.go`, `GET /events`): read-model cross-instance sobre `instance_events` JOIN `instances` (filtros date/kind/actor/folder/instance, cursor keyset por id, RBAC por conjunto) — timeline/auditoria do dia sem tocar o write-side. (4) **NL-query** (`api/query.go`, `POST /query {q}`): parser de intenção **determinístico** PT/EN (summary·list·count·explain, extração de folder e de job-ref por "\<job\> (não) rodou/falhou" ou "job \<X\>") → consulta estruturada reusando os mesmos filtros/RBAC, devolvendo a interpretação junto (sem chute; fora de escopo → "não entendi" com sugestões). Os 4 viram **tools MCP** (`job_neighborhood`·`root_cause`·`event_log`·`query`), read-only. UI: painéis **Causa raiz** (auto em NOTOK/bloqueado) e **Vizinhança** (opt-in, ±1/2/3) no InstanceDetailsDrawer. 20 testes Go novos + validação ao vivo headless (neighborhood ±2 · RCA · event feed+filtro · query summary/count/list/explain/unknown). |
| ✅ | ~~Aprofundamento enterprise: FECHAR a trilha (cyclic · CONFIRM · DATABASE · SET var · baterias · ViewPoints)~~ | **Feito (2026-07-03):** (1) **Cyclic runtime** — job que termina OK re-arma a MESMA instance pra rodar em `intervalMin` (`maybeCycle`): a volta vira WAITING com `scheduled_at` futuro (gate de janela mostra "próxima às HH:MM"), `attempts` reseta por volta, `cycle_runs` conta; encerra em `cyclicMaxRuns`, ao passar de `windowTo`, ou na virada da daily (WAITING-nunca-rodou não carrega). NOTOK NÃO cicla (espera operador). Validado ao vivo: volta 1 OK → re-armou pra +10min. (2) **CONFIRM** (clássico "Wait for confirmation") — `def.confirm:true` vira gate `WAIT_CONFIRM` no `gateInstance` (fonte única): nem o tick nem o Force reivindicam até `POST /instances/{id}/confirm` (rerun re-exige; bulk `confirm`). Botão "Confirmar execução" no ExplainPanel (keyed no blocker, sem flag denormalizada). Validado ao vivo: WAIT_CONFIRM → confirm → OK. (3) **Job DATABASE** — executor no agente (`agent/database.go`) roda SQL em **Postgres/MySQL/SQLite** via drivers pure-Go (sem CGO/JDBC): SELECT renderiza linhas (maxRows), DML mostra rows-affected, auto-detecção query/exec; capability `DATABASE`, validação server (driver+dsn+sql), palette + editor de params. 4 testes contra SQLite real. (4) **SET de var em runtime** (ctmvar) — job imprime `%%SET NOME=VALOR` no output → grava global no VariableStore (auditado, teto 20/job); **cálculo de datas** `%%ODATE±N` / `±NB` (dias úteis cientes do calendar do job) em `%%` e `${var.}`. (5) **Janela fechada** — WAITING depois de `windowTo` vira gate `WINDOW_CLOSED` (não submete mais hoje). (6) **ViewPoints salvos** — filtros nomeados do Monitoring (`/api/viewpoints`, upsert por nome, shared) + Find & Update estendido (enabled/runAt em lote). Baterias de teste (calendários complexos · recursos sob concorrência/all-or-nothing · Forecast ≥1 semana) + 9 testes de feature + validação ao vivo headless. |
| ✅ | ~~Validar R1/R3 em chaos/HA 2-nós real~~ | **Feito (2026-06-23):** failover ~4s · /readyz gate em DB-down · rejoin sem split-brain. |
| ✅ | ~~R6 DR/backup + R4 config no restart~~ | **Feito (2026-06-23):** `-backup` online (VACUUM INTO) + scripts + runbook (PITR) · config sobrevive backup/restart. |
| ✅ | ~~Adapters AWS/GCP~~ | **Feito (2026-06-23):** AWS Lambda (SigV4) + GCP Cloud Run, por capability, testados (httptest). |
| ✅ | ~~Segurança — RBAC/ACL · mTLS · audit→SIEM~~ | **Feito (2026-06-23):** mTLS opt-in + RBAC travado + audit→SIEM (JSON/HTTP). |
| ✅ | ~~Qualidade — E2E/carga/chaos/SLOs~~ | **Feito (2026-06-23):** E2E HTTP + smoke de carga + chaos-ha.sh + docs/slos.md. |
| ✅ | ~~e2e em infra REAL — k8s · SSO · carga~~ | **Feito (2026-06-23):** k8s em cluster kind REAL · SSO ponta-a-ponta com Keycloak REAL · carga REAL (`hey`, 11.6k req/s). |
| ✅ | ~~Enterprise — operação · quotas · drift · zero-downtime~~ | **Feito (2026-06-23):** zero-downtime validado · quotas-HA · multi-ambiente · reconciler de drift. |
| ✅ | ~~Escala P1 — write-path (materialização)~~ | **Feito (2026-06-23):** daily em lote → **1M em 17s** (~57k inst/s); era ~15min. TestScale_BenchmarkN. |
| ✅ | ~~Escala P2 — read-path (API paginada/filtrada + contadores)~~ | **Feito (2026-06-23):** /page (cursor) + /summary + `team` denormalizado + RBAC por conjunto → **51ms/18ms @100k** vs 491ms. |
| ✅ | ~~Escala P3 — UI por ViewPoint server-driven~~ | **Feito (2026-06-24):** ScaleMonitor (dashboard + folders + lista virtualizada) **validado AO VIVO @1M**; folder em ~39ms, DOM 36.777→932. |
| ✅ | ~~Ciclo de vida da daily (carry-over / Keep Active)~~ | **Feito (2026-06-24):** RUNNING/HELD persistem; NOTOK +1 / keepActive N; order_date avança; migration v5; validado ao vivo. |
| ✅ | ~~Diferencial: Explain ("por que não rodou?")~~ | **Feito (2026-06-24):** gating como fonte única (tick+Explain), read-only, 21 testes, validado ao vivo. Substrato do MCP `explain_job()`. |
| ✅ | ~~Diferencial: Diff de Daily~~ | **Feito (2026-06-24):** compara 2 order_date via snapshots congelados; diff por-campo; fast-path same-commit; 4 testes; validado ao vivo. |
| ✅ | ~~Diferencial: Blast Radius~~ | **Feito (2026-06-24):** BFS reverso de deps; downstream/SLA/folders/cascata; só o raio (barato a 1M); 4 testes; validado ao vivo. |
| ✅ | ~~Diferencial: Dry Run~~ | **Feito (2026-06-24):** simula daily futura sem materializar (RUN/WAIT/BLOCKED/NOT_SCHEDULED + razão, cascata); reusa IsScheduledOn; 3 testes; validado ao vivo. |
| ✅ | ~~Camada agent-native (MCP)~~ | **Feito (2026-06-24):** servidor MCP (`server/cmd/mcp`, stdio JSON-RPC, pure-Go) expõe os 4 diferenciais + summary/busca como tools; read-only por default, writes gated; 7 testes; validado ao vivo (pipe JSON-RPC). docs/mcp.md. |
| ✅ | ~~Aprofundamento enterprise: Actions/On-Do (motor backend)~~ | **Feito (2026-06-29):** motor On/Do nas 3 dimensões (result/attempt/runtime) + 4 ações (notify/set-condition/run-job/set-ok) reusando substratos; idempotência por ledger (migration v7); 14 testes + validado ao vivo. |
| ✅ | ~~Aprofundamento enterprise: Actions/On-Do (UI por job)~~ | **Feito (2026-06-30):** aba "On/Do" no JobConfigDrawer (OnDoEditor) — regras On‹gatilho›Do‹ação› com add/remove, campos contextuais, chips de canais e tradução natural por regra. ActionRule no modelo TS + map no ServerApiAdapter; round-trip provado (TestFileStore_ActionsRoundTrip). |
| ✅ | ~~Refinamento UI: fixes de Folders/Design~~ | **Feito (2026-07-01):** (1) botão bulk da tela Folders lê **"Abrir"** quando já em Design (era sempre "Abrir no Design", redundante); ao abrir folder(s) selecionadas, o modal **fecha e cai direto no canvas** (`onOpened` callback). (2) Bug feio: arrastar o 1º job de uma folder vazia mostrava "Nenhuma definition" sobreposto ao card recém-criado — overlay usava `hasDefs` (contagem global do repo) em vez de `designDefsWithDraft` (o que o canvas realmente renderiza, incluindo o rascunho não-salvo). (3) JobConfigDrawer: campo "Label" renomeado para **"Job Name"**; campo **ID removido da UI** (segue existindo internamente — nome do YAML/chave de dependências/ledger de actions — só não precisa mais aparecer pro usuário). (4) **Todos os 4 drawers docados padronizados no flutuante arredondado** (top/right/bottom:10 + border completa + borderRadius:16 + boxShadow): `JobConfigDrawer` (Edit Job) e `InstanceDetailsDrawer` (detalhe do Monitoring) alinhados ao padrão que a `DesignSidebarV2`/`MonitoringSidebarV2` já tinham; antes colavam nas bordas (top/right/bottom:0, só borderLeft, sem raio). `ScaleMonitor` fica de fora (view full-screen `inset:0`, full-bleed de propósito). (5) Botão **"Abrir"** da action bar de Folders virou **primary em destaque** (variante `primary` no `BarBtn`: preenchido no accent, texto 12px/800, pílula, glow + lift no hover) — é a ação principal quando há folder selecionada; os demais (Arquivar/Excluir/Cancelar) seguem discretos. (6) **Job "sumido" ao criar** corrigido: com o canvas em zoom/pan, o nó recém-criado (ou os já existentes) podia nascer fora da tela e parecer sumido (não era perda de dado — a lane contava certo, era só a câmera não reenquadrar); `handleSaveDef` agora dá `fitView` ao salvar um job NOVO. (7) **Aba Folders da sidebar esquerda** (`DesignSidebarV2`) agora **lista os jobs de cada folder como linhas clicáveis** (`JobRow`, hover destaca) abaixo do nome+contagem; clicar navega/centraliza o canvas no nó (`onJobClick` → `focusNode`). Validado ao vivo (server real + drag-and-drop simulado; viewport 1.25→fit com ambos on-screen; clique no job centralizou no nó). |
| ✅ | ~~Refinamento UI: viewport fluido + minimap~~ | **Feito (2026-07-01):** causa raiz dos jobs "sumindo" no Run Daily/Force e da câmera voltando ao centro sozinha = o effect que ancora o topo dependia de `canvas.nodes` (array novo a CADA re-layout) → todo update de dado (status via WS/tick a cada 2s, Run Daily, Force) reancorava a câmera. Agora dispara só em `[viewContextKey, hasNodes]` (troca de modo/folders ou jobs aparecendo 1×); churn de dado não mexe na câmera. `handleRunDaily` sem os `fitView` concorrentes; **Force** centraliza no job forçado quando ele materializa (`pendingFocusId`, mantém zoom) em vez de reenquadrar tudo. **Minimap** reescrito: só jobs, **quadradinhos** (rect na proporção do card) em vez de círculos, + **retângulo do viewport** (via `useStore` transform/width/height) refletindo a tela. Validado ao vivo: Run Daily materializa 3 jobs on-screen; 6s de churn sem snap (viewport fixo); Force cria o 4º e centraliza nele (21px do centro); minimap 4 rects/0 circles. |
| ✅ | ~~Refinamento UI: câmera consistente com a trava + board sem F5~~ | **Feito (2026-07-01):** três raízes fechadas. (1) **Pulo pra "posição travada"** ao mexer após centralizar/Organizar/Force: `translateExtent` é estático em px de MUNDO, mas âncora/centralização posicionavam em px de TELA — em zoom<1 ou centralizando job do topo a câmera ficava FORA do extent, e o RF só clampa pan do usuário (programático passa direto) → 1º arrasto reaplicava a trava (pulo de ~120px medido). Fix: `clampTy` + `focusOnPoint` aplicam o MESMO limite do extent a TODO movimento programático (Organizar, sidebar, pendingFocus do Force, minimap), e o extent ganhou `PAN_SLACK_TOP=176` world px (cobre a âncora de 88px de tela até o minZoom 0.5, e dá folga maior de puxada pra baixo). (2) **`fitView` assíncrono do RF v12** (promise nem resolve logo após o mount): `organizeView` agora calcula o fit NA MÃO (bounds das lanes + pane via `useStoreApi`), síncrono; prop `fitView` do `<ReactFlow>` removido (corria contra a âncora); gate de entrada espera `paneReady` (dimensões via `useStore`) — cobre o mount pós-login com nodes pré-existentes. (3) **Board vazio até F5 ao abrir**: carga inicial rodava pré-login com token errado (401 sem retry) e nada re-buscava após logar. Fix: `setAuthToken` reconecta o WS → `onopen` emite `_connected` sintético → store ressincroniza instances e a UI recarrega defs; retry de 5s na carga inicial; listener de instances sem refiltro por `todayOrderDate()` do browser (zerava o board no 1º evento WS com dia cliente ≠ dia server). Validado ao vivo (90 defs/102 instances): entrada=Organizar (`ty=76`@.5); drag pós-centralização sem snap; Force ×2 câmera imóvel; login → board sem F5. |
| ✅ | ~~Daily server-side configurável + WAIT EVENT (paridade enterprise clássica)~~ | **Feito (2026-07-02):** (1) **daily_at configurável**: `autoDailyIfDue` agora lê `settings.daily_at` (HH:MM validado; inválido loga e cai no default 00:00) a cada verificação — muda em runtime pela UI (Settings → Geral, admin) sem restart; relógio de referência = SEMPRE o do server. Novo `GET /api/daily/status` {orderDate, dailyAt, lastRunDate, lastRunAt, serverNow} = fonte do rodapé (fim do flag em localStorage em server mode; refetch em daily.started/settings.changed/_connected). Validado ao vivo: boot às 08:28 com daily_at=08:30 NÃO materializou; às 08:30:01 materializou 8 instances. (2) **Sucessor = Wait Event**: o tick cancelava o sucessor ~2s após o pai falhar (GateDepBlocked→CANCELLED) — CANCELLED é terminal, então rerun/Set OK no pai não revivia nada (fluxo de operação quebrado). Removido o auto-cancel: sucessor fica **WAITING** com pai falho/rodando/não-ordenado; rerun/Set OK destravam e o tick despacha sozinho; WAITING-nunca-rodou morre na virada (carry rules, como orquestrador clássico). UI: card mostra **WAIT EVENT** quando o WAITING é por dependência (waitEvent derivado em buildMonitoringCanvas da MESMA fonte visual das edges; "WAIT" fica pra espera de horário). Validado ao vivo com agente real: NOTOK→filho WAITING 4+ ticks (Explain BLOCKED_DEP)→Set OK→filho rodou; RUNNING 20s→filho WAIT EVENT (WAIT_DEP)→OK→filho rodou. Testes: TestTick_BlockedSuccessorWaitsAndRunsAfterSetOK + TestDailyAt_FromSettings. GOTCHA descoberto no caminho: agente Windows roda COMMAND via **powershell -Command** (não cmd) — `> NUL` falha; e o campo JSON de params da definition é **`actionConfig`** (tag json), `params` só no YAML. |
| ✅ | ~~Hardening pós-review (SQLITE_BUSY · V2Preview modular · resync total)~~ | **Feito (2026-07-01):** os 3 pontos de atenção da avaliação. (1) **SQLITE_BUSY em rajada**: pragmas iam via `Exec` numa conexão só do pool (`database/sql`) — as demais ficavam SEM `busy_timeout` e a daily perdia eventos de auditoria em rajada. Fix em `internal/db`: `sqliteDSN()` anexa `_pragma=busy_timeout(5000)/journal_mode(WAL)/foreign_keys(1)` ao DSN → o modernc/sqlite aplica em CADA conexão nova. Validado: rajada de 95 jobs, zero "database is locked", eventos todos persistidos. (2) **V2Preview.tsx desmontado** (2223→1485 linhas): `canvas-layout.ts` (constantes+builders dagre, puro), `NavMinimap.tsx`, `hooks/useCanvasCamera.ts` (panExtent+clampTy+focusOnPoint+organizeView+gate de entrada+pendingFocus — todo movimento programático clampado), `hooks/useOrchestratorData.ts` (defs+instances, bootstrap, subscribes, scheduler, WS de dados incl. `_connected`; expõe `reloadDefs`/`syncInstances`). Eventos de UI (alert.fired/changed) ficam no componente. tsc limpo; eslint = paridade exata com baseline (7 apontamentos pré-existentes que só mudaram de arquivo). (3) **Resync `_connected` ampliado**: badge de alertas, env label e `/me` se recuperam na reconexão (fecha a classe "fetch-once-e-confia-no-WS"). Regressão completa ao vivo pós-refactor: entrada=Organizar (`ty=76`@.5) · centralização anima até o clamp exato e FICA (`ty=167.2`@1.1) · drags sem pulo · Force ×2 câmera imóvel · recuperação de 401 no mount sem F5. |
| ✅ | ~~Hosting single-origin + demo pra amigos~~ | **Feito (2026-07-01):** server serve o SPA buildado na mesma porta da API+WS (flag `-spa-dir`; frontend `@origin` → `window.location.origin`, adapta a qualquer URL de túnel sem rebuild). `deploy/demo/`: Dockerfile.agent (agente sandbox em alpine descartável), `host-demo.ps1` (build + server GitOps-direct + agente Docker + Cloudflare Tunnel) e README com segurança. Validado ao vivo: app carregado de :9091 faz todas as chamadas same-origin (200); traversal barrado. |
| ✅ | ~~WAIT AGENT (azul claro) + zero churn sem agente~~ | **Feito (2026-07-02):** sem agente, o tick reivindicava (WAITING→RUNNING) e revertia a cada 2s — log/evento spam + UI piscando + jobs "sumindo" (bug report do lab .bat, que não sobe agente). Fix: disponibilidade de agente virou GATE (`GateAgent`/`WAIT_AGENT` no gateInstance = fonte única; forced também checa) — sem agente o job NEM é reivindicado (zero broadcast/evento/log; `maybeEmitNoAgent` 1×/5min). `Bus.HasAgent(agentID, capability)`: hub local + presença remota do NATS (`Distributed.findRemote`) — pré-check só no hub local starvaria dispatch multi-nó. Agente conecta → ws handler broadcast `agent.changed` + `go Tick()` (nudge) → jobs presos disparam NA HORA. UI: card **azul claro (#38bdf8) "WAIT AGENT"** derivado de `GET /api/agents` (refetch em agent.changed/_connected, SEM polling); prioridade WAIT EVENT (dep) > WAIT AGENT; badge AGENTE no Explain do drawer. Validado ao vivo: sem agente = 6s+ estável, zero `started`; conectou = dispatch <1.5s. `TestTick_NoAgentNoClaim` (WAITING estável em 4 ticks, throttle, Explain). |
| ✅ | ~~Lote enterprise 1-3 + %% + FILE_WATCH + shift de calendário~~ | **Feito (2026-07-02):** (1) **condition vazia = on-success** no server (`edgeState` case `""` movido de on-complete → on-success; era furo de segurança semântico: def YAML sem `condition:` rodava o filho com pai NOTOK; validado ao vivo — filho de YAML sem condition ficou WAITING/BLOCKED_DEP com pai NOTOK). (2) **API aceita `params` E `actionConfig`** no JSON (`decodeDefinition` em definitions+sessions; actionConfig vence se ambos; antes "params" era ignorado em silêncio e o job despachava sem comando; `TestDecodeDefinition_ParamsAlias`). (3) **mock-finish atrás de `-demo-mode`** (env `REGENTE_DEMO_MODE=1`): default OFF = sem agente, a instance REVERTE o claim pra WAITING (release de recursos + evento com throttle de 5min por instance) e o tick re-tenta quando um agente com a capability conectar; frota já alarmada pelo selfmon R7; testes usam DemoMode=true (comportamento antigo preservado). Validado: boot sem agente → 4 WAITING e 3 eventos (não dezenas); agente conectou → despachou tudo. (4) **Variáveis `%%`** (AutoEdit clássico): `%%NAME` equivale a `${var.NAME}` (nome = letra+word-chars; dotted names só na sintaxe `${var.}`); tokens runtime em MAIÚSCULAS: **ODATE** (YYYYMMDD da ordem — lido da PRÓPRIA instance, correto em rerun/carry), ORDERDATE, RUNDATE, TIME, JOBNAME, JOBLABEL, FOLDER, INSTANCEID; resolve def.variables e globais (F18) por nome; não-resolvido fica INTACTO. Validado ao vivo: output real `ODATE=20260702 JOB=var-echo FOLDER=lote3`. 3 testes. (5) **FILE_WATCH** ponta-a-ponta: executor no agente (`agent/filewatch.go`: poll `path` a cada `intervalSec` (def 5s), opcional `stableSec` = tamanho estável por N s, timeout do job = NOTOK com motivo; capability `FILE_WATCH` no `-caps`); validação server (`FILE_WATCH.path required`); front: palette + editor de params + tipo. 4 testes de agente + validado ao vivo (RUNNING pollando → arquivo criado → OK). (6) **Shift de calendário** (roll clássico): `schedule.shift = next-businessday \| prev-businessday` — dia nominal inelegível (feriado/exclude; sem calendar, fim de semana) rola pro dia elegível mais próximo; implementado DENTRO de `IsScheduledOn` (fonte única → daily, DryRun e SchedulePreview ganham juntos; `nominalScheduledOn`+`shiftEligible`); select no ScheduleEditor; 4 testes + validado via `/api/schedule/preview` (1/ago sáb: next→03/ago, prev→31/jul). |
| ✅ | ~~Jobs sumindo do canvas ao forçar em rajada (race de refresh)~~ | **Feito (2026-07-02, commit `0cc167e`):** bug recorrente (~6 forces seguidos → cards somem → só F5 volta). Causa raiz: `server-instance-store` disparava `GET /api/instances` COMPLETO por força E por evento WS parcial (todo broadcast `instance.changed` é parcial: só id+status) → rajada de N forças ≈ 3-4×N GETs concorrentes, cada um `cache.clear()`+repopula → resposta ANTIGA (snapshot pré-INSERTs) chegando POR ÚLTIMO apagava instances recém-criadas — e no monitoring nó do canvas = instance (`buildMonitoringCanvas`), então os cards sumiam e NADA re-disparava refresh até o F5. Três defesas no store: (1) `refresh()` **single-flight + rodada de cauda coalescida** (nunca 2 GETs em voo; gatilho durante fetch agenda UMA rodada extra DEPOIS dele = depois do commit que o originou; rajada de N eventos = ≤2 fetches e o último vê tudo; callers que aguardam — forceInstance/rerun — recebem a promise da cauda); (2) **gen guard** (`fetchGen`: resposta de fetch obsoleto descartada inteira); (3) **reconcile por MERGE**, nunca `cache.clear()` (`touchedAt`: id mutado via WS durante o fetch não é deletado/regredido pelo snapshot antigo; `tombstones`: deletado não ressuscita; marcas < startedAt podadas por fetch). Validado ao vivo (server demo-mode offline + preview): 10 forças paralelas + 2ª rajada de 6 com hold/release no meio → 16/16 cards firmes, 8 GETs coalescidos p/ ~30 eventos WS, zero console errors, sem F5. Descobertos no caminho (pendentes): ForceOrder gera id com resolução de SEGUNDO (`-FORCE-HHMMSS`, id é PK → 500 ao forçar o MESMO job 2× no mesmo segundo); cada evento WS refaz `GET /api/alerts?limit=500` sem coalesce. |
| ✅ | ~~Câmera lembra a posição por view + centraliza na faixa visível~~ | **Feito (2026-07-03, commit `1d3230a`):** dois incômodos ao alternar Monitoring↔Design. (1) A cada troca de aba a câmera **re-organizava** ("desalinha e realinha" + perdia a posição — centralizou o Monitoring, voltava descentralizado). Causa: o effect de auto-organizar disparava a cada mudança de `viewContextKey` (modo/folders). Fix: **persistência por view** (`savedViewports` Map em `useCanvasCamera`) — ao SAIR guarda o viewport (só quando o contexto muda de fato, via `prevKeyRef`, não no churn de load que gravaria o 0,0 inicial); ao ENTRAR restaura sem animar (`useLayoutEffect` → sem flash) ou enquadra só na 1ª vez. `hasNodes` é boolean (0↔N) → churn de dado não re-dispara. (2) Design nascia "**pra esquerda**": `organizeView`/`focusOnPoint` centralizavam na largura TOTAL do pane do RF (ocupa o palco inteiro), mas sidebar (esq.) e drawer (dir.) são overlays POR CIMA. Fix: `visibleInsets()` mede os overlays (marcados com `data-canvas-inset` em Monitoring/DesignSidebarV2 + InstanceDetailsDrawer) e centraliza/enquadra na faixa `[sidebar..drawer]`. Verificado ao vivo (board organiza; com drawer aberto centraliza no espaço restante). tsc limpo. |
| ✅ | ~~Cards somem em rajada — CAMADA 3 (raiz real: RF `visibility:hidden` preso)~~ | **Feito (2026-07-03, commit `8d86bf1`):** o sintoma sobreviveu às camadas 1/2 (delete-by-absence + 200 truncado, `0cc167e`/`fc78f63`) porque essas blindaram o **DADO**, não a **RENDERIZAÇÃO**. Diagnóstico ao vivo (Chrome DevTools no lab do `.bat`): sob rajada de rerun/cancel/force o board "some" e só volta com F5, mas o dado está intacto (server tem os 7, store não esvazia same-date, **sem crash/ErrorBoundary** — sidebar e drawer seguem renderizando). Prova irrefutável: os `.react-flow__node` existiam no DOM com **`visibility:hidden` e `measured:false`**; forçar `visibility:visible` trazia o board INTEIRO de volta na hora. Raiz: o **ReactFlow v12** renderiza cada nó com `visibility: hasDimensions ? 'visible' : 'hidden'` e só marca visível **após seu ResizeObserver MEDIR** as dimensões; sob rajada o observer estoura (`ResizeObserver loop completed with undelivered notifications` — capturado) e a medida nunca chega → nós presos em hidden → board vazio; F5 remonta e re-mede limpo. Fix: dar dimensão de cara aos nós em `canvas-layout.ts` via **`initialWidth`/`initialHeight`** (lane = colWidth×colHeight; job = NODE_W×NODE_H). `nodeHasDimensions` usa `measured ?? width ?? initialWidth` → hasDimensions=true já na 1ª render, visibilidade NUNCA depende do ResizeObserver. Verificado ao vivo pós-fix (reload HMR): os 8 nós nascem `visibility:visible` (hidden:0), board completo com edges. tsc limpo. |
| ✅ | ~~Linha de dependência some em rajada — CAMADA 4 (mesma raiz da 3, agora na ARESTA)~~ | **Feito (2026-07-04):** depois da camada 3 (nós blindados com `initialWidth`), o usuário reportou o MESMO sumiço agora nas **linhas de dependência**. Raiz simétrica no **ReactFlow v12**: `getEdgePosition()` exige `isNodeInitialized` = dimensão **E** `internals.handleBounds` (posição dos handles). A camada 3 satisfez a dimensão (`initialWidth`), mas o `handleBounds` só é populado quando o **ResizeObserver MEDE** o nó — e pior: a cada rebuild do array de nós (todo update de status) o `adoptUserNodes`→`parseHandles` **zera** `handleBounds` pra `undefined`, porque ele só preserva a medição anterior quando `userNode.measured` existe (e nossos nós não carregam `measured`). Com `handleBounds` nulo, `getEdgePosition` retorna `null` → **a edge não renderiza**; sob rajada o re-measure estoura e a linha fica sumida até um F5. Fix: declarar **`handles` estáticos** (`JOB_HANDLES` em `canvas-layout.ts`) nos dois builders de job (monitoring+design) — aí o fallback `toHandleBounds(node.handles)` mantém a aresta sempre posicionável, e a medição real do DOM assume depois (`getEdgePosition` prefere `internals.handleBounds`). Geometria = padrão do RF pro card 200×55 com nub de 6px (centro horizontal, 3px além de cada ponta), medida no lab → fallback coincide com o measured, sem "pulo". Provado contra o `@xyflow/system` real: sem handles `getEdgePosition`→NULL (some); com handles→`src(100,58)`/`tgt(100,197)` (posições exatas). Cobertura: as edges do canvas só saem de `buildMonitoringCanvas`/`buildDesignCanvas` (V2Preview); ScaleMonitor não desenha aresta e FolderCardsView expressa dependência como texto fora do ReactFlow. tsc limpo. |
| ✅ | ~~CI vermelho: flake `TempDir RemoveAll ... directory not empty` no pacote `scheduler`~~ | **Feito (2026-07-04):** o job `server` do CI falhava (não-determinístico) em `TestTick_BlockedSuccessorWaitsAndRunsAfterSetOK` e `TestAlertEngine_NoWebhookConfigured` com `testing.go: TempDir RemoveAll cleanup: unlinkat /tmp/.../001: directory not empty` — recorrência do "tempdir flake" (27ad8b9). Raiz: **goroutines fire-and-forget escreviam no DB do `t.TempDir()` DEPOIS do teste retornar**, correndo com o `RemoveAll` do cleanup. Duas fontes: (1) o dispatch em **DemoMode** (`go func` no `startInstance`) fazia `time.Sleep(1s)`→`FinishInstance` (write) sem ser rastreado/cancelável, e o backoff de **retry** (`time.AfterFunc(5s)`→`startInstance`) idem; (2) o **AlertEngine** fazia `go e.route(...)` (lê settings do DB) mesmo sem nenhum sink externo configurado — no-op que só existia pra vazar. Fix: (a) ciclo de vida no `Scheduler` (`quit`+`sync.WaitGroup`+`Stop()`; `sleepOrStop` torna os sleeps de fundo abortáveis; dispatch e retry rastreados no wg) e `t.Cleanup(s.Stop)` no helper de teste (LIFO: roda ANTES do `db.Close`) → nenhum write sobrevive ao teardown; (b) `hasExternalSink()` gateia os 3 `go e.route` (`fire`/`FireSystem`/`FireAction`) — sem canal (o default), não spawna goroutine (mata o flake e ainda poupa trabalho em produção). Verificado: `go build`/`go vet ./...` limpos, suíte completa verde, `scheduler -count=5` (estresse) verde. Os testes de webhook/pagerduty (que configuram sink) seguem passando; o pacote `api` não dispara em teste, sem risco análogo. |
| ✅ | ~~Refinamento UI: drafts do Design à prova de F5 (retomada de sessão)~~ | **Feito (2026-07-02, commit `317ecd0`):** bug do usuário — abrir folder → Monitoring/F5 → Design voltava VAZIO; reabrir folder criava OUTRA session por cima da esquecida (trabalho invisível, "folders bugam"). Causa: o `designSessionId` vivia só em memória de módulo — o clone com o trabalho seguia vivo no server (P6: DB+disco), mas a UI perdia o PONTEIRO sem caminho de recuperação. Fix em 3 camadas: (1) **ponteiro persistido** (`localStorage regente:designSessionId` + restore no boot com claim P7; 404 limpa, erro transiente NÃO derruba); (2) **recuperação/auto-descarte** (effect pós-auth lista sessions do actor: valida posse do sid, auto-descarta LIMPAS idle >10min, SUJAS viram banner Retomar/Descartar no canvas; addFolder sem session RETOMA a suja mais recente em vez de criar por cima); (3) **server protege trabalho** (`DesignSession.Dirty()`; GC por TTL PULA sessions sujas — antes 24h idle apagava trabalho; `sweepCleanIdle(actor,10min)` no Create; `dirty` exposto no list/get via `sessionView`). `session_test.go` (TestDesignSessionDirtyProtection). Validado ao vivo: F5 retoma com o job no canvas; banner recupera órfã; abrir folder-2 por cima reusa a MESMA session (escopo f1+f2, dirty intacto); limpa idle auto-descartada. go test ./... + tsc + build ok. |
| ✅ | ~~**Aprofundamento enterprise (restante)** — cyclic · CONFIRM · DATABASE · SET var + datas · baterias · ViewPoints~~ | **Feito (2026-07-03):** TRILHA 100%. Ver a linha do topo do changelog. |
| ✅ | ~~**Diferenciais (leva 1)** — Job Neighborhood · RCA · Event log · NL-query~~ | **Feito (2026-07-03).** Ver a linha do topo do changelog. |
| ✅ | ~~**Diferenciais (leva 2, D-1..D-15)** — orquestração híbrida/stateful · DevEx (schedule-as-code · `regente test`/`dev`/`promote`) · promotion · policy-as-code · chaos · "wow" (Gantt · templates · portal · quick-actions)~~ | **Feito (2026-07-08).** FECHA a trilha Diferenciais a 100%. Ver a linha do topo do changelog. |
| ✅ | ~~**Refinamento UI** — grade de jobs soltos · minimap revisto · virtualizar ACTIVE JOBS (LEGACY_CAP)~~ | **Feito (2026-07-09).** Grade+minimap já estavam; UI-1 (sidebar virtualizada @1M) + UI-3 (grade por folder) fecham. Ver a linha do topo do changelog. |
| ✅ | ~~**Fase Z (artefatos)** — case study + post LinkedIn~~ | **Feito (2026-07-13):** `docs/case-study.md` + `docs/linkedin-post.md`. **Revisado (2026-07-21):** posts PT+EN + teaser AI_AGENT (como roadmap); case study atualizado pro modelo vivo + **versão EN** (`case-study.en.md`), ambos paste-ready pra ARTIGO no LinkedIn (decisão do usuário). Resta SÓ a publicação manual (ver §🏁 Fase Z no Backlog). |

---

## 🏢 Backlog Enterprise E1..E6 *(SPEC/histórico — trilha ENTREGUE em 2026-07-07)*

> ⚠️ **Já entregue** (ver o §📜 Changelog: "E1+E2+E3" e "E4+E5+E6"). Mantido aqui como a **spec
> de implementação** que guiou o trabalho — vira doc de referência da feature. NÃO é backlog aberto.

Itens da avaliação enterprise, especificados para implementação SEM ambiguidade.
Regras gerais para TODOS os itens: (a) mudanças de schema = nova migration versionada
em `internal/db` (SQLite E Postgres); (b) settings novos via tabela `settings`
(editáveis por `PUT /api/settings`, admin-only) com fallback no default do processo;
(c) todo item entrega testes Go + validação ao vivo documentada no commit; (d) nada
quebra o modo demo/single-node — features avançadas são opt-in com default seguro.

### E1 — Timezone da daily (settings.daily_timezone) ✅ *(entregue 2026-07-07 — ver changelog)*
**Contexto:** a daily roda no relógio LOCAL do server (`time.Now()` em `autoDailyIfDue`);
em produção o server costuma rodar em UTC e o negócio pensa em `America/Sao_Paulo`.
**Spec:** novo setting `daily_timezone` (string IANA, ex. `America/Sao_Paulo`; vazio =
local do server, comportamento atual). Em `scheduler.autoDailyIfDue`: carregar via
`time.LoadLocation` (cache no struct; recarregar se o setting mudar); `now :=
time.Now().In(loc)`; `today` e `dailyTime` derivam de `now` NESSA location. O
`order_date` gravado é o dia NA TIMEZONE configurada. `GET /api/daily/status` passa a
incluir `"timezone"`. UI: campo texto ao lado do "Horário da daily" em Settings→Geral
(validar com uma lista de sugestões; valor inválido → loga e cai no local).
**Aceite:** teste com `daily_timezone=America/Sao_Paulo` e clock UTC fake (injetar
`nowFn func() time.Time` no Scheduler p/ testabilidade — refactor pequeno permitido):
às 02:59Z de 03/jul não roda (ainda 23:59 de 02/jul em SP); às 03:00Z roda com
`order_date=2026-07-03`. Cuidado: `parseHHMM` continua igual; só a base muda.

### E2 — Auditoria enterprise (retenção + export + audit de settings) ✅ *(entregue 2026-07-07 — ver changelog)*
**Contexto:** o event log (`instance_events`) e o audit (`audit` pkg, SIEM URL opcional)
existem, mas sem retenção nem trilha de mudanças de configuração.
**Spec (3 partes independentes):**
1. *Retenção:* setting `audit_retention_days` (int, 0 = infinito/default). GC diário
   (rodar logo após a daily, só no líder): `DELETE FROM instance_events WHERE ts <
   date('now', '-N days')` (dialect-safe via rebind; em lotes de 10k p/ não travar).
   Logar quantas linhas saíram.
2. *Audit de settings:* `PUT /api/settings` emite evento de auditoria (pkg `audit`)
   com actor + LISTA DE CHAVES alteradas e valores de→para — EXCETO chaves secretas
   (as mesmas mascaradas no GET: github_token, webhook_secret, alert_*_password/key).
3. *Export:* endpoint `GET /api/audit/export?from=&to=&format=jsonl` (admin-only,
   streaming, max 100k linhas por chamada com cursor `after_id`) devolvendo
   instance_events + audit events unificados `{ts, kind, actor, instanceId?, detail}`.
**Aceite:** testes: GC remove só o que passou do prazo; PUT settings gera evento sem
vazar segredo; export pagina com after_id estável.

### E3 — RBAC de escrita por AÇÃO OPERACIONAL (folder-scoped) ✅ *(entregue 2026-07-07 — ver changelog)*
**Contexto:** definitions já checam `auth.CanWriteFolder` (ACL por folder), mas as
ações de OPERAÇÃO em instances (hold/release/cancel/rerun/set-ok/force/bulk) usam só
`requireWriterMW` (role global operator+) — um operator do time FIN consegue cancelar
job do time RISCO.
**Spec:** nos handlers de `instances.go` (hold/release/cancel/rerun/set-ok) e
`bulk.go`: após carregar a instance, resolver a folder (coluna `team` da instance;
vazio → team da definition viva; vazio → permitir) e exigir
`auth.CanWriteFolder(db, user, team)` além do writer role. `forceOrder` idem (team da
definition). Bulk: checar POR ITEM e reportar 403 por item no resultado (não abortar
o lote inteiro). Bearer token legado (api-token) segue admin (bypassa).
**Aceite:** teste API: user operator com ACL write=[FIN] consegue rerun em instance
FIN e leva 403 em instance RISCO; bulk misto retorna ok/failed por item.
**NÃO fazer:** UI de gestão de ACL nesta entrega (já existe API de ACL) — só enforcement.

### E4 — Fila assíncrona de eventos de instance (protege o hot path) ✅ *(entregue 2026-07-07 — ver changelog)*
**Contexto:** `emitEvent` faz INSERT síncrono no caminho do tick/dispatch; em Postgres
sob carga extrema compete com o scheduling. (No SQLite o busy_timeout no DSN já
resolveu a rajada.)
**Spec:** `internal/scheduler/eventqueue.go`: canal buffered (cap 10_000) + goroutine
writer que agrega e grava em LOTE (INSERT multi-values, flush a cada 250ms OU 500
eventos, o que vier primeiro — mesmo padrão do insertDailyBatch). `emitEvent` vira
enqueue; se a fila estiver CHEIA, grava síncrono (degradação, nunca perde). Flush
final no shutdown (context). Métrica `regente_event_queue_depth` no /metrics.
Ordem por instance preservada (fila única FIFO).
**Aceite:** teste com 10k emits concorrentes → todas as linhas no banco, ordem por
instance preservada, zero perdas com fila cheia (modo síncrono cobre).

### E5 — Relatório/SLO da daily (o artefato que operação cobra) ✅ *(entregue 2026-07-07 — ver changelog)*
**Contexto:** hoje o resultado da daily se observa olhando o board; operação de
verdade quer um resumo por dia: o que rodou, o que falhou, atraso.
**Spec:** `GET /api/daily/report?date=YYYY-MM-DD` (default hoje) → `{date, dailyAt,
startedAt, counts:{ordered, ok, notok, waiting, running, cancelled, carried},
lateStart: bool (startedAt > dailyAt+5min), failures:[{defId, team, exitCode,
finishedAt} cap 100], slaBreaches:[...via SLAEngine se disponível]}`. Fonte: 1 query
agregada em `instances` (order_date=date) + `daily_runs`. Push opcional: setting
`daily_report_channels` (csv: slack/webhook/email — REUSAR os sinks do alerting) —
enviar quando a daily "fecha" (nenhuma instance WAITING/RUNNING; checar no tick 1×/min,
flag em daily_runs `report_sent_at` p/ idempotência) OU às `daily_report_at` (HH:MM).
UI: card compacto no topo do Monitoring com ok/notok/atraso do dia (dados do endpoint).
**Aceite:** teste do agregado (seeds em vários status → counts exatos); teste de
idempotência do envio (report_sent_at); UI mostra counts do endpoint (não recalcula).

### E6 — Importador de orquestrador legado (redutor de fricção nº 1 p/ adoção) ✅ *(entregue 2026-07-07 — ver changelog + README do cmd)*
**Contexto:** empresas que avaliarem o Regente têm CENTENAS de jobs no modelo clássico;
migrar na mão mata a adoção.
**Spec:** novo binário `server/cmd/importctm` (pure-Go, sem deps novas): lê o XML de
export do modelo clássico (`DEFTABLE`/`FOLDER`/`JOB` do ctm export/forecast) e gera um
workspace Regente (`definitions/<folder>/<job>.yaml` + `calendars/*.yaml`).
Mapeamentos v1 (documentar TODOS no README do cmd):
`SUB_APPLICATION/DATACENTER→ignorar com warning · JOBNAME→id (slug) · DESCRIPTION→label ·
PARENT_FOLDER→team · TASKTYPE Job/Command→COMMAND (CMDLINE→params.command) ·
FileWatcher→FILE_WATCH · INCOND→upstream (quando o OUTCOND correspondente é de 1 job
só; senão conditions F16 com o MESMO nome) · OUTCOND(+)→conditionsOut · TIMEFROM→runAt ·
DAYS/WEEKDAYS→frequency/daysOfWeek/daysOfMonth · DAYSCAL/WEEKSCAL→calendars include ·
CONFCAL+SHIFT→schedule.shift · SHOUT→actions notify · MAXRERUN→retries · CYCLIC→cyclic`.
Tudo que não mapear → `# TODO-import:` comentado no YAML + linha no relatório final
(`import-report.md`: N jobs ok, N parciais, N pulados e por quê). Flags: `-in export.xml
-out ./workspace [-dry-run] [-folder-filter X]`. NUNCA push — gera arquivos locais pro
usuário revisar e commitar.
**Aceite:** golden test com um XML de exemplo (fixture) cobrindo cada mapeamento;
`-dry-run` não escreve nada; relatório lista os não-mapeados.

---

## 🧩 Aprofundamento enterprise *(SPEC/histórico — status resumido no §✅ Entregue)*

> ⚠️ **As marcações abaixo foram corrigidas em 2026-07-08 (auditoria).** A trilha está **100%
> FECHADA** pro que foi CONSTRUÍDO (núcleo 2026-07-03; CTM-1/CTM-2/CTM-3 em 2026-07-06 —
> `%%SETLOCAL` · tokens nativos de data · Mass Update rico, ver changelog) — os itens abaixo que
> eram duplicatas de features já ✅ no §Entregue foram atualizados pra ✅ com ponteiro. As baterias
> de teste exaustivas (**CTM-4/CTM-5/CTM-6**) foram FECHADAS em 2026-07-08 (ver changelog no topo) —
> incluindo o fix da divergência do `Forecast()` (só olhava o calendar legado) e o novo
> `ForecastRange`/`GET /api/forecast/range` para o "≥1 semana à frente".

```
✅ Calendários complexos → CTM-4 FECHADO (2026-07-08, `ctm_batteries_test.go`); base (`IsScheduledOn`,
   `schedule.shift` next/prev-businessday, advanced/nth-businessday) já entregue.
✅ Controle de recursos → CTM-5 FECHADO (2026-07-08, `ctm_batteries_test.go`); feature (quotas, F15,
   RebuildResourcesFromRunning) já entregue.
✅ Actions / On-Do do job — ENTREGUE (motor 2026-06-29 + UI 2026-06-30). Regras On‹gatilho›Do‹ação› nas
   3 dimensões: (a) por Nº DE TENTATIVA (On attempt N — dispara na N-ésima falha, cobre a final) ·
   (b) por RESULTADO (On result OK/NOTOK, transição terminal) · (c) por TEMPO DE EXECUÇÃO (On runtime >N min,
   "shouts" avaliados a cada tick sobre o RUNNING, escalonáveis 30/40/60min). 4 ações reusando os substratos:
   notify (Slack/webhook/e-mail/PagerDuty) · set-condition (destrava sucessores) · run-job (Force Order) ·
   set-ok (auto-heal NOTOK→OK). Idempotente (ledger durável action_fires, migration v7). Decisor puro testável.
   server/internal/scheduler/actions.go + 14 testes + VALIDADO AO VIVO. UI: aba "On/Do" no JobConfigDrawer
   (`OnDoEditor`) — add/remove, campos contextuais por tipo, chips de canais e tradução em linguagem natural
   por regra (`ActionRule` no modelo TS + map no ServerApiAdapter; round-trip `TestFileStore_ActionsRoundTrip`).
   FALTA (opcional, não bloqueia): expor o histórico de disparos (action_fires) no drawer.
✅ Job FILE_WATCH — ENTREGUE (2026-07-02). jobType + capability `FILE_WATCH`: o agente (`agent/filewatch.go`)
   pesa `path` a cada `intervalSec` (def 5s) com estabilidade de tamanho opcional (`stableSec`) e timeout=NOTOK;
   palette + editor de params na UI; validação server (`FILE_WATCH.path required`). 4 testes de agente +
   validado ao vivo (RUNNING pollando → arquivo criado → OK → dispara o sucessor).
✅ Forecast → CTM-6 FECHADO (2026-07-08, `ctm_batteries_test.go`): Forecast passou a usar `IsScheduledOn`
   (fim da divergência com a daily) + `ForecastRange`/`GET /api/forecast/range` (≥1 semana), validado
   contra oráculo escrito à mão dia-a-dia; feature (D-4 p50/p90/tendência/ETA) já entregue.
✅ Ciclo de vida na daily (Keep Active / carry-over entre diárias) — ENTREGUE (2026-06-24):
   • RUNNING persiste (REGRA) — job EM EXECUÇÃO na virada da daily NÃO some: segue na daily até terminar,
     para o tracking da execução (jamais perder a instância no rollover). ✓
   • Keep Active — opção no job (`schedule.keepActive`, editável no Design): se NÃO executou com sucesso,
     sobrevive N diárias. ✓
   • DEFAULT — job que termina NOTOK e NÃO é tratado persiste +1 diária (carry-over automático). ✓
   • HOLD persiste — job em HOLD atravessa as diárias enquanto estiver em hold. ✓
   Mecanismo (New Day clássico): `scheduler.carryOver(date)` roda no topo do `RunDaily` (antes da
   existência), AVANÇANDO o order_date da ordem que sobrevive (mesmo id/status/started_at/snapshot/eventos)
   — assim tick, /page, /summary e RBAC (todos filtram order_date) a enxergam no novo dia sem mudança, e a
   ordem carregada SUBSTITUI a fresca daquele dia (sem duplicar). `carry_budget` (lazy-init, -1) bounda
   NOTOK/keepActive; `carried_from` exibe a origem (badge "↩" no ViewPoint); `carried_at` re-arma o watchdog
   de stuck-running (RUNNING carregado não é reapado no instante em que aparece). Migration v5. Idempotente.
   11 testes (regra pura + RUNNING/HELD/NOTOK/keepActive/idempotência/no-dup/watchdog). VALIDADO AO VIVO no
   binário: ontem 40→ficaram 25 (OK+WAITING), 15 abertos (RUNNING/NOTOK/HELD) migraram com carriedFrom, 1 só
   carry-over apesar de N ticks.
✅ CONFIRM → já entregue (gate WAIT_CONFIRM, nem Force bypassa), ver §Entregue L351.
✅ Job tipo DATABASE → já entregue (SQL Postgres/MySQL/SQLite pelo agente, drivers pure-Go), ver §Entregue L352.
✅ ViewPoint (Monitoring) → já entregue (ViewPoints salvos/upsert-por-nome/shared), ver §Entregue L355.
✅ Dashboards prontos → já entregue (barra de presets clicáveis reusando /summary?status=), ver §Entregue L355
   e changelog 2026-07-03 commit 719bd1b.
✅ Mass Update / Find & Update (Design) → já entregue CTM-3 (critério ids/folder/jobType/regex/campo-vazio →
   operação → preview diff → apply → undo pilha cap 10), ver §Entregue L360.
✅ Sistema de variáveis (estilo enterprise clássico %%) → COMPLETO. Interpolação (2026-07-02) + SET em runtime
   (`%%SET NOME=VALOR` no output → VariableStore global) + escopo LOCAL por instance (CTM-1 `%%SETLOCAL`,
   aplicado antes do retry) + tokens nativos extras (CTM-2: EOM/BOM/EOY/BOY/NEXTBD/PREVBD/FIRSTBD/LASTBD,
   cientes de calendar, componíveis com offset `%%EOM-1B`) + cálculo de datas (`%%ODATE±N/±NB`, dias úteis
   via `ctx.BusinessDay`). Ver §Entregue L353/356/358-359.
```

## ✅ Features avançadas *(SPEC/histórico — trilha INTEIRA entregue; detalhe no §Entregue "🚀 Features avançadas — ADV-1..ADV-8")*

- ✅ Job types com schema dedicado · Multi-ambiente/multi-site · What-If/Forecast/Statistics
- ✅ MFT (FILE_TRANSFER nativo) · Archives/Retention · Import de orquestrador legado · CLI/SDK · site de docs
- ✅ **Executores AWS extras** (Batch/Glue/Step) — adapters por capability no seam do Lambda; validação em conta
  paga fora de escopo por decisão (cobertura por fakes httptest de assinatura/protocolo/poll)

## 🌟 Diferenciais — visão de produto *(o racional)*

> **Onde o Regente passa o orquestrador clássico**, organizado por tema — o *porquê* de cada diferencial.
> O **status e a implementação** de cada um estão no §✅ Entregue (seção "🌟 Diferenciais além do
> enterprise clássico", trilha fechada). Esta seção é a narrativa pra Fase Z / case study — não repete status.

1. **Orquestração híbrida e stateful** *(grande gap do modelo clássico)* — human-in-the-loop + long-running
   (workflows de dias/semanas: "aprovação manual + retry após 3 dias"), pausa/resume com **estado** preservado
   (além do Hold) e event-driven **confiável** (reage a evento externo sem polling). → D-1, D-2, D-3.
2. **Observabilidade e análise avançada** — Explain ("por que não rodou?", sem IA) · Diff de Daily (barato
   via Git-native) · Blast Radius (impacto de uma ação) · Dry Run (simular sem materializar) · Job Neighborhood ·
   RCA · Event log CQRS-lite · forecasting com gráficos · query estruturada/busca rica. → Leva 1 + D-4, D-5.
3. **Developer experience** *(onde o orquestrador clássico perde feio)* — schedule-as-code (YAML + DSL), `regente test`
   (simula com o engine real), `regente dev daily` (daily local descartável). → D-6, D-7, D-8.
4. **Enterprise & operação** — multi-environment promotion (Dev→Staging→Prod, Git-native), policy-as-code
   (regras obrigatórias: SLA/retry/owner…), chaos ("Inject Failure"). → D-9, D-10, D-11.
5. **Features "wow"** — Visual Schedule Editor (Gantt da daily), templates reutilizáveis, self-service portal
   (negócio roda jobs aprovados sem tocar no Design), mobile alerts com ações rápidas. → D-12, D-13, D-14, D-15.

> Decisão de arquitetura preservada (Event log): evoluir `instance_events` p/ um log CQRS-lite
> (emissão transacional, sequência global) destrava replay/time-travel/forense — **ES puro foi
> avaliado e rejeitado** por ROI/risco (HA/DR/auditoria/histórico-de-config já cobertos por
> Postgres+leader · PITR · instance_events · Git). O que existe hoje (`GET /events`) é a projeção read-model.

---

## 🏁 Fase Z — ÚLTIMO GATE

Case study técnico + post LinkedIn — **só com tudo sólido** e o Backlog onde você quiser. Um
orquestrador que cai e não volta sozinho não vira post; a trilha Resiliência (R1–R7) já fecha isso.
