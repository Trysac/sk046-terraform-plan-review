package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// ---- raw plan model (terraform show -json) ----

type rawPlan struct {
	FormatVersion    string     `json:"format_version"`
	TerraformVersion string     `json:"terraform_version"`
	ResourceDrift    []rawRC    `json:"resource_drift"`
	ResourceChanges  []rawRC    `json:"resource_changes"`
	Configuration    *rawConfig `json:"configuration"`
}

type rawRC struct {
	Address         string    `json:"address"`
	PreviousAddress string    `json:"previous_address"`
	Mode            string    `json:"mode"`
	Type            string    `json:"type"`
	ActionReason    string    `json:"action_reason"`
	Change          rawChange `json:"change"`
}

type rawChange struct {
	Actions        []string `json:"actions"`
	Before         any      `json:"before"`
	After          any      `json:"after"`
	AfterSensitive any      `json:"after_sensitive"`
	ReplacePaths   []any    `json:"replace_paths"`
}

type rawConfig struct {
	ProviderConfig map[string]rawProvider `json:"provider_config"`
	RootModule     rawModule              `json:"root_module"`
}

type rawProvider struct {
	Name              string `json:"name"`
	VersionConstraint string `json:"version_constraint"`
}

type rawModule struct {
	ModuleCalls map[string]rawModuleCall `json:"module_calls"`
}

type rawModuleCall struct {
	Source            string    `json:"source"`
	VersionConstraint string    `json:"version_constraint"`
	Module            rawModule `json:"module"`
}

// ---- report model ----

type Change struct {
	Address          string   `json:"address"`
	Type             string   `json:"type"`
	Actions          []string `json:"actions"`
	Kind             string   `json:"kind"`
	Stateful         bool     `json:"stateful"`
	ReplacePaths     []string `json:"replace_paths,omitempty"`
	Reason           string   `json:"reason,omitempty"`
	SensitiveChanged []string `json:"sensitive_changed,omitempty"`
}

type Finding struct {
	Rule       string   `json:"rule"`
	Severity   string   `json:"severity"`
	Address    string   `json:"address"`
	Message    string   `json:"message"`
	Related    []string `json:"related,omitempty"`
	Attributes []string `json:"attributes,omitempty"`
}

type Drift struct {
	Address string   `json:"address"`
	Type    string   `json:"type"`
	Actions []string `json:"actions"`
	Changed []string `json:"changed_attributes"`
}

type Summary struct {
	Create   int `json:"create"`
	Update   int `json:"update"`
	Delete   int `json:"delete"`
	Replace  int `json:"replace"`
	Read     int `json:"read"`
	Noop     int `json:"noop"`
	Drift    int `json:"drift"`
	Findings int `json:"findings"`
}

type Analysis struct {
	File             string
	FormatVersion    string
	TerraformVersion string
	Summary          Summary
	Changes          []Change
	Drift            []Drift
	Findings         []Finding
	Verdict          string
	deltaItems       []costItem
}

type costItem struct {
	typ   string
	count int // +1 create, -1 delete
}

var statefulTypes = map[string]bool{
	"aws_db_instance": true, "aws_rds_cluster": true, "aws_rds_cluster_instance": true, "aws_s3_bucket": true,
	"aws_ebs_volume": true, "aws_kms_key": true, "aws_dynamodb_table": true, "aws_efs_file_system": true,
	"aws_elasticache_cluster": true, "aws_elasticache_replication_group": true, "aws_opensearch_domain": true,
	"aws_elasticsearch_domain": true, "aws_redshift_cluster": true, "aws_secretsmanager_secret": true,
	"aws_ecr_repository": true, "aws_docdb_cluster": true, "aws_neptune_cluster": true,
	"azurerm_mssql_database": true, "azurerm_mssql_server": true, "azurerm_postgresql_flexible_server": true,
	"azurerm_mysql_flexible_server": true, "azurerm_storage_account": true, "azurerm_managed_disk": true,
	"azurerm_key_vault": true, "azurerm_cosmosdb_account": true, "azurerm_redis_cache": true,
	"google_sql_database_instance": true, "google_storage_bucket": true, "google_compute_disk": true,
	"google_kms_crypto_key": true, "google_kms_key_ring": true, "google_bigquery_dataset": true,
	"google_bigquery_table": true, "google_spanner_instance": true, "google_firestore_database": true,
}

