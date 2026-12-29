export const DEFAULT_DATABASE_URL = 'postgres://paytest:paytest@127.0.0.1:5433/paytest';

export interface Config {
  webhookSecret: string;
  databaseUrl: string;
  host: string;
  port: number;
  disableDuplicateProtection: boolean;
}

/** Messages name the variable and never include its value: it may be a secret. */
export class ConfigError extends Error {}

export function loadConfig(env: Record<string, string | undefined>): Config {
  const webhookSecret = env.WEBHOOK_SECRET;
  if (!webhookSecret) {
    throw new ConfigError('WEBHOOK_SECRET is missing or empty');
  }

  const databaseUrl = env.DATABASE_URL || DEFAULT_DATABASE_URL;
  if (!/^postgres(ql)?:\/\//.test(databaseUrl)) {
    throw new ConfigError('DATABASE_URL must start with postgres:// or postgresql://');
  }

  const portText = env.PORT || '8080';
  const port = Number(portText);
  if (!/^\d+$/.test(portText) || port < 1 || port > 65535) {
    throw new ConfigError('PORT must be a number from 1 to 65535');
  }

  const flag = env.DISABLE_DUPLICATE_PROTECTION || 'false';
  if (flag !== 'true' && flag !== 'false') {
    throw new ConfigError('DISABLE_DUPLICATE_PROTECTION must be true or false');
  }

  return {
    webhookSecret,
    databaseUrl,
    host: env.HOST || '127.0.0.1',
    port,
    disableDuplicateProtection: flag === 'true',
  };
}
