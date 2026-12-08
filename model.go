package corpus

// Artifact is content, and only content: what one entry file says. It has no
// field for standing, approval or truth, because those are never in an entry
// file. A tool that records approvals keys them to the binding hash of this
// content, so editing the file makes them stop applying without anything here
// having to notice.
//
// Lifted from kept's internal/model, keeping only the fields the corpus model
// reads. See docs/provenance.md.
type Artifact struct {
	// ID is "type:slug", where the slug is authored in frontmatter and never
	// changes. It is not derived from the filename, so renaming a file changes
	// nothing; a file whose name and slug diverge is a diagnostic, not an
	// error. See kept decision 0021.
	ID string
	// Kind is the entry's type: the directory it sits under.
	Kind string
	// Title is the frontmatter title. It never binds.
	Title string
	// Body is the markdown beneath the frontmatter, trimmed as [split] trims
	// it.
	Body string
	// Links are the entry's edges from all three sources, without the
	// diagnostics [Entry.Links] carries.
	Links []Link
	// Fields is the frontmatter's fields: block, as authored. Everything that
	// binds lives here. See kept decision 0010.
	Fields map[string]any
}

// RefKind says which of the three things a reference names. Both ends of a link
// take any of them, in every source a link can be written in, because the
// person asserting a link is not always the author of either end. See kept
// decision 0030.
type RefKind string

const (
	// RefArtifact is "type:slug": an entry in the corpus. Identity is
	// authored, so renaming its file changes nothing.
	RefArtifact RefKind = "artifact"
	// RefFile is a path inside the workspace: source, config, a fixture, a
	// binary. It is named by where it is because there is no authored id to
	// name it by.
	RefFile RefKind = "file"
	// RefURI is anything outside the workspace. Whether it is reachable is a
	// question for the world; nothing here asks it.
	RefURI RefKind = "uri"
)

// Link is a typed edge from one reference to another. Citation is how
// something without standing acquires force.
type Link struct {
	// Target is the far end, as authored.
	Target string
	// TargetKind is which of the three Target names. It is read from Target
	// against the types the corpus has, never guessed from what exists.
	TargetKind RefKind
	Relation   string
}
