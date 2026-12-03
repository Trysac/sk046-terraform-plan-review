# Process log

## Time
- Start: 2026-12-03T01:21:00Z
- End: 2026-12-03T01:29:00Z
- Total: about 8 minutes of build time

## Tokens
Builder agent (Sonnet) total for its first assignment: 123,372 tokens and 147 tool calls across 4 repos (sk039, sk045, sk046, sk035), about 30,800 tokens per repo. The orchestrator measured this from the agent usage report; per-repo values are an even split, not separate measurements.

## Errors, causes and fixes
| step | error | cause | fix |
| --- | --- | --- | --- |
| build | render.go did not compile | a python replace in a heredoc turned the backslash-n in Go source into real newlines | fixed the string escapes with the editor |
| lite script | sed reported an invalid character class | the bracket expression put the colon class in the wrong order | rewrote the class so the closing bracket comes first |
| lite script | truncated plan was not rejected | it still carried format_version | added a closing-brace check on the file tail, exit 2 |
| lite script | exit status lost | awk status disappears in a pipe | write to a temp file, capture the status, then sort |
| fmt | gofmt flagged plan.go | leftover spacing after removing fields | gofmt -w |

## Decisions
- R01 covers any pure delete (high for stateful types, medium otherwise); a replace is R02 only.
- Replace and update count as zero in the cost estimate.
- Cost is a flat price per resource type; it never reads size attributes, so no values are printed.
- R06 default threshold is 100 USD; --fail-on narrows which kinds exit 1.
- R07 treats a lower bound only as unpinned; git sources need a ref; local modules are ignored.
- Findings are sorted by address, then rule.
- The lite and pro scripts are approximate (sed and awk flattening); the Go CLI is the exact engine and covers R06 and R07.

## Verification
- scripts/check.sh green: 14 unit tests, 14 e2e tests, exit codes, determinism, lite script.
- Pro scripts run once on the fixtures: risk.sh on mixed.json reported R01, R02, R03, R04 and R05; estimate.sh on cost_big.json printed +390.00 USD, approximate, with assumptions; truncated.json exits 2 on both.
- Pro tests/run.sh: 25 passed, 0 failed.
