package corpus

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/pbleisch/corpus/schema"
)

// Reserved frontmatter keys. Everything else at the top level is the author's,
// survives the read, and is available on Entry.Frontmatter.
const (
	keyID    = "id"
	keyType  = "type"
	keyTitle = "title"
	// keyFields holds the fields a schema declares. Frontmatter binds and the
	// body informs, and the fields that bind live under one key so that the
	// keys around them stay the artifact's own. See kept decision 0010.
	keyFields = "fields"
	keyLinks  = "links"
)

// ReservedKey reports whether a top-level frontmatter key is the envelope's
// own. Everything else at that level is the author's, and nothing declares it.
func ReservedKey(name string) bool {
	switch name {
	case keyID, keyType, keyTitle, keyFields, keyLinks:
		return true
	}
	return false
}

// Ref is "type:slug" - how an artifact is named in a link, on the command line,
// and as the key of every durable stream. The slug alone is what the author
// writes in frontmatter; the type comes from where the file sits.
func Ref(kind, slug string) string { return kind + ":" + slug }

// SplitRef separates a "type:slug" reference. An unqualified reference has no
// type, and resolving it is the corpus's job because only the corpus knows
// which types answer to a slug.
func SplitRef(ref string) (kind, slug string) {
	kind, slug, found := strings.Cut(ref, ":")
	if !found {
		return "", ref
	}
	return kind, slug
}

// read turns one file into an artifact. It returns a nil entry when the file is
// not an artifact - no frontmatter, unreadable frontmatter, or no authored id -
// which is a diagnostic rather than a failure: the corpus still loads.
func read(path, kind string, src []byte, sc *schema.Schema) (*Entry, []Problem) {
	var problems []Problem
	add := func(k ProblemKind, format string, args ...any) {
		problems = append(problems, Problem{Kind: k, Path: path, Detail: fmt.Sprintf(format, args...)})
	}

	front, body, err := split(src)
	if err != nil {
		add(NoFrontmatter, "%s, so this is a file in a type directory and not an artifact", err)
		return nil, problems
	}
	fm, err := decode(front)
	if err != nil {
		add(Unreadable, "frontmatter is not YAML: %s", firstLine(err.Error()))
		return nil, problems
	}

	// Identity, and nothing about it comes from the filename. See 0021.
	slug, idProblems := readID(path, kind, fm)
	problems = append(problems, idProblems...)
	if slug == "" {
		return nil, problems
	}

	id := Ref(kind, slug)
	for i := range problems {
		problems[i].ID = id
	}
	add = func(k ProblemKind, format string, args ...any) {
		problems = append(problems, Problem{Kind: k, Path: path, ID: id, Detail: fmt.Sprintf(format, args...)})
	}

	if base := strings.TrimSuffix(filepath.Base(path), ".md"); base != slug {
		add(PathMismatch, "the file is named %q and the artifact is %q; the id is what counts, so this changes nothing", base, slug)
	}
	if declared, ok := fm[keyType].(string); ok && declared != "" && declared != kind {
		add(TypeMismatch, "frontmatter says type %q and the directory says %q; the directory is what makes it one", declared, kind)
	}

	fields := asStringMap(fm[keyFields])
	if _, present := fm[keyFields]; present && fields == nil {
		add(FieldViolation, "fields is not a map, so nothing under it could be read")
		fields = map[string]any{}
	}
	if fields == nil {
		fields = map[string]any{}
	}

	art := &Artifact{
		ID:     id,
		Kind:   kind,
		Title:  asString(fm[keyTitle]),
		Body:   body,
		Fields: fields,
	}

	sections := Sections(body)
	if sc == nil {
		// No schema for the kind. Nothing is checked, and that is reported once
		// per type directory by the walk rather than once per artifact.
		return &Entry{Artifact: art, Path: path, Frontmatter: fm, Sections: sections}, problems
	}
	for _, v := range sc.Check(fields) {
		add(FieldViolation, "%s", v)
	}
	checkMisplaced(sc, fm, add)
	checkIDShape(sc, slug, add)
	checkSections(sc, sections, add)
	return &Entry{Artifact: art, Path: path, Frontmatter: fm, Sections: sections}, problems
}

