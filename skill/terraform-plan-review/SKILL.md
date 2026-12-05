---
name: terraform-plan-review
description: "Review a terraform show -json plan: flag deletes and replacements, estimate rough monthly cost delta by resource type, surface drift, and give a go/no-go summary. File-only, no cloud access. Use when a Terraform plan is ready for review before apply."
metadata:
  version: "1.0.0"
---

# Terraform plan review

Review a plan file before anyone runs `terraform apply`. Work on the JSON file only. Never run Terraform,
never connect to a cloud account, never print attribute values (names only).

## When to use

- "Review this plan before applying", "what gets destroyed or replaced?", "how much would the monthly cost change?", "is there drift?"
- A `plan.json` file or the output of `terraform show -json`.

## When NOT to use

- Accurate cost figures for a budget decision: use iac-cost-impact-review, or a pricing tool such as Infracost; these estimates are rough.
- Secrets in Terraform code or state: use iac-secrets-review.
- Architecture quality of the infrastructure (reliability, security pillars): use well-architected-iac-review.
- Raw HCL without a plan: generate `terraform show -json` first; the skill reads plans.
- Applying the plan: the review is file-only and never touches the cloud.

## Flow

1. Ask the user to produce the file: `terraform plan -out=tfplan && terraform show -json tfplan > plan.json`.
2. Run the counter: `sh scripts/summarize.sh plan.json`. It lists every delete and replace and counts actions.
3. Read the deletes and replaces first. For each one say what is lost and why it happens (see `references/destructive-types.md`).
4. Check the drift lines: the real world differs from the state, so apply will also change that.
5. Give a rough cost reading only as an approximation and state the assumptions (`references/reading-a-plan.md`).
6. Recommend `lifecycle { prevent_destroy = true }`, a `moved` block for a rename, or applying in stages.
7. End with a verdict: apply, apply with changes, or stop.

## Script

```sh
sh scripts/summarize.sh path/to/plan.json
```

Prints `SK046-R01` for deletes, `SK046-R02` for replaces and `SK046-R05` for drift, then a count line.
Exit 0 when nothing is deleted or replaced, 1 when something is, 2 on a usage error or a file that is
truncated or is not a plan. It flattens the JSON with sed and awk, so it is approximate: it never reads
attribute values and does not find the causes of a replacement.

## Verdict guide

- Stop: a stateful resource is deleted or replaced, or a network rule opens to the whole internet.
- Apply with changes: other deletes, drift, a rename without `moved`, unpinned versions.
- Apply: only creates and in-place updates.

## Limits

- Costs are the agent's own rough figures, not prices from a cloud. Always call them approximate.
- The plan shows what Terraform will do, not whether the change is safe for the application.
- The full tool with R01 to R07, causes of replacement and cost tables is the `tfplanrev` CLI and the pro package.
