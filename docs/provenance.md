# Provenance

The code, tests and base kinds here were lifted from kept (`github.com/pbleisch/kept`) at commit `29d819cf7aa7c12cfea4f9b37fe129e37cd7d47c` ("record step 5 on a real failure in the self-hosting path (#12)", 2026-11-28). kept's history explains why each rule is what it is: its decisions are in its `docs/decision/`, and comments here cite them as "kept decision NNNN".

kept was three things in one repository: the corpus model, an approval ledger, and an engine that observed and repaired promises. Only the corpus model came here. kept itself is unchanged and archived as it is, ledger included.

## What came from where

| Here | From kept | Changes |
|---|---|---|
| `schema/` | `internal/schema` | None beyond comments. |
| the root package (`corpus`) | `internal/corpus` | The engine hooks are cut (below). `Artifact`, `Link` and `RefKind` move in from `internal/model`, without the engine's fields. `Load` takes no options. `FindRoot` finds `docs/` in the enclosing git repository instead of reading `.kept/config.yaml`. `ProblemKinds` and `Scalar` are new. |
| `bind/` | `internal/canonical` | Renamed: `canonical.Bind` is `bind.Entry`. `Unbindable` gains a `Reason`. The `Verbatim` text rule, which addressed engine measurements, is gone. |
| `cmd/corpus/new.go` | `cmd/kept/new.go` | Without kept's worktree lock around minting a number. Values are written through `corpus.Scalar`, which asks the decoder, instead of kept's list of scalars that look typed (the list missed `.inf`, `0x1F` and `0b101`). |
| `cmd/corpus/list.go` | `cmd/kept/list.go` | The title rule only; problems are `check`'s. |
| `kinds/decision.yaml`, `desire.yaml`, `document.yaml`, `fact.yaml` | `docs/_schema/` | None: byte for byte. |
| `kinds/policy.yaml` | `docs/_schema/policy.yaml` | Binds `[statement, applies_to, on_fail]`; `gather` and `hold_when` are gone. |
| `testdata/corpus`, `testdata/duplicate` | `internal/corpus/testdata` | None. |
| `testdata/golden/kept-docs` | `docs/_schema` and every entry under `docs/` | None. See `testdata/golden/README.md`. |

`check`, `export`, `hash`, the vectors and the specification are new here. kept's `list` could not gate CI, because it exits 0 whatever it finds; `check` exits 1.

## What was left out

- **The engine's reading of entries**: the `gather`, `hold_when`, `trigger`, `max_age` and `repair` fields as typed values, the `max_age` duration check, the gatherer catalogue a load was checked against, and predicate parsing. With them go four problem kinds: `bad-predicate`, `ungathered-observation`, `unknown-gatherer` and `bad-gather-spec`. These fields are still read and kept as ordinary fields, and still bind wherever a schema says so.
- **Desire shaping** (`internal/corpus/desire.go`), which judged a desire's candidate with the engine's checks.
- **Everything else in kept**: the ledger and standing, sessions, threads, promises and canon as base kinds, and every verb but `new` and the part of `list` above.
- **kept's tests of those parts**, and of the promise and canon kinds' shipped schemas.

## Text

Comments and messages that named kept's own verbs (`kept doctor`, `kept ratify`) now say what this repository does instead. Em dashes in lifted comments and messages became hyphens. The four kinds copied byte for byte keep kept's text as it is.

## The hash

`norm:1` is kept's, unchanged, including its domain string `kept/binding-hash`. Three things show it:

- `bind`'s `TestAgreesWithKept` computes every hash kept printed over kept's own corpus, kept's test fixture and writ's vectors, and the hash kept's ledger granted each of kept's 116 ratified entries.
- Every digest in `testdata/vectors/` was printed by kept built at the commit above.
- writ ([github.com/pbleisch/writ](https://github.com/pbleisch/writ)) lifted the same code at the same commit, and its golden files are the ones in `testdata/golden/`.
