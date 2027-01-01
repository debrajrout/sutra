# Schedules

## What it is

A **schedule** starts a workflow for you, again and again, on a timetable. Think of it as cron for workflows. You say *when* (a cron expression or a fixed interval) and *what* (a workflow type, a queue and an input). Sutra starts one run at each time.

Schedules live in Postgres, like everything else in Sutra. They keep working when servers restart or deploy. Every server replica runs the schedule loop, and they never start the same fire twice.

Two kinds of timing:

- **Cron**: a time pattern, such as `0 2 * * *` (every day at 02:00).
- **Interval**: a fixed gap, such as `15m` (every 15 minutes). The gap is counted from the schedule's start time, or from when it was created.

## How to use it

### With the Go SDK

```go
import (
    "os"
    "time"

    sutra "github.com/debrajrout/sutra/sdk"
    "github.com/debrajrout/sutra/sdk/api"
)

c, err := sutra.NewClient(sutra.ClientOptions{
    URL:       "http://localhost:7233",
    Namespace: "billing",
    APIKey:    os.Getenv("SUTRA_API_KEY"), // a client key or admin key for "billing"
})
if err != nil {
    return err
}

s, err := c.CreateSchedule(ctx, api.Schedule{
    ID: "daily-invoices",
    Spec: api.ScheduleSpec{
        Cron:     "0 2 * * *",
        Timezone: "Asia/Kolkata",           // 02:00 in India, not UTC
        Jitter:   api.Duration(5 * time.Minute), // each fire starts up to 5 min late
    },
    Overlap:       api.OverlapSkip,         // if last night's run is still going, skip
    CatchupWindow: api.Duration(6 * time.Hour),
    Action: api.ScheduleAction{
        WorkflowType: "InvoiceRun",
        Queue:        "billing",
        Input:        []byte(`{"region":"in"}`),
    },
})
```

Pause it, resume it, or start a run now:

```go
c.PauseSchedule(ctx, "daily-invoices", true, "vendor outage")  // stop fires
c.PauseSchedule(ctx, "daily-invoices", false, "")              // start again
wid, err := c.TriggerSchedule(ctx, "daily-invoices")           // run now, once
```

### With curl

```bash
curl -s -X POST http://localhost:7233/api/v1/namespaces/billing/schedules \
  -H "Authorization: Bearer $SUTRA_API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"id":"every-5-min","spec":{"cron":"*/5 * * * *"},
       "action":{"workflow_type":"Sync","queue":"sync"}}'
```

Other routes: `GET .../schedules` (list), `GET .../schedules/{id}` (details, next fire times, last 10 runs), `PUT .../schedules/{id}` (replace settings), `DELETE .../schedules/{id}`, `POST .../schedules/{id}/pause` with `{"paused": true}`, and `POST .../schedules/{id}/trigger`. The full list is in [HTTP API](../reference/http-api.md).

### Timing rules

| Field | What it does |
|---|---|
| `cron` | Five fields: minute, hour, day of month, month, day of week. Also `@hourly`, `@daily`, `@every 10s`. |
| `interval` | A gap of at least `1s`. Use either `cron` or `interval`, not both. |
| `timezone` | IANA name such as `Asia/Kolkata`. Only cron uses it. Default is UTC. |
| `jitter` | A random delay up to this long, per fire. It is stable: the same fire gets the same delay on every replica. Sutra caps it at the gap to the next occurrence so fires stay in order. Use it to spread out schedules that fire at the same moment. |
| `start_at` | No fires before this time. For an interval, the gap is counted from here. |
| `end_at` | No fires after this time. |

The web console shows start and end times in your local timezone, including seconds. Leaving a time unchanged preserves its original instant, even when the clock goes back and that time occurs twice. For a new or changed ambiguous time the console uses the earlier occurrence. To explicitly select the later occurrence, use the API with a UTC timestamp or offset.

Examples of cron:

- `*/5 * * * *`: every 5 minutes
- `0 9 * * MON-FRI`: 09:00 on weekdays
- `@hourly`: at the top of every hour

### Daylight saving time

A cron schedule in a timezone that observes daylight saving time can skip a day or run twice when clocks change. With `America/New_York` in 2026:

- `30 2 * * *` does not run on 8 March, because 02:30 does not exist when clocks jump forward.
- `30 1 * * *` runs twice on 1 November, at 05:30 UTC (01:30 EDT) and 06:30 UTC (01:30 EST), because 01:30 happens twice when clocks fall back.

Each fire gets its own workflow ID (`<schedule id>-<nominal fire time in UTC>`), so Sutra does not remove the second run.

