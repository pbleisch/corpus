package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	corpus "github.com/pbleisch/corpus"
)

// checkCmd reports everything wrong with a corpus: every problem the load
// found, one per line. It exits 1 if there is any, so CI can gate on it, and
// 2 if the corpus could not be read at all.
func checkCmd(args []string, stdout, stderr io.Writer) int {
	fs, root := flags("check", stderr)
	asJSON := fs.Bool("json", false, "write the result as JSON")
	rest, err := parse(fs, args)
	if err != nil {
		return exitUsage
	}
	if len(rest) > 0 {
		fmt.Fprintf(stderr, "corpus: check takes no arguments, and was given %s\n", strings.Join(rest, " "))
		return exitUsage
	}

	c, code := open(*root, stderr)
	if code != exitOK {
		return code
	}
	entries := len(c.All())

	if *asJSON {
		out := checkJSON{Format: checkFormat, Entries: entries, Problems: problemsJSON(c.Problems)}
		if err := writeJSON(stdout, out); err != nil {
			fmt.Fprintf(stderr, "corpus: %s\n", err)
			return exitUsage
		}
	} else {
		for _, p := range c.Problems {
			fmt.Fprintln(stdout, p)
		}
		if len(c.Problems) == 0 {
			fmt.Fprintf(stdout, "%s, nothing wrong\n", count(entries, "entry"))
		} else {
			fmt.Fprintf(stdout, "%s, %s\n", count(entries, "entry"), count(len(c.Problems), "problem"))
		}
	}
	if len(c.Problems) > 0 {
		return exitFound
	}
	return exitOK
}

// checkFormat names the shape of check --json, so a reader can refuse one it
// does not know.
const checkFormat = "corpus-check/1"

type checkJSON struct {
	Format   string        `json:"format"`
	Entries  int           `json:"entries"`
	Problems []problemJSON `json:"problems"`
}

type problemJSON struct {
	Kind   corpus.ProblemKind `json:"kind"`
	Path   string             `json:"path"`
	ID     string             `json:"id,omitempty"`
	Detail string             `json:"detail"`
}

func problemsJSON(ps []corpus.Problem) []problemJSON {
	out := make([]problemJSON, 0, len(ps))
	for _, p := range ps {
		out = append(out, problemJSON{Kind: p.Kind, Path: p.Path, ID: p.ID, Detail: p.Detail})
	}
	return out
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}