var networkTypeHints = []string{"security_group", "firewall", "network_acl", "network_security"}

func isStateful(t string) bool { return statefulTypes[t] }

func kindOf(actions []string) string {
	switch {
	case len(actions) == 2 && ((actions[0] == "delete" && actions[1] == "create") || (actions[0] == "create" && actions[1] == "delete")):
		return "replace"
	case len(actions) == 1:
		switch actions[0] {
		case "create", "delete", "update", "read":
			return actions[0]
		case "no-op":
			return "noop"
		}
	}
	return "other"
}

// ParsePlan decodes a plan and checks that it looks like terraform show -json output.
func ParsePlan(data []byte) (*rawPlan, error) {
	var p rawPlan
	if err := json.Unmarshal(data, &p); err != nil {
		var se *json.SyntaxError
		if errors.As(err, &se) {
			return nil, fmt.Errorf("invalid JSON at byte %d", se.Offset)
		}
		if strings.Contains(err.Error(), "unexpected end") {
			return nil, errors.New("invalid JSON: input is truncated")
		}
		var te *json.UnmarshalTypeError
		if errors.As(err, &te) {
			return nil, fmt.Errorf("unexpected shape of field %q", te.Field)
		}
		return nil, errors.New("invalid JSON")
	}
	if p.FormatVersion == "" {
		return nil, errors.New("not a terraform plan: missing format_version")
	}
	return &p, nil
}

func pathName(p []any) string {
	var b strings.Builder
	for i, e := range p {
		switch v := e.(type) {
		case string:
			if i > 0 {
				b.WriteByte('.')
			}
			b.WriteString(v)
		case float64:
			fmt.Fprintf(&b, "[%d]", int(v))
		}
	}
	return b.String()
}

