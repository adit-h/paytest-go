# Quickstart: validating the feature

These commands describe the finished feature; they work once it is implemented.

## Prerequisites

Go 1.27, Node.js 24.9 or later, Docker with Compose.

## Setup

From the repository root:

```bash
docker compose up -d --wait
cd receiver && npm ci && npm run migrate
```

Set the same secret in both terminals. Use any made-up value.

```powershell
$env:WEBHOOK_SECRET = "local-demo-value"      # PowerShell
```

```bash
export WEBHOOK_SECRET="local-demo-value"      # bash
```

## 1. PASS demo

Terminal 1:

```bash
cd receiver && npm start
```

Terminal 2:

```bash
cd tester
go build -o paytest.exe ./cmd/paytest         # macOS/Linux: -o paytest
./paytest.exe -scenario duplicate
```

Expect `PASS duplicate` and exit code 0 (`$LASTEXITCODE` in PowerShell, `$?` in bash).

## 2. FAIL demo

Restart the receiver with the demo setting, then run the tester again.

```powershell
$env:DISABLE_DUPLICATE_PROTECTION = "true"; npm start
```

```bash
DISABLE_DUPLICATE_PROTECTION=true npm start
```

Expect a startup warning, `FAIL duplicate` with a credited total higher than expected, and exit code 1. Afterwards, clear the variable and restart.

## 3. Full run (after P4)

`./paytest.exe` with protection on: four PASS results, exit code 0, under 30 seconds. Run it ten times without resetting data for the same results.

## 4. Could not run

| Try | Expect |
|-----|--------|
| Stop the receiver, run the tester | Unreachable message, exit 2 |
| Change the tester's secret | "secret may be wrong", exit 2 |
| Unset `WEBHOOK_SECRET` | Variable named, exit 2 |

## 5. Automated tests

```bash
cd tester && go test ./...
cd receiver && npm test
```

See [plan.md](./plan.md#test-commands) for what CI adds.

## Cleanup

```bash
docker compose down        # add -v to delete the stored data
```
