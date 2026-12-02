#!/usr/bin/env python3
"""Splits faker.go's extension data out of a locale export.

    scripts/extensions/split.py <base-export> <extended-export> <out-dir>

Both exports are faker.go checkouts after scripts/locales/export.sh: <base-export> from
the faker.js release faker.go is a port of, <extended-export> from a faker.js tree with
more data (the release's data files win where both have them). For every locale, the
definitions the extended export has and the base export lacks (whole categories or
single entries) are written to <out-dir>/<code>.json; locales the base export lacks
entirely go to <out-dir>/locales/<code>.json with their chain in <out-dir>/locales.json.
It checks that merging the extensions into the base gives the extended data back, key
order included (faker.go merges the same way: extension keys are inserted in sorted
position).
"""
import json, os, sys
from collections import OrderedDict

base_dir, ext_dir, out = sys.argv[1:4]

def load(d, code):
    p = os.path.join(d, 'localedata', code + '.json') if code in ('en', 'base') else os.path.join(d, 'locales', code, 'data.json')
    if not os.path.exists(p):
        return None
    return json.load(open(p), object_pairs_hook=OrderedDict)

def insert_sorted(target, key, value):
    items = list(target.items())
    i = 0
    while i < len(items) and items[i][0] < key:
        i += 1
    items.insert(i, (key, value))
    target.clear()
    target.update(items)

def merge(base, ext):
    out = json.loads(json.dumps(base), object_pairs_hook=OrderedDict)
    for cat, entries in ext.items():
        if cat not in out:
            insert_sorted(out, cat, entries)
            continue
        for k, v in entries.items():
            if k in out[cat]:
                raise SystemExit(f'extension overrides {cat}.{k}')
            insert_sorted(out[cat], k, v)
    return out

# The base export's manifest also lists faker.go's extension locales: they are not base.
ext_locales = os.path.join(base_dir, 'extensions', 'locales.json')
own = {m['code'] for m in json.load(open(ext_locales))} if os.path.exists(ext_locales) else set()
manifest_base = {m['code']: m for m in json.load(open(os.path.join(base_dir, 'localedata', 'manifest.json'))) if m['code'] not in own}
manifest_ext = {m['code']: m for m in json.load(open(os.path.join(ext_dir, 'localedata', 'manifest.json')))}
os.makedirs(os.path.join(out, 'locales'), exist_ok=True)
new_locales = []
for code in sorted(manifest_ext):
    e = load(ext_dir, code)
    if code not in manifest_base:
        json.dump(e, open(os.path.join(out, 'locales', code + '.json'), 'w'), ensure_ascii=False)
        new_locales.append(manifest_ext[code])
        continue
    b = load(base_dir, code)
    diff = OrderedDict()
    for cat, entries in e.items():
        if cat not in b:
            diff[cat] = entries
            continue
        if not isinstance(entries, dict) or not isinstance(b[cat], dict):
            if entries != b[cat]:
                raise SystemExit(f'{code}.{cat} differs')
            continue
        for k, v in entries.items():
            if k not in b[cat]:
                diff.setdefault(cat, OrderedDict())[k] = v
            elif v != b[cat][k]:
                raise SystemExit(f'{code}.{cat}.{k} differs: the base must win')
    for cat, entries in b.items():
        if cat not in e or (isinstance(entries, dict) and any(k not in e[cat] for k in entries)):
            raise SystemExit(f'{code}.{cat}: the extended export lacks base data')
    if diff:
        if json.dumps(merge(b, diff)) != json.dumps(e):
            raise SystemExit(f'{code}: merging does not give the extended data back')
        json.dump(diff, open(os.path.join(out, code + '.json'), 'w'), ensure_ascii=False)
        print(code, ' '.join(f'{c}' + ('' if c not in b else '.{' + ','.join(diff[c]) + '}') for c in diff))
json.dump(new_locales, open(os.path.join(out, 'locales.json'), 'w'), ensure_ascii=False, indent=1)
print('new locales:', [m['code'] for m in new_locales])
