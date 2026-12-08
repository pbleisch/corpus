# Base kinds

The kinds a corpus copies into its own `docs/_schema/`. A copy is a version pin: a new release of this repository changes no corpus that does not copy again. docs/spec.md section 12 says what each binds.

`decision.yaml`, `desire.yaml`, `document.yaml` and `fact.yaml` are kept's at `29d819cf7a`, byte for byte, so a corpus that copied them from kept already has them. Their comments cite kept's decisions as `docs/decision/NNNN`; those are files in kept's repository. `policy.yaml` is slimmed: it binds `[statement, applies_to, on_fail]`.

Adding a field to a kind moves no hash. Changing a kind's `hash` list moves every hash of that kind, so it is a breaking change.
