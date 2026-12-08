// Package corpus reads a corpus: markdown entries with YAML frontmatter, one
// file per entry at {type}/{slug}.md under the corpus root, each type
// described by _schema/{type}.yaml, plus _links manifests for subjects that
// cannot carry links of their own. docs/spec.md is the format it reads.
//
// It reads and checks, and never writes: a corpus is written by people, and
// the one thing that creates a file, cmd/corpus's new verb, refuses to
// overwrite one. Every finding a checker reports is a [Problem] on the loaded
// [Corpus].
//
// The package is lifted from kept's internal/corpus; see docs/provenance.md.
//
// # Identity
//
// An artifact's identity is the slug authored in its frontmatter. The filename
// is not identity, so renaming a file changes nothing - a property this package
// gets structurally rather than by care: Artifact has nowhere to put a
// filename, and the path lives beside it on the Entry. Two artifacts claiming
// one id is the one thing that stops a corpus loading, and the error names
// every path so that whoever has to fix it does not have to go looking. See
// kept decision 0021.
//
// # What is an error, and what is reported
//
// The line is identity, not severity. A load error is one that would make the
// map from id to artifact wrong: an unreadable root, a schema nothing could
// parse, two artifacts claiming one id. Everything else - a file with no
// frontmatter, a required field nobody wrote, a link pointing at nothing - is a
// Problem, and the corpus loads with it. A reader who has just been told about
// a broken link is better served than one who has been told nothing.
//
// # References
//
// Either end of a link is an artifact, a file in the workspace, or a URI, in
// all three sources - frontmatter, prose and a _links manifest - because the
// person asserting a link is not always the author of either end. Which of the
// three a reference is comes from its shape, and the one ambiguous shape,
// "word:rest", is settled by the types this corpus has. What "broken" means
// differs by kind, and a URI is checked for shape and never for reach:
// reachability is a question for the world and not for a reader. See kept
// decision 0030.
//
// # Leniency
//
// A field no schema declares survives the read and is available to the caller,
// on Artifact.Fields and Entry.Frontmatter. It is never rejected and never
// silently dropped. It is also never written back, because nothing here
// rewrites a human-authored file - which is why a read is all it has to survive.
// See kept decision 0002 and 0029.
//
// # The YAML seam
//
// This package and package schema are the only two that decode YAML, and no
// type from the decoder appears in a signature either of them exports. That is
// the seam kept decision 0029 admitted the dependency behind, and a decoder
// type reaching past it is a review finding rather than a matter of taste.
//
// The decoder is still in the trust path of the binding hash: the type it gives
// a scalar (text, integer, float, boolean, null) is encoded into the preimage.
// So its version is pinned in go.mod, docs/spec.md states the typing as a
// table, and testdata/vectors/typing.jsonl fails if an upgrade changes a row.
//
// It does not know what standing or truth are. See kept decision 0002.
package corpus
