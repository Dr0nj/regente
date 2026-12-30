# Failure-resistant audit

The mandatory security ledger is separate from operational logs. From schema 32 onward, runtime database mutations commit their ledger record and delivery entry in the same transaction. An audit write failure or a full security backlog rolls back the mutation. A successful database commit survives an immediate process crash without a shutdown flush.

## Coverage and data policy

The database adapter covers identities, sessions, credentials, ACLs, settings, definitions/drafts/publications, daily orders, runtime transitions, execution attempts, effects, conditions, resource holds and recovery decisions. Records contain the request actor, route, correlation ID, statement fingerprint, affected row count and bounded identifiers. Prepared batches produce one aggregate per statement per transaction. SQL text, bound values, passwords, tokens, output and definition payloads are not exported.

Presence, heartbeat capacity, transient authentication challenges, web tickets, output, SLA/alert feeds, migration markers and legacy instance events are operational telemetry. The legacy audit feed and stderr sink remain historical diagnostics. Their retention/export does not establish the mandatory ledger's guarantees.

API mutation requests normally persist an intent before entering the handler. Protocol-2 ACK/result/output routes instead use their durable receipts; repeated delivery does not append another HTTP intent/result pair, while denials remain audited. Database commits carry the same request correlation ID. Responses and access denials are recorded before being returned; a failed audit write returns 503. Git and filesystem effects cannot share a database transaction: the durable intent is the admission record, I12 publication receipts remain the recovery evidence, and an interrupted request may have an unknown external outcome. Reconcile the receipt/Git state before retrying an external effect. Multi-step legacy operations can be partially completed, with each committed database step recorded.

## Keys, export and independent permissions

SQLite defaults to a signing key beside the database: `state.db.audit.key`. PostgreSQL requires `-audit-key` / `REGENTE_AUDIT_KEY` explicitly; all nodes of one stream need the same protected key. Initialize the empty stream on one node before starting peers. The key is Ed25519, stored outside the database, and must be backed up separately. A missing, mismatched or altered key refuses startup. Unix key files require owner-only permissions; Windows development deployments require operator-managed NTFS ACLs and do not claim the installed Linux permission proof.

```sh
regente-server -db /var/lib/regente/state.db -audit-verify
# Copy only the .pub file to the independent collector host.
sudo bash /var/lib/regente/deploy/audit/install-audit-collector.sh /secure/source.pub /secure/collector-token /secure/tls.crt /secure/tls.key 127.0.0.1:9445
```

The installer creates `regente-audit` with its own private directory and hardened systemd unit. It receives the public signing key, a separate bearer token of at least 32 characters and a TLS certificate/key. The control plane must not own or have read/write permission on the collector journal. Prefer a different host/account and protect off-host backups. Root or compromise of both hosts is outside this guarantee.

Configure the producer with `REGENTE_AUDIT_SIEM_URL=https://collector.example:9445` and `REGENTE_AUDIT_TOKEN_FILE=/etc/regente/audit-token`. This URL now requires the Regente collector protocol; generic SIEM endpoints returning a 2xx response are not ACKs. The application emits signed JSON records in order. The collector verifies sequence, previous hash, content hash and signature, appends and syncs its journal, then returns `{"stream":"...","seq":1,"hash":"..."}`. Lost receipts retry the same identity; duplicate records return the original receipt. Redirects are rejected. Production requires HTTPS and normal certificate verification.

Transport/5xx/429 failures retry with bounded exponential delay. Invalid ACKs and permanent 4xx responses enter dead letter; 20 unsuccessful attempts also stop delivery. No cursor skips the failed record. An administrator fixes the destination and calls `POST /api/audit/security/retry` to reset the oldest pending item; this action itself is durably recorded. Do not edit delivery rows manually in production.

## Capacity, retention and observation

`-audit-capacity` defaults to 100000 unacknowledged security records. Access denials have a separate capacity of 1000 and control intents/results have 10000. A full category refuses new records in that category. Output and operational telemetry never consume those budgets. Delivery is at least once; acknowledgement only changes transport state and never deletes the signed record. With no destination configured the local ledger remains durable and eventually refuses work at the configured capacity.

