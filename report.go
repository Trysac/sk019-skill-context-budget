package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

func writeJSON(w io.Writer, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	w.Write(append(b, '\n'))
}

func pct(part, whole int) string {
	if whole == 0 {
		return "0.0"
	}
	return fmt.Sprintf("%d.%d", part*100/whole, (part*1000/whole)%10)
}

func writeReport(w io.Writer, r *report, format string, top bool) {
	if format == "json" {
		if r.Items == nil {
			r.Items = []item{}
		}
		writeJSON(w, r)
		return
	}
	title := "# Context budget"
	if top {
		title = "# Top consumers"
	}
	fmt.Fprintf(w, "%s\n\n", title)
	fmt.Fprintf(w, "Total: %d tokens | always loaded: %d | on demand: %d", r.Total, r.AlwaysLoad, r.OnDemand)
	if r.Budget > 0 {
		fmt.Fprintf(w, " | budget: %d", r.Budget)
	}
	fmt.Fprintf(w, "\n\n> %s\n\n", r.Margin)
	kinds := make([]string, 0, len(r.ByKind))
	for k := range r.ByKind {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	var parts []string
	for _, k := range kinds {
		parts = append(parts, fmt.Sprintf("%s %d", k, r.ByKind[k]))
	}
	fmt.Fprintf(w, "By kind: %s\n\n", strings.Join(parts, ", "))
	if len(r.Items) > 0 {
		items := r.Items
		if !top {
			items = (&report{Items: r.Items}).topOnly(len(r.Items)).Items
		}
		fmt.Fprintln(w, "| path | kind | tokens | always | on demand | % of total | rules |")
		fmt.Fprintln(w, "|---|---|---:|---:|---:|---:|---|")
		for _, it := range items {
			fmt.Fprintf(w, "| %s | %s | %d | %d | %d | %s | %s |\n", it.Path, it.Kind, it.Tokens, it.Always, it.OnDemand, pct(it.Tokens, r.Total), strings.Join(it.Rules, " "))
		}
		fmt.Fprintln(w)
	}
	if len(r.Findings) == 0 {
		fmt.Fprintln(w, "No findings.")
	} else {
		fmt.Fprintln(w, "## Findings")
		for _, f := range r.Findings {
			fmt.Fprintf(w, "- %s %s: %s\n", f.Rule, f.Path, f.Message)
		}
	}
	if len(r.Suggestions) > 0 && !top {
		fmt.Fprintln(w, "\n## Suggested trims (best saving per effort first)")
		for i, s := range r.Suggestions {
			fmt.Fprintf(w, "%d. %s: %s (saves ~%d tokens, effort %d/3)\n", i+1, s.Path, s.Action, s.Saves, s.Effort)
		}
	}
}

type diffEntry struct {
	Path   string `json:"path"`
	Before int    `json:"before"`
	After  int    `json:"after"`
	Delta  int    `json:"delta"`
}

type diffOut struct {
	TotalBefore  int         `json:"total_before"`
	TotalAfter   int         `json:"total_after"`
	TotalDelta   int         `json:"total_delta"`
	AlwaysBefore int         `json:"always_before"`
	AlwaysAfter  int         `json:"always_after"`
	AlwaysDelta  int         `json:"always_delta"`
	Added        []diffEntry `json:"added"`
	Removed      []diffEntry `json:"removed"`
	Changed      []diffEntry `json:"changed"`
}

func loadReport(path string) (*report, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %v", path, err)
	}
	var r report
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("%s is not a scc JSON report: %v", path, err)
	}
	if r.Method != "bytes/4" {
		return nil, fmt.Errorf("%s is not a scc scan report (missing method bytes/4)", path)
	}
	return &r, nil
}

func diffReports(beforePath, afterPath string) (*diffOut, error) {
	b, err := loadReport(beforePath)
	if err != nil {
		return nil, err
	}
	a, err := loadReport(afterPath)
	if err != nil {
		return nil, err
	}
	d := &diffOut{TotalBefore: b.Total, TotalAfter: a.Total, TotalDelta: a.Total - b.Total,
		AlwaysBefore: b.AlwaysLoad, AlwaysAfter: a.AlwaysLoad, AlwaysDelta: a.AlwaysLoad - b.AlwaysLoad,
		Added: []diffEntry{}, Removed: []diffEntry{}, Changed: []diffEntry{}}
	bm := map[string]int{}
	for _, it := range b.Items {
		bm[it.Path] = it.Tokens
	}
	am := map[string]int{}
	for _, it := range a.Items {
		am[it.Path] = it.Tokens
	}
	for _, it := range a.Items {
		if bt, ok := bm[it.Path]; !ok {
			d.Added = append(d.Added, diffEntry{it.Path, 0, it.Tokens, it.Tokens})
		} else if bt != it.Tokens {
			d.Changed = append(d.Changed, diffEntry{it.Path, bt, it.Tokens, it.Tokens - bt})
		}
	}
	for _, it := range b.Items {
		if _, ok := am[it.Path]; !ok {
			d.Removed = append(d.Removed, diffEntry{it.Path, it.Tokens, 0, -it.Tokens})
		}
	}
	return d, nil
}

func writeDiff(w io.Writer, d *diffOut, format string) {
	if format == "json" {
		writeJSON(w, d)
		return
	}
	fmt.Fprintf(w, "# Context budget diff\n\nTotal: %d -> %d (%+d)\nAlways loaded: %d -> %d (%+d)\n\n> %s\n\n",
		d.TotalBefore, d.TotalAfter, d.TotalDelta, d.AlwaysBefore, d.AlwaysAfter, d.AlwaysDelta, margin)
	sec := func(name string, es []diffEntry) {
		if len(es) == 0 {
			return
		}
		fmt.Fprintf(w, "## %s\n", name)
		for _, e := range es {
			fmt.Fprintf(w, "- %s: %d -> %d (%+d)\n", e.Path, e.Before, e.After, e.Delta)
		}
		fmt.Fprintln(w)
	}
	sec("Added", d.Added)
	sec("Removed", d.Removed)
	sec("Changed", d.Changed)
	if d.AlwaysDelta > 0 || d.TotalDelta > 0 {
		fmt.Fprintln(w, "Result: context cost grew.")
	} else {
		fmt.Fprintln(w, "Result: context cost did not grow.")
	}
}
