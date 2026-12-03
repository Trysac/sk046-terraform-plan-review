# tfplanrev

Risk review of a `terraform show -json` plan. It flags deletes and replacements, newly opened
network rules, drift, unpinned versions and an approximate monthly cost delta, then gives a verdict.
It reads one file, never touches a cloud, and never prints attribute values, only names.

Includes an agent skill (`skill/terraform-plan-review`) that works without compiling anything.

## Install

Go 1.22 or newer, standard library only.

```sh
go build -o tfplanrev .
```

Skill only: copy `skill/terraform-plan-review` into your agent skills folder and run `sh scripts/summarize.sh plan.json`.

## Usage

```sh
terraform plan -out=tfplan && terraform show -json tfplan > plan.json
tfplanrev review plan.json
tfplanrev review plan.json --format json --fail-on delete,replace,cost:200
tfplanrev review - < plan.json
tfplanrev cost plan.json --prices prices.yaml
tfplanrev rules
```

Example output:

```text
# Terraform plan review

Verdict: stop

## Findings

- SK046-R02 [high] aws_db_instance.main: resource is destroyed and created again; forced by attribute engine; stateful data is lost
```

## Rules

| Rule | What |
| --- | --- |
| SK046-R01 | delete, high for stateful types |
| SK046-R02 | replace, with the attributes that force it |
| SK046-R03 | delete and create of one type, a possible rename without `moved` |
| SK046-R04 | network rule opened to 0.0.0.0/0 or ::/0 |
| SK046-R05 | drift |
| SK046-R06 | approximate monthly cost delta over the threshold |
| SK046-R07 | provider or module version not pinned |

## Exit codes

- 0 no risks over the threshold
- 1 risks found (with `--fail-on`, only the listed kinds)
- 2 usage or input error, including a truncated or invalid plan

## Cost

Costs are rough monthly figures per resource type, labelled approximate, with their assumptions in every
output. Pass your own table with `--prices`.

## More

- [docs/usage.md](docs/usage.md) CLI reference and JSON schema
- [docs/rules.md](docs/rules.md) every rule with examples
- [docs/process-log.md](docs/process-log.md) how it was built
- [skill/terraform-plan-review](skill/terraform-plan-review/SKILL.md) the lite skill

Run `sh scripts/check.sh` to build and test everything.

MIT licensed.
