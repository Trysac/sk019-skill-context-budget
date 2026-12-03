# Usage

## Commands

```
scc scan <paths...> [--mcp tools.json] [--budget N] [--format json|md]
scc top  <paths...> [-n 10] [--mcp tools.json] [--format json|md]
scc diff before.json after.json [--format json|md]
scc --version | --help
```

`<paths...>` are files or folders. Folders are walked in lexical order for `SKILL.md`, `CLAUDE.md` and `AGENTS.md` (`.git` and `node_modules` are skipped). A file named explicitly that is not a SKILL.md is counted as a context file. `--mcp` takes a saved `tools/list` result (`{"tools":[...]}` or a bare array) and may repeat.

## Flags

| Flag | Default | Rule |
|---|---|---|
| `--desc-max N` | 250 | R01, characters |
| `--body-max N` | 5000 | R02, tokens |
| `--context-max-bytes N` | 8192 | R03 |
| `--tool-max N` | 500 | R04, tokens per tool |
| `--budget N` | 0 (off) | R05, always-loaded tokens |
| `-n N` | 10 | `top` only |
| `--format` | md | json or md |

## Token model

tokens = ceil(bytes / 4). Skill always-loaded = name + description; on demand = body + `references/*.md`. Context files and MCP tools are always loaded. Margin: +-15% English, up to +-30% Spanish or code.

## JSON schema (scan)

```
{"method":"bytes/4","margin":"...","total":N,"always_loaded":N,"on_demand":N,"budget":N,
 "by_kind":{"skill":N,"context":N,"mcp-tool":N},
 "items":[{"path","kind","tokens","always","on_demand","rules":[]}],
 "findings":[{"path","rule","message"}],
 "suggestions":[{"path","rule","action","saves","effort","score"}]}
```

Items are sorted by path, findings by path then rule, suggestions by saving per effort. `top` keeps the n largest items by tokens. `diff` prints `total_*`, `always_*`, `added`, `removed`, `changed`.

## Exit codes

scan/top: 0 clean, 1 findings, 2 usage or input error (bad flag, unreadable path, invalid MCP JSON). diff: 0 cost did not grow, 1 grew, 2 error.

## Related repositories

- u023-mcp-schema-lint lints MCP schemas and per-tool budgets only; sk019 adds skills and context files into one per-turn total and prioritizes trims.
- u029-skill-linter validates SKILL.md format, not cost.
- u101-prompt-compressor compresses prompts; it does not audit an installation.
