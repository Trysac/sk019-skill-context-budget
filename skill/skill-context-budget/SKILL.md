---
name: skill-context-budget
description: "Measure per-turn token cost of installed skills, CLAUDE.md/AGENTS.md and MCP tool definitions, then rank what to trim. Use when context fills fast, before installing many skills, or when auditing context overhead."
metadata:
  version: "1.0.0"
---

# Skill Context Budget

Find out what your setup costs in tokens on every turn, then decide what to trim first.

## When to use

- "How many tokens do my skills cost per turn?"
- "My context fills very fast, what should I cut?"
- "Audit my CLAUDE.md and my MCP servers by cost."
- "I have too many skills installed."

## When NOT to use

- Rewriting a long context file once you know it is expensive: use agent-docs-compressor.
- Finding skills that duplicate or contradict each other: use skill-overlap-detector.
- Exact token counts for a specific model or bill: the script estimates; use the provider tokenizer or usage reports, or llm-finops for spend.
- MCP servers whose tool lists are only available at runtime: the script does not connect to servers, so pass it exported tool definitions.
- Making a skill trigger more reliably: use skill-trigger-writer.

## Always loaded vs on demand

| Cost type | What | Paid |
|---|---|---|
| Always loaded | skill `name` + `description`, CLAUDE.md / AGENTS.md, MCP tool definitions | every turn |
| On demand | SKILL.md body, `references/` files | only when the skill triggers |

Trim the always-loaded part first: it is paid on every turn whether or not it is used.

## Flow

1. Locate the roots: `~/.claude/skills`, `.claude/skills`, `.agents/skills`, CLAUDE.md, AGENTS.md. If the user has MCP servers, ask them to save the `tools/list` result as JSON by hand (never connect to a server yourself).
2. Run `sh scripts/scan.sh <path>...` (see below).
3. Separate always-loaded from on-demand cost using the two columns of the output.
4. Show the ten biggest consumers with tokens and their share of the total.
5. Propose trims ordered by estimated saving per effort (see `references/trim-playbook.md`).
6. Ask for confirmation before touching any file. Never edit or delete automatically.
7. Run the scan again after the changes and report the before/after difference.

## Running the script

```
sh scripts/scan.sh ~/.claude/skills .claude/skills CLAUDE.md
```

Output, one line per file, biggest first:

```
tokens always on_demand kind path
42 20 22 skill skills/alpha/SKILL.md
TOTAL 97 tokens (always 55, on demand 42), 3 files
```

The script takes every path as an argument and reads only the files you name. It does not use the network or environment variables.

## Thresholds to flag

- Skill description over 250 characters.
- SKILL.md body over about 5,000 tokens: move detail to `references/`.
- CLAUDE.md / AGENTS.md over about 2,000 tokens: keep rules, move long text out.
- One MCP tool over about 500 tokens: shorten description, prune schema properties.

## Accuracy

Tokens are bytes divided by 4. The margin is about +-15% for English prose and up to +-30% for Spanish or code. Always state this margin in the report. This is not an exact count for any model.

## Limits

Does not count exact model tokens, does not connect to MCP servers, does not edit files. See `references/rules.md` and `references/trim-playbook.md`.
