# corpus

The corpus model: its specification (`docs/spec.md`), its `norm:1` vectors (`testdata/vectors/`), its base kinds (`kinds/`), the Go packages that implement it, and the `corpus` command (`cmd/corpus`). `docs/provenance.md` says what was lifted from kept.

## Layout

- `*.go` at the root: package `corpus`, reading and checking a corpus.
- `schema/`: reading `_schema/<type>.yaml`.
- `bind/`: the `norm:1` binding hash.
- `cmd/corpus/`: the command: check, list, new, export, hash, version, help.
- `testdata/vectors/`: the conformance vectors. `testdata/golden/`: kept's own output over kept's corpus and writ's vectors. `testdata/corpus`, `testdata/duplicate`: kept's test fixtures.

## Checks

```sh
go vet ./...
go test ./...
golangci-lint run ./...
```

## Rules

- `norm:1` does not change: not the preimage, the text normalization, the section identifier rule, the domain string `kept/binding-hash`, or the scalar typing. A change to any of them is `norm:2` (docs/spec.md section 14). If a vector or a golden hash fails, the code is wrong, not the vector.
- Every digest in `testdata/vectors/` was printed by kept at 29d819cf7a. Do not regenerate them from this repository's code.
- `github.com/goccy/go-yaml` is pinned: its scalar typing is part of the hash. Upgrade it only with every test passing.
- `kinds/decision.yaml`, `desire.yaml`, `document.yaml` and `fact.yaml` stay byte for byte kept's; a test checks it. Changing a base kind's `hash` list is a breaking change.
- The `--json` outputs name their format (`corpus-check/1`, `corpus-export/1`). Removing or renaming a key is a new number.
- Commit messages and pull requests credit no agent or tool: no co-author trailers, session links or generated-by lines.
