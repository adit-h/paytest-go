import { createHmac, timingSafeEqual } from 'node:crypto';

/** Checks a hex HMAC-SHA256 of the raw body. Safe for any header value. */
export function verifySignature(rawBody: Buffer, header: unknown, secret: string): boolean {
  if (typeof header !== 'string' || !/^[0-9a-f]{64}$/i.test(header)) {
    return false;
  }
  const expected = createHmac('sha256', secret).update(rawBody).digest();
  return timingSafeEqual(Buffer.from(header, 'hex'), expected);
}
