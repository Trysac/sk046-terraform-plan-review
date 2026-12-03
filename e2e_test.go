package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestE2EExitCodes(t *testing.T) {
	cases := []struct {
		args []string
		want int
	}{
		{[]string{"review", "testdata/plans/create_only.json"}, 0},
		{[]string{"review", "testdata/plans/empty.json"}, 0},
		{[]string{"review", "testdata/plans/delete_db.json"}, 1},
		{[]string{"review", "testdata/plans/truncated.json"}, 2},
		{[]string{"review", "testdata/plans/not_a_plan.json"}, 2},
		{[]string{"review", "testdata/plans/wrong_shape.json"}, 2},
		{[]string{"review", "testdata/plans/missing.json"}, 2},
		{[]string{"review"}, 2},
		{[]string{"review", "a.json", "b.json"}, 2},
		{[]string{"review", "testdata/plans/create_only.json", "--bogus"}, 2},
		{[]string{"review", "testdata/plans/create_only.json", "--format", "xml"}, 2},
		{[]string{"review", "testdata/plans/create_only.json", "--fail-on", "everything"}, 2},
		{[]string{"review", "testdata/plans/create_only.json", "--fail-on", "cost:abc"}, 2},
		{[]string{"review", "testdata/plans/create_only.json", "--prices", "testdata/prices/bad.yaml"}, 2},
		{[]string{"review", "testdata/plans/create_only.json", "--prices", "testdata/nope.yaml"}, 2},
		{[]string{"cost", "testdata/plans/delete_db.json"}, 0},
		{[]string{"rules"}, 0},
		{[]string{"frobnicate"}, 2},
		{[]string{}, 2},
		{[]string{"--version"}, 0},
		{[]string{"--help"}, 0},
	}
	for _, c := range cases {
		if got, _, _ := runCLI(c.args...); got != c.want {
			t.Errorf("%v: exit %d want %d", c.args, got, c.want)
		}
	}
}

func TestE2ECreateOnlyIsClean(t *testing.T) {
	code, out, _ := runCLI("review", "testdata/plans/create_only.json")
	if code != 0 || !strings.Contains(out, "Verdict: apply") {
		t.Errorf("exit %d\n%s", code, out)
	}
}

func TestE2EDeleteDatabaseR01(t *testing.T) {
	_, out, _ := runCLI("review", "testdata/plans/delete_db.json")
	if !strings.Contains(out, "SK046-R01") || !strings.Contains(out, "aws_db_instance.main") || !strings.Contains(out, "Verdict: stop") {
		t.Errorf("missing R01:\n%s", out)
	}
}

func TestE2EReplaceEngineR02(t *testing.T) {
	_, out, _ := runCLI("review", "testdata/plans/replace_engine.json")
	if !strings.Contains(out, "SK046-R02") || !strings.Contains(out, "engine") {
		t.Errorf("missing R02:\n%s", out)
	}
}

func TestE2ERenameR03(t *testing.T) {
	_, out, _ := runCLI("review", "testdata/plans/rename.json")
	if !strings.Contains(out, "SK046-R03") || !strings.Contains(out, "moved") {
		t.Errorf("missing R03:\n%s", out)
	}
}

func TestE2EDriftR05(t *testing.T) {
	_, out, _ := runCLI("review", "testdata/plans/drift.json")
	if !strings.Contains(out, "SK046-R05") || !strings.Contains(out, "## Drift") {
		t.Errorf("missing R05:\n%s", out)
	}
}

func TestE2ECostCommandLabelsApproximate(t *testing.T) {
	for _, f := range []string{"md", "json"} {
		_, out, _ := runCLI("cost", "testdata/plans/cost_big.json", "--format", f)
		if !strings.Contains(strings.ToLower(out), "approximate") || !strings.Contains(out, "ssumptions") && !strings.Contains(out, "assumptions") {
			t.Errorf("%s cost output must say approximate and list assumptions:\n%s", f, out)
		}
	}
	_, out, _ := runCLI("cost", "testdata/plans/create_only.json", "--prices", "testdata/prices/custom.yaml")
	if !strings.Contains(out, "+1000.00") {
		t.Errorf("custom prices not applied:\n%s", out)
	}
}

func TestE2ETruncatedReportsNoValues(t *testing.T) {
	code, out, errs := runCLI("review", "testdata/plans/truncated.json")
	if code != 2 || out != "" || !strings.Contains(errs, "truncated") {
		t.Errorf("exit %d out %q err %q", code, out, errs)
	}
}

func TestE2ENoAttributeValuesInOutput(t *testing.T) {
	secrets := []string{"EXAMPLE-SECRET-VALUE", "EXAMPLE-TOKEN-VALUE", "ami-0abc", "t3.micro", "db.t3.medium", "logs-example"}
	files, _ := filepath.Glob("testdata/plans/*.json")
	for _, f := range files {
		for _, args := range [][]string{
			{"review", f}, {"review", f, "--format", "json"}, {"cost", f}, {"cost", f, "--format", "json"},
		} {
			_, out, errs := runCLI(args...)
			for _, s := range secrets {
				if strings.Contains(out, s) || strings.Contains(errs, s) {
					t.Errorf("%v leaks %q", args, s)
				}
			}
		}
	}
}

func TestE2EStdin(t *testing.T) {
	b, _ := os.ReadFile("testdata/plans/delete_db.json")
	code, out, _ := runIn(string(b), "review", "-", "--format", "json")
	if code != 1 || !strings.Contains(out, `"file": "stdin"`) {
		t.Errorf("exit %d\n%s", code, out)
	}
}

func TestE2EDeterministic(t *testing.T) {
	for _, f := range []string{"mixed.json", "unpinned.json", "sensitive.json"} {
		for _, format := range []string{"md", "json"} {
			_, a, _ := runCLI("review", "testdata/plans/"+f, "--format", format)
			_, b, _ := runCLI("review", "testdata/plans/"+f, "--format", format)
			if a != b || a == "" {
				t.Fatalf("%s %s output differs between runs", f, format)
			}
		}
	}
}

func TestE2EFindingsSortedAndPathsRelative(t *testing.T) {
	r := report(t, "mixed.json")
	for i := 1; i < len(r.Findings); i++ {
		a, b := r.Findings[i-1], r.Findings[i]
		if a.Address > b.Address || (a.Address == b.Address && a.Rule > b.Rule) {
			t.Fatalf("not sorted: %v then %v", a, b)
		}
	}
	if r.Plan.File != "testdata/plans/mixed.json" || strings.Contains(r.Plan.File, `\`) {
		t.Errorf("plan file path: %s", r.Plan.File)
	}
}

func TestE2EEveryDeleteAndReplaceDetected(t *testing.T) {
	r := report(t, "mixed.json")
	got := map[string]string{}
	for _, f := range r.Findings {
		if f.Rule == "SK046-R01" || f.Rule == "SK046-R02" {
			got[f.Address] = f.Rule
		}
	}
	want := map[string]string{"aws_db_instance.main": "SK046-R02", "aws_s3_bucket.old": "SK046-R01", "aws_instance.web": "SK046-R01"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: got %q want %q", k, got[k], v)
		}
	}
}

func TestE2ERulesListing(t *testing.T) {
	_, md, _ := runCLI("rules")
	_, js, _ := runCLI("rules", "--format", "json")
	for i := 1; i <= 7; i++ {
		id := "SK046-R0" + string(rune('0'+i))
		if !strings.Contains(md, id) || !strings.Contains(js, id) {
			t.Errorf("rules listing misses %s", id)
		}
	}
}