`GET /api/audit/security?after=SEQ` returns up to 500 signed records. `GET /api/audit/security/status` reports the head, pending count, dead letters and full integrity verification. Both require administrator access. Alert on pending growth, dead letters and failed integrity. Prometheus exposes `regente_audit_pending`, `regente_audit_dead_letters`, `regente_audit_oldest_pending_seconds` and a storage-unavailable gauge on read failure. Alert when lag exceeds the installation budget or dead letters are nonzero. The exporter drains at most 100 sequential successful acknowledgements per tick, stopping on empty backlog, backoff, error or cancellation. Ordering, signatures and durable collector receipts remain unchanged. The eight-record measurement and whole-system limits are recorded in [capacity](capacity.md); this bound is not a guaranteed records-per-second rate.

Mandatory ledger and collector retention is indefinite. The operational `audit_retention_days` setting does not purge either ledger or unacknowledged outbox entries. Archive complete verified snapshots to protected storage according to the installation's retention policy. Online pruning, key rotation and multi-stream collector rotation are not implemented; plan disk capacity and use one collector journal per stream. Do not delete prefixes or claim a shorter retention guarantee without an implemented archive/checkpoint protocol.

## Storage and upgrade (schema 35)

The producer keeps every signed record and receipt. It can store a payload as
lossless Zstandard text when smaller. Verification and export decode those
bytes before checking the original signature. The external protocol is
unchanged. Only outstanding deliveries need secondary indexes. Back up the
database and key before upgrading. Earlier binaries cannot read schema 35.

The collector still accepts JSONL journals. To convert a verified backup
rehearsal or upgrade a stopped, single-writer collector, start the new collector
with `-audit-collector-compress` or `REGENTE_COLLECTOR_COMPRESS=1`. Allow
space for both files. The collector checks every signature and link, writes
checksummed blocks in a private sibling file, syncs and reads the entire copy
back, compares the logical records, checks the original file identity, then
replaces it atomically. Conversion and replay can take time. Plan exporter
capacity and retry budgets before maintenance. A failed conversion before
replacement leaves the original intact. Never start two writers.

The RGAUD1 file contains length-prefixed Zstandard blocks, including synced
batches. It is a single backup unit, not a standalone JSONL or zstd stream.
The new collector detects it even without the flag. Keep the new reader when
restoring, never truncate or rotate individual blocks, and compare the last
independent receipt. A sparse in-memory index seeks into the verified journal
for duplicate receipts. Startup still verifies the entire chain.

Automatic scheduling shares identical frozen daily plans by SHA-256. Each
business date still has its own revision and plan checksum. The internal
scheduler converts at most one validated completed inline plan per minute.
New plans are limited to 1 GiB of uncompressed JSON. The scheduler reclaims
at most 256 acknowledged transport bodies every five seconds, only for
terminal success or failure with a durable result checksum older than 24 hours.
Attempt identities, receipts, results and recovery information remain intact.
Legacy rows remain readable. SQLite can reuse free pages without shrinking the file.

Age-based instance, event and output expiration stays opt-in. With instance
retention configured, `REGENTE_ARCHIVE_ZSTD=1` writes private
`instances-YYYY-MM-DD.ndjson.zst` archives. The admin download returns
the compressed file. Verify restoration before enabling expiration. Do not
apply operational expiration to the signed ledger.

For a storage-only stress test, run
`REGENTE_STORAGE_MILLION=1 go test ./server/internal/scheduler -run TestMillionRetainedMessages -count=1 -timeout 25m -v`
from the repository root. It seeds a disposable SQLite database and checks
one million receipts after reclamation. End-to-end qualification still
requires the [capacity profile](capacity.md).

## Integrity and restore

Each signed record links to its predecessor. Startup and verification detect changed content, missing records and head inconsistencies. A database-only attacker cannot forge a new signature without the external private key. A complete rollback to an older internally valid database needs comparison with the independent collector checkpoint; local verification alone cannot detect that rollback.

