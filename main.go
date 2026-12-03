// Command scc measures the per-turn token cost of skills, CLAUDE.md/AGENTS.md
// and MCP tool definitions, and ranks what to trim. Tokens are bytes/4.
package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const version = "1.0.0"

const usage = `scc - context budget for skills, CLAUDE.md/AGENTS.md and MCP tools

Usage:
  scc scan <paths...> [--mcp tools.json] [--budget N] [--format json|md]
  scc top  <paths...> [-n 10] [--mcp tools.json] [--format json|md]
  scc diff before.json after.json [--format json|md]
  scc --version | --help

Options:
  --mcp F               JSON of a saved tools/list result (repeatable)
  --budget N            max always-loaded tokens (rule R05); 0 disables
  --desc-max N          max description characters (R01, default 250)
  --body-max N          max SKILL.md body tokens (R02, default 5000)
  --context-max-bytes N max CLAUDE.md/AGENTS.md bytes (R03, default 8192)
  --tool-max N          max tokens per MCP tool (R04, default 500)
  --format json|md      output format (default md)

Tokens are approximated as bytes/4 (about +-15% English, up to +-30% Spanish or code).
Exit codes: 0 no findings, 1 findings, 2 usage or input error.
`

type options struct {
	format     string
	mcp        []string
	budget     int
	descMax    int
	bodyMax    int
	ctxMaxB    int
	toolMax    int
	topN       int
	positional []string
}

func defaults() options {
	return options{format: "md", descMax: 250, bodyMax: 5000, ctxMaxB: 8192, toolMax: 500, topN: 10}
}

func parseArgs(args []string) (options, error) {
	o := defaults()
	intFlag := func(name, v string, dst *int) error {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return fmt.Errorf("%s needs a non-negative integer, got %q", name, v)
		}
		*dst = n
		return nil
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") || a == "-" {
			o.positional = append(o.positional, a)
			continue
		}
		name, val, hasVal := a, "", false
		if k := strings.Index(a, "="); k > 0 && strings.HasPrefix(a, "--") {
			name, val, hasVal = a[:k], a[k+1:], true
		}
		switch name {
		case "--mcp", "--budget", "--desc-max", "--body-max", "--context-max-bytes", "--tool-max", "--format", "-n":
		default:
			return o, fmt.Errorf("unknown flag %s", name)
		}
		if !hasVal {
			if i+1 >= len(args) {
				return o, fmt.Errorf("%s needs a value", name)
			}
			i++
			val = args[i]
		}
		var err error
		switch name {
		case "--mcp":
			o.mcp = append(o.mcp, val)
		case "--budget":
			err = intFlag(name, val, &o.budget)
		case "--desc-max":
			err = intFlag(name, val, &o.descMax)
		case "--body-max":
			err = intFlag(name, val, &o.bodyMax)
		case "--context-max-bytes":
			err = intFlag(name, val, &o.ctxMaxB)
		case "--tool-max":
			err = intFlag(name, val, &o.toolMax)
		case "-n":
			err = intFlag(name, val, &o.topN)
			if err == nil && o.topN == 0 {
				err = fmt.Errorf("-n must be at least 1")
			}
		case "--format":
			if val != "json" && val != "md" {
				err = fmt.Errorf("--format must be json or md, got %q", val)
			}
			o.format = val
		}
		if err != nil {
			return o, err
		}
	}
	return o, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "--help", "-h", "help":
		fmt.Fprint(stdout, usage)
		return 0
	case "--version":
		fmt.Fprintln(stdout, "scc "+version)
		return 0
	}
	cmd := args[0]
	o, err := parseArgs(args[1:])
	if err != nil {
		fmt.Fprintln(stderr, "scc: "+err.Error())
		return 2
	}
	switch cmd {
	case "scan", "top":
		if len(o.positional) == 0 && len(o.mcp) == 0 {
			fmt.Fprintln(stderr, "scc: "+cmd+" needs at least one path or --mcp file")
			return 2
		}
		rep, err := scan(o)
		if err != nil {
			fmt.Fprintln(stderr, "scc: "+err.Error())
			return 2
		}
		if cmd == "top" {
			rep = rep.topOnly(o.topN)
		}
		writeReport(stdout, rep, o.format, cmd == "top")
		if len(rep.Findings) > 0 {
			return 1
		}
		return 0
	case "diff":
		if len(o.positional) != 2 {
			fmt.Fprintln(stderr, "scc: diff needs exactly two report files: before.json after.json")
			return 2
		}
		d, err := diffReports(o.positional[0], o.positional[1])
		if err != nil {
			fmt.Fprintln(stderr, "scc: "+err.Error())
			return 2
		}
		writeDiff(stdout, d, o.format)
		if d.AlwaysDelta > 0 || d.TotalDelta > 0 {
			return 1
		}
		return 0
	}
	fmt.Fprintf(stderr, "scc: unknown command %q\n%s", cmd, usage)
	return 2
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
