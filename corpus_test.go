package corpus

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const (
	fixture   = "testdata/corpus"
	duplicate = "testdata/duplicate"
	promiseID = "promise:core-packages-are-tested"
	canonID   = "canon:kernel-correctness"
)

func load(t *testing.T, root string) *Corpus {
	t.Helper()
	c, err := Load(root, root)
	if err != nil {
		t.Fatalf("Load(%s): %v", root, err)
	}
	return c
}

func get(t *testing.T, c *Corpus, id string) *Entry {
	t.Helper()
	e, ok := c.Get(id)
	if !ok {
		t.Fatalf("no artifact %s; the corpus has %v", id, ids(c))
	}
	return e
}

func ids(c *Corpus) []string {
	var out []string
	for _, e := range c.All() {
		out = append(out, e.Artifact.ID)
	}
	return out
}

// Reads a hand-written corpus and prints it faithfully - every field.
func TestLoadReadsEveryFieldOfAHandWrittenArtifact(t *testing.T) {
	c := load(t, fixture)
	art := get(t, c, promiseID).Artifact

	if art.Kind != "promise" {
		t.Errorf("Kind = %q, want %q", art.Kind, "promise")
	}
	if want := "Core packages are tested"; art.Title != want {
		t.Errorf("Title = %q, want %q", art.Title, want)
	}
	if want := "every package under internal/ has a test that runs and passes"; art.Fields["statement"] != want {
		t.Errorf("statement = %q, want %q", art.Fields["statement"], want)
	}
	if want := "all(obs.tests.packages, p => p.tests_run > 0 and p.failed == 0)"; art.Fields["hold_when"] != want {
		t.Errorf("hold_when = %q, want %q", art.Fields["hold_when"], want)
	}

	// Fields are what the file said, as authored, nested maps included.
	wantGather := map[string]any{
		"tests": map[string]any{"scope": "internal/**"},
		"build": map[string]any{
			"gatherer": "command",
			"run":      "go build ./...",
			"fields":   map[string]any{"ok": "exit == 0"},
		},
	}
	if !reflect.DeepEqual(art.Fields["gather"], wantGather) {
		t.Errorf("gather = %#v, want %#v", art.Fields["gather"], wantGather)
	}

	if !strings.HasPrefix(art.Body, "Tests that cannot fail are not evidence") {
		t.Errorf("Body starts %q", firstLine(art.Body))
	}
	if strings.HasSuffix(art.Body, "\n") {
		t.Error("Body keeps the file's trailing newline")
	}
}

// Reads a hand-written corpus and prints it faithfully - every link, from all
// three sources, deduplicated by priority.
func TestLoadResolvesTheThreeLinkSources(t *testing.T) {
	c := load(t, fixture)

	promise := get(t, c, promiseID)
	want := []ResolvedLink{
		{Link: link(canonID, RefArtifact, "serves"), From: FromFrontmatter},
		{Link: link("canon:nothing-claims-this", RefArtifact, "cites"), From: FromFrontmatter, Broken: true},
		{Link: link("canon/portrait.png", RefFile, "cites"), From: FromFrontmatter},
		{Link: link("promise/nothing-is-here.md", RefFile, "cites"), From: FromFrontmatter, Broken: true},
		{Link: link("https://example.com/kept/spec", RefURI, "cites"), From: FromFrontmatter},
		{Link: link("canon:absent-from-the-body", RefArtifact, ""), From: FromBody, Broken: true},
		{Link: link("canon/correctness.md", RefFile, ""), From: FromBody},
		{Link: link("https://example.com/kept/rationale", RefURI, ""), From: FromBody},
	}
	if !reflect.DeepEqual(promise.Links, want) {
		t.Errorf("links =\n%+v\nwant\n%+v", promise.Links, want)
	}

	// The body also names canon:kernel-correctness. The frontmatter entry says
	// more about the same edge, so the body one is dropped rather than added
	// as an untyped duplicate.
	for _, l := range promise.Links {
		if l.Target == canonID && l.From != FromFrontmatter {
			t.Errorf("the frontmatter link to %s lost to a %s one", canonID, l.From)
		}
	}

	// A manifest is the third source, and it loses to frontmatter the same way.
	canon := get(t, c, canonID)
	wantCanon := []ResolvedLink{
		{Link: link(promiseID, RefArtifact, "serves"), From: FromFrontmatter},
		{Link: link("canon:only-a-manifest-names-this", RefArtifact, "about"), From: FromManifest, Broken: true},
	}
	if !reflect.DeepEqual(canon.Links, wantCanon) {
		t.Errorf("canon links =\n%+v\nwant\n%+v", canon.Links, wantCanon)
	}
}

