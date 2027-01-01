# Upgrade and recovery compatibility

An available release, an additive migration or a patch version number is **not**
proof of mixed-version compatibility. Use the same tested server/agent release
unless the exact combination has separate evidence. This guide does not authorize
a production rollout without a workload-specific rehearsal.

## Compatibility matrix

The current schema and supported runtime range are maintained in the
[migration runbook](integration-baseline.md#current-runtime-schema-contract).

| Source / operation | Evidence and supported procedure | Not implied |
|---|---|---|
| Empty DB → current runtime | Fresh/concurrent migration tests on SQLite and PostgreSQL | Shared-file SQLite HA |
| Frozen schema 22 fixture → current runtime | Restore legacy snapshot to an isolated target, then migrate; data assertions in the mandatory lab | Every manually modified legacy installation is safe |
| Schema 23 → current runtime | Migration tests preserve metadata but retire legacy machine secrets; [reissue credentials](agent-identity.md) | Old agents/tokens keep working |
| Schema 24 → current runtime | Stop all old nodes; migrate together; human sessions revoked, federated identities need explicit linking; [authentication upgrade](authentication.md#upgrade-from-schema-24) | Old schema-24 binaries can restart against schema 25 |
| Schema 25 → schema 26 | Stop old nodes; new daily cycles have frozen plans/checkpoints; historical cycles stay legacy; [daily recovery](daily-recovery.md). Restore a verified schema-25 backup to return to an older binary | Invented historical completion proof or an automatic downgrade |
| Schema 26 → schema 27 | Stop old nodes; migrate together. New tables are for the opt-in development [attempt laboratory](adr-i08-attempts.md); production dispatch stays on v1. Restore a verified schema-26 recovery set to return to an older binary | Production v2 execution, agent journal or mixed-version rolling compatibility |
| Schema 29 → schema 30 | Stop all nodes; migrate together; verify/import legacy clones on their original node. New/migrated drafts and publication receipts are shared DB state; [draft recovery](shared-drafts.md) | Automatic recovery of absent legacy content or mixed-version rolling compatibility |
| Restart current build / same-build node drain | Restart tests and disposable same-binary drain drill | Cross-version rolling upgrade or end-to-end exactly-once effects |
| Older/future/unknown binary against current DB | Range/history checks refuse unsupported schemas; tests simulate older migration sets and future history | Historical binaries predating these checks are safe to try |
| Return after upgrade | Compatible binary only, or restore a verified pre-upgrade recovery set into a separate target | Copying a `.bak` binary reverses DB migrations |

Tests using older migration sets are schema-contract tests, not certification of
every historical release executable. No mixed-release rolling pair is currently
qualified by this matrix. Expand/contract is a design requirement, not permission
to bypass the runner's supported range or protocol changes.

## Executable runtime admission (REV-04)

Trusted server and agent binaries expose `-compatibility` as JSON without opening
state or listeners. The server descriptor derives its schema range from the real
migration runner, and the agent descriptor derives its journal version from the
journal implementation. Inspect the isolated target's migration history, then run:

```sh
python3 scripts/check-compatibility.py --server ./regente-server --agent ./regente-agent --schema 33
```

Exit zero requires matching nonempty build labels, schema within the server's
runtime range (currently 32), protocol 2 and journal 1. Different/empty build labels,
old/future runtime schemas and wire/journal versions fail closed. The report includes
binary SHA256 values. A matching label is not proof of provenance: use trusted
release artifacts (or explicitly identified local builds), and retain the hashes.
The checker does not read the DB: `--schema` must come from the actual restored,
migrated target. Schema 22/23/24 fixtures are migration **inputs**, not runnable
schema versions for the current binary. No mixed-release rolling pair is qualified.

This offline deployment admission check complements runtime rejection, not replaces
it: DB migration/history checks and journal owner/version checks still run at startup;
the durable handshake rejects unsupported protocol/journal before reconciliation or
agent registration. Build labels alone are not a transport authorization mechanism.

The mandatory integration runner invokes the checker on its freshly built binaries.
`test_compatibility.py` exercises the negative matrix; `TestMigrationSafety`,
`TestMigrationLegacySQLiteBackupRestore`, `TestI09JournalLockIdentityVersionCorruption`
and the I09 real-agent tests exercise actual migration, journal and handshake behavior.

For the complete recovery set, run the existing synthetic Linux rehearsal:

```sh
python3 scripts/recovery_rehearsal.py --server-bin ./regente-server --agent-bin ./regente-agent
# WSL: use a NEW native Linux directory for actual private-file permission semantics:
python3 scripts/recovery_rehearsal.py --server-bin ./regente-server --agent-bin ./regente-agent --work-dir /tmp/regente-recovery-unique
```

It restores DB, drafts, definitions/commit, identities, journal, configuration and
external signing material, rejects an older snapshot against the independent
checkpoint, and checks that the synthetic effect is not repeated. This is a technical
rehearsal; independent operator/pilot acceptance remains explicitly pending (I17).

## Before changing a deployment

1. Record source/target binary version, checksum, DB driver/history, service working
   directory, Git commit, configuration and agent versions. Read release-specific
   migration and identity requirements. Preserve a matching binary/UI bundle.
2. Stop new ordering/dispatch, account for in-flight jobs and external effects, and
   stop **all** control planes before a schema/identity transition. Agent reconnect
   alone does not reconcile uncertain effects. Do not promise a fixed outage time.
3. Capture and verify the [complete recovery set](dr-backup.md): DB, unpublished
   drafts, any local-only definitions and external configuration/secrets. The
   updater's online DB snapshot is not this complete, quiesced recovery set.
4. Rehearse restoration/migration on an isolated target with the intended binaries.
   Never test an older binary on the sole copy of an upgraded database. With writes
   stopped, run `-migrate-only` as the service user against the intended target,
   verify schema/history and follow the [migration runbook](integration-baseline.md#safe-schema-upgrade-and-interrupted-upgrade-recovery).
5. Start one node, check authenticated API access, schema, draft content, definitions
   and agent identities; then bring up other nodes on the same tested version.
   Reconcile in-flight work before resuming ordering. Record actual downtime.

For a rehearsed compatible single-node installation, `regente-update` downloads
and installs the bundle and restarts the service. It does not coordinate a fleet,
prove compatibility, quiesce all writers or back up draft directories. Reinstalling
through `install.sh` has the same migration constraints, not an exemption.

## Recovery is not a destructive schema downgrade

Stop every writer and preserve the failed DB/disk set for diagnosis. Restore the
verified pre-upgrade DB to a **new** target; restore the matching draft/configuration
set before starting a binary that accepts that schema. Restore the original
service working-directory/path layout as described in the DR guide. Validate in
isolation, then deliberately switch the deployment. Reconcile commits, orders and
external effects after the snapshot: they are not recovered by changing binaries.

Never delete migration history, rewrite checksums, run destructive down migrations
or reuse SQLite WAL/SHM files from a different database. A retained `.bak` file is
an artifact for a reviewed recovery plan, not a ready-to-run rollback command.

## Same-binary drain drill

`server/deploy/rolling-upgrade.sh` is a **disposable PostgreSQL same-binary drill**.
It rejects different binary bytes and requires `REGENTE_DISPOSABLE_DB=1`; never
point it at a real deployment. It owns only its spawned PIDs and temporary workspace.
It samples liveness while draining one process and checks leadership transfer.
It does not test all authenticated API routes, workload continuity, agent protocol
compatibility, draft distribution, partitions or different release versions.

For example, with an empty disposable PostgreSQL database and a local build:

```sh
REGENTE_DISPOSABLE_DB=1 REGENTE_PG_DSN="$LAB_DSN" \
  REGENTE_OLD_BIN=./regente-server REGENTE_NEW_BIN=./regente-server \
  ./server/deploy/rolling-upgrade.sh
```

Only a separate reviewed/tested compatibility matrix can justify a future
mixed-version procedure. A successful drain drill does not provide that evidence.

## Authenticated update payloads

Install/update requires a trusted bootstrap, GitHub CLI and authenticated release
manifest. See [authenticated releases](authenticated-releases.md) for the verification
policy and offline inputs. Unsigned historical packages are refused before use.

## Schema 37 and instance event recovery

On a file-backed SQLite server with internal scheduling, keep the private
`<database>.events` file next to the main database on persistent storage.
One server owns this queue. It uses SQLite WAL and FULL synchronization.
The producer waits for a durable queue commit. A tick groups changes in
waiting reasons before submission. A crash before submission can interrupt
that observation. Domain transactions, execution receipts and the signed
audit ledger retain their separate guarantees.

The writer delivers up to 500 rows per transaction. It advances the
database receipt together with the timeline, then removes confirmed rows
from the queue. Restart with the same files after an interruption. An
already committed prefix is acknowledged without adding duplicate events.
A stream or sequence mismatch stops startup. Never delete the queue to
clear an error. A new database-only restore has no local pending events.

Monitor `regente_event_queue_depth` and `regente_event_queue_retries_total`.
A sustained backlog, repeated retries or a full volume needs intervention.
At 100,000 outstanding events, producers wait for progress. A failure to
persist locally also blocks producers. Restore writable storage and check
the queue drains before taking a node out of service. Shutdown attempts a
final flush and leaves unconfirmed events on disk. PostgreSQL, external
scheduling and in-memory databases write directly and synchronously.

For complete offline recovery stop the service and preserve the database,
its event queue and any associated WAL and SHM files together, with
ownership and permissions. Include these in the recovery set described
above. An online single-database snapshot alone excludes the separate queue.
Test restoration in isolation. Do not mix queue files from different snapshots.

## Schema 38 and interrupted effects

Stop new work and drain active jobs before maintenance. A protocol 2 agent
stops polling on shutdown and allows up to three seconds for active jobs
to finish before signalling cancellation. Keep the journal across restarts.
Completed receipts can still be pending delivery. A command or script
interrupted after process start, or a durable HTTP call interrupted before
receipt, can have changed external state. An unresolved effect stays
UNCERTAIN instead of triggering automatic retry. Explicit operator
cancellation follows the existing cancellation protocol. Cancellation
does not undo a change in an external service.

Check the destination using a stable business operation ID before resolving
uncertainty or authorizing a rerun. Where possible, persist that ID and
the receipt atomically with the change in the destination. Recording a
new attempt in the signed ledger alone cannot enforce this property.
The upgrade does not reclassify previous results or pending receipts.

Schema 38 indexes daily status, waiting IDs, recent attempts and eligible events. It
initializes the delivery count from all outbox rows, including acknowledged
rows. Each successful claim updates that count in the same transaction.
Allow disk space for index creation, temporary storage and the write-ahead
log. Rehearse the migration on a restored copy with representative history.
Run this reconciliation offline after migration and before reopening traffic.

```sql
SELECT deliveries, (SELECT COALESCE(SUM(deliveries),0) FROM execution_outbox) AS expected
FROM execution_delivery_total WHERE id=1;
```

Expect exactly one row with equal totals. Preserve the outbox and stop
the upgrade if they disagree. A schema 37 binary cannot reopen schema 38.
Use a compatible build or a verified, consistent recovery set after
reconciling any effects since the snapshot.
