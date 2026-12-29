import fastify, { type FastifyError, type FastifyInstance, type FastifyRequest } from 'fastify';
import type { Pool } from 'pg';
import { eventSchema, MAX_ID_LENGTH } from './schema';
import { verifySignature } from './signature';
import { type Outcome, processEvent, readPayment } from './store';

export interface AppOptions {
  secret: string;
  pool: Pool;
  disableDuplicateProtection?: boolean;
  log?: (line: string) => void;
}

type LogOutcome = Outcome | 'invalid_payload' | 'invalid_signature' | 'error';

const WEBHOOK_PATH = '/webhooks/payment';

function parseJson(raw: Buffer): unknown {
  try {
    return JSON.parse(new TextDecoder('utf-8', { fatal: true }).decode(raw));
  } catch {
    return undefined;
  }
}

function readableId(payload: unknown, name: 'event_id' | 'payment_id'): string {
  const value = (payload as Record<string, unknown> | null | undefined)?.[name];
  return typeof value === 'string' && value !== '' ? value.slice(0, MAX_ID_LENGTH) : 'unknown';
}

export function buildApp(options: AppOptions): FastifyInstance {
  const { secret, pool, disableDuplicateProtection = false, log = console.log } = options;
  const app = fastify({
    bodyLimit: 16 * 1024,
    // The default of 100 would turn long payment IDs into 404s. Each character
    // can take up to 12 once percent-encoded.
    routerOptions: { maxParamLength: MAX_ID_LENGTH * 12 },
  });

  // The signature covers the exact bytes sent, so every body stays a Buffer (research.md R3).
  app.removeAllContentTypeParsers();
  app.addContentTypeParser('*', { parseAs: 'buffer' }, (_request, body, done) => done(null, body));
  // An unparseable Content-Type header would otherwise be refused with 415.
  app.addHook('onRequest', async (request) => {
    request.headers['content-type'] = 'application/octet-stream';
  });

  const logLine = (payload: unknown, outcome: LogOutcome) =>
    log(
      JSON.stringify({
        event_id: readableId(payload, 'event_id'),
        payment_id: readableId(payload, 'payment_id'),
        outcome,
      }),
    );

  const rawBody = (request: FastifyRequest) =>
    Buffer.isBuffer(request.body) ? request.body : Buffer.alloc(0);

  app.post(WEBHOOK_PATH, async (request, reply) => {
    const raw = rawBody(request);
    const payload = parseJson(raw);

    if (!verifySignature(raw, request.headers['x-signature'], secret)) {
      logLine(payload, 'invalid_signature');
      return reply.code(401).send({ error: 'invalid_signature' });
    }
    const parsed = eventSchema.safeParse(payload);
    if (!parsed.success) {
      logLine(payload, 'invalid_payload');
      return reply.code(400).send({ error: 'invalid_payload' });
    }

    const outcome = await processEvent(pool, parsed.data, disableDuplicateProtection);
    logLine(payload, outcome);
    if (outcome === 'conflict') {
      return reply.code(409).send({ error: 'event_conflict' });
    }
    return { outcome };
  });

  app.get<{ Params: { paymentId: string } }>('/payments/:paymentId', async (request, reply) => {
    const payment = await readPayment(pool, request.params.paymentId);
    return payment ?? reply.code(404).send({ error: 'not_found' });
  });

  app.setErrorHandler((error: FastifyError, request, reply) => {
    // Errors raised while reading the request, such as a body over the limit.
    const badRequest = (error.statusCode ?? 500) < 500;
    if (request.routeOptions.url === WEBHOOK_PATH) {
      logLine(parseJson(rawBody(request)), badRequest ? 'invalid_payload' : 'error');
    }
    return reply
      .code(badRequest ? 400 : 500)
      .send({ error: badRequest ? 'invalid_payload' : 'internal' });
  });

  return app;
}
