package main

import (
	"fmt"
	"io"
	"strings"

	corpus "github.com/pbleisch/corpus"
)

// listCmd prints one entry per line: its id, and beneath it its title when the
// title says something the id does not. It reports no problems beyond a count
// on stderr; check is the verb that says what is wrong.
func listCmd(args []string, stdout, stderr io.Writer) int {
	fs, root := flags("list", stderr)
	kind := fs.String("type", "", "list only entries of this type")
	asJSON := fs.Bool("json", false, "write the list as JSON")
	rest, err := parse(fs, args)
	if err != nil {
		return exitUsage
	}
	if len(rest) > 0 {
		fmt.Fprintf(stderr, "corpus: list takes no arguments, and was given %s\n", strings.Join(rest, " "))
		return exitUsage
	}

	c, code := open(*root, stderr)
	if code != exitOK {
		return code
	}
	if *kind != "" && !hasType(c, *kind) {
		fmt.Fprintf(stderr, "corpus: this corpus has no type %q; it has %s\n", *kind, strings.Join(types(c), ", "))
		return exitUsage
	}

	var entries []*corpus.Entry
	for _, e := range c.All() {
		if *kind == "" || e.Artifact.Kind == *kind {
			entries = append(entries, e)
		}
	}

	if *asJSON {
		out := make([]listJSON, 0, len(entries))
		for _, e := range entries {
			out = append(out, listJSON{ID: e.Artifact.ID, Type: e.Artifact.Kind, Title: e.Artifact.Title, Path: e.Path})
		}
		if err := writeJSON(stdout, out); err != nil {
			fmt.Fprintf(stderr, "corpus: %s\n", err)
			return exitUsage
		}
	} else {
		for _, e := range entries {
			fmt.Fprintln(stdout, e.Artifact.ID)
			if !restatesID(e.Artifact.ID, e.Artifact.Title) {
				fmt.Fprintf(stdout, "    %s\n", e.Artifact.Title)
			}
		}
	}
	if n := len(c.Problems); n > 0 {
		fmt.Fprintf(stderr, "corpus: %s; corpus check names them\n", count(n, "problem"))
	}
	return exitOK
}

type listJSON struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Title string `json:"title"`
	Path  string `json:"path"`
}

// types is every type the corpus has, from its schemas and its directories.
func types(c *corpus.Corpus) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range c.Schemas.Types() {
		seen[t] = true
		out = append(out, t)
	}
	for _, e := range c.All() {
		if !seen[e.Artifact.Kind] {
			seen[e.Artifact.Kind] = true
			out = append(out, e.Artifact.Kind)
		}
	}
	return out
}

func hasType(c *corpus.Corpus, kind string) bool {
	for _, t := range types(c) {
		if t == kind {
			return true
		}
	}
	return false
}

// restatesID reports whether a title is its own slug read aloud: the letters
// and digits of the slug are a prefix of the title's. Such a title says
// nothing the id does not, so list leaves it out. Lifted from kept's list.
func restatesID(id, title string) bool {
	_, slug := corpus.SplitRef(id)
	if slug == "" || title == "" {
		return true
	}
	return strings.HasPrefix(letters(title), letters(slug))
}

// letters is a string reduced to what a slug and a title have in common: the
// letters and digits, lowercased, in the order they were written.
func letters(s string) string {
	var out strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			out.WriteRune(r)
		}
	}
	return out.String()
}
