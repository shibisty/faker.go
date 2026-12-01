#!/usr/bin/env bash
# Regenerates localedata/ and locales/ from a faker.js checkout.
#
#   scripts/locales/export.sh /path/to/faker-js   (pnpm install done there)
set -euo pipefail

FAKERJS=$(cd "${1:?usage: export.sh <faker.js checkout>}" && pwd)
HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/../.." && pwd)

cp "$HERE/export.ts" "$FAKERJS/faker-go-locales.ts"
cp "$HERE/fixtures.ts" "$FAKERJS/faker-go-locale-fixtures.ts"
trap 'rm -f "$FAKERJS/faker-go-locales.ts" "$FAKERJS/faker-go-locale-fixtures.ts"' EXIT

# Generated locale packages are replaced as a whole.
rm -rf "$ROOT/locales"
(cd "$FAKERJS" && pnpm exec tsx faker-go-locales.ts "$ROOT")
mkdir -p "$ROOT/testdata"
(cd "$FAKERJS" && pnpm exec tsx faker-go-locale-fixtures.ts "$ROOT")
(cd "$ROOT" && node scripts/unicode/gen_nfkd.mjs)
gofmt -w "$ROOT/locales" "$ROOT/finance_iban_data.go" "$ROOT/finance_vat_data.go" "$ROOT/internet_charmap_data.go"
