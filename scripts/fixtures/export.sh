#!/usr/bin/env bash
# Regenerates testdata/fixtures from a faker.js checkout.
#
#   scripts/fixtures/export.sh /path/to/faker-js   (pnpm install done there)
#
# It temporarily patches test/support/seeded-runs.ts so that every seeded
# call is recorded, runs faker.js' module tests, and restores the file.
set -euo pipefail

FAKERJS=$(cd "${1:?usage: export.sh <faker.js checkout>}" && pwd)
HERE=$(cd "$(dirname "$0")" && pwd)
OUT=$(cd "$HERE/../.." && pwd)/testdata/fixtures

SEEDED="$FAKERJS/test/support/seeded-runs.ts"
cp "$SEEDED" "$SEEDED.orig"
cp "$HERE/setup.ts" "$FAKERJS/test/faker-go-fixtures.setup.ts"
cp "$HERE/vitest.config.ts" "$FAKERJS/vitest.faker-go.config.ts"
cleanup() {
  mv "$SEEDED.orig" "$SEEDED"
  rm -f "$FAKERJS/test/faker-go-fixtures.setup.ts" "$FAKERJS/vitest.faker-go.config.ts"
}
trap cleanup EXIT

python3 - "$SEEDED" <<'PY'
import sys
p = sys.argv[1]
s = open(p).read()
needle = "        const value = callable(...args);\n"
if needle not in s:
    sys.exit("seeded-runs.ts changed: cannot find the call to record")
# Arguments are encoded before the call: some methods mutate them
# (helpers.shuffle with inplace: true).
s = s.replace(needle, """        const fakerGoArgs = (globalThis as any).__fakerGoEncode?.(args);
""" + needle + """        (globalThis as any).__fakerGoRecord?.({
          module: this.moduleName,
          method,
          seed: this.seed,
          args: fakerGoArgs,
          value,
          test: expect.getState().currentTestName,
        });
""")
open(p, "w").write(s)
PY

rm -rf "$OUT"
mkdir -p "$OUT"
cd "$FAKERJS"
FAKER_GO_FIXTURES="$OUT" pnpm exec vitest run --config vitest.faker-go.config.ts -u=false >/dev/null 2>&1 || true

# Sort records so that regenerating produces stable diffs.
for f in "$OUT"/*.jsonl; do
  LC_ALL=C sort -o "$f" "$f"
done
echo "fixtures written to $OUT:"
wc -l "$OUT"/*.jsonl | tail -n 1
