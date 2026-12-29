# Tasks: Payment Webhook Stress Tester

**Input**: Design documents in `specs/001-payment-webhook-tester/` ([plan.md](./plan.md), [spec.md](./spec.md), [research.md](./research.md), [data-model.md](./data-model.md), [contracts/](./contracts/), [quickstart.md](./quickstart.md))

**Tests**: Required by FR-014. In each story, write the tests first and see them fail before implementing.

**Format**: `[ID] [P?] [Story?] Description with file path`. `[P]` means the task can run in parallel with its neighbouring `[P]` tasks: different files, nothing unfinished to wait for.

**Throughout**: When an AI mistake is found, add it at once to the "AI mistakes" section of `README.md`: what was wrong, how it was caught, the fix. Record only mistakes that really happened.

## Phase 1: Setup

- [X] T001 [P] Create `.gitattributes` with `* text=auto eol=lf` (so `gofmt` checks pass on Windows), and add `tester/paytest` and `tester/paytest.exe` to `.gitignore`
- [X] T002 [P] Create `compose.yaml` with a `db` service: `postgres:18-alpine`, database, user and password `paytest`, published on `127.0.0.1:5433`, a `pg_isready` healthcheck, and a named volume mounted at `/var/lib/postgresql`
- [X] T003 [P] Create `.env.example` listing the variables in `contracts/cli-and-config.md`, with `WEBHOOK_SECRET` left empty
- [X] T004 [P] Create `tester/go.mod` (module `paytest-go/tester`, `go 1.27`, no third-party requirements)
- [X] T005 [P] Create `receiver/package.json` (CommonJS; `engines.node` `>=24`; versions from `research.md` R1; scripts `start`, `test`, `typecheck`, `migrate`, `migrate:down`, using `tsx` to run TypeScript), `receiver/tsconfig.json` (strict, `module` `nodenext`) and `receiver/jest.config.js` (`ts-jest`, Node environment), then run `npm install` to produce `receiver/package-lock.json`
- [X] T006 [P] Add to `README.md` the section headings Purpose, Setup, Usage, Sample output, Tests and AI mistakes, with the Purpose text filled in

## Phase 2: Foundational

**Blocks all user stories.**

### Receiver

- [X] T007 [P] Write `receiver/migrations/001_init.up.sql` creating both tables with constraints for `data-model.md` events.event_id, events.payment_id, events.status, events.amount, events.currency, events.occurred_at, events.received_at, payments.payment_id, payments.status and payments.total_credited, and `receiver/migrations/001_init.down.sql` dropping both tables (rollback plan: `data-model.md`)
- [X] T008 Implement `receiver/src/migrate.ts`: runs the up or down script against `DATABASE_URL`, and exports a function tests can call for a given schema
- [X] T009 [P] Implement `receiver/src/config.ts` with the variables, defaults and refusal rules in `contracts/cli-and-config.md` (Receiver); error messages name the variable and never print its value
- [X] T010 Implement `receiver/tests/helpers.ts`: create a unique PostgreSQL schema per test file, migrate it, build a pool with that `search_path`, sign request bodies, drop the schema afterwards (depends on T008)

### Tester

- [X] T011 [P] Write `tester/internal/webhook/sign_test.go` and `tester/internal/webhook/client_test.go`: known HMAC-SHA256 value; request timeout; redirects not followed; one server hit per send
- [X] T012 [P] Implement `tester/internal/webhook/event.go` (event and payment-state types, JSON names from `contracts/http-api.md`, `evt_` and `pay_` IDs from `crypto/rand.Text()`)
- [X] T013 Implement `tester/internal/webhook/sign.go` and `tester/internal/webhook/client.go`: send a body with a given signature or none, read payment state (including 404); one `http.Client` with timeout, keep-alives disabled and redirects not followed; all calls take a `context.Context`
- [X] T014 [P] Implement `tester/internal/report/report.go` and `tester/internal/report/report_test.go`: the output format in `contracts/cli-and-config.md`, with name, PASS or FAIL, expected, actual, duration and a summary

**Checkpoint**: `go test ./...` passes and `npm run migrate` creates the tables.

## Phase 3: User Story 1 - Duplicate delivery (P1) 🎯 MVP

**Goal**: A redelivered event never credits twice, shown end to end: receiver, `duplicate` scenario, demo setting, report, exit codes, CI and README.

