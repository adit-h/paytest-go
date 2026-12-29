import type { FastifyInstance } from 'fastify';
import { buildApp } from '../src/app';
import { loadConfig } from '../src/config';
import { createTestDb, getPayment, makeEvent, post, SECRET, sign, type TestDb } from './helpers';

let db: TestDb;
let app: FastifyInstance;
let lines: string[] = [];

beforeAll(async () => {
  db = await createTestDb();
});
afterAll(async () => {
  await db.drop();
});
beforeEach(() => {
  lines = [];
});
afterEach(async () => {
  await app?.close();
});

const build = (disableDuplicateProtection = false) =>
  buildApp({ secret: SECRET, pool: db.pool, disableDuplicateProtection, log: (line) => lines.push(line) });

describe('duplicate protection off', () => {
  test('a redelivered paid event is credited again', async () => {
    app = build(true);
    const event = makeEvent();
    expect((await post(app, event)).statusCode).toBe(200);
    expect((await post(app, event)).statusCode).toBe(200);
    expect((await getPayment(app, event.payment_id)).body).toMatchObject({ total_credited: 3000 });
  });

  test('failed after paid still changes nothing', async () => {
    app = build(true);
    const paid = makeEvent();
    await post(app, paid);
    await post(app, makeEvent({ payment_id: paid.payment_id, status: 'failed' }));
    expect((await getPayment(app, paid.payment_id)).body).toMatchObject({
      status: 'paid',
      total_credited: 1500,
    });
  });
});

describe('configuration', () => {
  test('defaults', () => {
    expect(loadConfig({ WEBHOOK_SECRET: SECRET })).toMatchObject({
      host: '127.0.0.1',
      port: 8080,
      disableDuplicateProtection: false,
    });
  });

  test.each([undefined, ''])('refuses a secret of %p', (secret) => {
    expect(() => loadConfig({ WEBHOOK_SECRET: secret })).toThrow('WEBHOOK_SECRET');
  });

  test.each([
    ['DISABLE_DUPLICATE_PROTECTION', 'yes-please'],
    ['PORT', 'eighty'],
    ['PORT', '70000'],
    ['DATABASE_URL', 'mysql://user:hunter2@host/db'],
  ])('refuses a bad %s without printing the value', (name, value) => {
    const load = () => loadConfig({ WEBHOOK_SECRET: SECRET, [name]: value });
    expect(load).toThrow(name);
    expect(load).not.toThrow(value);
  });
});

describe('log lines', () => {
  test('carry the IDs and outcome, and no secret or signature', async () => {
    app = build();
    const event = makeEvent();
    const body = JSON.stringify(event);
    const ids = { event_id: event.event_id, payment_id: event.payment_id };

    await post(app, body);
    await post(app, body);
    await post(app, { ...event, amount: 1 });
    await post(app, body, sign(body, 'another-secret'));
    await post(app, { ...event, status: 'nope' });
    await post(app, { ...event, event_id: makeEvent().event_id, status: 'pending' });

    expect(lines.map((line) => JSON.parse(line))).toEqual([
      { ...ids, outcome: 'accepted' },
      { ...ids, outcome: 'duplicate' },
      { ...ids, outcome: 'conflict' },
      { ...ids, outcome: 'invalid_signature' },
      { ...ids, outcome: 'invalid_payload' },
      { ...ids, event_id: expect.any(String), outcome: 'ignored' },
    ]);
    expect(lines.join('\n')).not.toContain(SECRET);
    expect(lines.join('\n')).not.toMatch(/[0-9a-f]{64}/i);
  });

  test('mark unreadable IDs as unknown and cut long ones', async () => {
    app = build();
    await post(app, 'not json');
    await post(app, { event_id: 'e'.repeat(1000) }, null);

    expect(lines.map((line) => JSON.parse(line))).toEqual([
      { event_id: 'unknown', payment_id: 'unknown', outcome: 'invalid_payload' },
      { event_id: 'e'.repeat(255), payment_id: 'unknown', outcome: 'invalid_signature' },
    ]);
  });
});
