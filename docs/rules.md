# Rules

## SK019-R00 frontmatter unreadable (warning)
Detects a SKILL.md without opening/closing `---` fences or with an unterminated quoted value. Why: the always-loaded cost cannot be separated, so the file is counted fully as on-demand and reported. Positive: `testdata/broken`. Negative: `testdata/ok`. Fix: repair the frontmatter.

## SK019-R01 description too long
Description over 250 characters (`--desc-max`). Why: descriptions are paid on every turn. Positive: `testdata/long-desc` (about 480 characters). Negative: `testdata/ok` (under 100). Fix: keep the verb, object and a "Use when" cue; drop examples.

## SK019-R02 body too large
Body over 5,000 tokens (`--body-max`). Why: the whole body loads when the skill triggers. Positive: `testdata/big-body` (30 KB). Negative: same folder with `--body-max 99999`. Fix: move detail into `references/`.

## SK019-R03 context file too large
CLAUDE.md or AGENTS.md over `--context-max-bytes` (8,192). Why: loaded in full every turn. Positive: `testdata/big-context` with `--context-max-bytes 2048` (12 KB file). Negative: same file with a 20,000 limit. Fix: keep short rules, move long text to files read on demand.

## SK019-R04 MCP tool too heavy
A tool whose name + description + compact input schema exceeds 500 tokens (`--tool-max`). Positive: `testdata/tools40.json` (tools 37-40). Negative: same file with `--tool-max 100000`. Fix: shorten the description, prune schema properties.

## SK019-R05 always-loaded over budget
Always-loaded total above `--budget`. Positive: `testdata/ok --budget 5`. Negative: `--budget 100000`. Fix: remove or disable the largest always-loaded items.
