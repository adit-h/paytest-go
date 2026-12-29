import { createHmac, randomBytes } from 'node:crypto';
import type { FastifyInstance } from 'fastify';
import { Client, Pool } from 'pg';
import { DEFAULT_DATABASE_URL } from '../src/config';
import { migrate } from '../src/migrate';

export const SECRET = 'test-only-secret';
export const DATABASE_URL = process.env.DATABASE_URL || DEFAULT_DATABASE_URL;

export interface TestDb {
  schema: string;
  pool: Pool;
  drop: () => Promise<void>;
}

async function admin(sql: string): Promise<void> {
  const client = new Client({ connectionString: DATABASE_URL });
  await client.connect();
  try {
    await client.query(sql);
  } finally {
    await client.end();
  }
}

/** A migrated schema of its own, so test files never share data or touch demo data. */
export async function createTestDb(): Promise<TestDb> {
  const schema = `test_${randomBytes(8).toString('hex')}`;
  await admin(`CREATE SCHEMA ${schema}`);
  await migrate(DATABASE_URL, 'up', schema);
  const pool = new Pool({ connectionString: DATABASE_URL, options: `-c search_path=${schema}` });
  return {
    schema,
    pool,
    drop: async () => {
      await pool.end();
      await migrate(DATABASE_URL, 'down', schema);
      await admin(`DROP SCHEMA ${schema} CASCADE`);
    },
  };
}

export function sign(body: string | Buffer, secret: string = SECRET): string {
  return createHmac('sha256', secret).update(body).digest('hex');
}

export interface TestEvent {
  event_id: string;
  payment_id: string;
  status: string;
  amount: number;
  currency: string;
  occurred_at: string;
}

export function makeEvent(changes: Partial<TestEvent> = {}): TestEvent {
  return {
    event_id: `evt_${randomBytes(8).toString('hex')}`,
    payment_id: `pay_${randomBytes(8).toString('hex')}`,
    status: 'paid',
    amount: 1500,
    currency: 'USD',
    occurred_at: '2026-12-29T10:15:00Z',
    ...changes,
  };
}

/** Posts a body exactly as given. `signature: null` sends no X-Signature header. */
export function post(app: FastifyInstance, body: string | object, signature?: string | null) {
  const payload = typeof body === 'string' ? body : JSON.stringify(body);
  const header = signature === undefined ? sign(payload) : signature;
  return app.inject({
    method: 'POST',
    url: '/webhooks/payment',
    headers: { 'content-type': 'application/json', ...(header === null ? {} : { 'x-signature': header }) },
    payload,
  });
}

export async function getPayment(app: FastifyInstance, paymentId: string) {
  const response = await app.inject({ method: 'GET', url: `/payments/${encodeURIComponent(paymentId)}` });
  return { code: response.statusCode, body: response.json() };
}