Save the collector's last verified receipt (`stream`, `seq`, `hash`) independently of database backups. Restore the database, protected signing key and collector journal into new targets. Verify before admitting jobs:

```sh
regente-server -db restored.db -audit-key /secure/restored-signing.key -audit-verify -audit-checkpoint /independent/checkpoint.json
# PostgreSQL: use -db-driver postgres -db "$RESTORED_DSN" with the same flags.
```

The database must include the checkpoint record with its exact hash. If a backup predates the collector checkpoint, restore a newer database or perform explicit incident recovery; do not reset the collector to hide a gap. An incomplete collector tail refuses startup and requires a verified recovery copy. Database backups, the signing key and collector backups have separate permissions and custody. Existing pre-I14 history is not retroactively signed.

The mandatory gate proves SQLite/PostgreSQL rollback on storage failure, full backlog refusal, immediate process exit after commit, ACK loss/deduplication, invalid ACK dead letter, alteration detection and collector restore. Real processes additionally prove SIGKILL during a destination outage and PostgreSQL pg_dump/pg_restore against an independent checkpoint. The installed Linux smoke proves separate UIDs, inaccessible signing key/journal, TLS, outage and crash recovery.

## Startup verification

`-audit-startup-verify` selects what is verified before the server accepts
requests.

| Mode | Before serving | Afterwards |
|---|---|---|
| `incremental` (default) | Records after the last signed local checkpoint, anchored on the checkpoint hash | Older records are re-verified in the background at a limited pace; the checkpoint then advances every ten minutes |
| `full` | Every record, on every start | Nothing deferred |

The checkpoint is a small file beside the signing key (`<key>.checkpoint`)
holding the stream, a sequence number and that record's hash, signed with the
audit private key. It is written only for positions this server has verified.

What the incremental mode still guarantees before serving:

- A checkpoint that is missing, corrupt, signed by another key or from another
  stream is ignored and the full verification runs.
- A database whose head is *behind* the checkpoint is refused. This detects a
  restore of an older, internally valid database on the same host, which local
  verification alone could not detect before.
- The record at the checkpoint must carry the checkpointed hash, and every later
  record is verified in full.

What changes: alteration of a record older than the checkpoint is detected
after the server starts serving instead of before. When the background pass
finds it, the server removes the checkpoint and stops; the next start runs the
full verification and refuses to start, as it always did. Use `full` where that
window is unacceptable, and keep using `-audit-verify` with the independent
collector checkpoint for restores, which always verifies every record.

## Verified laboratory

[Full CI 37128702406](https://github.com/Dr0nj/regente/actions/runs/37128702406) passed at e76b5ce95d9974ebfc7096a52725ad093a4d1df1 with all eight gates, 305 mandatory integration tests/subtests and eight browser scenarios without skips or flaky results. The [recorded evidence](evidence/i14-e76b5ce.json) includes real SQLite/PostgreSQL SIGKILL/destination-outage recovery, PostgreSQL dump/restore against an independent checkpoint, and an installed Linux collector with distinct UIDs and inaccessible signing key/journal. This qualifies the documented synthetic laboratory, not an installed production pilot.

## Reserved completion and batch export (schema 33)

Schema 33 reserves lifecycle audit capacity before admitting an execution, including inventory of existing nonterminal attempts during upgrade. Reserved transitions commit state, evidence and slot consumption atomically, even when unreserved admission is full. Heartbeat lease/contact and output byte/sequence metadata remain operational telemetry. State, identity, recovery and result changes remain mandatory. The 64 KiB payload limit bounds reservation sizing; it is not a limit on the complete signed envelope or database storage.

Upgrade the collector first, then set `-audit-batch-size 128` on exporters. The default of one record preserves the single-record protocol. Batches are bounded to 128 records/1 MiB and acknowledge only a durable contiguous prefix. See [performance and recovery operations](performance-recovery.md) for migration, failure recovery, metrics and qualification limits.