**Independent Test**: `paytest -scenario duplicate` gives PASS and exit 0 with duplicate protection on, and FAIL and exit 1 with it off.

### Tests for User Story 1

- [X] T015 [P] [US1] Write `receiver/tests/rules.test.ts`: BR1 to BR3, every row of the state transitions table in `data-model.md`, sequential and 10 concurrent identical events, concurrent different `paid` events for one payment, 409 on each changed field (including concurrently and after a final status), equal `occurred_at` written differently is a duplicate, data still there after rebuilding the app, GET 200 and 404
- [X] T016 [P] [US1] Write `receiver/tests/rejection.test.ts`: BR4 and BR5 (wrong, missing, malformed signature; changed body; each invalid field; NUL character; over-long ID; body over 16 KB; non-JSON), no state change, 401 before 400, a rejected `event_id` usable later, unknown fields ignored
- [X] T017 [P] [US1] Write `receiver/tests/failure.test.ts`: a temporary trigger makes the payment write fail; expect 500, no event record, and successful redelivery (`research.md` R6); a database that cannot be reached gives 500
- [X] T018 [P] [US1] Write `receiver/tests/demo-and-logs.test.ts`: with protection off a redelivered `paid` event credits again and `failed` after `paid` still changes nothing; config refuses a missing secret and a bad flag value; log lines carry `event_id`, `payment_id` and outcome, and never the secret or a signature
- [X] T019 [P] [US1] Write `tester/internal/scenario/fake_test.go` (in-memory `httptest` receiver with a "no duplicate protection" switch) and `tester/internal/scenario/duplicate_test.go` (PASS with the switch off; FAIL with it on; FAIL on a timeout or unexpected status)
- [X] T020 [P] [US1] Write `tester/cmd/paytest/main_test.go`: exit 0, 1 and 2 as in `contracts/cli-and-config.md` (bad option, unknown scenario, missing secret, unreachable target, pre-check 401 and 404, pre-check timeout), and the secret and signatures absent from all output

### Implementation for User Story 1

- [X] T021 [P] [US1] Implement `receiver/src/signature.ts`: hex HMAC-SHA256 over the raw `Buffer`, compared with `timingSafeEqual`, safe for any header value
- [X] T022 [P] [US1] Implement `receiver/src/schema.ts` (Zod) for the fields `data-model.md` events.event_id, events.payment_id, events.status, events.amount, events.currency and events.occurred_at, including the maximum amount and NUL rule under Validation
- [X] T023 [P] [US1] Implement `receiver/src/store.ts`: the single transaction in `data-model.md` "Processing one event" for events.event_id, payments.status and payments.total_credited, the demo variant (`research.md` R4), and the payment read; return `total_credited` as a number
- [X] T024 [US1] Implement `receiver/src/app.ts` per `contracts/http-api.md`: keep the raw body for any content type, 16 KB limit, check signature, then JSON, then schema, then store; map errors to 400 or 500; one log line per webhook request as in `contracts/cli-and-config.md`; no default request logging (depends on T021 to T023)
- [X] T025 [US1] Implement `receiver/src/server.ts`: load config, fail with a clear message if the database or tables cannot be reached, handle pool `error` events so a database outage does not end the process, warn when duplicate protection is off, listen, close cleanly on Ctrl+C
- [X] T026 [US1] Implement `tester/internal/scenario/scenario.go` (scenario type and registry, result with expected and actual text) and `tester/internal/scenario/duplicate.go`: send one `paid` event twice and check state; then release 10 identical sends together through a start gate on a new payment and check state
- [X] T027 [US1] Implement `tester/cmd/paytest/main.go`: a testable `run` function returning the exit code; flags and `WEBHOOK_SECRET`; scenario selection listing valid names; the pre-check (FR-017 as widened in `plan.md`); cancel on Ctrl+C
- [X] T028 [US1] Create `.github/workflows/ci.yml` with the three jobs in `plan.md`; in `e2e`, generate the secret per run, require exit 0 with protection on and exactly 1 with it off, using the built binary
- [X] T029 [US1] Write Setup, Usage, Sample output and Tests in `README.md`, with PowerShell and bash commands from `quickstart.md`; paste PASS and FAIL output from real runs
- [X] T030 [US1] Run sections 1, 2, 4 and 5 of `quickstart.md` against the real receiver, run `npm run migrate:down` then `npm run migrate`, and fix whatever differs

