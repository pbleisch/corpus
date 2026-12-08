# kept's own output

Each `*.status.json` here is the output of `kept status --json --corpus <dir>` from kept built at commit `29d819cf7a`, over the directory it is named for. `bind`'s `TestAgreesWithKept` loads each corpus and requires the same entries, the same binding hash for every entry kept hashed, and a refusal wherever kept found nothing to bind.

The files and corpora came from writ's `internal/canonical/testdata/golden` at writ commit `50f8578`, where its README records how each was made:

- `kept-docs/` is kept's `docs/_schema` and every entry file under kept's `docs/` at `29d819cf7a`, unchanged. `kept-docs.status.json` is `kept status --all --json` over a clone of kept with its ledger. For the 116 entries kept's ledger ratified, `granted_hash` is the hash the ledger recorded, and this repository must compute exactly that. Entries only the ledger names, and the records' names and times, were left out.
- `kept-fixture.status.json` is kept's own golden (`cmd/kept/testdata/status.json`) over kept's test fixture, which is `../corpus`.
- `writ-vectors/` is the vector corpus writ wrote, and `writ-vectors.status.json` kept's output over it.

A change to any hash here is a change to `norm:1`, which docs/spec.md section 14 does not allow.
