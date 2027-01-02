# Escrita, recibos e limites por destino

## Servidor

Em SQLite com auditoria ativa, cada configuração de auditoria compartilha uma vaga de escrita entre as identidades do processo. A espera acontece antes de ocupar uma conexão e admite cancelamento. Ao atingir cinco segundos na fila, a escrita é recusada. O bloqueio do banco continua necessário para outros processos. O tempo gasto no banco pode acrescentar espera ao tempo da fila. PostgreSQL conserva o bloqueio transacional existente.

O servidor confirma a repetição de uma incerteza por uma consulta única quando a tentativa continua incerta, há evento correspondente e protocolo, agente, execução e geração conferem com a ordem atual. Esse recibo nunca permite iniciar uma execução. Os demais casos seguem o fluxo transacional. Um resultado tardio ainda exige identidade e geração válidas. Um resultado repetido precisa coincidir com o checksum persistido.

No endpoint protegido de métricas, acompanhe o histograma `regente_perf_stage_seconds` por etapa e os contadores abaixo. Os tempos são medidos no servidor.

| Série ou etapa | O que mede |
|---|---|
| `sqlite_writer_wait` | Espera pela vaga de escrita, inclusive cancelamentos |
| `sqlite_writer_hold` | Tempo de ocupação da vaga, incluindo o acesso ao banco |
| `execution_ack` e `execution_result` | Duração do processamento de fases e resultados |
| `regente_sqlite_writer_timeouts_total` | Limite de espera na fila local atingido |
| `regente_execution_uncertain_replays_total` | Recibos de incerteza confirmados pela consulta única |
| `regente_execution_late_results_total` | Resultados novos gravados após o vencimento da concessão ou em estado incerto |
| `regente_execution_result_duplicates_total` | Repetições com o mesmo checksum |

Correlacione atrasos com a idade da fila, pendências de auditoria e mensagens de bloqueio do SQLite. A fila local não mede bloqueios externos diretamente.

## Agente

O agente lê os identificadores pendentes antes de carregar cada entrada atualizada. Resultados, cancelamentos e renovações têm prioridade sobre novas partidas e incertezas antigas. O ciclo continua intercalando a consulta de novas entregas e controles.

Após sete dias da confirmação, cada passagem de manutenção processa até 256 entradas. A remoção dos blocos de saída, a redução do conteúdo e a marca de manutenção pertencem à mesma transação. Permanecem a identidade e a impressão digital usadas na deduplicação. A primeira abertura acrescenta a coluna `compacted` e um índice parcial. Entradas antigas confirmadas passam uma vez pelo novo fluxo, inclusive as já reduzidas pela versão anterior. O diário permanece na versão 1. A validação de integridade e a conferência de todos os envelopes continuam na abertura.

### HTTP e REST

Cada agente limita a quatro requisições simultâneas por origem (protocolo, host e porta). O limite inclui a leitura do corpo. Ao receber 429, o agente aplica `Retry-After` em segundos ou data HTTP, com intervalo entre um segundo e uma hora. O padrão é um segundo. A espera consome o prazo do job. A pausa fica em memória e termina se o agente reiniciar. O limite de origens simultâneas ou em pausa é 4.096.

O transporte devolve o 429 ao executor sem criar uma nova tentativa. Continuam valendo `expectStatus` e as regras configuradas de repetição do job. Configure repetições somente quando o destino suportar idempotência ou o efeito puder ser reconciliado. Prazo esgotado antes do envio resulta em código -2. Depois de um possível envio, inclusive em redirecionamentos, a ausência de confirmação de um efeito durável conserva a incerteza.

## Validação operacional

Antes de atualizar, preserve o banco, a fila de eventos, o diário, o coletor e as chaves no mesmo corte recuperável. Confira a cadeia e os recibos após a retomada. Um teste com um milhão de linhas mede o tamanho do histórico. Para declarar uma taxa diária, valide também os picos, a recuperação de falhas e a execução contínua no ambiente de destino.
