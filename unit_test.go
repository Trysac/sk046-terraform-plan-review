package main

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func runCLI(args ...string) (int, string, string) {
	return runIn("", args...)
}

func runIn(stdin string, args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errb)
	return code, out.String(), errb.String()
}

func report(t *testing.T, file string, extra ...string) Report {
	t.Helper()
	args := append([]string{"review", "testdata/plans/" + file, "--format", "json"}, extra...)
	_, out, errs := runCLI(args...)
	var r Report
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("%s: bad json: %v\n%s\n%s", file, err, out, errs)
	}
	return r
}

func ruleIDs(r Report) []string {
	ids := []string{}
	for _, f := range r.Findings {
		ids = append(ids, strings.TrimPrefix(f.Rule, "SK046-"))
	}
	return ids
}

func TestUnitRuleFixtures(t *testing.T) {
	cases := []struct {
		file string
		want []string
	}{
		{"create_only.json", []string{}},
		{"empty.json", []string{}},
		{"noop_and_data.json", []string{}},
		{"delete_db.json", []string{"R01"}},
		{"delete_instance.json", []string{"R01"}},
		{"replace_engine.json", []string{"R02"}},
		{"replace_cbd.json", []string{"R02"}},
		{"rename.json", []string{"R01", "R03"}},
		{"drift.json", []string{"R05"}},
		{"drift_deleted.json", []string{"R05"}},
		{"open_sg.json", []string{"R04"}},
		{"closed_sg.json", []string{}},
		{"open_sg_unchanged.json", []string{}},
		{"open_sg_update.json", []string{"R04"}},
		{"cost_big.json", []string{"R06"}},
		{"cost_unpriced.json", []string{}},
		{"unpinned.json", []string{"R07", "R07", "R07", "R07", "R07"}},
		{"no_config.json", []string{}},
		{"sensitive.json", []string{}},
	}
	for _, c := range cases {
		got := ruleIDs(report(t, c.file))
		if c.file == "unpinned.json" {
			got = got[:0:0]
			for _, f := range report(t, c.file).Findings {
				got = append(got, strings.TrimPrefix(f.Rule, "SK046-"))
			}
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v want %v", c.file, got, c.want)
		}
	}
}

func TestUnitStatefulSeverity(t *testing.T) {
	if f := report(t, "delete_db.json").Findings[0]; f.Severity != "high" {
		t.Errorf("stateful delete must be high, got %s", f.Severity)
	}
	if f := report(t, "delete_instance.json").Findings[0]; f.Severity != "medium" {
		t.Errorf("stateless delete must be medium, got %s", f.Severity)
	}
}

func TestUnitReplaceCause(t *testing.T) {
	r := report(t, "replace_engine.json")
	if r.Changes[0].Kind != "replace" || !reflect.DeepEqual(r.Changes[0].ReplacePaths, []string{"engine"}) {
		t.Errorf("replace change: %+v", r.Changes[0])
	}
	if !strings.Contains(r.Findings[0].Message, "engine") {
		t.Errorf("message must name the attribute: %s", r.Findings[0].Message)
	}
	if k := report(t, "replace_cbd.json").Changes[0].Kind; k != "replace" {
		t.Errorf("create-then-delete must count as replace, got %s", k)
	}
}

func TestUnitSummaryCounts(t *testing.T) {
	s := report(t, "mixed.json").Summary
	want := Summary{Create: 2, Delete: 2, Replace: 1, Drift: 1, Findings: s.Findings}
	if s != want {
		t.Errorf("summary %+v want %+v", s, want)
	}
	if n := report(t, "noop_and_data.json").Summary; n.Noop != 1 || n.Read != 1 {
		t.Errorf("noop/read counts: %+v", n)
	}
}

func TestUnitRenamePairsAndRelated(t *testing.T) {
	for _, f := range report(t, "rename.json").Findings {
		if f.Rule == "SK046-R03" && !reflect.DeepEqual(f.Related, []string{"aws_instance.new"}) {
			t.Errorf("R03 related: %v", f.Related)
		}
	}
}

func TestUnitDriftAttributesAreNames(t *testing.T) {
	d := report(t, "drift.json").Drift
	if len(d) != 1 || !reflect.DeepEqual(d[0].Changed, []string{"instance_type"}) {
		t.Errorf("drift: %+v", d)
	}
}