For work that must run exactly once a day (such as billing), use `UTC` or pick a local time outside the changeover hours. Workflows can also read `scheduled_for` to build a business key for deduplication — because the two 1 November fires have different `scheduled_for` timestamps (05:30 and 06:30 UTC), key off the local date (for example `2026-11-01` in `America/New_York`) rather than the raw timestamp so both fires map to the same key. See [Which time is this run for? (ScheduledFor)](#which-time-is-this-run-for-scheduledfor).

### Overlap: what happens when a fire comes and the last run is still open

Set this with `overlap`. The default is `SKIP`.

| Policy | What Sutra does |
|---|---|
| `SKIP` (default) | Do not start. Count it in `skipped_total`. |
| `BUFFER_ONE` | Wait. Start one run as soon as the open run finishes. Extra fires while one is waiting are not kept. |
| `ALLOW_ALL` | Start the new run anyway. Many runs can be open at once. |
| `CANCEL_OTHER` | Ask the open run to cancel (it cleans up), then start the new one. |
| `TERMINATE_OTHER` | Stop the open run at once, then start the new one. |

In this example each run takes two and a half hours and the schedule fires every hour. Choose a policy:

<!-- demo: overlap -->

Use `SKIP` for jobs that must not pile up. Use `ALLOW_ALL` only when each run is independent.

### Trigger now

`trigger` starts one run right away. It ignores the overlap policy. With an empty body or no `request_id`, its workflow ID is `<schedule id>-manual-<8 random characters>` and each call counts in `fires_total`. Send a nonempty `request_id` to make retries of the same manual trigger return the original workflow and run IDs without counting another fire, even after an edit or archival. For those calls the suffix is a 32-character hexadecimal hash of the request ID. The Go SDK generates one request ID per method invocation, including all transport retries; separate invocations are separate triggers. Retry safety requires an upgraded server.

### Pause and resume

A paused schedule starts no runs. When you resume it, Sutra looks at the time *now* and works out the next fire. It does **not** make up fires missed while paused.

### Update

`PUT` sends the whole schedule. Send every field you want to keep, including `paused`. A `PUT` with no `paused` field un-pauses the schedule. The counters (`fires_total`, `skipped_total`) and `created_at` are kept.

In the console, **Input (JSON)** shows strings in quotes. For example, `"123"` is a string and `123` is a number. Leave the field blank to omit the input, enter `null` for JSON null or `""` for an empty string.

In **Tags**, enter one `key=value` per line. Only the first `=` separates the key from the value, so `filter=a,b=c` is one tag with the value `a,b=c`. The **Start workflow** dialog uses the same format.

## What happens

### Each fire gets one workflow ID

The workflow ID of a scheduled run is:

```
<schedule id>-<nominal fire time in UTC>
```

For example, `daily-invoices-2026-11-17T02:00:00Z`. The request ID is the same string.

Because the ID is based on the fire time, two replicas that race for the same fire cannot both start it. The second one finds the first run and does nothing. A fire never starts twice, even when you run many servers.

A run started by a schedule has `schedule_id` set. Use it to find the runs of one schedule.

### The schedule loop

Every server replica checks for due schedules every `SUTRA_SCHEDULER_INTERVAL` (default 1 second). Each schedule is locked while it is handled, so replicas do not work on it at the same time.

### Catch-up after downtime

Say every server is down for 3 hours. A schedule runs every hour and its `catchup_window` is 1 hour.

- Fires inside the last hour (the window) are caught up.
- Older fires are skipped and counted in `skipped_total`.

If the next fire is older than the window, Sutra jumps to the first fire **after** the start of the window. A fire exactly at the start of the window counts as skipped in that jump.

For example, if the first missed hourly fire was at 01:00 and Sutra restarts at midnight with a one-hour window, it skips 01:00 through 23:00 (23 fires) and handles the midnight fire.

For intervals and `@every`, Sutra calculates the count directly. For other cron schedules, it counts up to 10,081 fires per jump to limit how long it holds the schedule lock. This covers a full week (168 hours) of minute-by-minute fires, including both endpoints. If more fires were skipped, `skipped_total` is a lower bound. Sutra still jumps over the whole gap.

With `SKIP`, the caught-up fires still follow the overlap rule. If the first caught-up run is still open, the next ones are skipped. Use `ALLOW_ALL` if every missed fire must run.

The default window is 1 hour. Set it when you create the schedule.

### Bad settings

Sutra checks the spec when you create or change a schedule. Bad input gets `400 BAD_REQUEST`: a bad cron, a cron that matches no date (such as `0 0 31 2 *`), an `end_at` earlier than `start_at`, an unknown timezone, both `cron` and `interval`, neither, an unknown overlap, a negative `execution_timeout` or `run_timeout`, a `priority` outside the 32-bit range, or an `action.input` bigger than 64 KB.

If a spec is still bad when a fire is due (for example after a version change), Sutra pauses the schedule. The note says `paused by Sutra: ...`. Fix the spec, then resume it. The same happens if the workflow cannot be started because of the action's settings. Other schedules keep firing.

## Which time is this run for? (ScheduledFor)

A scheduled run is for one **fire time**, not for "now". If the run starts late, the clock is wrong. So Sutra stores the fire time on the run as `scheduled_for`.

In Go, read it with `WorkflowInfo.ScheduledFor`:

```go
func DailyReport(ctx sutra.Context, in ReportIn) error {
    info := sutra.GetWorkflowInfo(ctx)
    day := info.ScheduledFor // the day this run is for, even if it started late
    if day == nil {
        return errors.New("not a scheduled run") // started by hand, not by a schedule
    }
    // process the day *day, not time.Now()
    return nil
}
```

- `ScheduledFor` is set on every scheduled run, and on manual fires and backfill runs too.
- It is `nil` for runs that were not started by a schedule.
- It is kept when a run uses continue-as-new.

## Backfill

A **backfill** starts a schedule's workflow for **past** fire times. Use it when a run was missed or a job must be run again for old days. For example, a daily report that failed for three days.

A backfill does not change the schedule itself. Its runs are made as if the schedule had fired at those times.

In the console, a schedule link with `?backfill=<id>` scrolls to that backfill and highlights it. The highlight stays as progress updates, but you can scroll away without the page pulling you back.

### How to use it

Step 1: preview what would happen. Nothing is started.

```bash
curl -s -X POST http://localhost:7233/api/v1/namespaces/billing/schedules/daily-invoices/backfill-preview \
  -H "Authorization: Bearer $SUTRA_API_KEY" -H 'Content-Type: application/json' \
  -d '{"start_at":"2026-11-20T02:00:00Z","end_at":"2026-11-23T02:00:00Z"}'
```

The reply lists each fire time with `START` or `SKIP`, and has `will_start` and `will_skip` counts.

If a backfill that is still `RUNNING` already covers part of your range, the reply also has `overlapping_backfill` with its ID. You cannot create a new backfill for that range until the other one finishes or is canceled.

Step 2: create the backfill, with the count from the preview:

```bash
curl -s -X POST http://localhost:7233/api/v1/namespaces/billing/schedules/daily-invoices/backfills \
  -H "Authorization: Bearer $SUTRA_API_KEY" -H 'Content-Type: application/json' \
  -d '{"start_at":"2026-11-20T02:00:00Z","end_at":"2026-11-23T02:00:00Z",
       "max_concurrent":5,"expected_count":4,"request_id":"fix-inv-nov20",
       "note":"vendor outage, rerun"}'
```

In Go, the same steps are `c.PreviewBackfill` and `c.Backfill`. There are also `c.GetBackfill`, `c.ListBackfills` and `c.CancelBackfill`.

Other routes: `GET .../schedules/{id}/backfills` (list), `GET .../schedules/{id}/backfills/{bid}` (one), and `POST .../schedules/{id}/backfills/{bid}/cancel`. See [HTTP API](../reference/http-api.md).

### The rules

| Field | Meaning |
|---|---|
| `start_at`, `end_at` | The range. Both ends are included. `end_at` must not be in the future. |
| `max_concurrent` | How many backfill runs may be open at once, 1 to 100. Default 1, so they run one after another. |
| `skip_existing` | Default `true`. A fire time that already has a run (open, closed or archived) is skipped. |
| `expected_count` | Optional. Must equal the preview's `will_start`. If it differs (for example, runs were added since), the call fails with `409 CONFLICT`. Preview again. |
| `request_id` | Makes the create call safe to retry. The same ID returns the same backfill. |
| `note` | A short note, up to 500 characters. |

Other facts:
- The schedule's own `start_at` and `end_at` do **not** apply. The range you give is the only limit.
- A paused schedule can still be backfilled.
- A backfill covers at most **1000 fire times**. Split bigger ranges into several backfills.
- Each run gets the same workflow ID a normal fire would get: `<schedule id>-<fire time UTC>`. So two runs for the same fire time can never be open at once.
- A run from a backfill has `backfill_id` set, and the tag `sutra.backfill` set to the backfill ID. Use the tag to find them.
- `scheduled_for` on each run is the fire time it stands for.
- A backfill **never cancels or stops** other runs. The schedule's overlap policy is not used. An open run for the same fire time is always skipped.
- Two backfills of the same schedule cannot overlap while both are `RUNNING`. A new backfill whose range covers part of a running one is refused with `409 CONFLICT`. Wait for the first to finish, or cancel it, then create the new one.

### What happens

The scheduler loop on every server replica starts the runs, in time order, a few at a time. Each start is safe to repeat: it uses the request ID `backfill:<backfill id>:<fire time>`. So a server restart does not start a fire twice.

The backfill is `COMPLETED` when every fire time is handled and its runs have closed.

### Cancel

`cancel` stops new runs from starting. Runs that already started keep going. To cancel those too, use a [bulk operation](search-and-bulk-operations.md#bulk-operations) filtered by the backfill's exact `sutra.backfill` tag. Use the tag as a filter only if your schedule actions and workflows leave it to Sutra: the tag is searchable metadata, not an immutable ownership field.

1. Cancel the backfill first. A client key is sufficient for this call:

   ```bash
   curl --fail-with-body -sS -X POST \
     "http://localhost:7233/api/v1/namespaces/billing/schedules/daily-invoices/backfills/$BACKFILL_ID/cancel" \
     -H "Authorization: Bearer $SUTRA_API_KEY"
   ```

   Set `BACKFILL_ID` to the ID returned by the create call. Check that the call succeeds before proceeding.

2. With an admin key, preview the bulk cancel. The filter contains only this backfill's tag; only open runs count.

   ```bash
   curl --fail-with-body -sS -X POST \
     http://localhost:7233/api/v1/namespaces/billing/bulk-operations/preview \
     -H "Authorization: Bearer $SUTRA_ADMIN_KEY" -H 'Content-Type: application/json' \
     -d "{\"action\":\"cancel\",\"filter\":{\"tags\":{\"sutra.backfill\":\"$BACKFILL_ID\"}}}"
   ```

3. Check the returned count and sample runs (at most 20). Confirm `backfill_id` matches the intended backfill. If the tag may have been assigned to other runs or changed on backfill runs, inspect the open runs instead and use verified, explicit `run_ids` with the bulk API. With the tag maintained correctly, a zero count means there are no matching open runs. Otherwise set `COUNT` to that count and create the operation with the same filter:

   ```bash
   curl --fail-with-body -sS -X POST \
     http://localhost:7233/api/v1/namespaces/billing/bulk-operations \
     -H "Authorization: Bearer $SUTRA_ADMIN_KEY" -H 'Content-Type: application/json' \
     -d "{\"action\":\"cancel\",\"filter\":{\"tags\":{\"sutra.backfill\":\"$BACKFILL_ID\"}},
          \"reason\":\"stop canceled backfill\",\"expected_count\":$COUNT,
          \"request_id\":\"cancel-backfill-$BACKFILL_ID\"}"
   ```

   If the count changes (a run may finish while you preview), creation responds with `409 CONFLICT`; preview again before retrying. This verifies the count, not the identity of each run; the operation snapshots the matching runs at creation. Use the same request ID when retrying an already submitted operation. Check the operation and its items until it is done. A successful cancel requests workflow cancellation; code that handles cancellation may take time to finish. If more runs need cancellation after the operation ends (for example, a run continued as new before its cancel was processed), preview again and use a new request ID for the new operation. Other runs, including normal fires of this schedule, are outside the filter as long as they do not carry this backfill's tag.

### Failure cases

| Case | What happens |
|---|---|
| `end_at` in the future | `400 BAD_REQUEST` |
| More than 1000 fire times | `400 BAD_REQUEST` |
| `max_concurrent` outside 1 to 100 | `400 BAD_REQUEST` |
| `expected_count` differs from the preview | `409 CONFLICT`. Nothing is created. |
| A `RUNNING` backfill of the same schedule overlaps the range | `409 CONFLICT`. Nothing is created. The preview shows `overlapping_backfill`. |
| The workflow cannot be started because of the action's settings | The backfill is `CANCELED`, with the reason in its note. Other backfills keep going. |
| The schedule was deleted while the backfill runs | The backfill is `CANCELED`, with the note "schedule was deleted". Runs already started keep going. |
| Servers restart in the middle | The backfill continues from where it stopped |

Load test L13 backfilled 1000 fire times, 50 at a time. It took 11 seconds. Every fire time ran exactly once, and each run saw the right fire time. See [Testing](../testing/README.md).

## Limits

- Interval must be at least 1 second. Cron has a resolution of 1 minute.
- `action.input` is at most 64 KB. For more data, pass an ID and load the data inside the workflow.
- Schedule ID: up to 200 characters.
- Timers and schedules fire within about `SUTRA_SCHEDULER_INTERVAL` after they are due, plus any jitter. A late fire is shown in the `sutra_schedule_lag_seconds` metric.
- The schedule loop skips fires that are far behind. It does not make up a long backlog one fire at a time.
- The schedule's upcoming fires and recent runs show in `GET .../schedules/{id}`. Only the last 10 runs are shown there.

## See also

- [Concurrency groups and queue limits](concurrency-and-queue-limits.md): limit how many runs of a schedule run at once across the system.
- [Retention and archive](retention-and-archive.md): what happens to old scheduled runs.
- [Operating Sutra](../guides/operating.md): what to do when schedules fire late.
