#!/usr/bin/env bash
# Regenerates faker.go's extensions (extensions/, testdata/extensions/) from faker.js.
#
#   scripts/extensions/record.sh <faker.js release checkout> <faker.js later checkout>
#
# faker.go is a port of a faker.js release (10.6.0: localedata/, locales/ and
# testdata/fixtures come from it, see scripts/locales and scripts/fixtures). Its
# extensions are what it has on top of the release: data, methods and fixes of a later
# faker.js (8d7e0f2e). This script builds that later faker.js with the release's locale
# data files (the release wins where both have a file, the later tree adds the others),
# exports it, keeps in extensions/ the definitions the release lacks, and records in
# testdata/extensions the seeded calls and locale picks that differ from the release's.
# Both checkouts need `pnpm install`; the later one is modified and restored with git.
set -euo pipefail

RELEASE=$(cd "${1:?usage: record.sh <release checkout> <later checkout>}" && pwd)
LATER=$(cd "${2:?usage: record.sh <release checkout> <later checkout>}" && pwd)
HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/../.." && pwd)
WORK=$(mktemp -d)
trap 'git -C "$LATER" checkout -q -- src/locales; git -C "$LATER" clean -fdq src/locales; rm -rf "$WORK"' EXIT

overlay() {
  python3 - "$RELEASE/src/locales" "$LATER/src/locales" <<'PY'
import os, shutil, sys
base, later = sys.argv[1:3]
for root, _, files in os.walk(base):
    for f in files:
        if f != 'index.ts':
            src = os.path.join(root, f)
            dst = os.path.join(later, os.path.relpath(src, base))
            os.makedirs(os.path.dirname(dst), exist_ok=True)
            shutil.copyfile(src, dst)
PY
}
overlay
(cd "$LATER" && pnpm run -s generate:locales >/dev/null)
overlay # generate:locales normalizes data files; the release's must stay as they are

# Export the combined tree into a copy of faker.go and split the extensions out.
mkdir -p "$WORK/go"
(cd "$ROOT" && git ls-files -z | xargs -0 -I{} cp --parents {} "$WORK/go/")
echo '[]' > "$WORK/go/extensions/locales.json"
bash "$WORK/go/scripts/locales/export.sh" "$LATER" >/dev/null
rm -rf "$ROOT/extensions/data" "$ROOT/extensions/locales"
mkdir -p "$ROOT/extensions/data" "$WORK/split"
python3 "$HERE/split.py" "$ROOT" "$WORK/go" "$WORK/split"
cp "$WORK/split/"*.json "$ROOT/extensions/data/"
mv "$ROOT/extensions/data/locales.json" "$ROOT/extensions/locales.json"
cp -r "$WORK/split/locales" "$ROOT/extensions/locales"

# Seeded calls and locale picks that differ from the release's.
bash "$WORK/go/scripts/fixtures/export.sh" "$LATER" >/dev/null
python3 - "$ROOT" "$WORK/go" <<'PY'
import glob, json, os, sys
root, go = sys.argv[1:3]
def load(d):
    out = {}
    for f in sorted(glob.glob(os.path.join(d, '*.jsonl'))):
        for line in open(f):
            r = json.loads(line)
            out[(r['module'], r['method'], r['seed'], r['test'], json.dumps(r['args']))] = line
    return out
base = load(os.path.join(root, 'testdata', 'fixtures'))
ext = load(os.path.join(go, 'testdata', 'fixtures'))
out = os.path.join(root, 'testdata', 'extensions', 'fixtures')
os.makedirs(out, exist_ok=True)
for f in glob.glob(os.path.join(out, '*.jsonl')):
    os.remove(f)
by_module = {}
for k, line in ext.items():
    if base.get(k) != line:
        by_module.setdefault(k[0], []).append(line)
for m, lines in by_module.items():
    open(os.path.join(out, m + '.jsonl'), 'w').writelines(sorted(lines))
picks = lambda p: {json.loads(l)['code']: l for l in open(p)}
b, e = picks(os.path.join(root, 'testdata', 'locales.jsonl')), picks(os.path.join(go, 'testdata', 'locales.jsonl'))
open(os.path.join(root, 'testdata', 'extensions', 'locales.jsonl'), 'w').writelines(e[c] for c in sorted(e) if b.get(c) != e[c])
print('extension fixtures:', {m: len(v) for m, v in sorted(by_module.items())})
PY
EOS=$(git -C "$LATER" rev-parse HEAD)
cat > "$ROOT/extensions/SOURCE" <<EOS2
faker.js $(git -C "$RELEASE" describe --tags) $(git -C "$RELEASE" rev-parse HEAD) (the release)
faker.js $EOS (the extensions: its code, and its locale data where the release has none)
recorded by scripts/extensions/record.sh
EOS2
echo "extensions written (later faker.js $EOS)"
