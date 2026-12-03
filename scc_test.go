package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func exec(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func scanJSON(t *testing.T, args ...string) (int, report) {
	t.Helper()
	code, out, errs := exec(t, append(append([]string{"scan"}, args...), "--format", "json")...)
	var r report
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("bad json (%v): %q stderr=%q", err, out, errs)
	}
	return code, r
}

func hasRule(r report, rule string) bool {
	for _, f := range r.Findings {
		if f.Rule == rule {
			return true
		}
	}
	return false
}

// --- unit tests

func TestTokApprox(t *testing.T) {
	for in, want := range map[int]int{0: 0, 1: 1, 4: 1, 5: 2, 400: 100} {
		if got := tok(in); got != want {
			t.Errorf("tok(%d)=%d want %d", in, got, want)
		}
	}
}

func TestFrontmatterVariants(t *testing.T) {
	n, d, b, ok := parseFrontmatter("---\nname: a\ndescription: \"x y\"\n---\nbody")
	if !ok || n != "a" || d != "x y" || b != "body" {
		t.Fatalf("got %q %q %q %v", n, d, b, ok)
	}
	_, d, _, ok = parseFrontmatter("---\nname: a\ndescription: >\n  one\n  two\n---\nb")
	if !ok || d != "one two" {
		t.Fatalf("folded: %q %v", d, ok)
	}
	if _, _, _, ok = parseFrontmatter("no frontmatter"); ok {
		t.Fatal("expected not ok")
	}
	if _, _, _, ok = parseFrontmatter("---\nname: a\n"); ok {
		t.Fatal("unterminated must fail")
	}
}

func TestParseArgsErrors(t *testing.T) {
	for _, a := range [][]string{{"--bogus"}, {"--budget"}, {"--budget", "x"}, {"--format", "xml"}, {"-n", "0"}} {
		if _, err := parseArgs(a); err == nil {
			t.Errorf("expected error for %v", a)
		}
	}
	o, err := parseArgs([]string{"p", "--budget=5", "--mcp", "a.json", "-n", "3"})
	if err != nil || o.budget != 5 || o.topN != 3 || len(o.mcp) != 1 || len(o.positional) != 1 {
		t.Fatalf("%+v %v", o, err)
	}
}

func TestPct(t *testing.T) {
	if pct(1, 3) != "33.3" || pct(0, 0) != "0.0" {
		t.Fatal(pct(1, 3))
	}
}

// --- rule fixtures: one positive and one negative per rule

func TestR00PositiveBrokenFrontmatter(t *testing.T) { // case 6
	code, r := scanJSON(t, "testdata/broken")
	if code != 1 || !hasRule(r, "SK019-R00") || len(r.Items) != 1 {
		t.Fatalf("code=%d %+v", code, r)
	}
}

func TestR00Negative(t *testing.T) {
	_, r := scanJSON(t, "testdata/ok")
	if hasRule(r, "SK019-R00") {
		t.Fatal("unexpected R00")
	}
}

func TestR01Positive(t *testing.T) { // case 2
	code, r := scanJSON(t, "testdata/long-desc")
	if code != 1 || !hasRule(r, "SK019-R01") {
		t.Fatalf("code=%d %+v", code, r.Findings)
	}
}

func TestR01Negative(t *testing.T) {
	_, r := scanJSON(t, "testdata/ok")
	if hasRule(r, "SK019-R01") {
		t.Fatal("unexpected R01")
	}
}

func TestR02Positive(t *testing.T) {
	code, r := scanJSON(t, "testdata/big-body")
	if code != 1 || !hasRule(r, "SK019-R02") {
		t.Fatalf("code=%d %+v", code, r.Findings)
	}
}

func TestR02Negative(t *testing.T) {
	_, r := scanJSON(t, "testdata/big-body", "--body-max", "99999")
	if hasRule(r, "SK019-R02") {
		t.Fatal("unexpected R02")
	}
}

func TestR03Positive(t *testing.T) { // case 3
	code, r := scanJSON(t, "testdata/big-context", "--context-max-bytes", "2048")
	if code != 1 || !hasRule(r, "SK019-R03") {
		t.Fatalf("code=%d %+v", code, r.Findings)
	}
}

func TestR03Negative(t *testing.T) {
	code, r := scanJSON(t, "testdata/big-context", "--context-max-bytes", "20000")
	if code != 0 || hasRule(r, "SK019-R03") {
		t.Fatalf("code=%d %+v", code, r.Findings)
	}
}

func TestR04PositiveAndSums(t *testing.T) { // case 4
	code, r := scanJSON(t, "--mcp", "testdata/tools40.json")
	if code != 1 || len(r.Items) != 40 {
		t.Fatalf("code=%d items=%d", code, len(r.Items))
	}
	sum, heavy := 0, 0
	for _, it := range r.Items {
		sum += it.Tokens
		if len(it.Rules) > 0 {
			heavy++
			if !strings.HasSuffix(it.Path, "tool_37") && !strings.HasSuffix(it.Path, "tool_38") && !strings.HasSuffix(it.Path, "tool_39") && !strings.HasSuffix(it.Path, "tool_40") {
				t.Errorf("light tool flagged: %s", it.Path)
			}
		}
	}
	if sum != r.Total || r.AlwaysLoad != sum || heavy != 4 {
		t.Fatalf("sum=%d total=%d always=%d heavy=%d", sum, r.Total, r.AlwaysLoad, heavy)
	}
}

