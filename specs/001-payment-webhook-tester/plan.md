# Implementation Plan: Payment Webhook Stress Tester

**Branch**: `001-payment-webhook-tester` | **Date**: 2026-12-29 | **Spec**: [spec.md](./spec.md)

## Summary

A Go command-line **tester** acts as a fake payment provider. A TypeScript **receiver** (Fastify, Zod) stores payments in PostgreSQL and is the test target. The two share only the HTTP contract in [contracts/http-api.md](./contracts/http-api.md). Duplicate delivery (P1) is built end to end first; the other stories are added one at a time.

## Technical Context

**Language/Version**: Go 1.27 (tester). TypeScript 6.0 on Node.js LTS (receiver): 24 and 26 are both supported.

**Primary Dependencies**: Tester: Go standard library only. Receiver: Fastify 5, Zod 4, `pg` 8; `tsx` to run TypeScript.

**Storage**: PostgreSQL 18 in Docker Compose, published on `127.0.0.1:5433`.

**Testing**: Go `testing` and `httptest`; Jest 30 with `ts-jest`, against a real PostgreSQL.

**Target Platform**: Developer laptop (Windows, macOS, Linux). CI on GitHub Actions (Linux).

**Project Type**: CLI tool plus a small web service.

**Performance Goals**: Full run within 30 seconds. 50 concurrent events with none lost.

**Constraints**: 5 second default request timeout, no retries, secret only from an environment variable, demo set up within 10 minutes.

**Scale/Scope**: Four scenarios, two endpoints, two tables.

## Constitution Check