// Reads a hand-written corpus and prints it faithfully - and every broken link.
func TestLoadDetectsBrokenLinks(t *testing.T) {
	c := load(t, fixture)

	got := map[string]string{}
	for _, b := range c.Broken() {
		got[b.Link.Target] = b.From
	}
	want := map[string]string{
		"canon:nothing-claims-this":        promiseID,
		"canon:absent-from-the-body":       promiseID,
		"promise/nothing-is-here.md":       promiseID,
		"canon:only-a-manifest-names-this": canonID,
		"canon:no-such-canon":              "https://example.com/kept/spec",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("broken =\n%v\nwant\n%v", got, want)
	}

	// The guard: a link that does resolve must not be reported, or the check
	// above would pass without ever having fired. One of each kind.
	for _, b := range c.Broken() {
		switch b.Link.Target {
		case canonID, "canon/portrait.png", "https://example.com/kept/spec":
			t.Errorf("%s resolves and was reported broken", b.Link.Target)
		}
	}
}

func link(target string, kind RefKind, relation string) Link {
	return Link{Target: target, TargetKind: kind, Relation: relation}
}

// A reference inside a code fence or a code span is a sample, not an edge.
func TestBodyLinksIgnoreCodeFencesAndSpans(t *testing.T) {
	c := load(t, fixture)
	for _, e := range c.All() {
		for _, l := range e.Links {
			if strings.Contains(l.Target, "inside-a-") {
				t.Errorf("%s links to %s, which is inside a code sample", e.Artifact.ID, l.Target)
			}
		}
	}
}

// Unknown fields intact and available: a field no schema declares survives the
// read, keeps its value, and is reachable without going back to the file.
func TestUnknownFieldsSurviveTheRead(t *testing.T) {
	c := load(t, fixture)
	e := get(t, c, promiseID)

	for name, want := range map[string]any{"owner": "paul", "review_every": "90d"} {
		got, present := e.Artifact.Fields[name]
		if !present {
			t.Errorf("field %q did not survive the read", name)
			continue
		}
		if got != want {
			t.Errorf("field %q = %v, want %v", name, got, want)
		}
	}

	// A top-level key nobody declares survives too, on the frontmatter the
	// artifact was read from.
	if got := e.Frontmatter["reviewed_by"]; got != "the operator" {
		t.Errorf("frontmatter reviewed_by = %v, want %q", got, "the operator")
	}

	sc, ok := c.Schemas.For("promise")
	if !ok {
		t.Fatal("no promise schema")
	}
	if want := []string{"owner", "review_every"}; !reflect.DeepEqual(e.Undeclared(sc), want) {
		t.Errorf("Undeclared = %v, want %v", e.Undeclared(sc), want)
	}

	// Undeclared is not a violation. Nothing about these two may appear as a
	// problem against this artifact.
	for _, p := range c.Problems {
		if p.ID != promiseID {
			continue
		}
		if strings.Contains(p.Detail, "owner") || strings.Contains(p.Detail, "review_every") {
			t.Errorf("an undeclared field was reported as a problem: %s", p)
		}
	}
}

// The guard for the test above: leniency is not the absence of checking. A
// required field nobody wrote, and an enum value the schema does not allow, are
// both reported - and neither stops the corpus loading.
func TestValidationReportsAndDoesNotRefuse(t *testing.T) {
	c := load(t, fixture)
	id := "promise:reported-not-refused"

	if _, ok := c.Get(id); !ok {
		t.Fatalf("%s did not load; a field violation is a report, not a refusal", id)
	}

	var details []string
	for _, p := range c.Problems {
		if p.ID == id && p.Kind == FieldViolation {
			details = append(details, p.Detail)
		}
	}
	joined := strings.Join(details, "\n")
	for _, want := range []string{"statement", "trigger", "on-change"} {
		if !strings.Contains(joined, want) {
			t.Errorf("no field violation mentions %q; got:\n%s", want, joined)
		}
	}
}

