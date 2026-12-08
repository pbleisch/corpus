# corpus

corpus keeps a project's decisions, policies, facts, desires and documents as typed markdown files in its git repository. It has three parts: a specification of that model, a command that checks a corpus and makes new entries, and `norm:1`, a binding hash of an entry that other tools can key approvals to.

```sh
go install github.com/pbleisch/corpus/cmd/corpus@latest
```

**Status:** v0.1.0. The `norm:1` hash is fixed: a change to it would be `norm:2` ([docs/spec.md section 14](docs/spec.md#14-changing-this-specification)). The command, the Go packages and the `--json` formats may still change before 1.0. **Licence:** MIT, see [LICENSE](LICENSE).

## What a corpus is

A corpus is a directory of entries, one file each, with YAML frontmatter, under `docs/` in the repository it describes. Each type has a schema, `docs/_schema/<type>.yaml`, that says which fields it has, which sections its body has, which links it may make, and which fields bind. [docs/spec.md](docs/spec.md) is the specification, and [kinds/](kinds/) holds the base kinds a corpus copies.

The binding hash is a digest of exactly the fields a schema says bind, normalized so that line endings, Unicode form and trailing spaces do not change it. A tool that records approvals keys them to it, so editing a binding field ends the match; [writ](https://github.com/pbleisch/writ) is one. corpus computes the hash and records no approvals. [testdata/vectors/](testdata/vectors/) is what another implementation must reproduce.

The model comes from [kept](https://github.com/pbleisch/kept), which combined it with an approval ledger and a promise engine; corpus is the model alone. [docs/provenance.md](docs/provenance.md) says what came from where.

## Build

```sh
CGO_ENABLED=0 go build -trimpath -o corpus ./cmd/corpus
```

One static binary with no runtime dependencies. Go 1.26 or later builds it.

## Use

Run it anywhere in a repository whose corpus is `docs/`, or point it at a corpus with `--corpus DIR`. File references in links resolve against the repository root.

```sh
corpus check                     # everything wrong, one problem per line; exit 1 if anything is
corpus check --json              # the same, as corpus-check/1 JSON
corpus list                      # every entry id, with its title when the title adds something
corpus list --type decision      # one type; --json for id, type, title and path
corpus new decision use-ci --set statement="CI checks the corpus"
corpus new fact go --set claim="Go 1.26 is installed" --set modality=measured --stdout
corpus export --json             # every entry parsed: fields, sections, links, hash
corpus hash decision:0001-use-ci # the entry's norm:1 hash, or why it has none
corpus version
corpus help
```

- **`corpus check`** loads the corpus and prints every problem as `path: kind: detail`, then a count. The problem kinds are in [docs/spec.md section 8](docs/spec.md#8-problems).
- **`corpus list`** prints the inventory. If the corpus has problems it says how many on stderr and still exits 0; `check` is the verb that gates.
- **`corpus new <type> <slug>`** writes `docs/<type>/<id>.md` with the frontmatter the type's schema asks for: every declared field, with its description as a comment, and the body's sections as headings. A numbered type gets the next number (`corpus new decision use-ci` writes `0001-use-ci`). It never writes a placeholder into a field that binds, never fills an enum, and never overwrites a file, so those values come from `--set name=value`. `--title` sets the title; `--stdout` prints the entry and writes nothing.
- **`corpus export --json`** writes every entry, parsed, as one JSON document ([docs/spec.md section 13](docs/spec.md#13-json-output)). A corpus's own rules (a decision needs a date, a log is newest first) are small scripts over this, so no corpus parses YAML or markdown again.
- **`corpus hash <entry>`** prints `sha256:...`. An entry whose type binds nothing is refused with the reason. The entry is `type:slug`, or a slug only one type has.

Exit codes are the same for every verb:

| Code | Meaning |
|---|---|
| 0 | Done, and nothing wrong. |
| 1 | A finding: `check` found problems, or `hash` was refused. |
| 2 | Not done: a bad argument, or a corpus that cannot be read (a schema that is not YAML, two entries claiming one id). |

### In CI

Build or download the binary, then run `corpus check` at the repository root. Rules of the corpus's own read the export:

```sh
corpus check
corpus export --json > /tmp/corpus.json && python3 scripts/house-rules.py /tmp/corpus.json
```

## Go packages

| Package | What it is |
|---|---|
| `github.com/pbleisch/corpus` | Reading a corpus: `Load`, `FindRoot`, entries, sections, links, problems. |
| `github.com/pbleisch/corpus/schema` | Reading `_schema/<type>.yaml` and checking fields against it. |
| `github.com/pbleisch/corpus/bind` | `norm:1`: `bind.Entry(entry, schema)` returns the hash or an `*Unbindable` refusal. |

```go
c, err := corpus.Load("docs", ".")
e, _ := c.Get("decision:0001-use-ci")
sc, _ := c.Schemas.For(e.Artifact.Kind)
h, err := bind.Entry(e, sc) // h.String() == "sha256:..."
```

The YAML decoder's version is pinned in `go.mod` because the type it gives a scalar is part of the hash ([docs/spec.md section 10](docs/spec.md#10-scalar-typing)). An upgrade that changes any row of the typing table fails the tests.

## Test

```sh
go vet ./...
go test ./...
```

The tests include every vector in `testdata/vectors/` and a comparison with kept's own output over kept's corpus (`testdata/golden/`). CI runs them, and `golangci-lint`, on every pull request ([.github/workflows/ci.yml](.github/workflows/ci.yml)).

## Release

A release is a tag on `main`, `vX.Y.Z`, and binaries built from it:

```sh
for target in linux/amd64 linux/arm64 darwin/arm64 darwin/amd64; do
  GOOS=${target%/*} GOARCH=${target#*/} CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X main.version=vX.Y.Z" -o dist/corpus-${target%/*}-${target#*/} ./cmd/corpus
done
(cd dist && shasum -a 256 corpus-* > SHA256SUMS)
```

A change that moves any `norm:1` digest is not a release: it is `norm:2` ([docs/spec.md section 14](docs/spec.md#14-changing-this-specification)).
