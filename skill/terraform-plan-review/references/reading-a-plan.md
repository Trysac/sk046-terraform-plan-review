# Reading a plan JSON

- `resource_changes[]`: one entry per resource with `change.actions`: `create`, `update`, `delete`, `read`, `no-op`.
  `["delete","create"]` or `["create","delete"]` is a replacement.
- `change.replace_paths`: the attributes that force a replacement. Report their names.
- `resource_drift[]`: resources whose real state differs from the state file.
- `configuration`: provider and module version constraints.

## Rough cost reading

Say it is approximate and list the assumptions every time:

- Figures are rough monthly numbers per resource type chosen by you, not live prices.
- Creates add, deletes subtract, replacements and updates count as zero.
- Size, region, usage and data transfer are ignored.
- Types you have no figure for are unpriced; say so instead of guessing.

## Never

- Never print values of attributes, even when they look harmless. Names only.
- Never claim a plan is safe; say what the file shows and what it cannot show.
