import type { FastifyInstance } from 'fastify';
import { buildApp } from '../src/app';
import { createTestDb, getPayment, makeEvent, post, SECRET, type TestDb, type TestEvent } from './helpers';

let db: TestDb;
let app: FastifyInstance;

const build = () => buildApp({ secret: SECRET, pool: db.pool, log: () => {} });

beforeAll(async () => {
  db = await createTestDb();
  app = build();
});
afterAll(async () => {
  await app.close();
  await db.drop();
});

async function send(event: TestEvent) {
  const response = await post(app, event);
  return { code: response.statusCode, body: response.json() };
}

const state = async (paymentId: string) => (await getPayment(app, paymentId)).body;

describe('state transitions', () => {
  test.each([
    ['pending', 'pending', 0],
    ['paid', 'paid', 1500],
    ['failed', 'failed', 0],
  ])('a new %s event gives status %s and total %i', async (status, expected, total) => {
    const event = makeEvent({ status });
    expect(await send(event)).toEqual({ code: 200, body: { outcome: 'accepted' } });
    expect(await state(event.payment_id)).toEqual({
      payment_id: event.payment_id,
      status: expected,
      total_credited: total,
    });
  });

  test.each([
    ['pending', 'pending', 0],
    ['paid', 'paid', 1500],
    ['failed', 'failed', 0],
  ])('pending then %s gives status %s and total %i', async (next, expected, total) => {
    const first = makeEvent({ status: 'pending' });
    await send(first);
    const second = makeEvent({ payment_id: first.payment_id, status: next });
    expect((await send(second)).body).toEqual({ outcome: 'accepted' });
    expect(await state(first.payment_id)).toMatchObject({ status: expected, total_credited: total });
  });

  // BR1 and BR3: final statuses never change and nothing more is credited.
  test.each(['paid', 'failed'])('%s is final', async (final) => {
    const first = makeEvent({ status: final });
    await send(first);
    const total = final === 'paid' ? 1500 : 0;
    for (const status of ['pending', 'paid', 'failed']) {
      const late = makeEvent({ payment_id: first.payment_id, status, occurred_at: '2020-01-01T00:00:00Z' });
      expect(await send(late)).toEqual({ code: 200, body: { outcome: 'ignored' } });
      expect(await state(first.payment_id)).toMatchObject({ status: final, total_credited: total });
    }
  });
});

describe('duplicates (BR2)', () => {
  test('a redelivered event is not credited twice', async () => {
    const event = makeEvent();
    await send(event);
    expect(await send(event)).toEqual({ code: 200, body: { outcome: 'duplicate' } });
    expect(await state(event.payment_id)).toMatchObject({ total_credited: 1500 });
  });

  test('10 identical events at once are credited once', async () => {
    const event = makeEvent();
    const results = await Promise.all(Array.from({ length: 10 }, () => send(event)));
    expect(results.map((r) => r.code)).toEqual(Array(10).fill(200));
    expect(results.filter((r) => r.body.outcome === 'accepted')).toHaveLength(1);
    expect(await state(event.payment_id)).toMatchObject({ total_credited: 1500 });
  });

  test('different paid events for one payment at once are credited once', async () => {
    const paymentId = makeEvent().payment_id;
    const results = await Promise.all(
      Array.from({ length: 10 }, () => send(makeEvent({ payment_id: paymentId }))),
    );
    expect(results.filter((r) => r.body.outcome === 'accepted')).toHaveLength(1);
    expect(await state(paymentId)).toMatchObject({ total_credited: 1500 });
  });

  test('the same instant written differently is a duplicate', async () => {
    const event = makeEvent({ occurred_at: '2026-12-29T10:15:00Z' });
    await send(event);
    const same = { ...event, occurred_at: '2026-12-29T12:15:00.000+02:00' };
    expect((await send(same)).body).toEqual({ outcome: 'duplicate' });
  });
});

describe('event_id reused with different content', () => {
  const changes: [string, Partial<TestEvent>][] = [
    ['payment_id', { payment_id: 'pay_other' }],
    ['status', { status: 'failed' }],
    ['amount', { amount: 9999 }],
    ['currency', { currency: 'EUR' }],
    ['occurred_at', { occurred_at: '2026-12-29T10:15:01Z' }],
  ];

  // The first event is paid, so the payment is already final.
  test.each(changes)('a changed %s gets 409 and changes nothing', async (_field, change) => {
    const event = makeEvent();
    await send(event);
    expect(await send({ ...event, ...change })).toEqual({ code: 409, body: { error: 'event_conflict' } });
    expect(await state(event.payment_id)).toMatchObject({ status: 'paid', total_credited: 1500 });
  });

  test('also when both arrive at once', async () => {
    const event = makeEvent();
    const results = await Promise.all([send(event), send({ ...event, amount: 9999 })]);
    expect(results.map((r) => r.code).sort()).toEqual([200, 409]);
    const winner = results[0].code === 200 ? 1500 : 9999;
    expect(await state(event.payment_id)).toMatchObject({ total_credited: winner });
  });
});

describe('stored state', () => {
  test('survives rebuilding the app', async () => {
    const event = makeEvent();
    await send(event);
    await app.close();
    app = build();
    expect((await send(event)).body).toEqual({ outcome: 'duplicate' });
    expect(await state(event.payment_id)).toMatchObject({ status: 'paid', total_credited: 1500 });
  });

  test('an unknown payment gets 404', async () => {
    expect(await getPayment(app, 'pay_unknown')).toEqual({ code: 404, body: { error: 'not_found' } });
    expect((await getPayment(app, 'pay_\u0000')).code).toBe(404);
  });

  test('a 255 character payment_id can be read back', async () => {
    const event = makeEvent({ payment_id: 'p'.repeat(255) });
    await send(event);
    expect((await getPayment(app, event.payment_id)).code).toBe(200);
  });
});
