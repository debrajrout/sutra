# Dev GKE load and chaos tests — raw reports (2026-11-27)

Stack: Sutra 95baa45 on dev GKE (2 pods, 0.5 CPU limit each, HPA 2-3, Istio sidecar), Cloud SQL PG18 db-perf-optimized-N-8 REGIONAL HA (dedicated). Load tool + 4 test workers in one pod (3 CPU limit) in the same cluster, namespace `test`.

---

## warmup

## Load run 2026-11-27 10:16

workers=4 processes, stack: dev GKE: 2 Sutra pods (0.5 CPU each), Cloud SQL PG18 perf-optimized N-8 HA

### L1 many short workflows — PASS

- runs: 500 started, 500 completed, 0 failed, **0 stuck**, **0 lost**
- start rate: 413/s
- throughput: 63 workflows/s (~444 tasks/s) over 8s
- latency start→done: p50 6.77s, p95 6.88s, p99 6.90s
- activity steps re-run (attempt > 1): 0 of 1500 attempts
- event history: 6000 events (12.0 per run); runs with wrong start events **0**, wrong close events **0**; activity steps with wrong events **0**


---

## phaseA

## Load run 2026-11-27 10:17

workers=4 processes, stack: dev GKE: 2 Sutra pods (0.5 CPU each), Cloud SQL PG18 perf-optimized N-8 HA

### L1 many short workflows — PASS

- runs: 5000 started, 5000 completed, 0 failed, **0 stuck**, **0 lost**
- start rate: 458/s
- throughput: 84 workflows/s (~587 tasks/s) over 60s
- latency start→done: p50 48.36s, p95 49.61s, p99 49.73s
- activity steps re-run (attempt > 1): 0 of 15000 attempts
- event history: 60000 events (12.0 per run); runs with wrong start events **0**, wrong close events **0**; activity steps with wrong events **0**

### L2 20000 timers waking together

- timer lag (fired after due): p50 4.86s, p99 36.41s, max 36.44s
### L2 (then one activity each) — PASS

- runs: 20000 started, 20000 completed, 0 failed, **0 stuck**, **0 lost**
- throughput: 130 workflows/s over 154s
- latency start→done: p50 114.41s, p95 128.32s, p99 128.63s
- activity steps re-run (attempt > 1): 0 of 20000 attempts
- event history: 180000 events (9.0 per run); runs with wrong start events **0**, wrong close events **0**; activity steps with wrong events **0**

- FAIL: p99 timer lag over 30s
### L3 600 long activities (20s each, heartbeat timeout 3s, all at once)

- false lease expiries (attempt > 1): **0**
### L3 result — PASS

- runs: 600 started, 600 completed, 0 failed, **0 stuck**, **0 lost**
- throughput: 27 workflows/s over 22s
- latency start→done: p50 20.63s, p95 20.80s, p99 20.85s
- activity steps re-run (attempt > 1): 0 of 600 attempts
- event history: 3600 events (6.0 per run); runs with wrong start events **0**, wrong close events **0**; activity steps with wrong events **0**

### L5 signal storm (200 workflows x 25 signals = 5000)

- took 11.097s, 451 signals/s end to end
- workflows with lost, repeated or out-of-order signals: **0**

### L6 concurrency group (1500 runs, limit 40)

- most RUNNING at once (sampled every 100ms): **40**
### L6 result — PASS

- runs: 1500 started, 1500 completed, 0 failed, **0 stuck**, **0 lost**
- throughput: 54 workflows/s (~381 tasks/s) over 28s
- latency start→done: p50 10.14s, p95 11.80s, p99 11.96s
- activity steps re-run (attempt > 1): 0 of 4500 attempts
- event history: 19460 events (13.0 per run); runs with wrong start events **0**, wrong close events **0**; activity steps with wrong events **0**

