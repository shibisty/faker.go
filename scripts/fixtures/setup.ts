// Vitest setup file used by export.sh: records every call made by faker.js'
// seeded tests (test/support/seeded-runs.ts) and writes them as fixtures for
// the Go port. Values are encoded as JSON with tagged objects for types JSON
// cannot express.
import { appendFileSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { afterAll } from 'vitest';

type Encoded = unknown;

function encode(v: unknown): Encoded {
  if (v === undefined) return { $undefined: true };
  if (v === null) return null;
  if (typeof v === 'bigint') return { $bigint: v.toString() };
  if (typeof v === 'number') {
    if (Number.isNaN(v)) return { $number: 'NaN' };
    if (!Number.isFinite(v)) return { $number: String(v) };
    return v;
  }
  if (typeof v === 'function') return { $function: true };
  if (v instanceof Date) return { $date: Number.isNaN(v.valueOf()) ? 'Invalid' : v.toISOString() };
  if (v instanceof RegExp) return { $regexp: v.source, flags: v.flags };
  if (Array.isArray(v)) return v.map(encode);
  if (typeof v === 'object') {
    const out: Record<string, Encoded> = {};
    for (const [k, x] of Object.entries(v as Record<string, unknown>)) out[k] = encode(x);
    return out;
  }
  return v;
}

interface Rec {
  module: string;
  method: string;
  seed: number;
  test: string;
  args: Encoded;
  results: Encoded[];
}

const records = new Map<string, Rec>();

(globalThis as Record<string, unknown>).__fakerGoEncode = encode;

(globalThis as Record<string, unknown>).__fakerGoRecord = (r: {
  module: string;
  method: string;
  seed: number;
  args: Encoded;
  value: unknown;
  test: string;
}) => {
  const key = `${r.module}|${r.test}|${r.seed}`;
  let rec = records.get(key);
  if (!rec) {
    rec = { module: r.module, method: r.method, seed: r.seed, test: r.test, args: r.args, results: [] };
    records.set(key, rec);
  }
  rec.results.push(encode(r.value));
};

afterAll(() => {
  const dir = process.env.FAKER_GO_FIXTURES;
  if (!dir || records.size === 0) return;
  mkdirSync(dir, { recursive: true });
  for (const rec of records.values()) {
    appendFileSync(join(dir, `${rec.module}.jsonl`), JSON.stringify(rec) + '\n');
  }
  records.clear();
});