// Renaming a file changes nothing about what it read. Identity is the slug in
// frontmatter and the filename is not identity, so the artifacts a rename
// produces are the artifacts it replaced.
func TestRenamingAFileChangesNothingItRead(t *testing.T) {
	root := t.TempDir()
	copyFixture(t, fixture, root)

	before := load(t, root)
	beforeArtifacts := artifactsByID(before)
	beforePath := get(t, before, promiseID).Path

	from := filepath.Join(root, "promise", "core-packages-are-tested.md")
	to := filepath.Join(root, "promise", "renamed-and-not-the-slug.md")
	if err := os.Rename(from, to); err != nil {
		t.Fatal(err)
	}

	after := load(t, root)
	afterEntry := get(t, after, promiseID)

	// The rename must have been real, or nothing below is a test.
	if afterEntry.Path == beforePath {
		t.Fatalf("the file was not renamed: still %s", afterEntry.Path)
	}
	if want := "promise/renamed-and-not-the-slug.md"; afterEntry.Path != want {
		t.Fatalf("Path = %q, want %q", afterEntry.Path, want)
	}

	if !reflect.DeepEqual(artifactsByID(after), beforeArtifacts) {
		t.Error("renaming a file changed what the corpus read")
	}
	if !reflect.DeepEqual(afterEntry.Frontmatter, get(t, before, promiseID).Frontmatter) {
		t.Error("renaming a file changed the frontmatter it read")
	}
	if !reflect.DeepEqual(afterEntry.Links, get(t, before, promiseID).Links) {
		t.Error("renaming a file changed the links it resolved")
	}
	if !reflect.DeepEqual(ids(after), ids(before)) {
		t.Errorf("ids after = %v, before = %v", ids(after), ids(before))
	}
}

// artifactsByID is what the corpus read, with nothing about where it read it.
func artifactsByID(c *Corpus) map[string]*Artifact {
	out := map[string]*Artifact{}
	for _, e := range c.All() {
		out[e.Artifact.ID] = e.Artifact
	}
	return out
}

// The same rule from the other side: a file whose name never matched its slug
// is read by its slug, and the divergence is reported rather than obeyed.
func TestFilenameIsNotIdentity(t *testing.T) {
	c := load(t, fixture)
	e := get(t, c, canonID)

	if e.Path != "canon/correctness.md" {
		t.Fatalf("Path = %q", e.Path)
	}
	if _, ok := c.Get("canon:correctness"); ok {
		t.Error("the corpus indexed an artifact under its filename")
	}

	var reported bool
	for _, p := range c.Problems {
		if p.ID == canonID && p.Kind == PathMismatch {
			reported = true
		}
	}
	if !reported {
		t.Error("a filename that is not the slug was not reported")
	}
}

// Two artifacts claiming one slug fail the load, with both paths named.
func TestTwoArtifactsClaimingOneSlugFailTheLoad(t *testing.T) {
	c, err := Load(duplicate, duplicate)
	if err == nil {
		t.Fatalf("the corpus loaded with a duplicate id: %v", ids(c))
	}

	dup, ok := errors.AsType[*DuplicateIDError](err)
	if !ok {
		t.Fatalf("error is %T, want *DuplicateIDError: %v", err, err)
	}
	if len(dup.Claims) != 1 {
		t.Fatalf("Claims = %+v, want one contested id", dup.Claims)
	}
	claim := dup.Claims[0]
	if claim.ID != "promise:tests-run" {
		t.Errorf("ID = %q, want %q", claim.ID, "promise:tests-run")
	}

	// Both paths, not one and not a count: whoever has to fix this should not
	// have to go looking for the other half of it.
	want := []string{"promise/first.md", "promise/second.md"}
	if !reflect.DeepEqual(claim.Paths, want) {
		t.Errorf("Paths = %v, want %v", claim.Paths, want)
	}
	for _, path := range want {
		if !strings.Contains(err.Error(), path) {
			t.Errorf("the error message does not name %s: %s", path, err)
		}
	}
}

// A slug that cannot be a path component would name a truth stream nobody
// meant, so it is refused as an identity and reported.
func TestASlugMustBeAPathComponent(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "promise", "traversal.md"), "---\nid: ../../escape\n---\n\nBody.\n")

	c := load(t, root)
	if len(c.All()) != 0 {
		t.Errorf("an unusable slug became an artifact: %v", ids(c))
	}
	if !hasKind(c, BadID) {
		t.Errorf("problems = %v, want one of kind %s", c.Problems, BadID)
	}
}