- event history: 34950 events (35.0 per run); runs with wrong start events **0**, wrong close events **0**; activity steps with wrong events **0**
### L10 retry storm (1000 runs retrying forever for 48s) — PASS

- failed attempts handled: 26951 (567/s), highest attempt 33
- ActivityAttemptFailed events kept: 27949 (cap 50 per step, then every 100th); steps breaking the cap: **0**
- usage: activity_attempts 28951 (want 28951), workflows_started 1000 (want 1000)
- slowest read during the storm: namespace pending list 52ms, run summary 89ms

### L11 signal-with-start storm (500 IDs x 20 concurrent callers) — PASS

- runs: 500 started, 500 completed, 0 failed, **0 stuck**, **0 lost**
- throughput: 37 workflows/s over 14s
- latency start→done: p50 13.21s, p95 13.35s, p99 13.38s
- activity steps re-run (attempt > 1): 0 of 0 attempts
- event history: 24792 events (49.6 per run); runs with wrong start events **0**, wrong close events **0**; activity steps with wrong events **0**

- 10000 calls in 13.0s (769 calls/s), errors 0; runs started 500 (want 500); IDs with more than one run **0**; runs with lost/repeated signals **0**

- event history: 10000 events (2.0 per run); runs with wrong start events **0**, wrong close events **0**; activity steps with wrong events **0**
### L12 5000 runs timing out together (run timeout 8s) — FAIL

- started in 4.8s; TIMED_OUT 5000 of 5000
- closed after deadline: p50 4.06s, p99 12.27s, max 12.31s

### L13 backfill of 1000 fire times, 50 at a time — PASS

- finished in 14.7s (68 runs/s); runs 1000, distinct workflow IDs 1000, completed 1000; runs that processed the wrong time **0**; most open at once 50 (limit 50)

### L14a bulk terminate 20000 open runs (rate limit 1000/s, sutra-1 killed at 1/3)

| check | value |
|---|---|
| preview count | 20000 |
| snapshot (create) took | 18.912s after start of seeding |
| operation | COMPLETED, 20000 succeeded / 0 skipped / 0 failed |
| processing time | 21.017s (**952 items/s** across 2 replicas, incl. the restart) |
| runs TERMINATED / still open | 20000 / 0 |
| runs acted on twice (>1 terminate event) | 0 |
| runs missed (0 terminate events) | 0 |
| result | PASS |

### L14b search latency on 200000 runs (HTTP, through nginx, 100 runs/page, 100 calls each)

| search | p50 | p99 | matches |
|---|---|---|---|
| newest 100 | 7.3 ms | 27.7 ms | 100 on page |
| status=FAILED | 7.1 ms | 12.5 ms | 100 on page |
| status=RUNNING,TERMINATED | 7.1 ms | 10.5 ms | 100 on page |
| type=Type9 & status=FAILED | 6.3 ms | 11.5 ms | 100 on page |
| queue=queue-3 oldest first | 6.2 ms | 10.3 ms | 100 on page |
| id_prefix=<seed>order-77- | 6.2 ms | 10.7 ms | 100 on page |
| tag org=org7 | 27.5 ms | 35.0 ms | 100 on page |
| closed in one day, closed_desc | 7.0 ms | 9.9 ms | 100 on page |
| status=BLOCKED | 4.7 ms | 7.8 ms | 0 on page |
| type=Type3 + count | 10.1 ms | 17.9 ms | count 10000 |
| page 50 deep (cursor) | 6.4 ms | 9.4 ms | 100 on page |

result: PASS (fails if any p99 is over 1s)


---

## l2b

## Load run 2026-11-27 10:28

workers=4 processes, stack: 2 server replicas + nginx + Postgres 17 (Docker on a laptop)

### L2 20000 timers waking together

- timer lag (fired after due): p50 9.10s, p99 33.60s, max 33.65s
### L2 (then one activity each) — PASS