func TestR04Negative(t *testing.T) {
	code, r := scanJSON(t, "--mcp", "testdata/tools40.json", "--tool-max", "100000")
	if code != 0 || hasRule(r, "SK019-R04") {
		t.Fatalf("code=%d", code)
	}
}

func TestR05PositiveAndNegative(t *testing.T) {
	code, r := scanJSON(t, "testdata/ok", "--budget", "5")
	if code != 1 || !hasRule(r, "SK019-R05") || len(r.Suggestions) == 0 {
		t.Fatalf("code=%d %+v", code, r.Findings)
	}
	code, r = scanJSON(t, "testdata/ok", "--budget", "100000")
	if code != 0 || hasRule(r, "SK019-R05") {
		t.Fatalf("code=%d", code)
	}
}

// --- e2e

func TestE2EEmptyFolder(t *testing.T) { // case 1
	code, r := scanJSON(t, t.TempDir())
	if code != 0 || r.Total != 0 || len(r.Items) != 0 {
		t.Fatalf("code=%d %+v", code, r)
	}
}

func TestE2EUnicodeMargin(t *testing.T) { // case 5
	code, out, _ := exec(t, "scan", "testdata/unicode")
	if code != 0 || !strings.Contains(out, "+-30%") || !strings.Contains(out, "bytes/4") {
		t.Fatalf("code=%d out=%s", code, out)
	}
}

func TestE2EMarginInJSON(t *testing.T) {
	_, r := scanJSON(t, "testdata/ok")
	if !strings.Contains(r.Margin, "+-15%") {
		t.Fatal(r.Margin)
	}
}

func TestE2EOkInstall(t *testing.T) {
	code, r := scanJSON(t, "testdata/ok")
	if code != 0 || len(r.Items) != 3 || r.OnDemand == 0 || r.AlwaysLoad == 0 {
		t.Fatalf("code=%d %+v", code, r)
	}
	if r.Total != r.AlwaysLoad+r.OnDemand {
		t.Fatal("total mismatch")
	}
}

func TestE2EDeterminism(t *testing.T) {
	_, a, _ := exec(t, "scan", "testdata", "--mcp", "testdata/tools40.json", "--format", "json")
	_, b, _ := exec(t, "scan", "testdata", "--mcp", "testdata/tools40.json", "--format", "json")
	if a != b || a == "" {
		t.Fatal("outputs differ")
	}
}

func TestE2ETop(t *testing.T) {
	_, out, _ := exec(t, "top", "testdata", "-n", "2", "--format", "json")
	var r report
	if err := json.Unmarshal([]byte(out), &r); err != nil || len(r.Items) != 2 {
		t.Fatalf("%v %d", err, len(r.Items))
	}
	if r.Items[0].Tokens < r.Items[1].Tokens {
		t.Fatal("not sorted")
	}
	_, md, _ := exec(t, "top", "testdata/ok")
	if !strings.Contains(md, "% of total") {
		t.Fatal(md)
	}
}

func TestE2EDiff(t *testing.T) {
	dir := t.TempDir()
	_, before, _ := exec(t, "scan", "testdata/big-context", "--format", "json")
	_, after, _ := exec(t, "scan", "testdata/ok", "--format", "json")
	bp, ap := filepath.Join(dir, "b.json"), filepath.Join(dir, "a.json")
	os.WriteFile(bp, []byte(before), 0o644)
	os.WriteFile(ap, []byte(after), 0o644)
	code, out, _ := exec(t, "diff", bp, ap, "--format", "json")
	if code != 0 || !strings.Contains(out, "\"total_delta\": -") {
		t.Fatalf("shrink: code=%d %s", code, out)
	}
	code, out, _ = exec(t, "diff", ap, bp)
	if code != 1 || !strings.Contains(out, "grew") {
		t.Fatalf("grow: code=%d %s", code, out)
	}
	if c, _, _ := exec(t, "diff", bp); c != 2 {
		t.Fatal("diff with one arg must be 2")
	}
	if c, _, _ := exec(t, "diff", bp, "testdata/tools-invalid.json"); c != 2 {
		t.Fatal("invalid report must be 2")
	}
}

func TestE2EUsageErrors(t *testing.T) {
	cases := [][]string{{}, {"scan"}, {"scan", "nope-missing-dir"}, {"scan", "--bogus", "x"}, {"frobnicate"},
		{"scan", "--mcp", "testdata/tools-invalid.json"}, {"scan", "--format", "xml", "testdata/ok"}}
	for _, c := range cases {
		if code, _, _ := exec(t, c...); code != 2 {
			t.Errorf("%v: code %d want 2", c, code)
		}
	}
}

func TestE2EVersionHelp(t *testing.T) {
	if c, out, _ := exec(t, "--version"); c != 0 || !strings.HasPrefix(out, "scc ") {
		t.Fatal(out)
	}
	if c, out, _ := exec(t, "--help"); c != 0 || !strings.Contains(out, "scc scan") {
		t.Fatal(out)
	}
}

func TestE2EMarkdownFindings(t *testing.T) {
	code, out, _ := exec(t, "scan", "testdata/long-desc")
	if code != 1 || !strings.Contains(out, "SK019-R01") || !strings.Contains(out, "Suggested trims") {
		t.Fatal(out)
	}
}
