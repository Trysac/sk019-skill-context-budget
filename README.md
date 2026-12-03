# sk019-skill-context-budget

Measure what your skills, CLAUDE.md/AGENTS.md and MCP tool definitions cost in tokens on every turn, and rank what to trim first. Deterministic, offline, stdlib-only Go.

Tokens are approximated as bytes/4: about +-15% for English and up to +-30% for Spanish or code. Every report says so.

## Install

```
go build -o scc .      # Go 1.22+, no dependencies
```

Lite skill without compiling anything: copy `skill/skill-context-budget/` into your skills folder and run `sh scripts/scan.sh <path>`.

## Usage

```
scc scan ~/.claude/skills .claude/skills CLAUDE.md --mcp tools.json --budget 4000
scc top  ~/.claude/skills -n 10
scc scan . --format json > before.json   # later: after.json
scc diff before.json after.json
```

Example output:

```
# Context budget

Total: 97 tokens | always loaded: 55 | on demand: 42

| path | kind | tokens | always | on demand | % of total | rules |
|---|---|---:|---:|---:|---:|---|
| testdata/ok/skills/alpha/SKILL.md | skill | 43 | 19 | 24 | 44.3 |  |

## Findings
- SK019-R01 skills/verbose/SKILL.md: description has 480 characters, limit is 250
```

## Rules

R00 frontmatter unreadable, R01 description over 250 characters, R02 body over 5,000 tokens, R03 context file over its byte limit, R04 MCP tool over 500 tokens, R05 always-loaded total over `--budget`. Details in [docs/rules.md](docs/rules.md).

## Exit codes

0 no findings, 1 findings, 2 usage or input error.

## More

- [docs/usage.md](docs/usage.md) CLI reference, JSON schema, related repositories
- [docs/rules.md](docs/rules.md) rules with examples
- [docs/process-log.md](docs/process-log.md) how this was built
- [skill/](skill/skill-context-budget/) the free lite skill

MIT licensed. Defensive use on your own files only; no network, no environment reads.
