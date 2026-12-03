# Rules

All rules read the plan only. Attribute values are never printed.

## SK046-R01 delete

Severity: high for stateful types (databases, buckets, volumes, KMS keys), medium otherwise.
Detects: `change.actions` is exactly `["delete"]` on a managed resource.
Why: the data is gone after apply unless a backup exists.
Positive: `aws_db_instance.main` with `["delete"]`. Negative: a plan with only creates.
Fix: add `lifecycle { prevent_destroy = true }`, or back up first and confirm the delete is intended.

## SK046-R02 replace

Severity: high for stateful types, medium otherwise.
Detects: actions `["delete","create"]` or `["create","delete"]`. The message names `replace_paths` attributes.
Why: an immutable attribute changed (for example `engine`); the resource is destroyed and created again.
Positive: `aws_db_instance.main` with `replace_paths [["engine"]]`. Negative: an in-place update.
Fix: revert the attribute, create a new resource and migrate, or accept the loss after a backup.

## SK046-R03 delete and create of the same type

Severity: medium.
Detects: a pure delete and a pure create of one resource type in the same plan; pairs are matched in address order.
Why: this is often a rename without a `moved` block, which destroys real infrastructure.
Positive: `aws_instance.old` deleted and `aws_instance.new` created. Negative: a delete with no create of that type.
Fix: add `moved { from = aws_instance.old to = aws_instance.new }`.

## SK046-R04 network opened to the internet

Severity: high.
Detects: in a create, update or replace of a type whose name contains security_group, firewall, network_acl or
network_security, an attribute path holds `0.0.0.0/0` or `::/0` after the change and did not before.
Why: it exposes a port to everyone.
Positive: a new security group with an ingress `cidr_blocks` entry of `0.0.0.0/0`. Negative: the same rule with a private range, or a rule that was already open.
Fix: restrict the range, or put the service behind a load balancer.

## SK046-R05 drift

Severity: medium.
Detects: each entry in `resource_drift`. The message lists the names of changed top-level attributes.
Why: someone changed the resource outside Terraform; apply may undo it or fail.
Fix: decide whether to import the change into code or let Terraform revert it.

## SK046-R06 cost delta

Severity: medium.
Detects: the approximate monthly delta is above the threshold (default 100 USD, or `--fail-on cost:N`).
The estimate adds the type price for each create and subtracts it for each delete; replaces and updates count as zero.
Why: a surprise bill. The figure is approximate and ignores size, region and usage.
Fix: review sizes, or confirm the budget.

## SK046-R07 unpinned provider or module

Severity: low.
Detects: a provider with no constraint or only a lower bound; a registry module with no version or only a lower bound;
a git module source without `?ref=`. Local modules are ignored.
Why: an upgrade can change the plan without any code change.
Positive: provider constraint `>= 3.0`. Negative: `~> 5.0`.
Fix: pin with `~>` or an exact version.