// A file in a type directory with no frontmatter is not an artifact: becoming
// one is placement plus frontmatter, and placement alone is not enough.
func TestPlacementAloneIsNotAnArtifact(t *testing.T) {
	c := load(t, fixture)
	for _, e := range c.All() {
		if strings.HasSuffix(e.Path, "not-an-artifact.md") {
			t.Fatalf("%s became %s", e.Path, e.Artifact.ID)
		}
	}
	if !hasKind(c, NoFrontmatter) {
		t.Errorf("a file with no frontmatter was not reported")
	}
}

// A checkout with CRLF line endings and a byte-order mark reads as the same
// content, which is the property the binding hash later has to hold too.
func TestLineEndingsAndAByteOrderMarkDoNotChangeWhatIsRead(t *testing.T) {
	body := "---\nid: same-either-way\ntype: promise\ntitle: Same\nfields:\n  statement: it reads the same\n---\n\nProse, and more prose.\n"

	plain := t.TempDir()
	write(t, filepath.Join(plain, "promise", "a.md"), body)

	odd := t.TempDir()
	write(t, filepath.Join(odd, "promise", "a.md"), "\uFEFF"+strings.ReplaceAll(body, "\n", "\r\n"))

	got := load(t, odd)
	if !reflect.DeepEqual(artifactsByID(got), artifactsByID(load(t, plain))) {
		t.Error("a CRLF checkout read differently from an LF one")
	}
	if _, ok := got.Get("promise:same-either-way"); !ok {
		t.Errorf("the artifact did not load: %v", got.Problems)
	}
}

// A schema that cannot be read is an error rather than a diagnostic: every
// artifact of the kind would otherwise be checked against nothing.
func TestAnUnreadableSchemaStopsTheLoad(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "_schema", "promise.yaml"), "type: promise\nfields: [this is not a map\n")
	write(t, filepath.Join(root, "promise", "a.md"), "---\nid: a\n---\n\nBody.\n")

	if _, err := Load(root, root); err == nil {
		t.Error("a corpus with an unparseable schema loaded")
	}
}

// A manifest speaks for something that cannot carry links of its own, and its
// links are checked exactly as an artifact's are - otherwise the one place a
// person cannot see a broken link by reading the artifact is the one place
// nothing checks.
func TestAManifestForAFileReportsItsBrokenLinks(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "canon", "held.md"), "---\nid: held\n---\n\nProse.\n")
	write(t, filepath.Join(root, "canon", "portrait.png"), "not really a png")
	write(t, filepath.Join(root, "_links", "portrait.yaml"),
		"subject: canon/portrait.png\nlinks:\n  - { target: canon:held, relation: about }\n"+
			"  - { target: canon:nobody-claims-this, relation: about }\n")

	c := load(t, root)

	var broken []string
	for _, b := range c.Broken() {
		if b.From != "canon/portrait.png" {
			t.Errorf("broken link attributed to %q", b.From)
		}
		broken = append(broken, b.Link.Target)
	}
	if want := []string{"canon:nobody-claims-this"}; !reflect.DeepEqual(broken, want) {
		t.Errorf("broken = %v, want %v", broken, want)
	}
}

// A manifest may not speak for something outside the workspace. It is reported
// as an escape rather than as a subject nothing claims, because those are
// different mistakes and only one of them is fixed by creating the file.
func TestAManifestSubjectStaysInsideTheWorkspace(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "_links", "escape.yaml"),
		"subject: ../../../etc/passwd\nlinks:\n  - { target: canon:anything }\n")

	c := load(t, root)
	if !hasKind(c, OutsideWorkspace) {
		t.Errorf("problems = %v, want one of kind %s", c.Problems, OutsideWorkspace)
	}
	// And its links are not resolved, because nothing owns them: the subject
	// was refused before anything was read.
	if len(c.Broken()) != 0 {
		t.Errorf("links of a refused subject were resolved: %v", c.Broken())
	}
}

