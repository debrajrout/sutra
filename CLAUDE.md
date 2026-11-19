# Working in Sutra

Sutra is our self-hosted workflow engine (a light Temporal replacement): one Go binary + Postgres + GCS. Design: `docs/ARCHITECTURE.md`.

## Rules

1. **Folder layout.** Follow `docs/reference/folder-structure.md`. Don't add new top-level folders.
   - Public SDK: `sdk/`. Server code: `internal/`. SQL only in `internal/store/`. Schema only in `migrations/` (new numbered file; never edit an old one).
2. **Docs as we go.** Every feature or behavior change updates its page in `docs/` and adds a line to `docs/CHANGELOG.md` in the same change. Write in simple English, but complete: what it does, how to use it, an example, what happens on failure, limits.
3. **Tests for everything.**
   - Unit tests next to the code (`*_test.go`).
   - **End-to-end tests in Docker** (`test/e2e/`, `make e2e`) for every feature, including edge cases: kill a worker or server mid-step, DB restart, duplicate calls, timeouts, zombie workers, late results.
   - **Load tests** (`test/load/`, `make load`) to prove reliability under load; no lost, duplicated or stuck runs.
   - Save each e2e/load run's results in `docs/testing/results/`. A phase is not done until these pass.
4. **Console.** `web/` must match `../poc-s3/archive-console`: React 18 + Vite + TypeScript + Tailwind v4 + shadcn/ui (new-york, neutral) + Radix + TanStack Query + react-router + lucide + sonner, and the same `src/` layout (app, components/ui, components/layouts, feature, pages, services, hooks, lib, types). Reuse its UI components and layout (Sidebar, Topbar, PageHeader).
5. **Deployments live in `stack-infra`.** Production Dockerfile, Helm chart, env files and Jenkins pipelines go in `~/Desktop/devs/zoop/stack-infra/sutra/`, shaped like `stack-infra/cdc-etl-connect` (see its `DEPLOYMENTS.md`). This repo's `deploy/` is only for local dev, e2e and load tests.
6. **Use a small model for docs and repetitive work.** Doc updates, changelog lines, result write-ups, dumps and other repetitive tasks go to a small/cheap model (e.g. a haiku subagent) with an exact brief. The strong model is for designing, building and reviewing code.
7. **Reliability first.** Every state change is one Postgres transaction. Every worker result checks its lease token. Every API write is idempotent.

## Commands
```
make dev        # Postgres + fake GCS + sutra server in Docker
make test       # unit tests
make e2e        # end-to-end tests in Docker
make load       # load test in Docker
make lint
```
