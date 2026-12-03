package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

const version = "1.0.0"

type RuleInfo struct {
	ID       string `json:"id"`
	Severity string `json:"severity"`
	Title    string `json:"title"`
}

var rules = []RuleInfo{
	{"SK046-R01", "high or medium", "Resource deleted (high for stateful types such as databases, buckets, volumes, KMS keys)"},
	{"SK046-R02", "high or medium", "Resource replaced because of an immutable attribute"},
	{"SK046-R03", "medium", "Delete and create of the same type; possible rename without a moved block"},
	{"SK046-R04", "high", "Network rule newly opened to 0.0.0.0/0 or ::/0"},
	{"SK046-R05", "medium", "Drift: resource changed or deleted outside Terraform"},
	{"SK046-R06", "medium", "Approximate monthly cost delta over the threshold"},
	{"SK046-R07", "low", "Provider or module version not pinned"},
}

type Report struct {
	Tool     string    `json:"tool"`
	Version  string    `json:"version"`
	Plan     PlanInfo  `json:"plan"`
	Summary  Summary   `json:"summary"`
	Changes  []Change  `json:"changes"`
	Findings []Finding `json:"findings"`
	Cost     Cost      `json:"cost"`
	Drift    []Drift   `json:"drift"`
	Verdict  string    `json:"verdict"`
}

type PlanInfo struct {
	File             string `json:"file"`
	FormatVersion    string `json:"format_version"`
	TerraformVersion string `json:"terraform_version"`
}

func buildReport(a *Analysis, c Cost) Report {
	r := Report{Tool: "tfplanrev", Version: version,
		Plan:    PlanInfo{a.File, a.FormatVersion, a.TerraformVersion},
		Summary: a.Summary, Changes: a.Changes, Findings: a.Findings, Cost: c, Drift: a.Drift, Verdict: a.Verdict}
	if r.Changes == nil {
		r.Changes = []Change{}
	}
	if r.Findings == nil {
		r.Findings = []Finding{}
	}
	if r.Drift == nil {
		r.Drift = []Drift{}
	}
	return r
}

func writeJSON(w io.Writer, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	w.Write(b)
	w.Write([]byte("\n"))
}

func writeMD(w io.Writer, r Report) {
	fmt.Fprintf(w, "# Terraform plan review\n\nPlan: %s\n\n", r.Plan.File)
	s := r.Summary
	fmt.Fprintf(w, "Verdict: %s\n\n", r.Verdict)
	fmt.Fprintf(w, "Create %d, update %d, delete %d, replace %d, drift %d, findings %d\n\n", s.Create, s.Update, s.Delete, s.Replace, s.Drift, s.Findings)
	fmt.Fprintf(w, "## Findings\n\n")
	if len(r.Findings) == 0 {
		fmt.Fprintf(w, "None.\n\n")
	}
	for _, f := range r.Findings {
		fmt.Fprintf(w, "- %s [%s] %s: %s\n", f.Rule, f.Severity, f.Address, f.Message)
	}
	if len(r.Findings) > 0 {
		fmt.Fprintln(w)
	}
	if len(r.Changes) > 0 {
		fmt.Fprintf(w, "## Changes\n\n")
		for _, c := range r.Changes {
			extra := ""
			if len(c.SensitiveChanged) > 0 {
				extra = " (sensitive attributes changed: " + strings.Join(c.SensitiveChanged, ", ") + ")"
			}
			fmt.Fprintf(w, "- %s %s%s\n", strings.Join(c.Actions, "+"), c.Address, extra)
		}
		fmt.Fprintln(w)
	}
	writeCostMD(w, r.Cost)
	if len(r.Drift) > 0 {
		fmt.Fprintf(w, "## Drift\n\n")
		for _, d := range r.Drift {
			fmt.Fprintf(w, "- %s (%s): %s\n", d.Address, strings.Join(d.Actions, ","), strings.Join(d.Changed, ", "))
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "Attribute values are never printed; only names.\n")
}

func writeCostMD(w io.Writer, c Cost) {
	fmt.Fprintf(w, "## Estimated monthly cost delta (approximate)\n\n%+.2f USD per month\n\n", c.MonthlyDelta)
	for _, l := range c.ByType {
		fmt.Fprintf(w, "- %s x %+d: %+.2f USD\n", l.Type, l.Count, l.Monthly)
	}
	if len(c.Unpriced) > 0 {
		fmt.Fprintf(w, "- Unpriced types (counted as zero): %s\n", strings.Join(c.Unpriced, ", "))
	}
	fmt.Fprintf(w, "\nAssumptions:\n")
	for _, a := range c.Assumptions {
		fmt.Fprintf(w, "- %s\n", a)
	}
	fmt.Fprintln(w)
}

func writeRules(w io.Writer, format string) {
	if format == "json" {
		writeJSON(w, map[string]any{"tool": "tfplanrev", "version": version, "rules": rules})
		return
	}
	fmt.Fprintf(w, "# tfplanrev rules\n\n")
	for _, r := range rules {
		fmt.Fprintf(w, "- %s [%s] %s\n", r.ID, r.Severity, r.Title)
	}
}
