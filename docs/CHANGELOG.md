# Changelog

## v0.1.0-beta.7 (unreleased)

- Truncated copyable console values show the full text on keyboard focus as well as hover. Escape dismisses the preview, and the copy button has an accessible name including the full value.
- Added a searchable [error reference](reference/errors.md) with built-in workflow, step and API errors, retry behavior and troubleshooting actions.
- Contributors can regenerate the recovery illustration with local regular and bold fonts on Linux or macOS and preview it in a separate output directory.
- Helm validates the replica count, image repository and pull policy, and existing Secret name before sending manifests to Kubernetes.
- The Helm chart can run the pods with their own Kubernetes service account, for access to a Cloud Storage bucket on GKE. Set `serviceAccount.create`, or `serviceAccount.name` for an account that exists. The default does not change.
- The Helm chart accepts `topologySpreadConstraints`, `affinity` and `tolerations`, and can create a PodDisruptionBudget with `podDisruptionBudget.enabled=true`, so that replicas run in different zones and a node drain stops one at a time. All of them are off by default.
- The Helm chart now runs the server with a read-only root filesystem. The server keeps nothing on local disk.
- The Helm chart accepts ordinary server settings in `config` and a `terminationGracePeriodSeconds` value. Passwords and the bootstrap key stay in the Secret. The default render does not change.
- A child workflow is now closed only once when it and its parent pass their deadlines before the same timer pass, for example after an outage. Before this, a child that its parent had just terminated or canceled was closed again as `TIMED_OUT`: its history had two closing events and the closed-run metric counted it twice.

## v0.1.0-beta.6 (2026-12-30)

