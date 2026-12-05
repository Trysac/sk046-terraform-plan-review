# Architecture

## Overview

`terraform-plan-review` (`sk046`) is a zero-dependency Go command-line tool. Risk review of a `terraform show -json` plan. It flags deletes and replacements, newly opened network rules, drift, unpinned versions and an approximate monthly cost delta, then gives a verdict. It reads one file, never touches a cloud, and never prints attribute values, only names.

## Components

| Path | Role |
|---|---|
| `*.go` (root) | Package `main`: `cost.go`, `main.go`, `plan.go`, `render.go`. |
| `testdata/` | Fixtures for unit and end-to-end tests. |
| `skill/` | Agent skill (`SKILL.md` and helper scripts) that wraps the CLI. |

Rules are identified as `SK046-Rnn`; [rules.md](rules.md) lists them and [usage.md](usage.md) shows
the commands, flags and exit codes.