// checkSections reports the two things a sectioned body can get wrong, and
// nothing else.
//
// An H2 the schema does not declare is not among them. It is the lenient case -
// the same answer Schema.Undeclared gives for a field nobody declared - so a
// kind's schema does not have to enumerate every heading anyone might write.
// What an undeclared section may not do is bind, and canonical refuses that
// rather than reporting it here.
func checkSections(sc *schema.Schema, sections []Section, add func(ProblemKind, string, ...any)) {
	if len(sc.Sections) == 0 {
		return
	}

	seen := map[string][]Section{}
	for _, s := range sections {
		seen[s.ID] = append(seen[s.ID], s)
	}
	for _, id := range sc.Sections {
		if len(seen[id]) == 0 {
			add(MissingSection, "the %s schema reads the body as sections and there is no heading for %q; the field is absent rather than empty",
				sc.Type, id)
		}
	}
	for _, id := range sc.Sections {
		if len(seen[id]) < 2 {
			continue
		}
		headings := make([]string, 0, len(seen[id]))
		for _, s := range seen[id] {
			headings = append(headings, fmt.Sprintf("%q on line %d", s.Heading, s.Line))
		}
		add(AmbiguousSection, "%s both name the section %q, and nothing picks one: %s cannot bind until one of them is renamed",
			strings.Join(headings, " and "), id, schema.HashBodyPrefix+id)
	}
}

// Misplaced reports whether a top-level frontmatter key is one the kind's own
// schema declares as a field - a value written where nothing will read it.
//
// [Entry.Frontmatter] keeps every key a file carried and [Artifact.Fields]
// is populated from the fields: block alone, so a declared name written beside
// id: and title: is read by nobody: not [project], not the packet, not a table,
// and not canonical's hash list, which resolves an ordinary name out of Fields.
// A decision whose statement sits at the top level therefore hashes as though it
// had none, and rewording it changes nothing - which is the opposite of what its
// schema's hash list promises.
//
// **The rule is narrow, and that is the choice rather than a shortfall.** A
// top-level key nobody declares is the author's own - 0010 reserves that level
// for exactly it, [decode] keeps every one, and `kept show` prints them - so
// reporting those would be reporting on files kept has no opinion about. What is
// reported is the disagreement: a name the schema *does* have an opinion about,
// written at a level where that opinion is never consulted.
//
// A reserved key is never misplaced. A schema may declare a field called "title"
// or "links" - that collision is what the fields: block exists to prevent - and
// a top-level title: is the envelope's own and means what it says.
//
// It is exported because it is the one owner of this question and two callers
// ask it: the load reports it as a [MisplacedField] problem, and `kept show`
// asks before labelling a top-level key as one nothing declares, which for a
// misplaced one would be the same silence said out loud.
func Misplaced(name string, sc *schema.Schema) bool {
	if sc == nil || ReservedKey(name) {
		return false
	}
	return sc.Declares(name)
}

// checkMisplaced reports every top-level key the schema declares as a field.
//
// Nothing is corrected and nothing is refused: kept does not rewrite a
// human-authored file, and an artifact whose statement went to the wrong level
// is still the artifact it is - the map from id to artifact is not made wrong by
// it, which is the line problem.go draws. So this says what happened, where the
// value should have gone, and what it costs where the schema binds on the name,
// and stops.
//
// It replaces a hint that used to ride on a missing-required violation. The hint
// could only fire for a *required* field, so a schema like decision's - whose
// statement is optional, because the H1 already says it - got nothing at all,
// which is how five decisions came to be authored with an unbound statement and
// be called clean. A finding of its own fires whether or not the field is
// required, carries a kind a reader can grep for, and says the same thing in one
// place instead of two.
func checkMisplaced(sc *schema.Schema, fm map[string]any, add func(ProblemKind, string, ...any)) {
	for _, name := range sortedKeys(fm) {
		if !Misplaced(name, sc) {
			continue
		}
		cost := "so nothing reads it"
		if sc.Binds(name) {
			cost = fmt.Sprintf("so nothing reads it and this artifact hashes as though it had no %s", name)
		}
		add(MisplacedField, "%s: the %s schema declares this field and it is written at the top level, where only the envelope's own keys live - %s. Nest it under fields:",
			name, sc.Type, cost)
	}
}