func changedKeys(before, after any) []string {
	bm, _ := before.(map[string]any)
	am, _ := after.(map[string]any)
	seen := map[string]bool{}
	var out []string
	for k := range bm {
		seen[k] = true
	}
	for k := range am {
		seen[k] = true
	}
	for k := range seen {
		if !reflect.DeepEqual(bm[k], am[k]) {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func truthy(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case map[string]any:
		return len(t) > 0
	case []any:
		return len(t) > 0
	}
	return false
}

func sensitiveChanged(c rawChange) []string {
	sm, _ := c.AfterSensitive.(map[string]any)
	var out []string
	for _, k := range changedKeys(c.Before, c.After) {
		if truthy(sm[k]) {
			out = append(out, k)
		}
	}
	return out
}

// openPaths lists attribute paths (names only) whose string value is an open CIDR.
func openPaths(v any, path string, out map[string]bool) {
	switch t := v.(type) {
	case string:
		if t == "0.0.0.0/0" || t == "::/0" {
			out[path] = true
		}
	case map[string]any:
		for k, e := range t {
			p := k
			if path != "" {
				p = path + "." + k
			}
			openPaths(e, p, out)
		}
	case []any:
		for i, e := range t {
			openPaths(e, fmt.Sprintf("%s[%d]", path, i), out)
		}
	}
}

func isNetworkType(t string) bool {
	for _, h := range networkTypeHints {
		if strings.Contains(t, h) {
			return true
		}
	}
	return false
}

func unpinned(c string) bool {
	c = strings.TrimSpace(c)
	if c == "" {
		return true
	}
	if strings.HasPrefix(c, "~>") || strings.Contains(c, "<") {
		return false
	}
	return strings.Contains(c, ">") || strings.Contains(c, "!=")
}

func localSource(s string) bool { return strings.HasPrefix(s, "./") || strings.HasPrefix(s, "../") }

func gitSource(s string) bool {
	return strings.HasPrefix(s, "git::") || strings.HasPrefix(s, "github.com/") || strings.HasPrefix(s, "git@")
}

func severityStateful(st bool) string {
	if st {
		return "high"
	}
	return "medium"
}

// Analyze applies every rule. costThreshold is the monthly USD delta above which R06 fires.
func Analyze(file string, p *rawPlan, prices map[string]float64, costThreshold float64) *Analysis {
	a := &Analysis{File: file, FormatVersion: p.FormatVersion, TerraformVersion: p.TerraformVersion}
	var deletes, creates []rawRC
	for _, rc := range p.ResourceChanges {
		k := kindOf(rc.Change.Actions)
		switch k {
		case "create":
			a.Summary.Create++
		case "update":
			a.Summary.Update++
		case "delete":
			a.Summary.Delete++
		case "replace":
			a.Summary.Replace++
		case "read":
			a.Summary.Read++
		case "noop":
			a.Summary.Noop++
			continue
		}
		managed := rc.Mode != "data"
		ch := Change{Address: rc.Address, Type: rc.Type, Actions: append([]string{}, rc.Change.Actions...), Kind: k,
			Stateful: isStateful(rc.Type), Reason: rc.ActionReason, SensitiveChanged: sensitiveChanged(rc.Change)}
		for _, rp := range rc.Change.ReplacePaths {
			if l, ok := rp.([]any); ok {
				ch.ReplacePaths = append(ch.ReplacePaths, pathName(l))
			}
		}
		sort.Strings(ch.ReplacePaths)
		a.Changes = append(a.Changes, ch)
		if !managed {
			continue
		}
		switch k {
		case "delete":
			deletes = append(deletes, rc)
			a.deltaItems = append(a.deltaItems, costItem{rc.Type, -1})
			msg := "resource is deleted"
			if ch.Stateful {
				msg = "stateful resource is deleted; its data is lost unless backed up"
			}
			a.add(Finding{Rule: "SK046-R01", Severity: severityStateful(ch.Stateful), Address: rc.Address, Message: msg})
		case "replace":
			a.deltaItems = append(a.deltaItems, costItem{rc.Type, 0})
			msg := "resource is destroyed and created again"
			if len(ch.ReplacePaths) > 0 {
				msg += "; forced by attribute " + strings.Join(ch.ReplacePaths, ", ")
			} else if rc.ActionReason != "" {
				msg += "; reason " + rc.ActionReason
			}
			if ch.Stateful {
				msg += "; stateful data is lost"
			}
			a.add(Finding{Rule: "SK046-R02", Severity: severityStateful(ch.Stateful), Address: rc.Address, Message: msg, Attributes: ch.ReplacePaths})
		case "create":
			creates = append(creates, rc)
			a.deltaItems = append(a.deltaItems, costItem{rc.Type, 1})
		}
		if (k == "create" || k == "update" || k == "replace") && isNetworkType(rc.Type) {
			after, before := map[string]bool{}, map[string]bool{}
			openPaths(rc.Change.After, "", after)
			openPaths(rc.Change.Before, "", before)
			var added []string
			for path := range after {
				if !before[path] {
					added = append(added, path)
				}
			}
			sort.Strings(added)
			if len(added) > 0 {
				a.add(Finding{Rule: "SK046-R04", Severity: "high", Address: rc.Address, Attributes: added,
					Message: "rule opens access to the whole internet at " + strings.Join(added, ", ")})
			}
		}
	}
	// R03: a delete and a create of the same type may be a rename without a moved block.
	byType := func(l []rawRC) map[string][]string {
		m := map[string][]string{}
		for _, r := range l {
			m[r.Type] = append(m[r.Type], r.Address)
		}
		for _, v := range m {
			sort.Strings(v)
		}
		return m
	}
	dm, cm := byType(deletes), byType(creates)
	for t, d := range dm {
		c := cm[t]
		for i := 0; i < len(d) && i < len(c); i++ {
			a.add(Finding{Rule: "SK046-R03", Severity: "medium", Address: d[i], Related: []string{c[i]},
				Message: "deleted while " + c[i] + " of the same type is created; if this is a rename, add a moved block"})
		}
	}
	// R05: drift.
	for _, rc := range p.ResourceDrift {
		d := Drift{Address: rc.Address, Type: rc.Type, Actions: append([]string{}, rc.Change.Actions...), Changed: changedKeys(rc.Change.Before, rc.Change.After)}
		if d.Changed == nil {
			d.Changed = []string{}
		}
		a.Drift = append(a.Drift, d)
		msg := "changed outside Terraform"
		if kindOf(rc.Change.Actions) == "delete" {
			msg = "deleted outside Terraform"
		} else if len(d.Changed) > 0 {
			msg += "; attributes " + strings.Join(d.Changed, ", ")
		}
		a.add(Finding{Rule: "SK046-R05", Severity: "medium", Address: rc.Address, Message: msg, Attributes: d.Changed})
	}
	sort.Slice(a.Drift, func(i, j int) bool { return a.Drift[i].Address < a.Drift[j].Address })
	a.Summary.Drift = len(a.Drift)
	// R07: unpinned providers and modules.
	if p.Configuration != nil {
		names := make([]string, 0, len(p.Configuration.ProviderConfig))
		for k := range p.Configuration.ProviderConfig {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			pc := p.Configuration.ProviderConfig[k]
			if unpinned(pc.VersionConstraint) {
				a.add(Finding{Rule: "SK046-R07", Severity: "low", Address: "provider[" + k + "]", Message: "provider version is not pinned to an upper bound"})
			}
		}
		a.moduleRules("", p.Configuration.RootModule)
	}
	// R06: cost.
	cost := ComputeCost(a, prices)
	if cost.MonthlyDelta > costThreshold {
		a.add(Finding{Rule: "SK046-R06", Severity: "medium", Address: "plan",
			Message: fmt.Sprintf("approximate monthly cost delta %+.2f USD is over the threshold of %.2f USD", cost.MonthlyDelta, costThreshold)})
	}
	sort.SliceStable(a.Changes, func(i, j int) bool { return a.Changes[i].Address < a.Changes[j].Address })
	sort.SliceStable(a.Findings, func(i, j int) bool {
		x, y := a.Findings[i], a.Findings[j]
		if x.Address != y.Address {
			return x.Address < y.Address
		}
		return x.Rule < y.Rule
	})
	a.Summary.Findings = len(a.Findings)
	a.Verdict = "apply"
	for _, f := range a.Findings {
		if f.Severity == "high" {
			a.Verdict = "stop"
			break
		}
		a.Verdict = "apply-with-changes"
	}
	return a
}

func (a *Analysis) add(f Finding) { a.Findings = append(a.Findings, f) }

func (a *Analysis) moduleRules(prefix string, m rawModule) {
	names := make([]string, 0, len(m.ModuleCalls))
	for k := range m.ModuleCalls {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		mc := m.ModuleCalls[k]
		addr := prefix + "module." + k
		if !localSource(mc.Source) {
			bad := false
			if gitSource(mc.Source) {
				bad = !strings.Contains(mc.Source, "?ref=")
			} else {
				bad = unpinned(mc.VersionConstraint)
			}
			if bad {
				a.add(Finding{Rule: "SK046-R07", Severity: "low", Address: addr, Message: "module version is not pinned"})
			}
		}
		a.moduleRules(addr+".", mc.Module)
	}
}
