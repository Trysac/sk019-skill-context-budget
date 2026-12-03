#!/bin/sh
# Full local validation: build, unit and e2e tests, lite scripts, determinism.
set -eu
cd "$(dirname "$0")/.."
gofmt_out=$(gofmt -l .)
[ -z "$gofmt_out" ] || { echo "gofmt needed: $gofmt_out" >&2; exit 1; }
go vet ./...
mkdir -p bin
go build -o bin/scc .
go test -count=1 ./...
# determinism: two runs, byte-identical
./bin/scc scan testdata --mcp testdata/tools40.json --format json > bin/run1.json || [ $? -eq 1 ]
./bin/scc scan testdata --mcp testdata/tools40.json --format json > bin/run2.json || [ $? -eq 1 ]
cmp bin/run1.json bin/run2.json
# exit codes through the real binary
./bin/scc scan testdata/ok > /dev/null
rc=0; ./bin/scc scan testdata/long-desc > /dev/null || rc=$?
[ "$rc" -eq 1 ] || { echo "expected exit 1, got $rc" >&2; exit 1; }
rc=0; ./bin/scc scan testdata/does-not-exist > /dev/null 2>&1 || rc=$?
[ "$rc" -eq 2 ] || { echo "expected exit 2, got $rc" >&2; exit 1; }
# lite scripts
for f in skill/skill-context-budget/scripts/*.sh; do sh -n "$f"; done
out=$(sh skill/skill-context-budget/scripts/scan.sh testdata/ok)
echo "$out" | grep -q 'TOTAL' || { echo "lite scan.sh produced no TOTAL line" >&2; exit 1; }
out2=$(sh skill/skill-context-budget/scripts/scan.sh testdata/ok)
[ "$out" = "$out2" ] || { echo "lite scan.sh not deterministic" >&2; exit 1; }
echo "check: OK"