**Checkpoint**: MVP. All suites pass and the PASS and FAIL demo works from the README.

## Phase 4: User Story 2 - Signature validation (P2)

**Goal**: Forged and altered events are rejected with no effect.

**Independent Test**: `paytest -scenario signature` passes against the receiver, and fails against a fake that accepts bad signatures.

- [X] T031 [US2] Add an "accepts bad signatures" switch to `tester/internal/scenario/fake_test.go` and write `tester/internal/scenario/signature_test.go` (PASS and FAIL)
- [X] T032 [US2] Implement `tester/internal/scenario/signature.go` (wrong secret, no signature, body changed after signing; each on a new payment, expecting 401 and then 404 on the state read) and register it in `tester/internal/scenario/scenario.go`
- [X] T033 [US2] Add the `signature` scenario to Usage and Sample output in `README.md`

## Phase 5: User Story 3 - Out-of-order delivery (P3)

**Goal**: Late events never overwrite a final status.

**Independent Test**: `paytest -scenario out-of-order` passes against the receiver, and fails against a fake that overwrites final status.

- [X] T034 [US3] Add an "overwrites final status" switch to `tester/internal/scenario/fake_test.go` and write `tester/internal/scenario/outoforder_test.go` (PASS and FAIL)
- [X] T035 [US3] Implement `tester/internal/scenario/outoforder.go` (`paid` then an earlier `pending`; `paid` then `failed`; expect 200 and unchanged status and total) and register it in `tester/internal/scenario/scenario.go`
- [X] T036 [US3] Add the `out-of-order` scenario to Usage and Sample output in `README.md`

## Phase 6: User Story 4 - Burst (P4)

**Goal**: 50 concurrent events are each credited exactly once.

**Independent Test**: `paytest -scenario burst` passes against the receiver, and fails against a fake that loses an update.

- [X] T037 [US4] Add a "loses an update" switch to `tester/internal/scenario/fake_test.go` and write `tester/internal/scenario/burst_test.go` (PASS and FAIL)
- [X] T038 [US4] Implement `tester/internal/scenario/burst.go` (50 new payments, sends released together, then read all 50 states; actual result counts missing and wrongly credited payments) and register it in `tester/internal/scenario/scenario.go`
- [X] T039 [US4] Add the `burst` scenario to Usage and Sample output in `README.md`

## Phase 7: Polish

- [X] T040 Run `quickstart.md` section 3: ten full runs without resetting data, all four PASS, each under 30 seconds (SC-001, SC-003 to SC-005); also confirm that `duplicate` fails with protection off
- [X] T041 From a fresh clone, follow only `README.md` and time setup plus demo (SC-002, under 10 minutes); fix unclear steps in `README.md`
- [X] T042 Check the repository, tester output and receiver logs for the secret and signatures (SC-007), and complete the "AI mistakes" section of `README.md`
- [X] T043 Run every suite in `plan.md` "Test commands" and confirm the CI run on GitHub is green (needs a push, which the user must ask for)
- [X] T044 Propose filling the two TODOs (test commands, service boundaries) in `.specify/memory/constitution.md` through `/speckit-constitution`, for maintainer approval

## Dependencies & Execution Order

```text
Setup → Foundational → US1 (MVP) → US2 → US3 → US4 → Polish
```

- US2, US3 and US4 each depend only on US1. They could be built in any order, but they edit the same files (`fake_test.go`, `scenario.go`, `README.md`), so do them one at a time.
- Within Foundational: T008 needs T007; T010 needs T008; T013 needs T012.
- Within US1: tests T015 to T020, then T021 to T023, T024, T025; T026 then T027; then T028 to T030. The receiver and tester tracks do not depend on each other until T028.

## Parallel Examples

**US1**: T015 to T020 are six test files and can be written together. Then T021, T022 and T023 together.

**Setup**: T001 to T006 together. **Foundational**: T007 with T009; T011, T012 and T014.

**US2, US3, US4**: no parallel tasks inside a story; each is test, then scenario, then README.

## Implementation Strategy

1. **MVP**: Phases 1 to 3, then stop and check the PASS and FAIL demo.
2. **Then** add one story at a time, running all tests after each.
3. **Finish** with Phase 7.

Commit after each phase or logical group, when asked.
