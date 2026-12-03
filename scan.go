package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

const margin = "Token counts are approximate (bytes/4): about +-15% for English prose and up to +-30% for Spanish or code. They are not exact for any specific model."

type item struct {
	Path     string   `json:"path"`
	Kind     string   `json:"kind"`
	Tokens   int      `json:"tokens"`
	Always   int      `json:"always"`
	OnDemand int      `json:"on_demand"`
	Rules    []string `json:"rules"`
}

type finding struct {
	Path    string `json:"path"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

type suggestion struct {
	Path   string `json:"path"`
	Rule   string `json:"rule"`
	Action string `json:"action"`
	Saves  int    `json:"saves"`
	Effort int    `json:"effort"`
	Score  int    `json:"score"`
}

type report struct {
	Method      string         `json:"method"`
	Margin      string         `json:"margin"`
	Total       int            `json:"total"`
	AlwaysLoad  int            `json:"always_loaded"`
	OnDemand    int            `json:"on_demand"`
	Budget      int            `json:"budget"`
	ByKind      map[string]int `json:"by_kind"`
	Items       []item         `json:"items"`
	Findings    []finding      `json:"findings"`
	Suggestions []suggestion   `json:"suggestions"`
}

func tok(bytesN int) int { return (bytesN + 3) / 4 }

// parseFrontmatter returns name, description, body and ok=false when the
// frontmatter is missing, unterminated or has an unsupported shape.
func parseFrontmatter(src string) (name, desc, body string, ok bool) {
	src = strings.TrimPrefix(src, "\xef\xbb\xbf")
	src = strings.ReplaceAll(src, "\r\n", "\n")
	if !strings.HasPrefix(src, "---\n") {
		return "", "", src, false
	}
	rest := src[4:]
	end := -1
	var lines []string
	pos := 0
	for _, l := range strings.SplitAfter(rest, "\n") {
		if strings.TrimRight(l, "\n") == "---" {
			end = pos + len(l)
			break
		}
		lines = append(lines, strings.TrimRight(l, "\n"))
		pos += len(l)
	}
	if end < 0 {
		return "", "", src, false
	}
	body = rest[end:]
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		k := strings.Index(l, ":")
		if k <= 0 || strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t") {
			continue
		}
		key, val := l[:k], strings.TrimSpace(l[k+1:])
		if key != "name" && key != "description" {
			continue
		}
		if val == ">" || val == "|" || val == ">-" || val == "|-" {
			var parts []string
			for i+1 < len(lines) && (strings.HasPrefix(lines[i+1], " ") || strings.HasPrefix(lines[i+1], "\t") || lines[i+1] == "") {
				i++
				parts = append(parts, strings.TrimSpace(lines[i]))
			}
			val = strings.TrimSpace(strings.Join(parts, " "))
		} else if len(val) >= 2 && (val[0] == '"' || val[0] == '\'') && val[len(val)-1] == val[0] {
			val = val[1 : len(val)-1]
		} else if len(val) >= 1 && (val[0] == '"' || val[0] == '\'') {
			return "", "", body, false
		}
		if key == "name" {
			name = val
		} else {
			desc = val
		}
	}
	if desc == "" && name == "" {
		return "", "", body, false
	}
	return name, desc, body, true
}

func scan(o options) (*report, error) {
	r := &report{Method: "bytes/4", Margin: margin, Budget: o.budget, ByKind: map[string]int{"skill": 0, "context": 0, "mcp-tool": 0}}
	seen := map[string]bool{}
	for _, p := range o.positional {
		st, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("cannot read %s: %v", p, err)
		}
		if !st.IsDir() {
			if err := addFile(r, o, p, filepath.ToSlash(filepath.Clean(p)), seen); err != nil {
				return nil, err
			}
			continue
		}
		base := filepath.ToSlash(filepath.Clean(p))
		err = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if n := d.Name(); n == ".git" || n == "node_modules" {
					return filepath.SkipDir
				}
				return nil
			}
			if k := kindOf(d.Name()); k != "" {
				rel, _ := filepath.Rel(p, path)
				return addFile(r, o, path, base+"/"+filepath.ToSlash(rel), seen)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("cannot scan %s: %v", p, err)
		}
	}
	for _, m := range o.mcp {
		if err := addMCP(r, o, m); err != nil {
			return nil, err
		}
	}
	finish(r, o)
	return r, nil
}

func kindOf(name string) string {
	switch name {
	case "SKILL.md":
		return "skill"
	case "CLAUDE.md", "AGENTS.md":
		return "context"
	}
	return ""
}

func addFile(r *report, o options, path, label string, seen map[string]bool) error {
	if seen[label] {
		return nil
	}
	seen[label] = true
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("cannot read %s: %v", path, err)
	}
	kind := kindOf(filepath.Base(path))
	if kind == "" {
		kind = "context"
	}
	it := item{Path: label, Kind: kind, Rules: []string{}}
	if kind == "context" {
		it.Always = tok(len(data))
		if len(data) > o.ctxMaxB {
			flag(r, &it, "SK019-R03", fmt.Sprintf("%d bytes exceeds the %d byte limit for context files", len(data), o.ctxMaxB))
		}
	} else {
		name, desc, body, ok := parseFrontmatter(string(data))
		if !utf8.Valid(data) {
			ok = false
		}
		if !ok {
			it.OnDemand = tok(len(data))
			flag(r, &it, "SK019-R00", "frontmatter is missing, unterminated or unreadable; counted the whole file as on-demand")
		} else {
			it.Always = tok(len(name) + len(desc))
			it.OnDemand = tok(len(body))
			if n := utf8.RuneCountInString(desc); n > o.descMax {
				flag(r, &it, "SK019-R01", fmt.Sprintf("description has %d characters, limit is %d", n, o.descMax))
			}
			if tok(len(body)) > o.bodyMax {
				flag(r, &it, "SK019-R02", fmt.Sprintf("body is about %d tokens, limit is %d", tok(len(body)), o.bodyMax))
			}
		}
		it.OnDemand += referencesTokens(filepath.Dir(path))
	}
	it.Tokens = it.Always + it.OnDemand
	r.Items = append(r.Items, it)
	return nil
}

// referencesTokens sums the bytes of references/*.md next to a SKILL.md.
func referencesTokens(dir string) int {
	ents, err := os.ReadDir(filepath.Join(dir, "references"))
	if err != nil {
		return 0
	}
	total := 0
	for _, e := range ents {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			if st, err := os.Stat(filepath.Join(dir, "references", e.Name())); err == nil {
				total += tok(int(st.Size()))
			}
		}
	}
	return total
}

type mcpTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

func addMCP(r *report, o options, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("cannot read %s: %v", path, err)
	}
	var tools []mcpTool
	var wrapped struct {
		Tools []mcpTool `json:"tools"`
	}
	if err := json.Unmarshal(data, &wrapped); err == nil && wrapped.Tools != nil {
		tools = wrapped.Tools
	} else if err := json.Unmarshal(data, &tools); err != nil {
		return fmt.Errorf("%s is not a tools/list JSON (array of tools or {\"tools\":[...]}): %v", path, err)
	}
	label := filepath.ToSlash(filepath.Clean(path))
	for i, t := range tools {
		if t.Name == "" {
			return fmt.Errorf("%s: tool #%d has no name", path, i+1)
		}
		n := len(t.Name) + len(t.Description)
		if len(t.InputSchema) > 0 {
			var buf bytes.Buffer
			if err := json.Compact(&buf, t.InputSchema); err != nil {
				return fmt.Errorf("%s: tool %s has an invalid inputSchema: %v", path, t.Name, err)
			}
			n += buf.Len()
		}
		it := item{Path: label + "#" + t.Name, Kind: "mcp-tool", Always: tok(n), Rules: []string{}}
		it.Tokens = it.Always
		if it.Tokens > o.toolMax {
			flag(r, &it, "SK019-R04", fmt.Sprintf("tool %s costs about %d tokens, limit is %d", t.Name, it.Tokens, o.toolMax))
		}
		r.Items = append(r.Items, it)
	}
	return nil
}

func flag(r *report, it *item, rule, msg string) {
	it.Rules = append(it.Rules, rule)
	r.Findings = append(r.Findings, finding{Path: it.Path, Rule: rule, Message: msg})
}

func finish(r *report, o options) {
	sort.SliceStable(r.Items, func(i, j int) bool { return r.Items[i].Path < r.Items[j].Path })
	for _, it := range r.Items {
		r.Total += it.Tokens
		r.AlwaysLoad += it.Always
		r.OnDemand += it.OnDemand
		r.ByKind[it.Kind] += it.Tokens
	}
	if o.budget > 0 && r.AlwaysLoad > o.budget {
		r.Findings = append(r.Findings, finding{Path: "(total)", Rule: "SK019-R05",
			Message: fmt.Sprintf("always-loaded total is %d tokens, budget is %d", r.AlwaysLoad, o.budget)})
	}
	if r.Findings == nil {
		r.Findings = []finding{}
	}
	sort.SliceStable(r.Findings, func(i, j int) bool {
		a, b := r.Findings[i], r.Findings[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return a.Rule < b.Rule
	})
	r.Suggestions = suggest(r, o)
}

func suggest(r *report, o options) []suggestion {
	out := []suggestion{}
	add := func(path, rule, action string, saves, effort int) {
		if saves < 1 {
			saves = 1
		}
		out = append(out, suggestion{path, rule, action, saves, effort, saves / effort})
	}
	for _, it := range r.Items {
		for _, rule := range it.Rules {
			switch rule {
			case "SK019-R01":
				add(it.Path, rule, "shorten the description to the limit, keep the trigger cues", (it.Always*4-o.descMax)/4, 1)
			case "SK019-R02":
				add(it.Path, rule, "move detail from the body into references/ files loaded on demand", it.OnDemand-o.bodyMax, 3)
			case "SK019-R03":
				add(it.Path, rule, "split the context file: keep rules, move long reference text out", it.Always-o.ctxMaxB/4, 3)
			case "SK019-R04":
				add(it.Path, rule, "shorten the tool description and prune unused schema properties", it.Always-o.toolMax, 2)
			}
		}
	}
	if o.budget > 0 && r.AlwaysLoad > o.budget {
		add("(total)", "SK019-R05", "remove or disable the largest always-loaded items until under budget", r.AlwaysLoad-o.budget, 2)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		if out[i].Saves != out[j].Saves {
			return out[i].Saves > out[j].Saves
		}
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Rule < out[j].Rule
	})
	return out
}

// topOnly keeps the n biggest items (by tokens, ties by path).
func (r *report) topOnly(n int) *report {
	c := *r
	items := append([]item(nil), r.Items...)
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Tokens != items[j].Tokens {
			return items[i].Tokens > items[j].Tokens
		}
		return items[i].Path < items[j].Path
	})
	if len(items) > n {
		items = items[:n]
	}
	c.Items = items
	return &c
}