- Clarified archive contents, timed-out run retention, payload cleanup settings and metric labels, and the immediate requeue of expired workflow task leases. No server behavior changed.
- Manual schedule triggers accept a request ID to avoid duplicate runs after a lost reply. The Go SDK supplies one per call; upgrade the server for retry safety.
- Backfills of interval schedules with a `start_at` now use the same times as the normal runs, so `skip_existing` works. Periods backfilled before this upgrade run once more if you backfill them again. Let running backfills finish before upgrading.
- Shared SDK replay tests now cover canceling earlier than the recorded history and version markers across a historical signal wait.
- Shared SDK replay tests now cover child workflow results and continuing as new on a fresh worker.
- The schedules guide shows how to stop a canceled backfill’s open runs with a tag-filtered bulk cancel.
- The console now shows one connection error for failed background requests and clears it when a request succeeds. Failed actions still show their own errors.
- Two servers that start together during an upgrade no longer deadlock when a migration builds an index. Before this, Postgres ended one of them: a server tried again by itself, but `sutra migrate` failed.
- Each server now reports when it last refreshed all database metrics and how many refreshes failed. A failed query leaves the previous values in place. Upgrade the servers before loading the new `SutraDatabaseMetricsStale` alert.
- The tutorial and expense recipe now return cancellation while waiting for approval. The timer retry example uses one activity attempt per loop, and the deadline example uses replay-safe workflow time.
- The failover test has a 2-hour `release` mode for checking a final build. Its databases now log lock waits, slow statements and vacuum work.
- A [CSV import example](../examples/import/) shows how to resume from a heartbeat after a worker dies.
- Servers now recheck the payload bucket’s soft-delete retention every hour, so the warning can clear without a restart.
- The console Overview lists timed-out runs alongside failed runs in Recent failures. Each row shows its status, and the link opens the same search.
- Console pages keep previously loaded data visible when a background refresh fails and offer a retry, preserving open workflow details and dialogs.
- The restore drill now exits 2 for missing settings, incomplete arguments and connection failures. It also detects active payload cleanup on large metrics pages.
- The Go SDK worker now logs an error line when an activity panics, with the activity name, workflow ID, run ID, attempt and the stack. Before this, the log said nothing and only the short `Panic` message reached the server. The failure sent to the server stays short and has no stack.
- Console copy buttons now report blocked clipboard access. If copying a new API key fails, the console selects the key and explains how to copy it manually.
- Documentation now distinguishes metadata-only viewer keys and scoped custom roles from roles that can read full workflow data. No access rules changed.
- Go workers now report rejected activity results immediately instead of waiting for a timeout. An oversized result (413) fails with `ActivityResultTooLarge` without retrying the activity. A bad request (400) fails with `ActivityResultRejected` and follows the retry policy. Rebuild workers to pick up the fix.
- The Runs tab and the timeline of an open workflow now refresh their child workflows every five seconds, like the rest of the page. Before this, a finished child could stay "Running" and a new child was missing until you pressed Refresh. The list of children no longer reads their inputs and results from the database.
- Backfill times that daylight saving skips, such as 02:30 on 8 March 2026 in `America/New_York`, now move to just after the gap in the console. Before this, zones behind UTC moved them one hour earlier, which could add a run to the backfill.
- The Helm chart can create a ServiceMonitor for the Prometheus Operator with `serviceMonitor.enabled=true`. It sets the job name to `sutra`, which the alert rules expect. It is off by default.
- A misspelled `view` on `GET /workflows/{id}` or its `/history`, or `order` on its `/events`, now gets `400`. Before this it was ignored, so the reply could hold the full payloads or list the oldest events first. Scripts that send other values must be fixed before upgrading.
- The Go SDK now warns, once per attempt, when `RecordHeartbeat` cannot save progress: the activity has no `HeartbeatTimeout`, or the details cannot be encoded as JSON. Details that cannot be encoded no longer replace the last good ones with an empty heartbeat.
- When a Go SDK call's context ends while the client is retrying, the error now also says why the last attempt failed, such as `context deadline exceeded; last failure: ... connection refused`. `errors.Is` still matches the context error and `errors.As` finds the last `*APIError`. Code that compares the error with `==` must use `errors.Is`.
- Fixed the Usage chart axis so action counts use whole-number steps, and numbers that round to a million show `1M` instead of `1000k`.
- The Usage page now keeps the selected period in its link, such as `?period=previous` or `?from=2026-11-01&to=2026-11-15`, so a reload or a shared link shows the same dates.
- The no-workers alert stays quiet when workers are busy holding tasks on the same queue and task kind. It starts counting the waiting period when the last lease is released or reaped and no workers poll. Alert rule tests now run in CI.
- The two archive alerts stay quiet when no GCS bucket is configured. Upgrade the servers before loading the updated rules, which use the new `sutra_archiver_enabled` gauge.
- The Workflows page now shows only the last value entered for each tag key, matching the filter used for search and bulk actions.
- `sutra verify-payloads` now exits with `2`, not `0`, when no object is missing but some could not be checked, for example because the bucket cannot be read. It also shows the first error. Exit code `1` still means missing objects.
- Console schedule editing preserves seconds in start and end times, and leaves unchanged limits at their original instants when clocks go back.
- Editing a schedule in the console no longer loses what you typed when a background refresh fails. The edit page also stops refreshing when you return to its window.
- The log now names each database migration when it starts and when it finishes, with the time it took, and says when a server waits for another one to migrate. `sutra migrate` no longer logs "migrations applied" after an error.
- `sutra server`, `migrate` and `verify-payloads` check their arguments before reading any settings. `-h` and `--help` show help, and an unknown flag or extra argument exits with code `2`. Before this, `sutra migrate --help` applied the pending migrations.
- `sutra-history -diff` accepts `-ignore-inputs` after both filenames and reports unreadable or invalid files with exit code `2`, so scripts can reserve `1` for differences.
- The Temporal migration guide now maps workers and replay tests, explains missing equivalents, and shows how to collect each activity result once with a fresh selector.
- The Go SDK now sends unsent heartbeat progress before it reports a failed activity attempt or releases it at shutdown, so the next attempt repeats less work. Rebuild workers to get this.
- `sutra help`, `-h` and `--help` now list commands without database settings. Unknown commands show an error and the same help.
- The server now logs a warning at start for each `SUTRA_*` variable it does not know, such as `SUTRA_STICKEY`, and suggests the closest real name. It still starts, and values are never logged.
- Fixed lost context when an activity, `sutra.Run` or a workflow wraps a `sutra.Error`. The type and retry setting are kept, and the message is now the full wrapped text. A wrapped cancellation returned by `sutra.Run` is a new value, so `err == sutra.ErrCanceled` and `errors.Is(err, sutra.ErrCanceled)` are false for it. To detect it, use `sutra.IsCanceled`. Rebuild workers with the updated Go SDK to get the fix.
- `Authorization: bearer <key>` now works in any letter case, and a `401` reply names the scheme in `WWW-Authenticate`. Before this, a lowercase `bearer` got "missing API key".
- The server now stops with a config error for a zero or negative poll timeout, workflow task lease, or timer, reaper, scheduler, archive or metrics interval, and for a `SUTRA_LOG_LEVEL` other than `debug`, `info`, `warn` or `error` (any letter case). Check these settings before upgrading.
- New metrics show when storage measurements stop: `sutra_storage_measurement_errors_total` counts failed ones and `sutra_storage_measurement_age_seconds` is the time since the last good one by any server. Upgrade the servers before alerting on them.
- Fixed heavy database reads on large databases. The [storage measurement](concepts/usage.md#storage) now reads each finished run once instead of all history every time, and all servers share one schedule. Before this, three servers measured about three times per interval.
- The [Sutra MCP server](https://github.com/debrajrout/sutra/blob/main/mcp/README.md) has a new read-only tool for reader keys, `sutra_list_schedules`. It shows if a schedule is paused, when it fires next and how many fires were skipped, without its input, tags or note.
- Payload cleanup no longer counts every row in `payload_refs` on each pass. Nothing used that count, and on a large database it was a slow read. The metrics stay the same.
- A path or query value that is not valid UTF-8, or has a NUL byte, such as `GET /workflows/order%00`, now gets `400`, not `503`. It no longer counts as a server error.
- **Security:** one schedule that could not start its workflow stopped due schedules and backfills in every namespace. Any client key could create one, for example with a negative timeout. Each schedule now fails on its own and is paused with a reason in its note. A backfill is canceled the same way. New schedules with a negative timeout, or a priority outside the 32-bit range, get `400`.
- Creating or changing a schedule that can never fire now gets `400`: a cron that matches no date, such as `0 0 31 2 *`, or an `end_at` earlier than `start_at`. Before this, it was saved with no next fire time. If such a schedule is already stored, resuming it now returns `400`.
- Editing a schedule in the console keeps JSON strings and `null` intact. The schedule and start workflow forms now read one tag per line, so commas in values like `filter=a,b=c` no longer split a tag.
- **Security:** `sutra-history -h` and its flag errors no longer print the value of `SUTRA_API_KEY`. If that output went to a shared log, rotate the key.
- A server that shuts down during a usage flush no longer writes the same counts twice. A lost connection at that moment [can still do so](concepts/usage.md#limits).
- A signal, cancel or terminate request that arrives while a workflow continues as new now reaches the new run. Before this it could get `404 NOT_FOUND` although the workflow was still running.
- A queue or concurrency group limit that does not fit in the database now gets `400`, not `503`, so the SDK no longer retries it. A `PATCH` that sends a `burst` below 1 now replies with the stored value, 1.
- Tags a workflow sets in the same turn as `continue-as-new` now reach the next run. Before this the server saved the new tags but handed the next run the tags it had read before them, so a change such as `batch: 2` was lost, and a tag removed in that turn stayed.
- Two `PATCH` requests for the same queue at the same moment now both take effect, for example a pause and a new `max_rate`. Before this, the second one could undo the first although both got `200`.
- The Go SDK's `NewClient` now returns an error when the server URL is not an `http` or `https` URL with a host, such as `localhost:7233`. Before this, the first call retried for the whole `RetryFor` before it failed. A trailing slash is now removed.
- The Go SDK's `WorkflowRun.Get` now follows a run that continued as new to the run that continued it. Before this it moved to the newest run with the same workflow ID, so it could return the result of an unrelated later run. If the next run is archived or not among the newest 200 runs, `Get` returns an error.
- The server now logs a warning when `OTEL_TRACES_SAMPLER_ARG` is not a number from 0 to 1, such as `5` or `5%`. It still keeps every trace then. The "tracing on" log line shows the ratio in use.
- Storage over time now counts the full gap when `SUTRA_STORAGE_INTERVAL` is longer than 2 hours.
- The Go SDK now panics with a clear message when a workflow or activity name is registered twice on one worker or `Replayer`, or when something is registered after the worker started. Before this, the last registration won, and a late one could race with running tasks or never get a task. A worker that starts with nothing registered logs a warning. Before you upgrade, check that your code registers each name once and before `Start` or `Run`.
- Workflow code that waits with the wrong context, such as the outer one inside `sutra.Go`, now fails the workflow task with a message that says so. Before this, the worker hung: the task kept its slot, `Worker.Stop` never returned and the run showed no error.
- The console Workflows page now shows search results in a real table, so screen readers read each value with its column name and table navigation keys work.
- The console dialog that shows a new API key no longer closes on Escape. The key is shown only once, so use the close icon or button.
- Switching tabs on a workflow page in the console no longer replaces the whole page with a loading screen, and keyboard focus stays on the tab. Input, Result and State load inside their own tab and show their own errors.
- Opening a backfill link in the console scrolls to the selected backfill once. Progress updates no longer pull the page back after you scroll away.
- A retried signal is no longer delivered twice when the workflow continues as new between the first send and the retry. The server now also looks for the request ID in the earlier runs of the chain that closed in the last 10 minutes. If you set `RetryFor` above that, see [duplicate sends](concepts/signals.md#duplicate-sends-request-id).
- The Helm chart accepts `imagePullSecrets` for a registry that needs a login, and `podAnnotations` for tools that restart pods when a Secret changes. Both are empty by default.
- The server and demo images now use Alpine 3.25, which gets security updates until November 2028. Alpine 3.21 no longer gets them. No action is needed when you upgrade.

Migration 0033 is additive. The first measurement after the upgrade reads all finished runs once.

## v0.1.0-beta.5 (2026-12-22)

- Added the optional [Sutra MCP server](https://github.com/debrajrout/sutra/blob/main/mcp/README.md) for offline Go examples and read-only queue and workflow diagnostics in one namespace. Build it separately from source with Go or Docker.
- Fixed a beta.4 SDK panic when a workflow returns early and the next step is missing from its history. Offline replay now returns `ReplayMissingStep` with the sequence number. A worker reports `NonDeterminism` without sending commands. Investigate the history gap before retrying the workflow.
- Reduced allocations when replaying long histories. On one Linux amd64 Docker runner, replaying 4,096 activity steps allocated 1.17 MB per operation, down from 1.43 MB with beta.4.
- Added a PostgreSQL regression test for task recovery when the notification buffer fills and the worker holding the sticky reservation goes offline. Burst reports now distinguish zero observed lock waiters from a run too short to collect samples.

Rebuild workers and offline replay tools with the updated Go SDK to get the fix. This update adds no database migrations or protocol changes. Transactional notifications remain the default.

## v0.1.0-beta.4 (2026-12-21)

- Reduce Go SDK replay memory for long workflow histories. At 4,096 activity steps, replay memory fell from about 3.2 MB to 0.85 MB.
- Reduce duplicate workflow polls around sticky reservation expiry and improve sticky fallback scheduling across replicas.
- Reduce PostgreSQL notification statements by 42.5% in the matched Docker release-candidate load test when `SUTRA_BATCH_NOTIFY=on`, while keeping batching opt-in.
- Add access-concurrency, scoped-role, storage pacing, dispatch-load, notification, and workflow-history immutability tests.

#### Details

- Reduce Go SDK replay memory for long workflow histories by keeping immutable task steps shared and copying only steps that replay must adjust. Add a history-immutability regression test.
- Group nearby [sticky worker fallback checks](concepts/sticky-workers.md#on-failure) and avoid waking two pollers for the same queue when a notification arrives during a successful claim.
- Sticky workers now check the shared queue and their cache in one database call. Shared tasks that have waited a full sticky timeout take priority over new cache hits.
- Save storage measurements on the same PostgreSQL connection that holds the measurement lock. This lets the job finish even when the pool has only one connection.
- Use the existing open-run counters for monitoring. Bound each [storage measurement](concepts/usage.md#storage) and slow down between batches when reads take longer.
- Add a metadata-only viewer, scoped custom roles, and a filterable security activity panel. See [permissions and examples](concepts/auth-and-namespaces.md#give-a-team-limited-access). Upgrade every server and apply migration 0032 before assigning these roles.
- Protect active namespaces by default. Global admins can change protection and set a cancellation period of 0–90 days. The default is seven days. Cancelling leaves keys revoked.
- Add expiring credentials and replacement keys. A reader key can read and export workflow data without permission to change it.
- Recheck positive authorizations against the primary database. Measure the extra database traffic before upgrading a busy cluster.
- Record key and deletion policy changes in PostgreSQL. Stop all previous server versions before [migration 0031](reference/database.md#access-policy-migration-0031-beta4).

## v0.1.0-beta.3 (2026-12-18)

- Synchronize Go worker startup, health checks and shutdown so a stopped worker cannot start new pollers. Release the interrupt signal subscription after the first signal.
- Deny unknown roles and namespace permissions. Check custom role names before upgrading.
- Refresh the Alpine packages in the PostgreSQL 17 demo image. The release bundle targets Linux amd64.

- Reject workflow and activity completion or failure requests that use a lease for the wrong task type. The original task remains available to its worker.

- Preserve committed tags and state when a replacement Go worker replays earlier tasks. Changes to progress labels now take effect when a live task publishes them.

- During migration retries, rebuild an invalid concurrent index only on the intended table. Preserve same-named indexes in other PostgreSQL schemas.

- Update `golang.org/x/net` to v0.64.0 to fix CVE-2026-97044 and CVE-2026-97047.

- Add a [documentation website](https://debrajrout.github.io/sutra/) built from these files, and a guide on [when to use Sutra](guides/when-to-use-sutra.md).

- Document the [production database](guides/self-hosting.md#production-database) setup: a highly available PostgreSQL, synchronous replication, backups, connection rules and a failover test.

- Fix compressed reads above 256 MiB when the configured payload limit permits them. Record original JSON sizes in new workflow history events, including GCS payloads. Migration 0030 adds a nullable size column for bulk signals. Existing events are unchanged.

- Add optional zstd payload compression (`SUTRA_PAYLOAD_COMPRESSION=zstd`, off by default). JSON payloads are stored 30–40% smaller than with Postgres's default compression, inline and in GCS. Deploy this version everywhere before turning it on. See [payload compression](concepts/payloads-and-gcs.md#compression).

- Make run, bulk operation and backfill IDs time-ordered (UUIDv7) to keep run indexes about 20% smaller. Add receipt and usage timestamps, status and kind checks, and drop an unused task index in migrations 0026–0029. Migration 0028 fails if an existing row has an unknown status or kind. See the [database guide](reference/database.md#schema-hardening-migrations-00260029).

- Add stable namespace IDs and metadata timestamps in migrations 0023–0025. Before upgrading, check for unowned usage rows and reserve a maintenance window for index rebuilds. See the [database guide](reference/database.md#namespace-identity-and-metadata).

- Add a [Go service integration guide](guides/service-integration.md) and a [runnable order API and worker](../examples/orders/) with tests for duplicate starts, worker restarts, cancellation and replay.

## [0.1.0-beta.2](https://github.com/debrajrout/sutra/releases/tag/v0.1.0-beta.2)

#### Engine and Go SDK

- Insert single history events directly. Larger batches still use ordered inserts.
- Lease an activity and mark its step started in one SQL statement. Queue limits, deadline checks and lease fencing remain in force.
- Reuse response buffers for successful Go SDK workflow polls. Each process keeps at most eight idle buffers of up to 512 KiB each. Larger responses are still accepted.
- Add experimental post-commit notification batching. The default keeps transactional notifications. See [latency and recovery trade-offs](reference/settings.md#notification-batching) and [benchmark results](../test/replayperf/README.md#beta2-candidate-observations).

- Share concurrent API key refreshes per replica, bound the cache to 4,096 digests and retry invalidated lookups. A failed database query is never cached.
- Report [batched notification metrics](reference/metrics.md#batched-notifications) for backlog, overflow and delivery errors.

#### Operations and testing

- Add isolated Docker replay comparisons, repeated load tests, upgrade checks and failure injection. Verify payload references after restoring a database copy.
- Fix a race in the SDK staging test and start the trace collector before the replicas to avoid missing spans during startup.
- Add an image-digest quickstart, upgrade and troubleshooting guides, community policies, documentation checks and a public Helm image default.

#### Upgrade notes

There are no new migrations or worker protocol changes. Keep PostgreSQL synchronous commits enabled. Leave batching off during the upgrade. To test it separately, set `SUTRA_BATCH_NOTIFY=on`. Set it back to `off` and restart all servers to restore transactional notifications. Follow the [upgrade checklist](guides/upgrades.md) for application-specific replay validation.

## [0.1.0-beta.1](https://github.com/debrajrout/sutra/releases/tag/v0.1.0-beta.1)

- Start the quickstart database as postgres without a root handoff.
- Prepare portable source archives and offline images. Exclude local diagnostics, generated binaries and historical screenshots. Add console tests to CI.

- Beta packaging: PostgreSQL quickstart, Helm chart, console documentation, CI, SDK module moved to github.com/debrajrout/sutra/sdk. The version command now works without database settings. No schema changes.
- 2026-12-12: Workflow replay checks recorded task boundaries and restores historical task numbers and attempts. `GetVersion` uses the old path for a new change ID during historical replay. Migration 0022 adds records for workflow cancellations so replay can catch missing cancels. Offline replay reports an input mismatch when the new input cannot be encoded for a step with saved input. Deploy migrations 0021 and 0022 and drain old servers before upgrading SDK workers. See [Replay testing](guides/replay-testing.md).
- 2026-12-12: Sticky workers release the replay journal after saving a task and keep the active workflow state. When many steps are waiting during full replay, the SDK looks up ready results by task number. See [Sticky workers](concepts/sticky-workers.md) and [Workflows and the step journal](concepts/workflows-and-journal.md).
- 2026-12-12: Go SDK adds opt-in `BuildQueue(queue, buildID)` to route new runs to a build-specific queue saved on the run. See [Versioning and BLOCKED runs](concepts/versioning-and-blocked.md).
- 2026-12-10: Overview recent failures and **View failed runs** now sort newest first by failure time (the run's closed time). The queue backlog table fits its rows up to the scroll limit, so quiet queues use less space.
- 2026-12-10: Settings > API keys now shows active keys by default. Admins can check **Show revoked keys** to include revoked records when any exist.
- 2026-12-10: `SUTRA_DB_NAMESPACE_LOCK_MAX_CONNS` caps the namespace-lock pool at 8 connections by default. `SUTRA_DB_MAX_CONNS` caps the primary pool separately. Workflow heartbeats and inline activity updates can continue while namespace lock connections are busy.
- 2026-12-10: SDK workflow tasks use one heartbeat across replay, staging, and the final save. `WorkflowTaskCompletionTimeout` caps the final save at 2 minutes by default. The server checks the lease before uploading inline payloads to GCS and checks it again before saving.
- 2026-12-10: Go workers renew a workflow task's lease while waiting for completion. This gives slow GCS uploads time to finish before another worker can claim the same task.
- 2026-12-10: Review fixes for staged payloads and tracing: completions with staged refs go to the new route `.../complete-staged` (an older server answers 404 and the SDK sends payloads inline, so a mixed-version deploy or a rollback can never commit empty inputs); `/complete` refuses refs and `/complete-staged` refuses unknown fields. Staging is capped per task lease (`SUTRA_STAGE_MAX_BYTES`, default 1 GiB, migration 0020) and usage is counted when refs are committed. Payload cleanup `on` needs a grace of at least 72h. Sticky IDs must be UUIDs. A task that ends after `Worker.Stop` no longer caches its workflow. The server's trace sampler ignores a caller's sampled flag (`OTEL_TRACES_SAMPLER_ARG` share); error text on spans is cut to 256 bytes. See docs/decisions/0008-staged-payloads-for-big-fan-outs.md.
- 2026-12-10: Big fan-outs: big payloads of one workflow task are uploaded first (staged), and the completion sends refs, so one task can schedule thousands of activities. GCS transfers run in parallel (`SUTRA_PAYLOAD_CONCURRENCY`, default 16). See docs/concepts/payloads-and-gcs.md and docs/decisions/0008-staged-payloads-for-big-fan-outs.md.
- 2026-12-10: Sticky workers (off by default, `SUTRA_STICKY=on`): a run's next task goes to the worker that ran its last task, so it only gets the new steps and signals. It falls back to the full history when the cache does not match. See docs/concepts/sticky-workers.md and docs/decisions/0009-sticky-workers.md.
- 2026-12-10: Autovacuum settings for the busy tables (migration 0019), so dead rows are cleaned sooner. The lock does not block writes. New metrics `sutra_table_tuples` and `sutra_table_seconds_since_vacuum`. See docs/reference/database.md#autovacuum-migration-0019.
- 2026-12-10: OpenTelemetry tracing (off by default, `SUTRA_TRACING=on`): one trace from client to server to worker. Tracing failures never fail a workflow. See docs/concepts/tracing.md and docs/decisions/0010-opentelemetry-tracing-off-by-default.md.
- 2026-12-10: Replay checker compares step inputs too. `Replayer` checks them by default (`IgnoreInputs` turns it off), exports include inputs, and `sutra-history -diff` compares two files. See docs/guides/replay-testing.md and docs/decisions/0011-replay-checker-compares-inputs.md.
- 2026-12-10: Restore drill: `scripts/restore-drill.sh` checks that every payload reference in a restored database still exists in the bucket. Proven in Docker. The dev drill is a written procedure, not yet run on dev. See docs/guides/restore-runbook.md#restore-drill.
- 2026-12-08: Replay checker: `GET .../workflows/{wid}/history/export` returns a run's replay history (live or archived). SDK `ExportHistory`, `SaveHistory`, `DownloadHistories`, and `Replayer` (`ReplayHistory`, `ReplayHistoryDir`, and more) check workflow code against saved histories in a unit test or CI. New command `sutra-history` downloads histories. It compares the kind and name of each step, not inputs. See docs/guides/replay-testing.md.
- 2026-12-08: Namespace limits: start rate, open runs and storage per namespace, set with `PUT .../limits` (global admin key). Over a limit the API returns `429` with `NAMESPACE_START_RATE_LIMITED`, `NAMESPACE_OPEN_RUNS_LIMIT` or `NAMESPACE_STORAGE_LIMIT`, and the SDK retries and then returns `*NamespaceLimitError`. Open runs are counted exactly, in 16 shards with a recount endpoint. Migration 0015 locks `runs` briefly while it counts. New setting `SUTRA_LIMITS_CACHE_TTL`, metrics `sutra_namespace_*`, and console Settings and Usage panels. See docs/concepts/namespace-limits.md and docs/decisions/0006-namespace-limits.md.
- 2026-12-08: Restore-safe payload cleanup: unused GCS payload files are deleted only after a grace period (`SUTRA_PAYLOAD_GC_GRACE`, default 7 days, at least the PITR window), with a fence and a generation check. Off by default (`SUTRA_PAYLOAD_GC=off`, then `dry-run`, then `on`). Migration 0016 adds reference tracking, `sutra verify-payloads` checks the bucket against the database, and the server checks the bucket's soft-delete retention at startup. See docs/concepts/payload-cleanup.md, docs/guides/restore-runbook.md and docs/decisions/0007-restore-safe-payload-cleanup.md.
- 2026-12-08: Fix: object names with non-ASCII characters (for example `été`, emoji, or a backslash in a namespace name) are read from the reference bytes as UTF-8, so they match the names Sutra wrote.
- 2026-12-08: Payload cleanup no longer takes a lock per reference. A workflow task that schedules thousands of activities no longer fills the server's lock table. The trigger locks only an orphan row that already exists. See docs/decisions/0007-restore-safe-payload-cleanup.md.
- 2026-12-08: Payload cleanup waits at a transaction barrier (at most 30s) before it confirms an orphan. Candidates that get a reference are dropped (`candidate_referenced`), and timeouts (`barrier_timeout`) wait for the next pass. New alert `SutraPayloadCleanupBlockedByLongTransaction`.
- 2026-12-08: Payload cleanup grace default is now 9 days (`216h`). `on` runs as `dry-run` unless the grace is at least `SUTRA_PITR_WINDOW` plus one day. `SUTRA_PITR_WINDOW` means the larger of the Cloud SQL PITR window and the automated backup retention.
- 2026-12-08: Migrations run with `lock_timeout` (default 5s) and retry up to 20 times on lock timeouts and deadlocks, so a waiting migration no longer blocks writers for long. Each retry is logged. See docs/reference/database.md#how-migrations-take-locks.
- 2026-12-08: Fix: a namespace limit refund gives back only the start token that was really taken, into the same local batch.
- Workflows restores its cursor-paged result page when returning from a run with browser Back or the Workflows breadcrumb.
- Refresh the public Go example and console guide for current workflow search, bulk actions, signal-with-start, timeouts, backfills, blocked runs and worker diagnostics. Direct links to lazy page sections now scroll to the requested section.
- Reduce overview polling to 20 seconds for stats and 30 seconds for recent activity, and let Refresh update every overview list. Workflow search no longer reads input and result payloads from Postgres when building list responses. See docs/guides/operating.md.
- Overview ranks queues by oldest wait or backlog and shows the share of closed runs for each outcome. Each 24-hour outcome links to its filtered workflow list.
- Simplify the console overview and paginate queue health, concurrency groups, and long workflow detail lists. See docs/guides/operating.md.
- Console time axis shows the actual elapsed time, millisecond ticks on short runs, and separate markers for failed and released attempts. See docs/guides/operating.md.
- Health edge-case fixes: a burst of crashes followed by a good run no longer makes a loop unhealthy; a database outage no longer makes `/healthz` 503 or triggers the fatal exit (`"database":"unreachable"` is shown instead); shutdown waits at most 10s for hung loops and logs `background loops did not stop in time`; bulk and namespace-deletion list queries time out after 1 minute; SDK `HealthStallAfter` has a 2-minute minimum and stall time starts when a slot frees; `WorkerHealth` adds `overdue_activities` and `overdue_workflow_tasks`. See docs/concepts/health-and-supervision.md and tests SV8 to SV10.
- Worker and loop supervision: server background loops restart after a panic or an unexpected return (back-off 1s up to 1m). A loop that is stuck or keeps crashing makes `/healthz` return 503; after `SUTRA_LOOP_FATAL_AFTER` the process exits so Kubernetes restarts it (`SUTRA_LOOP_FATAL_EXIT`, default true). Side goroutines are panic-safe and counted in `sutra_panics_total`. `/readyz` checks starting, draining and the database. New metrics `sutra_loop_restarts_total` and `sutra_loop_healthy`. See docs/concepts/health-and-supervision.md and tests SV1 to SV7.
- SDK worker health: `Worker.Health()` and `Worker.HealthHandler()` report healthy, degraded (Sutra server unreachable) and busy poll loops. New `HealthStallAfter` option (default 3m). A panic in the SDK's own task handling no longer kills the worker: the task fails with `WorkerPanic`.
- Fix: a worker-reported `StartToCloseTimeout` on an attempt whose deadline is the schedule-to-close deadline is now recorded as `ScheduleToCloseTimeout`. The result is the same whichever side reports it first.
- 2026-11-27: SDK fix (found by load test B1 on dev GKE): each activity heartbeat request was cut off after the send interval (timeout/3), so a briefly slow server made live workers lose their lease ("HeartbeatTimeout" on a healthy worker). A heartbeat request may now run until the lease would really expire. On dev, B1 went from 105 false second expiries to 0. Workers get it by updating the SDK; no server change.
- 2026-11-27: Bursts: activities started in one workflow task are saved in one batch; reaper handles 8 runs at a time; raising a concurrency limit starts all runs that fit in one batch. Dev GKE before: 600 expired leases took 9.2s to recover, a 1,000-activity fan-out took 3.9s (p50), a limit raise releasing 3,000 runs took 14.2s. Laptop after: 3.8s, 0.28s, 0.19s.
- 2026-11-27: Fix: a delayed retry could wake 5ms before it was ready, miss its task and wait for the 1s recheck. Wake-ups now fire 10ms after the (rounded-up) ready time.
- 2026-11-27: Timers: when many timers are due at once, the server writes them in one INSERT and sends one NOTIFY per queue per batch. Local L2 timer lag p99 went from 8.18s to 2.56s.
- 2026-11-27: Startup: if the database is not ready at start, the server keeps retrying for `SUTRA_STARTUP_DB_WAIT` (default `2m`) before it exits.
- 2026-11-27: Migrations: a file that starts with `-- sutra:no-transaction` runs one statement at a time outside a transaction (needed for `CREATE INDEX CONCURRENTLY`). Its statements must be safe to rerun, and an `INVALID` index left by an interrupted build is dropped and built again. Migration 0011 builds the runs search indexes (moved out of 0010) and a new `signals_by_run` index, without blocking writes. See docs/reference/database.md.
- 2026-11-27: Fix: every workflow task and run summary did a full scan of the `signals` table. `signals_by_run` (migration 0011) fixes the full scan.
- 2026-11-27: Usage: storage is measured in chunks of 1,000 runs (20 ms pause between chunks), one replica at a time. Storage over time is added as `storage_active_byte_hours` and `storage_retained_byte_hours` (MB-h = divide by 1,048,576). A child workflow start counts as 2 actions. See docs/concepts/usage.md.
- 2026-11-27: Bulk operations: a run locked by another transaction puts its item back for 200 ms, without a failed try. A retried create with the same `request_id` returns the existing operation before it uploads the signal payload again (no orphan GCS objects).
- 2026-11-27: Fix (found by load test L10): a worker that disconnected while its claim was committing could make the server report an error although Postgres had committed, so that activity attempt was not counted in usage. Transactions now commit with a context the caller cannot cancel once their work is done.
- 2026-11-27: Search: list and search workflows by filters (status, type, queue, tags, times, schedule, parent, concurrency key), with cursor paging and a count up to 100,000. Bulk operations: cancel, terminate or signal many runs at once (preview first, snapshot, each run acted on once, rate limit, progress and items). Migration 0010, metric `sutra_bulk_items_total`, load test L14. See docs/concepts/search-and-bulk-operations.md.
- 2026-11-27: Fix: a retried start whose first attempt committed at the same moment (for example during a restart) could get `ALREADY_STARTED`. Now the open run with the same request ID is returned.
- 2026-11-27: Overlapping backfills are refused: a new backfill whose range covers part of a `RUNNING` backfill of the same schedule gets `409 CONFLICT`. The preview shows `overlapping_backfill`.
- 2026-11-27: Tests: `make compare-temporal` adds scenarios h (Signal-With-Start), i (workflow run/execution timeouts, child timeout) and j (schedule backfill) against Temporal 1.10.1. All 10 scenarios pass (0 mismatches).
- 2026-11-27: Workflow ops: signal-with-start (one step to signal or start a run), workflow execution and run timeouts (TIMED_OUT), schedule backfill (run past fire times, with `scheduled_for` on runs), migration 0009, three new metrics, load tests L11 to L13. See docs/concepts/signal-with-start.md, timeouts-and-deadlines.md and schedules.md.
- 2026-11-26: Fix: a delayed retry (backoff, or a failed workflow task) now starts on time. It used to wait for the 1s matcher recheck, so it could start up to 1s late. Replicas wake one poller at the ready time; the 1s recheck stays as a safety net. Test TestH2 checks each retry starts within 250ms of its planned time.
- 2026-11-26: API: events and run summary return `attempt_event_cap`; the events endpoint accepts `seq=<step>`; usage returns `previous_totals`; blocker `detail` no longer has relative times (use `until`/`since`).
- 2026-11-26: Tests: `make compare-temporal` (test/compare/temporal, deploy/compose/docker-compose.temporal.yml) runs the same 7 scenarios on Temporal 1.10.1 (Server 1.32.2) and Sutra and compares pending activities, history and actions. Found: retries with backoff start up to 1s after next_attempt_at (1s matcher recheck, no wake-up for delayed tasks).
- 2026-11-26: Run diagnostics: event history per run (`run_events`), pending activities, run summary with blockers, namespace usage and storage metering, and the new routes to read them (events, summary, pending-activities, usage).
- 2026-11-19: `SUTRA_DATABASE_URL` is now required: the server stops at start with "SUTRA_DATABASE_URL is required" instead of quietly trying `localhost`. Local Docker files, `.env.example` and test defaults use the key=value form (`host=... user=... password=... dbname=...`), which pgx accepts the same way, so secret scanners no longer flag the throwaway local password.
- 2026-11-18: Fix (found by capacity test C): each new task woke every idle long poll and each ran a claim query, so Postgres hit its CPU limit near 150 workflows/s and throughput collapsed to 83/s at 200/s. The matcher now wakes one waiter per task; a waiter that gets a task wakes the next (one transaction can add several tasks but sends one NOTIFY); a signal on a leaving waiter is passed on; the 1s recheck stays. Prod pod values (3 x 1 CPU, 4-CPU DB): safe load 150 -> 200 workflows/s, DB CPU at 150/s 4.0 -> 1.5 cores. Unit tests in internal/matcher/matcher_test.go.
- 2026-11-18: Capacity tests: test/capacity/run.sh (dev|prod pod values: e2e + L1-L8 + step load C + L9) and test/capacity/sweep.sh (replicas:cpus:mem[:pgcpus] list), deploy/compose/docker-compose.limits.yml (pod CPU/memory limits, optional sutra-3) and nginx.capacity.conf. New load scenarios C (step load until it falls behind, writes JSON) and L9 (park N sleeping runs, re-probe). Test helpers honour COMPOSE_FILE.
- 2026-11-18: Tests: make e2e now fails when a test fails; M1 reads /metrics from every replica; S5 waits for the scheduler to run after the outage instead of a fixed sleep.
- 2026-11-17: Fix (found by load test L7): a graceful shutdown cancelled every request in flight, so a "start workflow" sent during a rolling deploy could fail with 499 and the run was never created. Now shutdown only ends long polls (task polls and `?wait=`); other requests finish inside `SUTRA_SHUTDOWN_GRACE`. A claim already running when drain starts still returns its task. The SDK also retries a 499 (safe: every write has a request ID or lease token).
- 2026-11-17: Console moved from `/ui/` to `/sutra-con/`. Old `/ui/...` links redirect (301), and `/` redirects to `/sutra-con/`.
- 2026-11-17: The API is also served at `/sutra-con/api/v1/...` with the same key checks. The plain `/api/v1/...` path still works for workers and the SDK. `/metrics`, `/healthz` and `/readyz` stay internal.
- 2026-11-17: Missing static files under `/sutra-con` (such as `/sutra-con/assets/...`) return 404 instead of the HTML page, so a rolling deploy does not break a browser that has an old asset. App routes still get the HTML page. The console accepts only GET and HEAD.
- 2026-11-17: Public route `https://workflow.example.org/sutra-con/` (development) and `https://workflow.example.com/sutra-con/` (production) through Istio, with a 90 second timeout. UAT stays internal only. Only `/sutra-con` is public.
- 2026-11-17: Database connections are 40 per pod. Cloud SQL `max_connections` must be at least 150 for development and UAT (3 pods), and 270 for production (6 pods = 240, plus the migration job and spare).
- 2026-11-17: Tests: M2 (console and API under `/sutra-con` through nginx with 2 replicas), and load scenarios L7 (rolling deploy under load) and L8 (two Postgres restarts under load).
- 2026-11-17: Expanded the public overview into an interactive four-chapter workflow journey, a crash/recovery lab with approval and timer controls, and a six-component architecture explorer. Added official GSAP/Motion-guided transitions, reduced-motion handling and simulation invariant tests.
- 2026-11-17: Console redesign: saffron thread branding, light/dark themes, public animated landing page and local guide, interactive crash simulation, overview health and failure summaries, thread timeline, and `/ui/console` routes with legacy redirects. The server allows bundled font data URLs and the theme bootstrap is an external script compatible with its CSP. Motion stays in the landing chunk; reduced-motion preferences and hero pause are supported.
- 2026-11-17: Project created. Architecture draft, folder structure, test plan, decisions 0001–0003.
- 2026-11-17: Phase 1 core: server, Postgres schema, Go SDK (workflows, activities, timers, signals, retries, timeouts, heartbeats, leases), e2e failure tests F1–F12.
- 2026-11-17: Phase 2: ordered replay (fixes parallel-branch replay), Select/Await/ReceiveAsync, cancel scopes (activities, timers, children), workflow cancel, child workflows with parent-close policies, continue-as-new, GetVersion + BLOCKED runs + retry-task, tags/search/live state, concurrency groups with priority, queue limits (max running, rate, pause), workflow-task lease heartbeats, big payloads in GCS. Breaking: sutra.Sleep now returns an error.
- 2026-11-17: Phase 3 (server): API keys with roles + namespaces (auth on by default), schedules (cron/interval, timezone, jitter, overlap policies, catch-up window, pause/trigger), retention archiver to GCS, Prometheus metrics + alert rules, console served at /ui/, SDK moved to its own Go module (github.com/debrajrout/sutra/sdk), queue PATCH.
- 2026-11-17: Fix: timezone data is built into the binary, so schedules with a timezone work on images without tzdata.