// checkIDShape reports an id that is not the shape its kind declares.
//
// It is a diagnostic and never a refusal, by problem.go's line: the artifact
// still is what it is, it loads under the id it wrote, and every stream keyed to
// that id keeps working. What is wrong is narrower and worth saying - the number
// a numbered kind carries is part of the identity every citation writes, so an
// unnumbered decision is an id of a shape nothing in its kind has, and nothing
// was checking. See kept decision 0069.
//
// Nothing here corrects it, and nothing may: an id is authored and does not
// change (0021), so renumbering one is a person's act with a re-ratification
// behind it rather than a fix a tool applies.
func checkIDShape(sc *schema.Schema, slug string, add func(ProblemKind, string, ...any)) {
	if !sc.ID.Numbered() {
		return
	}
	if _, after, ok := sc.ID.Split(slug); !ok || after == "" {
		add(IDShape, "the %s schema declares its ids as %s and this one is %q; the number is part of the id every citation writes, not a filename habit",
			sc.Type, sc.ID, slug)
	}
}

// readID reads the authored slug. A frontmatter id may be written bare, as
// decision 0021 writes it, or qualified as "type:slug", as the example in 0010
// writes it; both name the same artifact, and a qualifier that contradicts the
// directory is reported rather than obeyed.
func readID(path, kind string, fm map[string]any) (string, []Problem) {
	raw, present := fm[keyID]
	if !present {
		return "", []Problem{{
			Kind: NoID, Path: path,
			Detail: "no id in frontmatter, so nothing names this artifact; identity is authored and is never taken from the filename",
		}}
	}
	text := strings.TrimSpace(asString(raw))
	if text == "" {
		return "", []Problem{{
			Kind: NoID, Path: path,
			Detail: fmt.Sprintf("id is %v, which names nothing", raw),
		}}
	}

	var problems []Problem
	qualifier, slug := SplitRef(text)
	if qualifier != "" && qualifier != kind {
		problems = append(problems, Problem{
			Kind: TypeMismatch, Path: path,
			Detail: fmt.Sprintf("the id is qualified %q and the directory says %q; the directory is what makes it one", qualifier, kind),
		})
	}
	if bad := BadSlug(slug); bad != "" {
		return "", append(problems, Problem{
			Kind: BadID, Path: path,
			Detail: fmt.Sprintf("%q %s, and the slug is a path component of every stream keyed to this artifact", slug, bad),
		})
	}
	return slug, problems
}

// BadSlug says why a slug cannot be used, or "" if it can. The bar is that it
// must be a path component: the truth and disposition streams are files named
// after it, so a slug that is not one names a file nobody meant.
//
// It is exported because whatever mints a slug has to refuse the ones this
// refuses, rather than writing an id the next read would reject.
func BadSlug(slug string) string {
	switch {
	case slug == "":
		return "is empty"
	case slug == "." || slug == "..":
		return "is a directory reference"
	case strings.ContainsAny(slug, `/\`):
		return "contains a path separator"
	}
	for _, r := range slug {
		if unicode.IsSpace(r) {
			return "contains whitespace"
		}
		if unicode.IsControl(r) {
			return "contains a control character"
		}
	}
	return ""
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

// asStringMap accepts either shape a YAML mapping may arrive in. Nothing is
// dropped: a key that is not a string is rendered rather than discarded,
// because the caller is entitled to everything the file said.
func asStringMap(v any) map[string]any {
	switch t := v.(type) {
	case map[string]any:
		return t
	case map[any]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[fmt.Sprint(k)] = val
		}
		return out
	}
	return nil
}

func sortedKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