func TestLookupResolvesASlugAndRefusesAnAmbiguousOne(t *testing.T) {
	c := load(t, fixture)

	if e, err := c.Lookup("kernel-correctness"); err != nil || e.Artifact.ID != canonID {
		t.Errorf("Lookup by slug = %v, %v", e, err)
	}
	if e, err := c.Lookup(canonID); err != nil || e.Artifact.ID != canonID {
		t.Errorf("Lookup by ref = %v, %v", e, err)
	}
	if _, err := c.Lookup("no-such-artifact"); err == nil {
		t.Error("Lookup of a missing artifact succeeded")
	}

	// Two types answering to one slug is a question, not a guess.
	root := t.TempDir()
	write(t, filepath.Join(root, "promise", "a.md"), "---\nid: shared\n---\n\nOne.\n")
	write(t, filepath.Join(root, "canon", "b.md"), "---\nid: shared\n---\n\nTwo.\n")

	two := load(t, root)
	_, err := two.Lookup("shared")
	if err == nil {
		t.Fatal("an ambiguous slug resolved")
	}
	for _, want := range []string{"canon:shared", "promise:shared"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not name %s: %s", want, err)
		}
	}
}

func TestFindRootIsTheRepositorysDocs(t *testing.T) {
	base := t.TempDir()
	write(t, filepath.Join(base, ".git", "HEAD"), "ref: refs/heads/main\n")
	write(t, filepath.Join(base, "docs", "promise", "a.md"), "---\nid: a\n---\n\nBody.\n")

	// From a subdirectory, so the walk upward is exercised.
	root, workspace, err := FindRoot(filepath.Join(base, "docs", "promise"))
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(base, "docs"); root != want {
		t.Errorf("root = %q, want %q", root, want)
	}
	if workspace != base {
		t.Errorf("workspace = %q, want %q", workspace, base)
	}

	// A linked worktree has a .git file rather than a directory.
	linked := t.TempDir()
	write(t, filepath.Join(linked, ".git"), "gitdir: elsewhere\n")
	write(t, filepath.Join(linked, "docs", "promise", "a.md"), "---\nid: a\n---\n\nBody.\n")
	if root, _, err := FindRoot(linked); err != nil || root != filepath.Join(linked, "docs") {
		t.Errorf("FindRoot in a linked worktree = %q, %v", root, err)
	}

	bare := t.TempDir()
	write(t, filepath.Join(bare, ".git", "HEAD"), "ref: refs/heads/main\n")
	if _, _, err := FindRoot(bare); err == nil {
		t.Error("a repository with no docs/ resolved to a corpus")
	}

	if ws, err := Workspace(filepath.Join(base, "docs")); err != nil || ws != base {
		t.Errorf("Workspace(docs) = %q, %v; want %q", ws, err, base)
	}
}