| Principle | Before research | After design |
|-----------|-----------------|--------------|
| I. Public API Compatibility | Pass: no public API exists yet. | Pass: the new contracts are written down in [contracts/](./contracts/). |
| II. Existing Service Boundaries | Pass with approval needed: no boundaries exist yet, and this plan creates two services. | Same. See below. |
| III. Reversible Database Migrations | Pass if every migration has a rollback. | Pass: up and down scripts, with a [rollback plan](./data-model.md#migration-001-and-its-rollback-plan). |
| IV. Established Test Suites | Pass: no suite exists yet; this feature creates them. | Pass: commands are listed under Test commands. |

**New boundaries (approval needed before work starts)**:

- `tester/` owns event generation, signing, scenarios and reporting.
- `receiver/` owns signature checking, validation, business rules and the database.
- The tester talks to the receiver only over HTTP. It never reads the database or imports receiver code. This is what lets a developer point it at their own endpoint.

The specification requires both components, so two services is the smallest design that meets it. Approving this plan approves these boundaries.

## Project Structure

### Documentation (this feature)

```text
specs/001-payment-webhook-tester/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── http-api.md
│   └── cli-and-config.md
└── tasks.md             # created later by /speckit-tasks
```

### Source Code (repository root)

```text
tester/
├── go.mod
├── cmd/paytest/main.go          # flags, environment, exit code
└── internal/
    ├── webhook/                 # event type, signing, HTTP client
    ├── scenario/                # duplicate, signature, outoforder, burst
    │   └── fake_test.go         # switchable faulty receiver, tests only
    └── report/                  # PASS/FAIL lines and summary

receiver/
├── package.json
├── migrations/
│   ├── 001_init.up.sql
│   └── 001_init.down.sql
├── src/
│   ├── server.ts                # reads config, checks database, listens
│   ├── app.ts                   # Fastify routes and logging
│   ├── config.ts
│   ├── signature.ts
│   ├── schema.ts                # Zod
│   ├── store.ts                 # all SQL, one transaction per event
│   └── migrate.ts
└── tests/

compose.yaml
.env.example
.github/workflows/ci.yml
README.md
```

**Structure Decision**: One repository with a top-level folder per service. `go.mod` sits in `tester/`, not at the root, so Go commands never scan `receiver/node_modules`.

## Go Choices Explained

For a reader new to Go.

| Choice | What it means | Why here |
|--------|---------------|----------|
| `go.mod` | The project file, like `package.json`. It names the module and the Go version. | With no third-party packages there is nothing to install and no `go.sum`. |
| `cmd/paytest/` | By convention, each program has a folder under `cmd/` holding `package main`. | `main` only reads settings and sets the exit code, so everything else can be tested. |
| `internal/` | The Go compiler refuses imports of these packages from outside the module. | Nothing here is a library for others, so no public Go API has to be kept compatible. |
| `flag` | The standard option parser. `-target` and `--target` both work. | Enough for three options. A bad option already exits with code 2. |
| `net/http` | Standard HTTP client and server. | No library needed. |
| One `http.Client` with a `Timeout` | The timeout covers the whole request. Go's default client has **no** timeout. | Meets the 5 second rule. |
| Keep-alives off, redirects not followed | Each request uses a new connection. Go can otherwise resend some requests by itself. | Meets the no-retry rule: one send is one delivery. |
| Goroutines with `sync.WaitGroup` | A goroutine is a very light thread; a `WaitGroup` waits for a set of them to finish. | Sends 10 or 50 events at once. |
| Start gate (`close(ch)`) | Goroutines wait on a channel; closing it releases them together. | Makes the concurrent sends overlap as much as possible. |
| `context.Context` | A value passed down calls to cancel work. | Ctrl+C stops requests in flight. |
| Errors as return values | Go functions return `error`; there are no exceptions for this. | Separates "could not run" (exit 2) from "scenario failed" (exit 1). |
| `Scenario` as a list of functions | Each scenario has a name and a `Run` function, registered in one slice. | Adding a story adds one file and one entry. |
| `httptest.Server` | Starts a real HTTP server inside a test. | Tests each scenario's PASS and FAIL without Node or a database. |
| Files ending `_test.go` | Compiled only by `go test`. | The faulty test receiver never ships in the program. |
| `go test -race` | Detects unsafe access to shared memory between goroutines. | Run in CI; on Windows it needs a C compiler. |
| `gofmt`, `go vet` | Standard formatter and checker, both built in. | CI runs both; no style settings to agree on. |
| `go build`, not `go run` | `go run` turns every failing exit code into 1. | The README builds the program so exit codes 1 and 2 stay distinct. |

## Delivery Order

Each step ends with something that runs and is tested.

1. **P1 end to end**: Compose file and migration; receiver with both endpoints, signature check, validation, all business rules and the demo setting; tester with configuration, pre-check, `duplicate` scenario, report and exit codes; Go and Jest tests; CI; README with the PASS and FAIL demo.
2. **P2**: `signature` scenario, its faulty-receiver test, README update.
3. **P3**: `out-of-order` scenario, the same.
4. **P4**: `burst` scenario, the same, plus the ten-run repeat check (SC-005).

The receiver is complete in step 1 because its rules live in one request handler and one transaction. Its Jest tests cover BR1 to BR5 from the start.

## Test commands

| Suite | Command | Needs |
|-------|---------|-------|
| Tester | `cd tester && go test ./...` | Go |
| Receiver | `cd receiver && npm test` | PostgreSQL running |
| Receiver types | `cd receiver && npm run typecheck` | Node |
| End to end | see [quickstart.md](./quickstart.md) | Both |

**CI** (`.github/workflows/ci.yml`), three jobs:

- `tester`: `gofmt` check, `go vet`, `go test -race ./...`.
- `receiver`: type check and Jest, on Node 24 and 26, with PostgreSQL from the Compose file.
- `e2e`: run the built tester against the real receiver. Expect exit 0 with protection on, and exactly 1 for `duplicate` with protection off. CI generates a new secret on each run.

## Decisions beyond the spec

- The pre-check (FR-017) exits with code 2 on **any** response other than 200, and on a connection error or timeout, not only on 401. A wrong URL or a broken target then gives one clear message.
- `event_id` and `payment_id` are limited to 255 characters; longer values get 400.
- With duplicate protection off, the `event_id` check is skipped completely, so reuse with different content no longer returns 409. A final status still cannot change.

## Complexity Tracking

No violations to justify.
