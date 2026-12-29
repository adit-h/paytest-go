# Data Model: Payment Webhook Stress Tester

## Table `events` (processed event records)

| Column        | Type          | Rule                                   |
|---------------|---------------|----------------------------------------|
| `event_id`    | `text`        | Primary key, 1 to 255 characters       |
| `payment_id`  | `text`        | Not null                               |
| `status`      | `text`        | `pending`, `paid` or `failed`          |
| `amount`      | `bigint`      | Greater than 0                         |
| `currency`    | `text`        | Three uppercase letters                |
| `occurred_at` | `timestamptz` | Not null                               |
| `received_at` | `timestamptz` | Not null, defaults to now              |

## Table `payments`

| Column           | Type     | Rule                              |
|------------------|----------|-----------------------------------|
| `payment_id`     | `text`   | Primary key, 1 to 255 characters  |
| `status`         | `text`   | `pending`, `paid` or `failed`     |
| `total_credited` | `bigint` | Not null, 0 or more               |

Many events refer to one payment. There is no foreign key, because the event is written first.

## Validation

As in [contracts/http-api.md](./contracts/http-api.md). In addition, `amount` must be an integer no larger than 9007199254740991, and text fields must not contain the NUL character (PostgreSQL cannot store it).

## State transitions

| Current         | Event     | New status | Credited      |
|-----------------|-----------|------------|---------------|
| none            | `pending` | `pending`  | 0             |
| none            | `paid`    | `paid`     | `amount`      |
| none            | `failed`  | `failed`   | 0             |
| `pending`       | `pending` | `pending`  | 0             |
| `pending`       | `paid`    | `paid`     | adds `amount` |
| `pending`       | `failed`  | `failed`   | 0             |
| `paid`/`failed` | any       | unchanged  | unchanged     |

With duplicate protection off, one row differs: `paid` + `paid` adds `amount` again.

## Processing one event

In one transaction:

1. Insert into `events`, doing nothing if `event_id` exists.
2. If nothing was inserted, compare the stored fields with the new ones: same means `duplicate` (200), different means `conflict` (409). Stop.
3. Upsert the payment, updating only if its status is `pending`. No row changed means `ignored` (200); otherwise `accepted` (200).

Any error rolls back both writes (500). `occurred_at` is compared as a point in time, to microsecond precision.

## Migration 001 and its rollback plan

- **Up** (`001_init.up.sql`): creates `events` and `payments`.
- **Down** (`001_init.down.sql`): drops both tables, returning to an empty schema. Run with `npm run migrate:down`.
- **Data lost**: all payments and event records. They are invented test data.
- **Restoring it, if wanted**: before rolling back, run
  `docker compose exec -T db pg_dump -U paytest --data-only paytest > backup.sql`;
  after migrating up again, load it with
  `docker compose exec -T db psql -U paytest paytest < backup.sql` (in PowerShell, use `cmd /c` for the redirection).
- **Order**: stop the receiver before rolling back.
