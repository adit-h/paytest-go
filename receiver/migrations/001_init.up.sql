CREATE TABLE IF NOT EXISTS events (
  event_id    text PRIMARY KEY CHECK (char_length(event_id) BETWEEN 1 AND 255),
  payment_id  text NOT NULL CHECK (char_length(payment_id) BETWEEN 1 AND 255),
  status      text NOT NULL CHECK (status IN ('pending', 'paid', 'failed')),
  amount      bigint NOT NULL CHECK (amount > 0),
  currency    text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
  occurred_at timestamptz NOT NULL,
  received_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS payments (
  payment_id     text PRIMARY KEY CHECK (char_length(payment_id) BETWEEN 1 AND 255),
  status         text NOT NULL CHECK (status IN ('pending', 'paid', 'failed')),
  total_credited bigint NOT NULL CHECK (total_credited >= 0)
);
