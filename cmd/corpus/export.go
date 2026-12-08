package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	corpus "github.com/pbleisch/corpus"
	"github.com/pbleisch/corpus/bind"
)

// exportCmd writes every entry, parsed, as one JSON document: what a corpus's
// own rules read, so that no corpus has to parse YAML or markdown again. The
// shape is docs/spec.md's "Export".
func exportCmd(args []string, stdout, stderr io.Writer) int {
	fs, root := flags("export", stderr)
	asJSON := fs.Bool("json", false, "write JSON, the one format export has")
	rest, err := parse(fs, args)
	if err != nil {
		return exitUsage
	}
	if len(rest) > 0 {
		fmt.Fprintf(stderr, "corpus: export takes no arguments, and was given %s\n", strings.Join(rest, " "))
		return exitUsage
	}
	if !*asJSON {
		fmt.Fprint(stderr, "corpus: export writes JSON only; pass --json\n")
		return exitUsage
	}

	c, code := open(*root, stderr)
	if code != exitOK {
		return code
	}
	out := exportJSON{
		Format:    exportFormat,
		Norm:      bind.Version,
		Types:     types(c),
		Entries:   []entryJSON{},
		Manifests: []manifestJSON{},
		Problems:  problemsJSON(c.Problems),
	}
	for _, e := range c.All() {
		out.Entries = append(out.Entries, exportEntry(c, e))
	}
	for _, m := range c.Manifests {
		out.Manifests = append(out.Manifests, manifestJSON{
			Path: m.Path, Subject: m.Subject, SubjectKind: m.Reference.Kind, Links: linksJSON(m.Links),
		})
	}
	if err := writeJSON(stdout, out); err != nil {
		fmt.Fprintf(stderr, "corpus: %s\n", err)
		return exitUsage
	}
	return exitOK
}

// exportFormat names the shape of export --json. A change that removes or
// renames a key is a new number.
const exportFormat = "corpus-export/1"

type exportJSON struct {
	Format    string         `json:"format"`
	Norm      int            `json:"norm"`
	Types     []string       `json:"types"`
	Entries   []entryJSON    `json:"entries"`
	Manifests []manifestJSON `json:"manifests"`
	Problems  []problemJSON  `json:"problems"`
}

type entryJSON struct {
	ID          string         `json:"id"`
	Type        string         `json:"type"`
	Slug        string         `json:"slug"`
	Title       string         `json:"title"`
	Path        string         `json:"path"`
	Fields      map[string]any `json:"fields"`
	Frontmatter map[string]any `json:"frontmatter"`
	Body        string         `json:"body"`
	Sections    []sectionJSON  `json:"sections"`
	Links       []linkJSON     `json:"links"`
	Hash        string         `json:"hash,omitempty"`
	Refusal     *refusalJSON   `json:"refusal,omitempty"`
}

type sectionJSON struct {
	ID      string `json:"id"`
	Heading string `json:"heading"`
	Line    int    `json:"line"`
	Text    string `json:"text"`
}

type linkJSON struct {
	Target     string         `json:"target"`
	TargetKind corpus.RefKind `json:"target_kind"`
	Relation   string         `json:"relation"`
	From       string         `json:"from,omitempty"`
	Broken     bool           `json:"broken,omitempty"`
}

type refusalJSON struct {
	Reason bind.Reason `json:"reason"`
	Why    string      `json:"why"`
}

type manifestJSON struct {
	Path        string         `json:"path"`
	Subject     string         `json:"subject"`
	SubjectKind corpus.RefKind `json:"subject_kind"`
	Links       []linkJSON     `json:"links"`
}

func exportEntry(c *corpus.Corpus, e *corpus.Entry) entryJSON {
	_, slug := corpus.SplitRef(e.Artifact.ID)
	out := entryJSON{
		ID:          e.Artifact.ID,
		Type:        e.Artifact.Kind,
		Slug:        slug,
		Title:       e.Artifact.Title,
		Path:        e.Path,
		Fields:      jsonMap(e.Artifact.Fields),
		Frontmatter: jsonMap(e.Frontmatter),
		Body:        e.Artifact.Body,
		Sections:    []sectionJSON{},
		Links:       []linkJSON{},
	}
	for _, s := range e.Sections {
		out.Sections = append(out.Sections, sectionJSON{ID: s.ID, Heading: s.Heading, Line: s.Line, Text: s.Text})
	}
	for _, l := range e.Links {
		out.Links = append(out.Links, linkJSON{
			Target: l.Target, TargetKind: l.TargetKind, Relation: l.Relation, From: string(l.From), Broken: l.Broken,
		})
	}

	sc, _ := c.Schemas.For(e.Artifact.Kind)
	h, err := bind.Entry(e, sc)
	var refused *bind.Unbindable
	if errors.As(err, &refused) {
		out.Refusal = &refusalJSON{Reason: refused.Reason, Why: refused.Why}
	} else if err == nil {
		out.Hash = h.String()
	}
	return out
}

func linksJSON(ls []corpus.Link) []linkJSON {
	out := make([]linkJSON, 0, len(ls))
	for _, l := range ls {
		out = append(out, linkJSON{Target: l.Target, TargetKind: l.TargetKind, Relation: l.Relation})
	}
	return out
}

// jsonMap makes a decoded YAML map something encoding/json can write without
// losing anything it can represent. Keys the decoder did not type as text are
// written as text, as the binding hash writes them. A float JSON has no
// number for (infinity, not-a-number) is written as the YAML that means it:
// ".inf", "-.inf", ".nan".
func jsonMap(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = jsonValue(v)
	}
	return out
}

func jsonValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		return jsonMap(t)
	case map[any]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[fmt.Sprint(k)] = jsonValue(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, item := range t {
			out[i] = jsonValue(item)
		}
		return out
	case float64:
		return jsonFloat(t)
	case float32:
		return jsonFloat(float64(t))
	case nil, bool, string, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return t
	default:
		return fmt.Sprint(t)
	}
}

func jsonFloat(f float64) any {
	switch {
	case math.IsInf(f, 1):
		return ".inf"
	case math.IsInf(f, -1):
		return "-.inf"
	case math.IsNaN(f):
		return ".nan"
	}
	// A float that is a whole number would be written by encoding/json as an
	// integer, and a reader would lose that the author wrote a float.
	if f == math.Trunc(f) && math.Abs(f) < 1e21 {
		return jsonNumber(strconv.FormatFloat(f, 'f', 1, 64))
	}
	return f
}

// jsonNumber is a number written exactly as given.
type jsonNumber string

func (n jsonNumber) MarshalJSON() ([]byte, error) { return []byte(n), nil }
