import type { Pool, PoolClient } from 'pg';
import type { PaymentEvent } from './schema';

export type Outcome = 'accepted' | 'duplicate' | 'ignored' | 'conflict';

export interface Payment {
  payment_id: string;
  status: string;
  total_credited: number;
}

/**
 * Processes one event in one transaction (data-model.md, "Processing one event").
 * Any error rolls back every write.
 */
export async function processEvent(
  pool: Pool,
  event: PaymentEvent,
  disableDuplicateProtection: boolean,
): Promise<Outcome> {
  const client = await pool.connect();
  // A lost connection also rejects the running query. Without a listener the extra
  // 'error' event would end the process.
  const ignore = () => {};
  client.on('error', ignore);
  let broken = false;
  try {
    await client.query('BEGIN');
    const outcome = await apply(client, event, disableDuplicateProtection);
    await client.query('COMMIT');
    return outcome;
  } catch (error) {
    await client.query('ROLLBACK').catch(() => {
      broken = true;
    });
    throw error;
  } finally {
    client.off('error', ignore);
    client.release(broken);
  }
}

async function apply(
  client: PoolClient,
  event: PaymentEvent,
  disableDuplicateProtection: boolean,
): Promise<Outcome> {
  const fields = [
    event.event_id,
    event.payment_id,
    event.status,
    event.amount,
    event.currency,
    event.occurred_at,
  ];

  // The demo setting skips the event check altogether (research.md R4).
  if (!disableDuplicateProtection) {
    // A concurrent insert of the same key waits here until the first transaction ends.
    const inserted = await client.query(
      `INSERT INTO events (event_id, payment_id, status, amount, currency, occurred_at)
       VALUES ($1, $2, $3, $4, $5, $6)
       ON CONFLICT (event_id) DO NOTHING`,
      fields,
    );
    if (inserted.rowCount === 0) {
      const stored = await client.query<{ same: boolean }>(
        `SELECT (payment_id = $2 AND status = $3 AND amount = $4::bigint AND currency = $5
                 AND occurred_at = $6::timestamptz) AS same
         FROM events WHERE event_id = $1`,
        fields,
      );
      return stored.rows[0].same ? 'duplicate' : 'conflict';
    }
  }

  // Only a pending payment may change. The demo setting also lets 'paid' credit again.
  const guard = disableDuplicateProtection
    ? `payments.status = 'pending' OR (payments.status = 'paid' AND EXCLUDED.status = 'paid')`
    : `payments.status = 'pending'`;
  const upserted = await client.query(
    `INSERT INTO payments (payment_id, status, total_credited)
     VALUES ($1, $2, $3)
     ON CONFLICT (payment_id) DO UPDATE
     SET status = EXCLUDED.status,
         total_credited = payments.total_credited + EXCLUDED.total_credited
     WHERE ${guard}`,
    [event.payment_id, event.status, event.status === 'paid' ? event.amount : 0],
  );
  return upserted.rowCount === 0 ? 'ignored' : 'accepted';
}

export async function readPayment(pool: Pool, paymentId: string): Promise<Payment | undefined> {
  // No stored ID contains NUL, and PostgreSQL rejects it as a parameter.
  if (paymentId.includes('\u0000')) {
    return undefined;
  }
  const result = await pool.query<{ payment_id: string; status: string; total_credited: string }>(
    'SELECT payment_id, status, total_credited FROM payments WHERE payment_id = $1',
    [paymentId],
  );
  const row = result.rows[0];
  // pg returns bigint as text.
  return row && { ...row, total_credited: Number(row.total_credited) };
}
