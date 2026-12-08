# The corpus model

This is the specification of a corpus: typed entries kept as markdown files in a git repository, the schemas that say what each type holds, the links between entries, and `norm:1`, the binding hash of an entry. The Go packages in this repository are its reference implementation, and `testdata/vectors/` holds the conformance vectors a second implementation must reproduce.

The model came out of kept (see [provenance.md](provenance.md)). Where a rule has a reason recorded in one of kept's decisions, the decision is cited as "kept decision NNNN"; those files are under `docs/decision/` in kept's repository.

Contents:

1. [Terms](#1-terms)
2. [Layout](#2-layout)
3. [Schemas](#3-schemas)
4. [Entries](#4-entries)
5. [Sections](#5-sections)
6. [References and links](#6-references-and-links)
7. [Identity and numbering](#7-identity-and-numbering)
8. [Problems](#8-problems)
9. [The binding hash, norm:1](#9-the-binding-hash-norm1)
10. [Scalar typing](#10-scalar-typing)
11. [Vectors](#11-vectors)
12. [Base kinds](#12-base-kinds)
13. [JSON output](#13-json-output)
14. [Changing this specification](#14-changing-this-specification)

## 1. Terms

- **Corpus root**: the directory a corpus lives in. By convention it is `docs/` at the root of the repository the corpus describes.
- **Workspace**: the directory a file reference is resolved against: the repository root, which is the nearest directory at or above the corpus root that holds `.git`, or the corpus root itself when there is none.
- **Type** (or kind): a name such as `decision`. A type is declared by a schema, by a directory of that name, or both.
- **Entry**: one markdown file, with YAML frontmatter, in a type directory. Its id is `type:slug`.
- **Schema**: the file `_schema/<type>.yaml`, which says what an entry of that type holds and which of it binds.
- **Binds**: a field or section that the binding hash covers. Changing it changes the hash; changing anything else does not.
- **Problem**: something wrong with a corpus that does not stop it being read. A **load error** is the one kind of wrong that does (section 8).

An entry carries content only. It never records whether anyone approved it, whether it is in force, or whether it is true. A tool that records approvals keys each approval to the entry's binding hash, so editing what binds ends the approval without anything having to notice (kept decision 0001).

## 2. Layout

Under the corpus root:

| Path | What it is |
|---|---|
| `_schema/<type>.yaml` or `.yml` | The schema of one type (section 3). |
| `_links/<name>.yaml` or `.yml` | A link manifest (section 6.3). |
| `<type>/**/<file>.md` | An entry of `<type>`, at any depth below its type directory. |

- A **type directory** is any directory directly under the root whose name does not start with `_` or `.`.
- Inside a type directory, files whose names start with `.` and directories whose names start with `.` are skipped, as is every file not ending in `.md`.
- Files directly under the root are not entries. A corpus may keep prose there (a layout note, a register) that no rule reads.
- A type directory with no schema still loads; its entries are checked against nothing, and it is reported once as `no-schema`.

The directory an entry sits under is its type. Nothing else makes an entry a type, including what its frontmatter says.

## 3. Schemas

A schema is a YAML mapping. Every key is optional.

| Key | Value | Meaning |
|---|---|---|
| `type` | text | The type this schema declares. When absent, the file name without its extension. Two schemas declaring one type is a load error. |
| `label` | text | A display name. Informative only. |
| `description` | text | Informative only. |
| `icon` | text | Informative only. |
| `id` | mapping | The shape of this type's ids (below). Absent means a plain slug. |
| `hash` | list of text | The names that bind (section 9.2). Absent or `[]` means nothing binds, and every entry of the type is refused a hash. |
| `fields` | mapping | The declared fields, in the order a reader should see them (below). |
| `body` | text, or list of text | What the markdown body is read as (below). |
| `links` | mapping | `allowed_relations`: a list of the relations a link from this type may carry. Absent or empty allows any. |

**`id`.** `shape` is `slug` (the default) or `numbered`. A numbered type also gives `width`, at least 1: its ids are a zero-padded ordinal of exactly that many digits, a hyphen, then a slug, as in `0040-a-sectioned-body-and-its-names`. `width` on a `slug` shape, a `numbered` shape without a positive width, or any other shape is a load error (kept decision 0069).

**`fields`.** Each key is a field name, and its value a mapping with these keys, all optional:

| Key | Meaning |
|---|---|
| `type` | `string`, `map`, `list`, `enum` or `reference`. A reference is checked as text. Any other value is accepted and not checked. |
| `required` | `true` makes an absent value, a null, or the empty string a `field-violation`. |
| `values` | For an enum, the permitted values. |
| `default` | What absence means. Recorded for a reader and never substituted: an absent field stays absent, in the hash too. |
| `description` | Informative only. |

**`body`.** A text value names the one prose field the body is (`why`, `detail`): informative, since the body binds only through the reserved name `body`. A list declares the H2 sections the body is read as (section 5). Each item must already be a section identifier, that is, equal to what section 5.2 makes of it, and may appear once; otherwise the schema is a load error. Any other value is a load error.

A schema that is not YAML, or whose values have the wrong shape, is a load error rather than a problem: every entry of the type would otherwise be checked against nothing, silently.

## 4. Entries

### 4.1 The file

The file's bytes are read as UTF-8. Before anything else, a leading byte-order mark (U+FEFF) is dropped, every CRLF becomes LF, and every remaining CR becomes LF. Nothing is written back; this only makes the same content read the same on every platform.

The **frontmatter** is the block between two fences:

- The file must start with `---`, and the rest of that first line must be empty or only whitespace.
- The block closes at the first later line that, with trailing spaces and tabs removed, is `---` or `...`.
- A file with no opening fence, or one whose block never closes, is not an entry (`no-frontmatter`).
- The block must be a YAML mapping, or empty. Anything else is not an entry (`unreadable`).

The **body** is everything after the closing fence's line, with leading newlines removed and trailing spaces, tabs and newlines removed.

### 4.2 Frontmatter keys

Five top-level keys are the envelope's own:

| Key | Meaning |
|---|---|
| `id` | The entry's identity (4.3). Required. |
| `type` | Optional. If present and different from the directory, `type-mismatch` is reported; the directory still decides. |
| `title` | Optional text, for a reader. Never binds. |
| `fields` | A mapping of the entry's fields. Everything that binds by name lives here (kept decision 0010). |
| `links` | A list of links (6.2). |

Every other top-level key is the author's own: it survives the read, a reader may use it, and nothing checks it. The one exception is a key the type's schema declares as a field. Written at the top level it is read by nothing, including the hash, so it is reported as `misplaced-field` (kept decision 0003).

If `fields` is present and is not a mapping, `field-violation` is reported and the entry reads as having no fields.

### 4.3 Identity

- `id` is the slug, written bare (`0040-a-name`) or qualified with its type (`decision:0040-a-name`). A qualifier that names another type is reported as `type-mismatch`, and the directory still decides.
- `id` must be YAML text. A number, a list or a null names nothing and is reported as `no-id`, and so is an absent or empty id. Write `id: "0040"` rather than `id: 0040` if a slug is all digits.
- A slug must be usable as one path component: not empty, not `.` or `..`, and without `/`, `\`, whitespace or control characters. Otherwise the file is not an entry (`bad-id`).
- The entry's id is `<type>:<slug>`. The file name is not identity: a file whose name (without `.md`) differs from its slug loads under its slug, and `path-mismatch` is reported (kept decision 0021).
- Two entries with one id is a load error, naming every path that claims it.

### 4.4 Field checks

For each field the schema declares, in declared order:

- Absent, null, or the empty string, and `required`: `field-violation` ("required ... and not set", or "empty").
- Otherwise checked against its `type`: `string` and `reference` must be text; `enum` must be text and, when `values` is non-empty, one of them; `map` must be a mapping; `list` must be a list. A mismatch is a `field-violation`. Values are never coerced.

A field the schema does not declare is legal, survives the read, and is not reported (kept decisions 0002 and 0029).

## 5. Sections

A type whose schema lists `body` sections reads the body as H2 sections. The rules here decide what a hash names as `body.<id>`, so they are frozen under `norm:1` (kept decision 0040).

### 5.1 Finding the sections

The body is split into lines on LF and scanned in order:

- A **fence** is a line that, after leading spaces, starts with three or more backticks or three or more tildes. Outside a fenced block, a fence opens one. Inside, a fence of the same character at least as long closes it. Lines inside a fenced block, and the fence lines, open no section.
- A **heading** is a line that starts, at column 0, with `##` followed by a space or by nothing. `###` and `##Text` are not headings. The heading text is the rest of the line with trailing spaces and tabs removed; then a closing run of `#` is removed if whitespace precedes it or nothing else remains; then surrounding whitespace is trimmed.
- A heading whose identifier (5.2) is empty opens no section.
- A section's **text** is the lines after its heading, up to the next heading or the end of the body, with blank lines (empty or only whitespace) removed from both ends, joined with LF.
- Text before the first heading belongs to no section. It is still part of the body.

Lines are numbered from 1 within the body; a section records the line of its heading.

### 5.2 Section identifiers

A heading's identifier is computed as follows:

1. Normalize the text to Unicode NFC, then lowercase it.
2. Keep every letter (Unicode category L) and decimal digit (Nd), in order.
3. Wherever one or more other characters separate two kept characters, write one `-`. Nothing is written for other characters at the start or the end.

| Heading | Identifier |
|---|---|
| `## Context` | `context` |
| `## What this does not decide` | `what-this-does-not-decide` |
| ``## The `run:` line`` | `the-run-line` |
| `## Kael's eyes` | `kael-s-eyes` |
| `## DECISION ##` | `decision` |

The reference implementation uses the Unicode tables of the Go release it is built with.

### 5.3 What is reported

- A declared section with no heading: `missing-section`. The section is absent, which is not the same as present and empty.
- Two headings producing one declared identifier: `ambiguous-section`. Such a section cannot bind (9.4).
- A heading the schema does not declare is legal and not reported, and it cannot bind.

## 6. References and links

### 6.1 References

Both ends of a link are references, and a reference names one of three things:

- an **artifact**: `type:slug`, an entry of this corpus;
- a **file**: a path in the workspace;
- a **URI**: anything outside the workspace.

Which one is read from the text, trimmed of surrounding whitespace, in this order:

1. No `:`, or a `/` before the first `:`: a file.
2. `:` followed by `//`: a URI.
3. The text before the first `:` is a type this corpus has (from a schema or a type directory): an artifact.
4. The text before the first `:` is a URI scheme (a letter, then letters, digits, `+`, `-` or `.`): a URI.
5. Otherwise: a file.

A file reference is cleaned as a relative path: a leading `/` means the workspace root, so `/Makefile` and `Makefile` are one reference. A path that cleans to `.`, `..` or starts with `../` escapes the workspace.

What makes a reference **broken**:

| Kind | Broken when | Problem |
|---|---|---|
| artifact | no entry has exactly this id | `broken-link` |
| file | it escapes the workspace | `outside-workspace` |
| file | nothing exists at that path in the workspace | `broken-link` |
| URI | it does not parse as a URI with a scheme | `malformed-uri` |

A URI is never fetched: whether it answers is not a property of the text (kept decision 0030).

### 6.2 Links an entry writes

**Frontmatter.** `links:` is a list. Each item is either:

- a text value, the target, with no relation; or
- a mapping with `target` (required) and `relation` (optional text).

Targets and relations are trimmed. An item with no target, an empty one, or another shape is reported as `malformed-link`, and so is a `links:` that is not a list.

**Prose.** `[[target]]` and `[[target|display]]` in the body, outside fenced blocks and inline code spans, are links with no relation. The display text is not part of the link. A target is taken once, at its first occurrence. Fences here are lines whose trimmed text starts with ```` ``` ```` or `~~~`, closed by the next line starting with the same three characters; a code span opens on a run of backticks and closes on the next run of the same length on the same line.

### 6.3 Manifests

A manifest, `_links/<name>.yaml`, holds links for a subject that cannot carry its own (an image, a binary), or that a third party wants to link without editing it:

```yaml
subject: canon/cover.png        # an artifact, file or URI; the file name when absent
links:
  - { target: canon:kael-eyes-are-green, relation: about }
```

A manifest whose subject is broken is reported as `manifest-subject` (or `outside-workspace`, `malformed-uri`) and asserts nothing. When the subject is an entry, the manifest's links join that entry's links. When it is not, they are still checked. A manifest that is not YAML is `unreadable`; a malformed link in it is `malformed-link`.

### 6.4 One entry's links

An entry's links are its three sources merged in this order: frontmatter, prose, manifest. Within one source a target may appear with different relations, and an exact repeat of target and relation is dropped. A target that an earlier source already linked is not added again from a later one.

Each link is checked as in 6.1. A link whose relation is not empty and is not in the schema's `allowed_relations` (when that list is non-empty) is reported as `undeclared-relation`.

A manifest link never binds (9.3).

## 7. Identity and numbering

- Two entries claiming one id is a load error (4.3).
- In a numbered type, an id that is not the declared shape (the ordinal, a hyphen, and a non-empty slug) is reported as `id-shape`. It still loads under that id.
- Two entries of a numbered type with one ordinal are reported together as `duplicate-number`. The ids differ, so this is not a load error, but every citation by number becomes ambiguous (kept decision 0069).
- A new entry of a numbered type takes the highest ordinal the type already has, plus one. Gaps stay gaps.

## 8. Problems

A load fails only when the map from id to entry would be wrong: the root is not a directory, a schema cannot be read (section 3), two schemas declare one type, or two entries claim one id. Everything else is a problem, and the corpus loads with it.

| Kind | What it means |
|---|---|
| `no-frontmatter` | A `.md` file in a type directory with no frontmatter block, or one never closed. Not an entry. |
| `unreadable` | Frontmatter, or a manifest, that is not a YAML mapping, or a file that could not be read. |
| `no-id` | Frontmatter with no usable `id`. Not an entry. |
| `bad-id` | An id that cannot be a path component. Not an entry. |
| `type-mismatch` | Frontmatter `type`, or an id qualifier, naming another type than the directory. |
| `path-mismatch` | A file name that is not the slug. |
| `id-shape` | An id not of its numbered type's declared shape. |
| `duplicate-number` | Two entries of a numbered type with one ordinal. |
| `no-schema` | A type directory with no schema. |
| `field-violation` | A field that is required and missing, of the wrong type, or outside its enum; or `fields` that is not a mapping. |
| `undeclared-relation` | A link relation the schema does not allow. |
| `broken-link` | A reference to no entry, or to no file in the workspace. |
| `outside-workspace` | A file reference that escapes the workspace. |
| `malformed-uri` | A URI that does not parse. |
| `malformed-link` | A link item that is not a link. |
| `misplaced-field` | A declared field written at the top level instead of under `fields`. |
| `missing-section` | A declared section with no heading. |
| `ambiguous-section` | Two headings producing one declared section identifier. |
| `manifest-subject` | A manifest whose subject is a reference to nothing. |

Problems are sorted by path, then kind, then detail.

## 9. The binding hash, norm:1

### 9.1 What it is

The binding hash of an entry is `sha256:` followed by the lowercase hex SHA-256 of a preimage built from exactly the names the schema's `hash` list gives. It is world-independent: nothing about where or when it is computed enters the preimage. Every hash is computed under a rules version, `norm`, and this section is `norm: 1`.

### 9.2 Names a hash list may give

| Name | Stands for | Absent when |
|---|---|---|
| `body` | The whole body (4.1) as text. | Never: an entry with no prose has an empty body. |
| `body.<id>` | One declared section's text (5.1). | The entry has no heading for it. |
| `links.<relation>` | The targets of the entry's frontmatter and prose links with exactly that relation, sorted. `links.` with an empty relation names the links that carry none. | Never: no such link is an empty list. |
| anything else | The field of that name under `fields:`. | The entry's `fields` has no such key. |

### 9.3 Building the preimage

The preimage is bytes, built by appending in order:

1. The domain: `kept/binding-hash` LF `norm:1` LF. The domain string is frozen: renaming a project does not change it, and a different string would be a different norm.
2. The names from the hash list, sorted by byte order, encoded as a list header `l<n>:` where `<n>` is how many names there are. A name listed twice is counted and written twice.
3. For each name, in that order: the name as text (below), then `-` if it is absent, or `+` and then its value.

Values are encoded with tags:

| Value | Encoding |
|---|---|
| null | `n` |
| boolean | `b1` or `b0` |
| signed integer | `i` + decimal digits, with `-` if negative + `;` |
| unsigned integer | `u` + decimal digits + `;` |
| float | `f` + the shortest decimal that reads back as the same 64-bit float, in Go's `strconv.FormatFloat(v, 'g', -1, 64)` form + `;`. That form uses an exponent when it is below -4 or at least 6 places: `0.5`, `1000`, `123456.7`, `1e+06`, `1e-05`, `+Inf`, `-Inf`, `NaN` |
| text | `s` + the byte length of the normalized text + `:` + the normalized text |
| list | `l` + the number of items + `:` + each item encoded |
| mapping | `m` + the number of keys + `:` + each key encoded as text followed by its value encoded, keys in byte order of their encodings |

Which of these a YAML value is comes from section 10. A mapping key is always text: keys written `1`, `true` and `~` are the text `1`, `true` and `null`.

**Text is normalized** before it is encoded, every text: names, keys, values, the body, sections and link targets.

1. A leading byte-order mark is dropped.
2. The text is normalized to Unicode NFC.
3. CRLF and then lone CR become LF.
4. Trailing spaces (U+0020) and tabs (U+0009) are removed from each line. No other whitespace is: a non-breaking space is prose.
5. Trailing LFs are removed and exactly one LF is appended. So the empty text normalizes to a single LF.

Normalization is for the hash only. The file keeps its bytes (kept decision 0022).

The link targets for `links.<relation>` are sorted by the byte order of their text as written, before normalization.

**Manifest links never bind.** A manifest lets anyone write a link about an entry without editing it, so a manifest edge that bound would let a third party change what an approval was granted against (kept decision 0030).

### 9.4 Refusals

An entry with nothing to bind has no binding hash, and is refused rather than hashed over nothing. An approval keyed to a hash that covered nothing would survive every edit.

| Refusal | When |
|---|---|
| `no-schema` | The entry's type has no schema. |
| `nothing-binds` | The schema's `hash` list is absent or empty. |
| `undeclared-section` | The hash list names `body.<id>` for a section the schema's `body` list does not declare. |
| `ambiguous-section` | The hash list names a section two headings produce. |

### 9.5 Worked example

The schema `type: item` / `hash: [statement, v]` and an entry whose `fields:` holds only `statement: tests pass` (vector `text/plain`) give this preimage, with LF written as `\n`:

```
kept/binding-hash\nnorm:1\nl2:s10:statement\n+s11:tests pass\ns2:v\n-
```

The names sort as `statement`, `v`; each is normalized, so it ends in LF and its length counts it. `statement` is present, `v` is absent. The hash is `sha256:8b2bd68f51d02d50a420a18c147bd8705571a1a3db3b6a5ee85493bd159f88b5`. Adding `v: {b: 1, a: [x, y]}` (vector `structure/map`) replaces the final `-` with `+m2:s2:a\nl2:s2:x\ns2:y\ns2:b\nu1;`.

## 10. Scalar typing

The type a YAML scalar decodes to enters the preimage (9.3), so the decoder is part of `norm:1`. YAML readers disagree on ordinary values: one reads `2026-12-05` as a date and another as text, one reads `012` as 10 and another as 12. This table is the typing `norm:1` uses, which is what goccy/go-yaml v1.19.2 produces and what kept used. A second implementation must type every row as shown, and a decoder upgrade that changes a row changes hashes.

Each row is one line of `testdata/vectors/typing.jsonl`, an entry whose `fields:` holds `v:` followed by the written scalar, under a schema binding `[v]`.

| Written after `v: ` | Decodes as | Value | Note |
|---|---|---|---|
| `tests pass` | text | `tests pass` | Plain text. |
| `"12"` | text | `12` | Quoted digits are text. |
| `'12'` | text | `12` | Single-quoted digits are text. |
| `2026-12-05` | text | `2026-12-05` | A date is text: the decoder does not type timestamps. |
| `2026-12-05T10:00:00Z` | text | `2026-12-05T10:00:00Z` | A timestamp is text. |
| `yes` | text | `yes` | YAML 1.1's yes is text. |
| `no` | text | `no` | YAML 1.1's no is text. |
| `on` | text | `on` | YAML 1.1's on is text. |
| `off` | text | `off` | YAML 1.1's off is text. |
| `y` | text | `y` | y is text. |
| `true` | bool | `true` | true is a boolean. |
| `True` | bool | `true` | True is a boolean. |
| `TRUE` | bool | `true` | TRUE is a boolean. |
| `false` | bool | `false` | false is a boolean. |
| `~` | null |  | ~ is null. |
| `null` | null |  | null is null. |
| `Null` | null |  | Null is null. |
| (nothing) | null |  | No value at all is null. |
| `0` | uint | `0` | Zero is an unsigned integer. |
| `12` | uint | `12` | A non-negative integer is unsigned. |
| `+12` | uint | `12` | A plus sign still gives an unsigned integer. |
| `-3` | int | `-3` | A negative integer is signed. |
| `-0` | int | `0` | Minus zero is a signed zero, which encodes differently from unsigned 0. |
| `012` | uint | `10` | A leading zero is octal: 012 is 10. |
| `007` | uint | `7` | 007 is octal 7. |
| `08` | text | `08` | 08 is not octal, so it is text. |
| `0o17` | uint | `15` | 0o17 is octal 15. |
| `0x1F` | uint | `31` | 0x1F is hexadecimal 31. |
| `0b101` | uint | `5` | 0b101 is binary 5. |
| `1_000` | uint | `1000` | Underscores in an integer are dropped: 1000. |
| `18446744073709551615` | uint | `18446744073709551615` | The largest unsigned 64-bit integer. |
| `18446744073709551616` | text | `18446744073709551616` | One past it is text. |
| `1.5` | float | `1.5` | A decimal is a float. |
| `.5` | float | `0.5` | A leading dot is a float. |
| `1.` | float | `1` | A trailing dot is a float. |
| `1.0e3` | float | `1000` | An exponent with a decimal point is a float: 1000. |
| `1e3` | text | `1e3` | An exponent without a decimal point is text. |
| `1e-3` | text | `1e-3` | 1e-3 is text. |
| `0.0` | float | `0` | 0.0 is a float zero. |
| `.inf` | float | `+Inf` | .inf is positive infinity. |
| `-.inf` | float | `-Inf` | -.inf is negative infinity. |
| `+.inf` | text | `+.inf` | +.inf is text. |
| `.nan` | float | `NaN` | .nan is not-a-number. |
| `12:30` | text | `12:30` | Sexagesimal is text. |
| `!!str 12` | text | `12` | An explicit !!str tag makes text. |
| `!!int "12"` | int | `12` | An explicit !!int tag makes a signed integer. |

Nested values follow the same rules: a sequence decodes to a list and a mapping to a mapping, with every scalar in them typed as above.

## 11. Vectors

`testdata/vectors/` holds JSON Lines files. Each line is one vector:

| Key | Meaning |
|---|---|
| `name` | Unique within the files. |
| `about` | What the vector shows. |
| `files` | Path (relative to a corpus root) to exact file contents. Load these as a corpus whose workspace is the same directory. |
| `id` | The entry to hash. |
| `hash` | The expected binding hash. |
| `refusal` | Instead of `hash`: the expected refusal (9.4). |
| `same_as`, `differs_from` | Optional: another vector whose hash this one equals, or does not. |
| `written`, `decodes_as` | Typing rows only: the scalar written, and its `type` (`text`, `int`, `uint`, `float`, `bool` or `null`) and `value`. |

`norm.jsonl` covers normalization, absent and empty fields, the envelope, the hash list as a set, structure, the body, sections, links and the refusals. `typing.jsonl` has a row per line of the table in section 10.

Every digest in both files was printed by kept, built at commit 29d819cf7a, over the vector's files, and every `same_as` and `differs_from` held there. Beyond these vectors, the reference implementation is tested against kept's own output on kept's corpus, where 116 entries carry the hash kept's ledger granted them (`testdata/golden/`).

## 12. Base kinds

`kinds/` holds the base kinds a corpus copies into its own `_schema/`. The copy is the version pin: a new release of this repository never changes a corpus that does not copy again. A corpus may add fields and types of its own.

| Kind | Binds | Body |
|---|---|---|
| `decision` | `statement`, `body.decision` | sections `context`, `decision`, `consequences`; numbered, width 4 |
| `desire` | nothing | `note` |
| `document` | nothing | `text` |
| `fact` | nothing | `detail` |
| `policy` | `statement`, `applies_to`, `on_fail` | `why` |

`decision`, `desire`, `document` and `fact` are kept's, byte for byte. `policy` drops kept's `gather` and `hold_when`, which bound a predicate kept's engine evaluated: a policy here binds by being read. kept's `promise` and `canon` kinds are not base kinds, because each bound an engine's instrument.

Adding a field to a base kind moves no hash. Changing a base kind's `hash` list moves the hash of every entry of that kind, so it is a breaking change of the base kinds.

## 13. JSON output

Two commands write JSON for programs, and each names its shape in `format`. A change that removes or renames a key is a new format number.

**`corpus check --json`** (`corpus-check/1`):

```json
{
  "format": "corpus-check/1",
  "entries": 12,
  "problems": [
    {"kind": "broken-link", "path": "decision/0002-x.md", "id": "decision:0002-x", "detail": "..."}
  ]
}
```

**`corpus export --json`** (`corpus-export/1`) is every entry, parsed, so that a corpus's own rules need not read YAML or markdown:

| Key | Meaning |
|---|---|
| `format`, `norm` | `corpus-export/1`, and the norm the hashes are under. |
| `types` | Every type the corpus has. |
| `entries` | Sorted by id. Each has `id`, `type`, `slug`, `title`, `path` (relative to the corpus root), `fields`, `frontmatter` (every top-level key as written), `body`, `sections` (`id`, `heading`, `line`, `text`), `links` (`target`, `target_kind`, `relation`, `from`, and `broken` when true), and either `hash` or `refusal` (`reason`, `why`). |
| `manifests` | `path`, `subject`, `subject_kind`, `links`. |
| `problems` | As in `check --json`. |

Values keep their YAML types where JSON has them. A float that is a whole number is written with a decimal point (`1.0`), so it is not read back as an integer. Infinity and not-a-number, which JSON cannot write as numbers, are written as the text `.inf`, `-.inf` and `.nan`. JSON does not tell a signed integer from an unsigned one; `hash` is computed from the decoded types, so it does.

## 14. Changing this specification

The rules in sections 5.1, 5.2 and 9, and the typing in section 10, are `norm:1`. They do not change. A change to any of them is `norm:2`: a new domain line, new vectors, and both versions computed side by side, because approvals recorded under `norm: 1` keep naming it. The vectors fail before any such change can ship by accident.

Everything else here (what is checked, what is reported, the JSON formats) may change in a release, and the release notes say what changed.
