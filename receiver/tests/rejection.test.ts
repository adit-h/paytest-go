import type { FastifyInstance } from 'fastify';
import { buildApp } from '../src/app';
import { createTestDb, getPayment, makeEvent, post, SECRET, sign, type TestDb } from './helpers';

let db: TestDb;
let app: FastifyInstance;

beforeAll(async () => {
  db = await createTestDb();
  app = buildApp({ secret: SECRET, pool: db.pool, log: () => {} });
});
afterAll(async () => {
  await app.close();
  await db.drop();
});

async function rowCount(): Promise<number> {
  const result = await db.pool.query(
    'SELECT (SELECT count(*) FROM events) + (SELECT count(*) FROM payments) AS n',
  );
  return Number(result.rows[0].n);
}

async function expectRejected(body: string | object, signature: string | null | undefined, code: number) {
  const before = await rowCount();
  const response = await post(app, body, signature);
  expect(response.statusCode).toBe(code);
  expect(response.json()).toEqual({ error: code === 401 ? 'invalid_signature' : 'invalid_payload' });
  expect(await rowCount()).toBe(before);
}

describe('signature (BR4)', () => {
  const body = JSON.stringify(makeEvent());

  test.each([
    ['wrong secret', sign(body, 'another-secret')],
    ['missing', null],
    ['empty', ''],
    ['not hex', 'z'.repeat(64)],
    ['too short', sign(body).slice(0, 62)],
    ['with trailing text', `${sign(body)}00`],
  ])('%s gets 401', async (_name, signature) => {
    await expectRejected(body, signature, 401);
  });

  test('a body changed after signing gets 401', async () => {
    await expectRejected(body.replace('1500', '9500'), sign(body), 401);
  });

  test('uppercase hex is accepted', async () => {
    const event = JSON.stringify(makeEvent());
    expect((await post(app, event, sign(event).toUpperCase())).statusCode).toBe(200);
  });

  test('401 comes before 400', async () => {
    await expectRejected('not json', null, 401);
  });
});

describe('payload (BR5)', () => {
  test.each<[string, object]>([
    ['missing event_id', { event_id: undefined }],
    ['empty event_id', { event_id: '' }],
    ['numeric event_id', { event_id: 7 }],
    ['over-long event_id', { event_id: 'e'.repeat(256) }],
    ['NUL in event_id', { event_id: 'evt_\u0000' }],
    ['missing payment_id', { payment_id: undefined }],
    ['empty payment_id', { payment_id: '' }],
    ['over-long payment_id', { payment_id: 'p'.repeat(256) }],
    ['NUL in payment_id', { payment_id: 'pay_\u0000' }],
    ['unknown status', { status: 'refunded' }],
    ['zero amount', { amount: 0 }],
    ['negative amount', { amount: -1 }],
    ['fractional amount', { amount: 1.5 }],
    ['text amount', { amount: '1500' }],
    ['amount too large', { amount: 9007199254740992 }],
    ['lowercase currency', { currency: 'usd' }],
    ['long currency', { currency: 'USDT' }],
    ['date without time', { occurred_at: '2026-12-29' }],
    ['time without offset', { occurred_at: '2026-12-29T10:15:00' }],
    ['impossible date', { occurred_at: '2026-02-30T10:15:00Z' }],
    ['year zero', { occurred_at: '0000-01-01T00:00:00Z' }],
    ['impossible offset', { occurred_at: '2026-12-29T10:15:00+23:00' }],
    ['endless fraction', { occurred_at: `2026-12-29T10:15:00.${'1'.repeat(200)}Z` }],
  ])('%s gets 400', async (_name, change) => {
    await expectRejected({ ...makeEvent(), ...change }, undefined, 400);
  });

  test.each([
    ['non-JSON', 'not json'],
    ['an empty body', ''],
    ['a JSON array', '[]'],
    ['null', 'null'],
    ['a body over 16 KB', JSON.stringify({ ...makeEvent(), padding: 'x'.repeat(17000) })],
  ])('%s gets 400', async (_name, body) => {
    await expectRejected(body, undefined, 400);
  });

  test.each(['text/plain', 'application/octet-stream', 'nonsense'])(
    'the content type %s does not matter',
    async (contentType) => {
      const payload = JSON.stringify(makeEvent());
      const response = await app.inject({
        method: 'POST',
        url: '/webhooks/payment',
        headers: { 'content-type': contentType, 'x-signature': sign(payload) },
        payload,
      });
      expect(response.statusCode).toBe(200);
    },
  );

  test('unknown fields are ignored', async () => {
    const event = makeEvent();
    expect((await post(app, { ...event, extra: true })).statusCode).toBe(200);
    expect((await post(app, event)).json()).toEqual({ outcome: 'duplicate' });
  });

  test.each([
    ['400', (body: string) => post(app, body.replace('"paid"', '"nope"')), 400],
    ['401', (body: string) => post(app, body, null), 401],
  ])('an event_id rejected with %s can be used later', async (_name, reject, code) => {
    const event = makeEvent();
    const body = JSON.stringify(event);
    expect((await reject(body)).statusCode).toBe(code);
    expect((await post(app, body)).json()).toEqual({ outcome: 'accepted' });
    expect((await getPayment(app, event.payment_id)).body).toMatchObject({ total_credited: 1500 });
  });
});
