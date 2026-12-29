# paytest-go

A small webhook stress tester written in Go.

## Purpose

Payment providers can deliver the same webhook twice, out of order or all at once, and anyone can
send a forged one. This project checks that a payment webhook endpoint copes with that.

- **Tester** (`tester/`, Go): a fake payment provider. It sends events, reads the resulting payment
  state and reports PASS or FAIL.
- **Receiver** (`receiver/`, TypeScript and PostgreSQL): a minimal endpoint to test against.

Everything runs locally with invented data. No real payment provider or money is involved.

## Setup

You need Go 1.27, Node.js 24.9 or later, and Docker with Compose.

From the repository root, start PostgreSQL (on `127.0.0.1:5433`) and create the tables:

```bash
docker compose up -d --wait
cd receiver
npm ci
npm run migrate
cd ..
```

The tester and the receiver share a secret through the `WEBHOOK_SECRET` environment variable. Use
any made-up value, and set the same one in **both terminals**:

```powershell
$env:WEBHOOK_SECRET = "local-demo-value"      # PowerShell
```

```bash
export WEBHOOK_SECRET="local-demo-value"      # bash
```

[.env.example](.env.example) lists all settings. The programs do not load `.env` files.

## Usage

**Terminal 1**, start the receiver:

```bash
cd receiver
npm start
```

**Terminal 2**, build and run the tester:

```powershell
cd tester                                     # PowerShell (Windows)
go build -o paytest.exe ./cmd/paytest
./paytest.exe
```

```bash
cd tester                                     # bash (macOS, Linux)
go build -o paytest ./cmd/paytest
./paytest
```

Build the program rather than using `go run`, which turns every failing exit code into 1.

| Option      | Default                 | Meaning                                                   |
|-------------|-------------------------|-----------------------------------------------------------|
| `-scenario` | `all`                   | `all`, `duplicate`, `signature`, `out-of-order` or `burst` |
| `-target`   | `http://127.0.0.1:8080` | Base URL of the receiver                                  |
| `-timeout`  | `5s`                    | Limit for each request; there are no retries              |

| Scenario       | What it checks |
|----------------|----------------|
| `duplicate`    | A redelivered event, and 10 identical events at once, are each credited once |
| `signature`    | A wrong secret, a missing signature and a changed body get 401 and create nothing |
| `out-of-order` | A `pending` or `failed` event after `paid` changes nothing |
| `burst`        | 50 different events at once are each credited once |

| Exit code | Meaning |
|-----------|---------|
| 0 | All selected scenarios passed |
| 1 | At least one scenario failed |
| 2 | Could not run: bad option, missing or wrong secret, or unreachable target |

The exit code is in `$LASTEXITCODE` (PowerShell) or `$?` (bash).

### See a failure

Stop the receiver (Ctrl+C) and start it with duplicate protection turned off:

```powershell
$env:DISABLE_DUPLICATE_PROTECTION = "true"; npm start      # PowerShell
```

```bash
DISABLE_DUPLICATE_PROTECTION=true npm start                # bash
```

It warns at startup, and the `duplicate` scenario now fails. In PowerShell the variable stays set,
so afterwards run `Remove-Item Env:DISABLE_DUPLICATE_PROTECTION` and restart the receiver.

### Test your own endpoint

Point `-target` at any endpoint that follows the [HTTP contract](specs/001-payment-webhook-tester/contracts/http-api.md),
including the `GET /payments/{payment_id}` state read. Use test data only: the tester creates
payments.

### Clean up

```bash
docker compose down        # add -v to delete the stored data
```

## Sample output

All scenarios against the receiver:

```text
PASS  duplicate  (0.10s)
      expected: status 200 for every delivery; total_credited 1500 after a redelivery and total_credited 1500 after 10 identical sends at once
      actual:   status 200 for every delivery; total_credited 1500 after a redelivery and total_credited 1500 after 10 identical sends at once
PASS  signature  (0.02s)
      expected: wrong secret: status 401, no payment; no signature: status 401, no payment; changed body: status 401, no payment
      actual:   wrong secret: status 401, no payment; no signature: status 401, no payment; changed body: status 401, no payment
PASS  out-of-order  (0.10s)
      expected: late pending: status 200 for every delivery, total_credited 1500; late failed: status 200 for every delivery, total_credited 1500
      actual:   late pending: status 200 for every delivery, total_credited 1500; late failed: status 200 for every delivery, total_credited 1500
PASS  burst  (0.34s)
      expected: status 200 for every delivery; 0 missing and 0 wrongly credited of 50 payments
      actual:   status 200 for every delivery; 0 missing and 0 wrongly credited of 50 payments

4 passed, 0 failed
```

`-scenario duplicate` with duplicate protection turned off:

```text
FAIL  duplicate  (0.28s)
      expected: status 200 for every delivery; total_credited 1500 after a redelivery and total_credited 1500 after 10 identical sends at once
      actual:   status 200 for every delivery; total_credited 3000 after a redelivery and total_credited 15000 after 10 identical sends at once

0 passed, 1 failed
```

## Tests

| Suite          | Command                              | Needs |
|----------------|--------------------------------------|-------|
| Tester         | `cd tester && go test ./...`         | Go |
| Receiver       | `cd receiver && npm test`            | PostgreSQL running |
| Receiver types | `cd receiver && npm run typecheck`   | Node.js |

In Windows PowerShell, run the two parts of each command one after the other instead of using `&&`.
The receiver tests use a temporary database schema and leave demo data alone.
[CI](.github/workflows/ci.yml) also runs `go test -race` and an end-to-end PASS and FAIL check.
To undo the database migration, run `npm run migrate:down` in `receiver/`; this deletes all stored
payments (see the [rollback plan](specs/001-payment-webhook-tester/data-model.md#migration-001-and-its-rollback-plan)).

## AI mistakes

Each entry records what was wrong, how it was caught and the fix.

- **The planned test tools did not work together.** The plan paired Jest with Fastify without
  checking that they load each other: a dependency of Fastify's request injector (`cookie` 2) ships
  only as ES modules, so most receiver tests failed with "Must use import to load ES Module".
  Caught on the first test run after implementing the receiver. Fix: `npm test` starts Jest with
  `--experimental-vm-modules`, and the minimum Node version is now 24.9.
- **A test that never finished.** In the timeout test for the `duplicate` scenario, the blocked
  handler was released by a cleanup that ran after the one closing the server, and closing waits for
  handlers. Caught when `go test` hung until it was stopped. Fix: the handler returns by itself
  after a short sleep.
- **README steps that did not follow on.** Setup left the reader inside `receiver/`, so the next
  step's `cd receiver` failed. Caught by reading the steps in order while testing them from a clean
  copy. Fix: Setup ends with `cd ..`.
- **A command that waited forever.** A script for writing three scenarios began with a stray
  `cat > /dev/null`, which waits for input, so nothing after it ran. Caught when the step timed out
  with no files written. Fix: removed the line and wrote the files one at a time.