func TestUnitSensitiveChangedNamesOnly(t *testing.T) {
	c := report(t, "sensitive.json").Changes[0]
	if !reflect.DeepEqual(c.SensitiveChanged, []string{"password"}) {
		t.Errorf("sensitive changed: %v (token did not change)", c.SensitiveChanged)
	}
}

func TestUnitCostDefaultAndCustom(t *testing.T) {
	if d := report(t, "cost_big.json").Cost.MonthlyDelta; d != 390 {
		t.Errorf("default delta %v want 390", d)
	}
	if d := report(t, "delete_db.json").Cost.MonthlyDelta; d != -130 {
		t.Errorf("delete delta %v want -130", d)
	}
	r := report(t, "create_only.json", "--prices", "testdata/prices/custom.yaml")
	if r.Cost.MonthlyDelta != 1000 || r.Cost.Label != "approximate" {
		t.Errorf("custom cost: %+v", r.Cost)
	}
	if ids := ruleIDs(r); !reflect.DeepEqual(ids, []string{"R06"}) {
		t.Errorf("custom prices should trigger R06: %v", ids)
	}
	if u := report(t, "cost_unpriced.json").Cost.Unpriced; !reflect.DeepEqual(u, []string{"aws_sqs_queue"}) {
		t.Errorf("unpriced: %v", u)
	}
	if r := report(t, "create_only.json"); len(r.Cost.Assumptions) == 0 {
		t.Error("cost must carry assumptions")
	}
}

func TestUnitReplaceCostIsZero(t *testing.T) {
	if d := report(t, "replace_engine.json").Cost.MonthlyDelta; d != 0 {
		t.Errorf("replace delta %v want 0", d)
	}
}

func TestUnitFailOnThreshold(t *testing.T) {
	cases := []struct {
		file, flag string
		want       int
	}{
		{"cost_big.json", "cost:1000", 0},
		{"cost_big.json", "cost:300", 1},
		{"delete_db.json", "replace", 0},
		{"delete_db.json", "delete", 1},
		{"replace_engine.json", "replace", 1},
		{"open_sg.json", "delete,replace", 0},
	}
	for _, c := range cases {
		code, _, _ := runCLI("review", "testdata/plans/"+c.file, "--fail-on", c.flag)
		if code != c.want {
			t.Errorf("%s --fail-on %s: exit %d want %d", c.file, c.flag, code, c.want)
		}
	}
}

func TestUnitVerdict(t *testing.T) {
	cases := map[string]string{
		"create_only.json": "apply", "delete_db.json": "stop", "drift.json": "apply-with-changes", "open_sg.json": "stop",
	}
	for f, want := range cases {
		if got := report(t, f).Verdict; got != want {
			t.Errorf("%s verdict %s want %s", f, got, want)
		}
	}
}

func TestUnitParsePlanErrors(t *testing.T) {
	for name, in := range map[string]string{
		"empty": "", "garbage": "nope", "truncated": `{"format_version":"1.2","resource_changes":[`,
		"no version": `{"a":1}`, "wrong shape": `{"format_version":"1","resource_changes":3}`,
	} {
		if _, err := ParsePlan([]byte(in)); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
	if _, err := ParsePlan([]byte(`{"format_version":"1.2"}`)); err != nil {
		t.Errorf("minimal plan: %v", err)
	}
}

func TestUnitPinnedRules(t *testing.T) {
	for c, want := range map[string]bool{"": true, ">= 3.0": true, "~> 5.0": false, "5.1.0": false, ">= 1.0, < 2.0": false, "= 1.2.3": false} {
		if got := unpinned(c); got != want {
			t.Errorf("unpinned(%q) = %v want %v", c, got, want)
		}
	}
}

func TestUnitLoadPrices(t *testing.T) {
	p, err := LoadPrices("testdata/prices/custom.yaml")
	if err != nil || p["aws_instance"] != 1000 || p["aws_s3_bucket"] != 0 {
		t.Errorf("prices %v err %v", p, err)
	}
	if _, err := LoadPrices("testdata/prices/bad.yaml"); err == nil {
		t.Error("bad prices must fail")
	}
	d := t.TempDir() + "/p.yaml"
	os.WriteFile(d, []byte("aws_instance: -5\n"), 0o644)
	if _, err := LoadPrices(d); err == nil {
		t.Error("negative price must fail")
	}
}
