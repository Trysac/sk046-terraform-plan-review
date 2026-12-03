#!/bin/sh
# Counts the actions in a terraform show -json plan and lists deletes and replacements.
# Usage: sh summarize.sh plan.json
# Exit: 0 nothing destructive, 1 delete or replace found, 2 usage or input error.
set -eu
[ "$#" -eq 1 ] || { echo "usage: summarize.sh plan.json" >&2; exit 2; }
[ -f "$1" ] || { echo "error: cannot read $1" >&2; exit 2; }
tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT INT TERM
tr -d '\n\r' < "$1" |
  sed 's/[[:space:]]*\([],:{}[]\)[[:space:]]*/\1/g' |
  sed 's/"resource_drift":/\n#DRIFT\n/; s/"resource_changes":/\n#CHANGES\n/; s/"configuration":/\n#CONFIG\n/; s/"planned_values":/\n#PLANNED\n/; s/{"address":"/\n{"address":"/g' > "$tmp"
[ "$(tail -c 2 "$1" | tr -d '[:space:]')" = "}" ] || { echo "error: $1 looks truncated (no closing brace)" >&2; exit 2; }
grep -q '"format_version"' "$tmp" || { echo "error: $1 is not a terraform show -json plan" >&2; exit 2; }
grep -q '^#CHANGES$' "$tmp" || { echo "error: $1 has no resource_changes (truncated or not a plan)" >&2; exit 2; }
rc=0
awk '
function field(line, key,   m, s) {
  s = "\"" key "\":\""
  m = index(line, s)
  if (m == 0) return ""
  line = substr(line, m + length(s))
  return substr(line, 1, index(line, "\"") - 1)
}
BEGIN { sec = ""; create = 0; update = 0; del = 0; repl = 0; drift = 0; bad = 0 }
/^#DRIFT$/ { sec = "drift"; next }
/^#CHANGES$/ { sec = "changes"; next }
/^#(CONFIG|PLANNED)$/ { sec = "other"; next }
sec == "drift" && /^\{"address":"/ { drift++; print "SK046-R05 [medium] " field($0, "address") ": drift"; next }
sec == "changes" && /^\{"address":"/ {
  if ($0 ~ /"mode":"data"/) next
  addr = field($0, "address"); typ = field($0, "type")
  a = $0; m = index(a, "\"actions\":["); a = substr(a, m + 11); a = substr(a, 1, index(a, "]") - 1)
  st = (typ ~ /^(aws_db_instance|aws_rds_cluster|aws_s3_bucket|aws_ebs_volume|aws_kms_key|aws_dynamodb_table|aws_efs_file_system|azurerm_mssql_database|azurerm_storage_account|azurerm_managed_disk|azurerm_key_vault|google_sql_database_instance|google_storage_bucket|google_compute_disk)$/)
  sev = st ? "high" : "medium"
  if (a == "\"create\"") create++
  else if (a == "\"update\"") update++
  else if (a == "\"delete\"") { del++; bad = 1; print "SK046-R01 [" sev "] " addr ": delete" }
  else if (a == "\"delete\",\"create\"" || a == "\"create\",\"delete\"") { repl++; bad = 1; print "SK046-R02 [" sev "] " addr ": replace" }
}
END {
  print "# create " create " update " update " delete " del " replace " repl " drift " drift
  exit bad
}' "$tmp" > "$tmp.out" || rc=$?
LC_ALL=C sort "$tmp.out"
rm -f "$tmp.out"
exit "$rc"
