#!/bin/sh
# Full local validation: build, vet, unit + e2e tests, lite skill script on fixtures, determinism.
set -eu
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT INT TERM

echo "== build"
go build -o "$tmp/tfplanrev" .
go vet ./...

echo "== unit tests"
go test -count=1 -v -run 'TestUnit' ./... > "$tmp/unit.txt" || { cat "$tmp/unit.txt"; exit 1; }
n=$(grep -c '^--- PASS' "$tmp/unit.txt" || true)
[ "$n" -gt 0 ] || { echo "no unit tests ran"; exit 1; }
echo "unit tests passed: $n"

echo "== e2e tests"
go test -count=1 -v -run 'TestE2E' ./... > "$tmp/e2e.txt" || { cat "$tmp/e2e.txt"; exit 1; }
n=$(grep -c '^--- PASS' "$tmp/e2e.txt" || true)
[ "$n" -gt 0 ] || { echo "no e2e tests ran"; exit 1; }
echo "e2e tests passed: $n"

echo "== binary exit codes"
rc=0; "$tmp/tfplanrev" review testdata/plans/create_only.json > /dev/null || rc=$?
[ "$rc" -eq 0 ] || { echo "create-only plan should exit 0, got $rc"; exit 1; }
rc=0; "$tmp/tfplanrev" review testdata/plans/delete_db.json > /dev/null || rc=$?
[ "$rc" -eq 1 ] || { echo "delete plan should exit 1, got $rc"; exit 1; }
rc=0; "$tmp/tfplanrev" review testdata/plans/truncated.json > /dev/null 2>&1 || rc=$?
[ "$rc" -eq 2 ] || { echo "truncated plan should exit 2, got $rc"; exit 1; }

echo "== determinism"
"$tmp/tfplanrev" review testdata/plans/mixed.json --format json > "$tmp/a.json" || true
"$tmp/tfplanrev" review testdata/plans/mixed.json --format json > "$tmp/b.json" || true
cmp "$tmp/a.json" "$tmp/b.json"
"$tmp/tfplanrev" review testdata/plans/mixed.json > "$tmp/a.md" || true
"$tmp/tfplanrev" review testdata/plans/mixed.json > "$tmp/b.md" || true
cmp "$tmp/a.md" "$tmp/b.md"

echo "== lite skill script"
sum=skill/terraform-plan-review/scripts/summarize.sh
for f in skill/terraform-plan-review/scripts/*.sh; do sh -n "$f"; done
sh "$sum" testdata/plans/create_only.json > /dev/null
rc=0; sh "$sum" testdata/plans/delete_db.json > "$tmp/l.txt" || rc=$?
[ "$rc" -eq 1 ] || { echo "lite summarize: delete_db should exit 1, got $rc"; exit 1; }
grep -q 'SK046-R01' "$tmp/l.txt" || { echo "lite summarize: missing R01"; exit 1; }
rc=0; sh "$sum" testdata/plans/replace_engine.json > "$tmp/l.txt" || rc=$?
[ "$rc" -eq 1 ] || { echo "lite summarize: replace should exit 1, got $rc"; exit 1; }
grep -q 'SK046-R02' "$tmp/l.txt" || { echo "lite summarize: missing R02"; exit 1; }
rc=0; sh "$sum" testdata/plans/truncated.json > /dev/null 2>&1 || rc=$?
[ "$rc" -eq 2 ] || { echo "lite summarize: truncated should exit 2, got $rc"; exit 1; }
sh "$sum" testdata/plans/sensitive.json > "$tmp/l.txt"
grep -q 'update 1' "$tmp/l.txt" || { echo "lite summarize: pretty-printed plan not counted"; exit 1; }

echo "check ok"
