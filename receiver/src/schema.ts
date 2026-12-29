import { z } from 'zod';

export const MAX_ID_LENGTH = 255;

// PostgreSQL cannot store the NUL character.
const id = z
  .string()
  .min(1)
  .max(MAX_ID_LENGTH)
  .refine((value) => !value.includes('\u0000'));

// The extra limits keep out values that are valid ISO 8601 text but that PostgreSQL
// refuses, which would turn a bad request into a 500: year 0, offsets beyond 15 hours
// and very long fractions.
const occurredAt = z.iso
  .datetime({ offset: true })
  .max(64)
  .refine((value) => !value.startsWith('0000') && !/[+-](1[6-9]|2\d):?\d\d$/.test(value));

export const eventSchema = z.object({
  event_id: id,
  payment_id: id,
  status: z.enum(['pending', 'paid', 'failed']),
  // z.int() stops at 9007199254740991, the largest exact integer.
  amount: z.int().positive(),
  currency: z.string().regex(/^[A-Z]{3}$/),
  occurred_at: occurredAt,
});

export type PaymentEvent = z.infer<typeof eventSchema>;
