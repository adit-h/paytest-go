# Contract: Tester command line and configuration

## Tester

```text
paytest [-target URL] [-scenario NAME] [-timeout DURATION]
```

| Option      | Default                 | Meaning                                              |
|-------------|-------------------------|------------------------------------------------------|
| `-target`   | `http://127.0.0.1:8080` | Base URL of the receiver                             |
| `-scenario` | `all`                   | `all`, `duplicate`, `signature`, `out-of-order`, `burst` |
| `-timeout`  | `5s`                    | Limit for each request                               |

| Variable         | Required | Meaning                                  |
|------------------|----------|------------------------------------------|
| `WEBHOOK_SECRET` | Yes      | Shared secret. There is no option for it. |

| Exit code | Meaning |
|-----------|---------|
| 0 | All selected scenarios passed |
| 1 | At least one scenario failed |
| 2 | Could not run: bad option or configuration, unknown scenario, missing secret, or the pre-check did not get 200 |

Until a scenario is delivered, its name is reported as unknown.

**Output** (standard output; errors that stop the run go to standard error):

```text
FAIL  duplicate  (0.21s)
      expected: status 200 for every delivery; total_credited 1500
      actual:   status 200 for every delivery; total_credited 3000

0 passed, 1 failed
```

PASS results show the same four items.

## Receiver

| Variable                       | Default     | Meaning                          |
|--------------------------------|-------------|----------------------------------|
| `WEBHOOK_SECRET`               | none, required | Shared secret                 |
| `DATABASE_URL`                 | `postgres://paytest:paytest@127.0.0.1:5433/paytest` | Local database |
| `HOST`                         | `127.0.0.1` | Listen address                   |
| `PORT`                         | `8080`      | Listen port                      |
| `DISABLE_DUPLICATE_PROTECTION` | `false`     | Demo setting; only `true` or `false` |

The receiver does not start if the secret is missing, a value is invalid, or the database or its tables cannot be reached. It prints a warning at startup when duplicate protection is off.

**Log line**, one per webhook request:

```json
{"event_id":"evt_7K2Q...","payment_id":"pay_9M4X...","outcome":"accepted"}
```

Outcomes: `accepted`, `duplicate`, `ignored`, `conflict`, `invalid_payload`, `invalid_signature`, `error`. IDs that cannot be read are `unknown`; IDs from rejected requests are cut to 255 characters. Headers, bodies, secrets and signatures are never logged.
