# Usage

## Commands

```text
tfplanrev review <plan.json|-> [--format json|md] [--prices prices.yaml] [--fail-on delete|replace|cost:N]
tfplanrev cost   <plan.json|-> [--format json|md] [--prices prices.yaml]
tfplanrev rules  [--format json|md]
tfplanrev --version | --help
```

`-` reads the plan from stdin; the file is then reported as `stdin`. The default format is `md`.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | no findings (or none of the kinds listed in `--fail-on`) |
| 1 | findings (with `--fail-on`: a listed kind is present) |
| 2 | bad flag, unreadable file, invalid or truncated JSON, JSON that is not a plan, bad prices file |

`--fail-on` takes a comma list: `delete` (any R01), `replace` (any R02), `cost:N` (monthly delta above N USD, which also sets the R06 threshold).
Without `--fail-on` any finding exits 1. The R06 threshold defaults to 100 USD.

## Prices file

```yaml
prices:
  aws_instance: 70
  aws_db_instance: 130
```

One `resource_type: number` per line, `#` comments, optional `prices:` header. A custom file replaces the built-in table.

## JSON schema (`review`)

```json
{
  "tool": "tfplanrev",
  "version": "1.0.0",
  "plan": {"file": "plan.json", "format_version": "1.2", "terraform_version": "1.9.0"},
  "summary": {"create": 0, "update": 0, "delete": 0, "replace": 0, "read": 0, "noop": 0, "drift": 0, "findings": 0},
  "changes": [{"address": "", "type": "", "actions": [], "kind": "replace", "stateful": true, "replace_paths": [], "reason": "", "sensitive_changed": []}],
  "findings": [{"rule": "SK046-R02", "severity": "high", "address": "", "message": "", "related": [], "attributes": []}],
  "cost": {"label": "approximate", "currency": "USD", "monthly_delta": 0, "by_type": [], "unpriced_types": [], "assumptions": []},
  "drift": [{"address": "", "type": "", "actions": [], "changed_attributes": []}],
  "verdict": "stop"
}
```

Findings are sorted by address, then rule. `verdict` is `apply`, `apply-with-changes` or `stop` (any high finding).
Output has no timestamps and is byte-identical between runs.

## No values in the output

The tool prints addresses, resource types, attribute names and paths. It never prints an attribute value,
including inside error messages. `sensitive_changed` lists names of sensitive attributes whose value changed.

## Related repositories

Extends u181-tf-plan-summary (risk by replace and delete) with cost, a verdict and the agent flow, and absorbs
u281-tf-drift-check in a single pass. It keeps their rule of never printing values.
