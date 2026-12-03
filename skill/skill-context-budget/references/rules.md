# Rules

| Id | Flags | Default |
|---|---|---|
| R01 | skill description too long | 250 characters |
| R02 | SKILL.md body too large | 5,000 tokens |
| R03 | CLAUDE.md / AGENTS.md too large | 2,000 tokens (8 KB) |
| R04 | one MCP tool definition too heavy | 500 tokens |
| R05 | always-loaded total above the budget | user-set |

Frontmatter that cannot be read is reported and the scan continues: count the whole file as on-demand and ask the user to fix the file.

## Counting

- tokens = ceil(bytes / 4).
- Skill always-loaded cost = bytes of `name` and `description`.
- Skill on-demand cost = body bytes plus `references/*.md`.
- Context files are always loaded in full.
- MCP tool cost = bytes of name, description and compact input schema.
- Multibyte text (accents, CJK) uses more bytes per token estimate: expect the error margin on the high side.
