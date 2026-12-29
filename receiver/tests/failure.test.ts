import { Pool } from 'pg';
import { buildApp } from '../src/app';
import { createTestDb, getPayment, makeEvent, post, SECRET, type TestDb } from './helpers';

let db: TestDb;

beforeAll(async () => {
  db = await createTestDb();
});
afterAll(async () => {
  await db.drop();
});

test('a failed payment write leaves no event record and allows redelivery', async () => {
  const app = buildApp({ secret: SECRET, pool: db.pool, log: () => {} });
  await db.pool.query(`
    CREATE FUNCTION fail_write() RETURNS trigger LANGUAGE plpgsql
    AS $$ BEGIN RAISE EXCEPTION 'injected failure'; END $$;
    CREATE TRIGGER fail_write BEFORE INSERT OR UPDATE ON payments
    FOR EACH ROW EXECUTE FUNCTION fail_write();
  `);
  const event = makeEvent();

  const failed = await post(app, event);
  expect(failed.statusCode).toBe(500);
  expect(failed.json()).toEqual({ error: 'internal' });
  const stored = await db.pool.query('SELECT 1 FROM events WHERE event_id = $1', [event.event_id]);
  expect(stored.rowCount).toBe(0);

  await db.pool.query('DROP TRIGGER fail_write ON payments');
  expect((await post(app, event)).json()).toEqual({ outcome: 'accepted' });
  expect((await getPayment(app, event.payment_id)).body).toMatchObject({ total_credited: 1500 });
  await app.close();
});

test('an unreachable database gives 500', async () => {
  const pool = new Pool({ connectionString: 'postgres://paytest:paytest@127.0.0.1:1/paytest' });
  const lines: string[] = [];
  const app = buildApp({ secret: SECRET, pool, log: (line) => lines.push(line) });

  expect((await post(app, makeEvent())).statusCode).toBe(500);
  expect((await getPayment(app, 'pay_1')).code).toBe(500);
  expect(lines).toHaveLength(1);
  expect(JSON.parse(lines[0])).toMatchObject({ outcome: 'error' });

  await app.close();
  await pool.end();
});
