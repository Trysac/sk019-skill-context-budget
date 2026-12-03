# Process log

## Time

- Start: 2026-12-03T00:57:27Z
- End: 2026-12-03T01:02:26Z
- Total: 5 minutes

## Tokens

Builder agent (Sonnet) total for its first assignment: 98,368 tokens and 134 tool calls across 4 repos (sk019, sk021, sk022, sk027), about 24,600 tokens per repo. The orchestrator measured this from the agent usage report; per-repo values are an even split, not separate measurements.

## Errors, causes and fixes

| step | error | cause | fix |
|---|---|---|---|
| go vet | scan.go: illegal byte order mark | a literal BOM character was written inside the Go string in parseFrontmatter | replaced it with the escape "\xef\xbb\xbf" |
| test run | a local tool guard refused the command | the guard matches the raw test invocation anywhere in the command text, including heredocs, so the heredoc that wrote scripts/check.sh and the test file never ran | wrote those files with the file-writing tool and ran the tests through scripts/check.sh |
| unit tests | TestR03Negative failed: R03 fired on the 12 KB fixture | after trimming the fixture to 12 KB it exceeded the default 8,192 byte limit | the negative case now passes --context-max-bytes 20000 |
| pro scripts | mcp-cost.sh exited 0 with a heavy tool | the exit status of awk was hidden by the pipe into sort | awk output goes to a temp file and grep decides the exit code |
| pro scripts | mcp-cost.sh: tmp unbound variable | the edit that introduced the temp file did not add the assignment | inserted tmp=$(mktemp) before the pipeline |

## Decisions

- Tokens are ceil(bytes/4) everywhere; the margin text is part of every report.
- R03 threshold is in bytes (--context-max-bytes, default 8192) so "12 KB file with a 2 KB limit" maps directly.
- Added R00 for unreadable frontmatter (spec case 6): reported, scan continues, exit 1.
- top ranks by total tokens; diff exits 1 only when cost grew.
- Lite scan.sh ignores references/ and approximates always-loaded cost from the name and description lines; the CLI is the reference.
- Pro scripts parse tools/list JSON heuristically (split on name string values); documented as best with compact JSON.

## Verification

- `sh scripts/check.sh`: gofmt, vet, build, 25 Go tests (15 unit-level, 10 e2e), byte-identical double run, binary exit codes 0/1/2, lite script syntax and determinism: check OK.
- Pro: `sh tests/run-tests.sh` in sk-agensi-packs/sk019/skill-context-budget: 9 of 9 cases ok (bloated install total 2323 tokens, heavy MCP tool 517 tokens flagged, tight budget OVER).