func hasKind(c *Corpus, kind ProblemKind) bool {
	for _, p := range c.Problems {
		if p.Kind == kind {
			return true
		}
	}
	return false
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func copyFixture(t *testing.T, from, to string) {
	t.Helper()
	if err := os.RemoveAll(to); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(to, os.DirFS(from)); err != nil {
		t.Fatal(err)
	}
}

// A frontmatter key the schema declares as a field, written at the top level,
// is reported - and the report names the key and where it should have gone.
//
// The mistake it catches is not new; what was missing was a check that fires
// for it. What stood here before was a *hint* appended to a missing-required
// violation, so it could only speak for a field the schema required. A
// decision's statement is optional - the H1 already says it - so five decisions
// were authored with the statement beside id: rather than under fields:, and
// kept called the corpus clean. Nothing read those statements: not the tick,
// not `kept show`, and not the binding hash, whose list says `[statement,
// body.decision]` and which resolves an ordinary name out of Fields alone. Each
// hashed as though it had no statement, so rewording one changed nothing -
// which is the opposite of what its schema promised.
func TestAFieldWrittenAtTheTopLevelIsReportedWithWhereItBelongs(t *testing.T) {
	root := t.TempDir()
	// statement is *optional* here, which is the whole point: the hint this
	// replaces only fired for a required field, and the defect it missed was in
	// a kind whose statement is not required.
	write(t, filepath.Join(root, "_schema", "promise.yaml"),
		"type: promise\nhash: [statement]\nfields:\n  statement: { type: string }\n  max_age:   { type: string }\n  title:     { type: string, required: true }\n")

	// The mistake, on a field the schema binds on.
	write(t, filepath.Join(root, "promise", "misplaced.md"),
		"---\nid: misplaced\nstatement: every package under internal/ has a test\n---\n\nWhy.\n")

	// The same mistake on a declared field the schema does *not* bind on. It is
	// still ignored by everything that reads the artifact, so it is still
	// reported - and the reason must not claim a hash moved.
	write(t, filepath.Join(root, "promise", "unbound.md"),
		"---\nid: unbound\nmax_age: 7d\nfields:\n  statement: it says something\n---\n\nWhy.\n")

	// The first guard: a top-level key nobody declares is the author's own.
	// 0010 reserves that level for exactly it and `kept show` prints it, so
	// reporting it would be reporting on a file kept has no opinion about.
	write(t, filepath.Join(root, "promise", "authors-own.md"),
		"---\nid: authors-own\nreviewed_by: nobody in particular\nfields:\n  statement: it says something\n---\n\nWhy.\n")

	// The second guard: a schema may declare a field called title, which is the
	// collision the fields: block exists to prevent. A top-level title: is the
	// envelope's own and means what it says, so it is never misplaced.
	write(t, filepath.Join(root, "promise", "titled.md"),
		"---\nid: titled\ntitle: An ordinary title\nfields:\n  statement: it says something\n---\n\nWhy.\n")

	c := load(t, root)

	got := detailsOf(c, "promise:misplaced", MisplacedField)
	if !strings.Contains(got, "statement") {
		t.Errorf("the report does not name the key:\n%s", got)
	}
	if !strings.Contains(got, "fields:") {
		t.Errorf("the report does not say where the key belongs:\n%s", got)
	}
	if !strings.Contains(got, "hashes as though it had no statement") {
		t.Errorf("the schema binds on statement and the report does not say what that costs:\n%s", got)
	}
	// The file is named by the problem, because an author fixes a file.
	if !hasPath(c, "promise:misplaced", MisplacedField, "promise/misplaced.md") {
		t.Errorf("the report does not name the file:\n%v", c.Problems)
	}

	// Reported, and nothing else: the corpus loaded, the artifact is here, and
	// the value the author wrote survived the read on Frontmatter. Refusing
	// would turn a wording defect into an outage over artifacts that are in
	// force.
	e, ok := c.Get("promise:misplaced")
	if !ok {
		t.Fatal("a misplaced field stopped the artifact being read at all")
	}
	if e.Frontmatter["statement"] == nil {
		t.Error("the value a person wrote did not survive the read")
	}
	if _, ok := e.Artifact.Fields["statement"]; ok {
		t.Error("a top-level statement reached Fields, so this test is measuring nothing")
	}

	if got := detailsOf(c, "promise:unbound", MisplacedField); !strings.Contains(got, "max_age") {
		t.Errorf("a declared field nothing binds on was not reported:\n%s", got)
	} else if strings.Contains(got, "hashes as though") {
		t.Errorf("the schema does not bind on max_age and the report says a hash moved:\n%s", got)
	}

	// Both guards are only guards if the artifact is read at all, so each is
	// checked for its own report before it is checked for silence.
	for _, id := range []string{"promise:authors-own", "promise:titled"} {
		if _, ok := c.Get(id); !ok {
			t.Fatalf("%s was not read, so the guard proves nothing", id)
		}
		if got := detailsOf(c, id, MisplacedField); got != "" {
			t.Errorf("%s was reported as misplaced and nothing at its top level is declared:\n%s", id, got)
		}
	}
}

// problemsOf returns one artifact's problems of one kind, joined.
func detailsOf(c *Corpus, id string, kind ProblemKind) string {
	var out []string
	for _, p := range c.Problems {
		if p.ID == id && p.Kind == kind {
			out = append(out, p.Detail)
		}
	}
	return strings.Join(out, "\n")
}

func hasPath(c *Corpus, id string, kind ProblemKind, path string) bool {
	for _, p := range c.Problems {
		if p.ID == id && p.Kind == kind && p.Path == path {
			return true
		}
	}
	return false
}

// A numbered kind, and everything the reader says about an id's shape.
const numberedSchema = `type: decision
id:
  shape: numbered
  width: 4
hash: [statement]
fields:
  statement: { type: string }
body: [context, decision, consequences]
`

func decisionFile(slug string) string {
	return "---\nid: " + slug + "\ntitle: " + slug + "\nfields:\n  statement: what was decided\n---\n\n" +
		"## Context\n\nwhy\n\n## Decision\n\nthe thing\n\n## Consequences\n\nthe cost\n"
}

func corpusOf(t *testing.T, files map[string]string) *Corpus {
	t.Helper()
	root := t.TempDir()
	for name, body := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return load(t, root)
}

func problemsOfKind(c *Corpus, kind ProblemKind) []Problem {
	var out []Problem
	for _, p := range c.Problems {
		if p.Kind == kind {
			out = append(out, p)
		}
	}
	return out
}

// An id that is not the shape its kind declares. Every decision in kept's own
// corpus is numbered and the number is in the id every citation writes, so an
// unnumbered one is an identity of a shape nothing else in the kind has - and
// until the schema said so, nothing was checking. See kept decision 0069.
func TestAnIDThatIsNotItsKindsDeclaredShapeIsReported(t *testing.T) {
	c := corpusOf(t, map[string]string{
		"_schema/decision.yaml":     numberedSchema,
		"decision/0069-numbered.md": decisionFile("0069-numbered"),
		"decision/unnumbered.md":    decisionFile("unnumbered"),
		"decision/069-too-short.md": decisionFile("069-too-short"),
		"decision/0070-.md":         decisionFile("0070-"),
	})

	found := problemsOfKind(c, IDShape)
	if len(found) != 3 {
		t.Fatalf("%d id-shape problems, want 3: %v", len(found), found)
	}
	for _, want := range []string{"unnumbered", "069-too-short", "0070-"} {
		var seen bool
		for _, p := range found {
			seen = seen || strings.Contains(p.Detail, `"`+want+`"`)
		}
		if !seen {
			t.Errorf("%q was not reported: %v", want, found)
		}
	}
	// The one that is the declared shape is not among them, and every one of
	// them still loaded - the artifact is what it is, and the id it wrote is
	// the id it has.
	if len(c.All()) != 4 {
		t.Errorf("%d artifacts loaded, want 4", len(c.All()))
	}
	if _, ok := c.Get("decision:unnumbered"); !ok {
		t.Error("an id of the wrong shape stopped the artifact loading")
	}
}

// A kind that declares no shape has none reported, however its ids are written.
// The check is what the schema says and not a habit read off the corpus.
func TestAKindThatDeclaresNoShapeReportsNothingAboutItsIDs(t *testing.T) {
	c := corpusOf(t, map[string]string{
		"_schema/promise.yaml": "type: promise\nhash: [statement]\nfields:\n  statement: { type: string }\nbody: why\n",
		"promise/a.md":         "---\nid: 0001-numbered\ntitle: a\nfields:\n  statement: s\n---\n\nwhy\n",
		"promise/b.md":         "---\nid: plain\ntitle: b\nfields:\n  statement: s\n---\n\nwhy\n",
	})
	if found := problemsOfKind(c, IDShape); len(found) != 0 {
		t.Errorf("a kind declaring no shape reported %v", found)
	}
}

// Two artifacts numbered alike. It is not the load error a duplicate id is -
// the slugs differ, so the map from id to artifact is still right - and it is
// worth reporting because a number is what a person cites in prose, and two
// branches cut from one commit both mint the same free one.
func TestTwoArtifactsClaimingOneNumberAreReportedAndStillLoad(t *testing.T) {
	c := corpusOf(t, map[string]string{
		"_schema/decision.yaml":   numberedSchema,
		"decision/0069-first.md":  decisionFile("0069-first"),
		"decision/0069-second.md": decisionFile("0069-second"),
		"decision/0070-alone.md":  decisionFile("0070-alone"),
	})

	found := problemsOfKind(c, DuplicateNumber)
	if len(found) != 1 {
		t.Fatalf("%d duplicate-number problems, want 1: %v", len(found), found)
	}
	for _, want := range []string{"0069", "decision:0069-first", "decision:0069-second"} {
		if !strings.Contains(found[0].Detail, want) {
			t.Errorf("the finding does not name %q: %s", want, found[0].Detail)
		}
	}
	if strings.Contains(found[0].Detail, "0070") {
		t.Errorf("the finding names a number nobody contests: %s", found[0].Detail)
	}
	if len(c.All()) != 3 {
		t.Errorf("%d artifacts loaded, want 3 - a contested number is not a duplicate id", len(c.All()))
	}
}
