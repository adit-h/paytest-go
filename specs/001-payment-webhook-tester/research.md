# Research: Payment Webhook Stress Tester

Versions were checked against the official release feeds and package registry on 2026-12-29.

## R1. Versions

- **Decision**: Go 1.27 (latest stable 1.27.5); Node 24 and 26; Fastify 5.12, Zod 4.6, `pg` 8.23, Jest 30, `ts-jest` 29.4, TypeScript 6.0; PostgreSQL 18; `actions/checkout@v7`, `setup-go@v7`, `setup-node@v7`.
- **Rationale**: Node 26 is the newest LTS and Node 24 is still maintained until April 2028. `ts-jest` requires TypeScript below 7.
- **Alternatives**: TypeScript 7 with a different Jest transformer that skips type checking: one more moving part for no gain here. PostgreSQL 19: only just released.

## R2. Preventing double processing under concurrency

- **Decision**: One transaction per event at the default isolation level. First `INSERT ... ON CONFLICT DO NOTHING` on the event's primary key, then one upsert on the payment with a `WHERE` guard on its status.
- **Rationale**: PostgreSQL makes a second insert of the same key wait for the first transaction, so concurrent duplicates cannot both pass. The guarded upsert locks the payment row, so different events for one payment cannot both credit it.
- **Alternatives**: Read then write in application code (races); serializable isolation (needs retries); an in-process lock (fails with more than one receiver process).

## R3. Signature over the raw body

- **Decision**: Replace Fastify's content type parsers with one that keeps the body as a `Buffer`. Verify with HMAC-SHA256 and `timingSafeEqual`, then parse JSON, then validate with Zod.
- **Rationale**: Re-serialized JSON would not match the signed bytes, and the order gives 401 for a request that is both unsigned and invalid.
- **Alternatives**: A raw-body plugin: an extra dependency for a few lines.

## R4. Demo setting

- **Decision**: `DISABLE_DUPLICATE_PROTECTION=true` skips the event check and lets a `paid` event credit an already `paid` payment.
- **Rationale**: Turning off only the event check would still leave the status guard, and the duplicate scenario would pass. Keeping the change this narrow leaves the other final-status rules in force.
- **Alternatives**: A separate code path for demo mode: it could drift from the real one.

## R5. Testing each scenario's PASS and FAIL

- **Decision**: A small in-memory receiver inside the Go tests, with one switch per fault: no duplicate protection, accepts bad signatures, overwrites final status, loses an update.
- **Rationale**: Every FAIL path can be produced on demand, quickly and without Node or Docker. The `e2e` CI job checks the real receiver.
- **Alternatives**: Adding fault switches to the real receiver: the spec asks for only one, and faults would ship in the product.

## R6. Testing "no partial update"

- **Decision**: A Jest test adds a temporary database trigger that raises an error on the payment write, expects 500, then checks that no event record remains and that redelivery succeeds.
- **Rationale**: Tests the real transaction without a test hook in receiver code.

## R7. Database for Jest and migrations

- **Decision**: Each test file creates its own PostgreSQL schema, migrates it and drops it afterwards. Migrations are plain SQL files run by a short script.
- **Rationale**: Tests never touch demo data, and the rollback script is exercised on every run.
- **Alternatives**: A migration library (not needed for one migration); Compose init scripts (run only on an empty volume and have no rollback).

## R8. Ports and addresses

- **Decision**: PostgreSQL on host port 5433; receiver on `127.0.0.1:8080`; the tester targets `http://127.0.0.1:8080`.
- **Rationale**: Port 5432 is often taken by a local install. The state read has no authentication, so nothing listens beyond the local machine. A numeric address avoids `localhost` resolving to IPv6 first.

## R9. Unique IDs per run

- **Decision**: `crypto/rand.Text()` with an `evt_` or `pay_` prefix.
- **Rationale**: Standard library, no collisions across runs.