- runs: 20000 started, 20000 completed, 0 failed, **0 stuck**, **0 lost**
- throughput: 127 workflows/s over 157s
- latency start→done: p50 117.88s, p95 131.11s, p99 132.01s
- activity steps re-run (attempt > 1): 0 of 20000 attempts
- event history: 180000 events (9.0 per run); runs with wrong start events **0**, wrong close events **0**; activity steps with wrong events **0**

- FAIL: p99 timer lag over 30s

---

## l12b

## Load run 2026-11-27 10:32

workers=4 processes, stack: 2 server replicas + nginx + Postgres 17 (Docker on a laptop)

- event history: 10000 events (2.0 per run); runs with wrong start events **0**, wrong close events **0**; activity steps with wrong events **0**
### L12 5000 runs timing out together (run timeout 8s) — PASS

- started in 4.7s; TIMED_OUT 5000 of 5000
- closed after deadline: p50 1.68s, p99 3.29s, max 3.31s


---

## phaseB

## Load run 2026-11-27 10:34

workers=4 processes, stack: dev GKE: Sutra pods 0.5 CPU (HPA 2-3), Cloud SQL PG18 N-8 HA; chaos: pod kill, rolling restart, Cloud SQL failover

### L4 short workflows under chaos — PASS

- runs: 20000 started, 20000 completed, 0 failed, **0 stuck**, **0 lost**
- start rate: 399/s
- throughput: 83 workflows/s (~582 tasks/s) over 241s
- latency start→done: p50 180.97s, p95 184.01s, p99 198.81s
- activity steps re-run (attempt > 1): 268 of 60268 attempts
- event history: 240373 events (12.0 per run); runs with wrong start events **0**, wrong close events **0**; activity steps with wrong events **0**

- chaos: 10s kill -9 worker 3; 23s kill server sutra-1 (3s down); 30s kill -9 worker 2; 43s kill server sutra-2 (3s down); 50s kill -9 worker 3; 63s kill server sutra-1 (3s down); 70s kill -9 worker 2; 83s kill server sutra-2 (3s down); 90s kill -9 worker 0; 103s kill server sutra-1 (3s down); 110s kill -9 worker 0; 123s kill server sutra-2 (3s down); 130s kill -9 worker 0; 143s kill server sutra-1 (3s down); 150s kill -9 worker 1; 163s kill server sutra-2 (3s down); 170s kill -9 worker 2; 183s kill server sutra-1 (3s down); 190s kill -9 worker 1; 203s kill server sutra-2 (3s down); 210s kill -9 worker 3; 223s kill server sutra-1 (3s down); 230s kill -9 worker 2; 243s kill server sutra-2 (3s down)

## Chaos timeline (operator, UTC)

- 10:35:04 +40s force-kill 
-    '<resource>'
- 10:36:04 +100s rollout restart deploy/sutra
- deployment.apps/sutra restarted
- 10:37:15 +171s Cloud SQL failover sutra
- targetProject: zoop-one-development
- user: debaraj@zoop.one
- 10:37:17 +173s chaos steps sent
- 10:37:24 force-kill sutra-c468f469d-hjj5c
- Cloud SQL failover operation: 10:37:17 → 10:37:41 (24 s)

## Local laptop L2 after batching timer wake-ups (same day)

## Load run 2026-11-27 16:15

workers=4 processes, stack: 2 server replicas + nginx + Postgres 17 (Docker on a laptop)

### L2 20000 timers waking together

- timer lag (fired after due): p50 1.45s, p99 2.56s, max 2.56s
### L2 (then one activity each) — PASS

- runs: 20000 started, 20000 completed, 0 failed, **0 stuck**, **0 lost**
- throughput: 191 workflows/s over 105s
- latency start→done: p50 92.95s, p95 101.48s, p99 104.01s
- activity steps re-run (attempt > 1): 0 of 20000 attempts
- event history: 180000 events (9.0 per run); runs with wrong start events **0**, wrong close events **0**; activity steps with wrong events **0**

