# Architecture

## Overview

`skill-context-budget` (`sk019`) is a zero-dependency Go command-line tool. Measure what your skills, CLAUDE.md/AGENTS.md and MCP tool definitions cost in tokens on every turn, and rank what to trim first. Deterministic, offline, stdlib-only Go.

## Components

| Path | Role |
|---|---|
| `*.go` (root) | Package `main`: `main.go`, `report.go`, `scan.go`. |
| `testdata/` | Fixtures for unit and end-to-end tests. |
| `skill/` | Agent skill (`SKILL.md` and helper scripts) that wraps the CLI. |

Rules are identified as `SK019-Rnn`; [rules.md](rules.md) lists them and [usage.md](usage.md) shows
the commands, flags and exit codes.
