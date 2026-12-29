import { Pool } from 'pg';
import { buildApp } from './app';
import { loadConfig } from './config';

async function main(): Promise<void> {
  const config = loadConfig(process.env);
  const pool = new Pool({ connectionString: config.databaseUrl, connectionTimeoutMillis: 5000 });
  // An idle connection lost in a database outage must not end the process.
  pool.on('error', (error) => console.error(`database connection lost: ${error.message}`));

  try {
    await pool.query('SELECT 1 FROM events, payments LIMIT 0');
  } catch (error) {
    await pool.end();
    const { message, code } = error as Error & { code?: string };
    throw new Error(
      `cannot reach the database or its tables: ${message || code}\n` +
        'Start it with "docker compose up -d --wait", then run "npm run migrate".',
    );
  }

  const app = buildApp({
    secret: config.webhookSecret,
    pool,
    disableDuplicateProtection: config.disableDuplicateProtection,
  });
  if (config.disableDuplicateProtection) {
    console.warn('WARNING: duplicate protection is DISABLED. Redelivered events are credited again.');
  }
  const address = await app.listen({ host: config.host, port: config.port });
  console.log(`receiver listening on ${address}`);

  const stop = async () => {
    await app.close();
    await pool.end();
  };
  process.once('SIGINT', stop);
  process.once('SIGTERM', stop);
}

main().catch((error: Error) => {
  console.error(error.message);
  process.exitCode = 1;
});
