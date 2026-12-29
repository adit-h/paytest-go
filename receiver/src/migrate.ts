import { readFile } from 'node:fs/promises';
import path from 'node:path';
import { Client } from 'pg';
import { DEFAULT_DATABASE_URL } from './config';

export type Direction = 'up' | 'down';

/** Runs migration 001 in the given schema, or in the default one. */
export async function migrate(databaseUrl: string, direction: Direction, schema?: string): Promise<void> {
  const file = path.join(__dirname, '..', 'migrations', `001_init.${direction}.sql`);
  const sql = await readFile(file, 'utf8');
  const client = new Client({
    connectionString: databaseUrl,
    connectionTimeoutMillis: 5000,
    options: schema ? `-c search_path=${schema}` : undefined,
  });
  await client.connect();
  try {
    // A multi-statement query runs as one transaction.
    await client.query(sql);
  } finally {
    await client.end();
  }
}

async function main(): Promise<void> {
  const direction = process.argv[2];
  if (direction !== 'up' && direction !== 'down') {
    console.error('usage: migrate up|down');
    process.exitCode = 2;
    return;
  }
  await migrate(process.env.DATABASE_URL || DEFAULT_DATABASE_URL, direction);
  console.log(`migration ${direction} applied`);
}

if (require.main === module) {
  main().catch((error: Error & { code?: string }) => {
    console.error(`migration failed: ${error.message || error.code}`);
    process.exitCode = 1;
  });
}
