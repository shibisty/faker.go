// Writes testdata/locales.jsonl for faker.go: for every locale, a hash of
// its merged definitions (faker.rawDefinitions) and the result of
// helpers.fake('{{category.entry}}') with seed 42 for every plain list.
// Run by export.sh inside a faker.js checkout.
import { createHash } from 'node:crypto';
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { allFakers } from './src';

const goDir = process.argv[2];

function canonical(v: unknown): string {
  if (Array.isArray(v)) return `[${v.map(canonical).join(',')}]`;
  if (v !== null && typeof v === 'object') {
    const keys = Object.keys(v).sort();
    return `{${keys.map((k) => `${JSON.stringify(k)}:${canonical((v as Record<string, unknown>)[k])}`).join(',')}}`;
  }
  return JSON.stringify(v);
}

const lines: string[] = [];
for (const [code, faker] of Object.entries(allFakers).sort()) {
  const raw = faker.rawDefinitions as Record<string, Record<string, unknown>>;
  const hash = createHash('sha256').update(canonical(raw)).digest('hex');
  const picks: Record<string, string> = {};
  // Expressions whose path is also a faker method: helpers.fake resolves
  // both, so they match only once the method is ported.
  const methods: string[] = [];
  for (const category of Object.keys(raw).sort()) {
    for (const entry of Object.keys(raw[category] ?? {}).sort()) {
      const v = raw[category][entry];
      if (!Array.isArray(v) || v.length === 0) continue;
      if (!v.every((x) => typeof x === 'string' && !x.includes('{{'))) continue;
      const expr = `{{${category}.${entry}}}`;
      faker.seed(42);
      try {
        picks[expr] = faker.helpers.fake(expr);
        const mod = (faker as unknown as Record<string, Record<string, unknown>>)[category];
        if (typeof mod?.[entry] === 'function') methods.push(`${category}.${entry}`);
      } catch {
        // expressions that call unported methods are skipped
      }
    }
  }
  lines.push(JSON.stringify({ code, hash, picks, methods }));
}
writeFileSync(join(goDir, 'testdata', 'locales.jsonl'), lines.join('\n') + '\n');
console.log(`locale fixtures for ${lines.length} locales`);
