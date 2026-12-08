package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// repo makes a git repository (a .git directory is all FindRoot asks for)
// whose docs/ has the base kinds and the given files, and returns its root.
func repo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/main\n")
	kinds, err := filepath.Glob(filepath.Join("..", "..", "kinds", "*.yaml"))
	if err != nil || len(kinds) == 0 {
		t.Fatalf("no base kinds: %v", err)
	}
	for _, k := range kinds {
		b, err := os.ReadFile(k)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(root, "docs", "_schema", filepath.Base(k)), string(b))
	}
	for name, content := range files {
		writeFile(t, filepath.Join(root, "docs", filepath.FromSlash(name)), content)
	}
	return root
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// in runs the command with the working directory at dir.
func in(t *testing.T, dir string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	t.Chdir(dir)
	var out, errb bytes.Buffer
	code = run(args, &out, &errb)
	return code, out.String(), errb.String()
}

const decision = `---
id: 0001-check-in-ci
title: 0001 - Check in CI
fields:
  statement: the corpus is checked in CI
---

# 0001 - Check in CI

## Context

Nothing checked it.

## Decision

CI runs corpus check.

## Consequences

A broken link fails the build.
`

func TestCheckIsCleanThenFindsASeededDefect(t *testing.T) {
	root := repo(t, map[string]string{"decision/0001-check-in-ci.md": decision})

	code, out, _ := in(t, root, "check")
	if code != exitOK || !strings.Contains(out, "1 entry, nothing wrong") {
		t.Fatalf("a clean corpus: exit %d\n%s", code, out)
	}

	writeFile(t, filepath.Join(root, "docs", "decision", "0002-cites-nothing.md"),
		"---\nid: 0002-cites-nothing\nlinks:\n  - { target: decision:0009-absent, relation: amends }\n---\n\n# 0002\n\n## Context\n\n## Decision\n\nx\n\n## Consequences\n")
	code, out, _ = in(t, root, "check")
	if code != exitFound {
		t.Fatalf("a broken link: exit %d, want %d\n%s", code, exitFound, out)
	}
	if !strings.Contains(out, "decision/0002-cites-nothing.md: broken-link: ") || !strings.Contains(out, "2 entries, 1 problem") {
		t.Errorf("the report does not name the problem:\n%s", out)
	}

	code, out, _ = in(t, root, "check", "--json")
	if code != exitFound {
		t.Fatalf("check --json: exit %d", code)
	}
	var got checkJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("check --json is not JSON: %v\n%s", err, out)
	}
	if got.Format != checkFormat || got.Entries != 2 || len(got.Problems) != 1 || got.Problems[0].Kind != "broken-link" {
		t.Errorf("check --json = %+v", got)
	}
}

func TestACorpusThatCannotBeReadExitsTwo(t *testing.T) {
	// Two entries claiming one id is the one thing that stops a load.
	root := repo(t, map[string]string{
		"decision/a.md": "---\nid: 0001-same\n---\n",
		"decision/b.md": "---\nid: 0001-same\n---\n",
	})
	code, _, errs := in(t, root, "check")
	if code != exitUsage || !strings.Contains(errs, "2 artifacts claim decision:0001-same") {
		t.Errorf("a duplicate id: exit %d, %q", code, errs)
	}

	code, _, errs = in(t, t.TempDir(), "check")
	if code != exitUsage || !strings.Contains(errs, "pass --corpus DIR") {
		t.Errorf("outside a repository: exit %d, %q", code, errs)
	}
}

func TestCheckReadsTheCorpusItIsPointedAt(t *testing.T) {
	root := repo(t, map[string]string{"decision/0001-check-in-ci.md": decision})
	code, out, errs := in(t, t.TempDir(), "check", "--corpus", filepath.Join(root, "docs"))
	if code != exitOK {
		t.Errorf("--corpus: exit %d\n%s%s", code, out, errs)
	}
}

func TestListNamesEveryEntryAndFiltersByType(t *testing.T) {
	root := repo(t, map[string]string{
		"decision/0001-check-in-ci.md": decision,
		"fact/go.md":                   "---\nid: go\ntitle: The runner has Go 1.26\nfields:\n  claim: Go 1.26\n---\n",
	})
	code, out, _ := in(t, root, "list")
	if code != exitOK || out != "decision:0001-check-in-ci\nfact:go\n    The runner has Go 1.26\n" {
		t.Errorf("list: exit %d\n%q", code, out)
	}
	code, out, _ = in(t, root, "list", "--type", "fact", "--json")
	var got []listJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != exitOK {
		t.Fatalf("list --json: exit %d, %v\n%s", code, err, out)
	}
	if len(got) != 1 || got[0].ID != "fact:go" || got[0].Path != "fact/go.md" {
		t.Errorf("list --type fact --json = %+v", got)
	}
	if code, _, _ := in(t, root, "list", "--type", "canon"); code != exitUsage {
		t.Errorf("a type the corpus does not have: exit %d", code)
	}
}

func TestHashPrintsTheDigestOrTheRefusal(t *testing.T) {
	root := repo(t, map[string]string{
		"decision/0001-check-in-ci.md": decision,
		"document/notes.md":            "---\nid: notes\n---\n\nNotes.\n",
	})
	code, out, _ := in(t, root, "hash", "decision:0001-check-in-ci")
	if code != exitOK || !regexp.MustCompile(`^sha256:[0-9a-f]{64}\n$`).MatchString(out) {
		t.Errorf("hash: exit %d, %q", code, out)
	}
	// A bare slug only one type has is enough.
	if _, again, _ := in(t, root, "hash", "0001-check-in-ci"); again != out {
		t.Errorf("hash by slug = %q, by id = %q", again, out)
	}

	code, out, errs := in(t, root, "hash", "notes")
	if code != exitFound || out != "" || !strings.Contains(errs, "(nothing-binds)") {
		t.Errorf("hash of a document: exit %d, %q, %q", code, out, errs)
	}
	if code, _, _ := in(t, root, "hash", "nothing:here"); code != exitUsage {
		t.Errorf("hash of no entry: exit %d", code)
	}
}

func TestExportCarriesWhatHouseRulesRead(t *testing.T) {
	root := repo(t, map[string]string{
		"decision/0001-check-in-ci.md": decision,
		"fact/odd.md": "---\nid: odd\nfields:\n  claim: odd values\n  ratio: .inf\n  whole: 1.0\n" +
			"links:\n  - { target: decision:0001-check-in-ci, relation: cites }\n---\n\nSee [[decision:0001-check-in-ci]].\n",
	})
	if code, _, errs := in(t, root, "export"); code != exitUsage || !strings.Contains(errs, "--json") {
		t.Errorf("export without --json: exit %d, %q", code, errs)
	}

	code, out, errs := in(t, root, "export", "--json")
	if code != exitOK {
		t.Fatalf("export --json: exit %d, %s", code, errs)
	}
	var got exportJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("export --json is not JSON: %v\n%s", err, out)
	}
	if got.Format != exportFormat || got.Norm != 1 || len(got.Entries) != 2 || len(got.Problems) != 0 {
		t.Fatalf("export = %+v", got)
	}

	d := got.Entries[0]
	if d.ID != "decision:0001-check-in-ci" || d.Slug != "0001-check-in-ci" || d.Type != "decision" ||
		d.Fields["statement"] != "the corpus is checked in CI" || !strings.HasPrefix(d.Hash, "sha256:") || d.Refusal != nil {
		t.Errorf("decision = %+v", d)
	}
	if len(d.Sections) != 3 || d.Sections[1].ID != "decision" || d.Sections[1].Text != "CI runs corpus check." {
		t.Errorf("sections = %+v", d.Sections)
	}
	// The hash export prints is the one hash prints.
	if _, h, _ := in(t, root, "hash", d.ID); strings.TrimSpace(h) != d.Hash {
		t.Errorf("export says %s and hash says %s", d.Hash, h)
	}

	f := got.Entries[1]
	if f.Refusal == nil || f.Refusal.Reason != "nothing-binds" || f.Hash != "" {
		t.Errorf("a fact binds nothing, and export says hash %q, refusal %+v", f.Hash, f.Refusal)
	}
	if f.Fields["ratio"] != ".inf" || f.Fields["whole"] != 1.0 {
		t.Errorf("fields = %#v", f.Fields)
	}
	if !strings.Contains(out, `"whole": 1.0`) {
		t.Error("a whole float was written as an integer")
	}
	if len(f.Links) != 1 || f.Links[0].Relation != "cites" || f.Links[0].From != "frontmatter" || f.Links[0].TargetKind != "artifact" {
		t.Errorf("links = %+v: the prose link to the same target is folded into the frontmatter one", f.Links)
	}
}

// new writes an entry of every base kind that the next check finds nothing
// wrong with, given the fields it will not invent.
func TestNewWritesACleanEntryOfEveryBaseKind(t *testing.T) {
	root := repo(t, nil)
	for _, args := range [][]string{
		{"new", "decision", "check-in-ci", "--set", "statement=the corpus is checked in CI"},
		{"new", "decision", "second"},
		{"new", "desire", "faster-ci", "--set", "want=CI under a minute"},
		{"new", "document", "how-it-works"},
		{"new", "fact", "go", "--set", "claim=Go 1.26 is installed", "--set", "modality=measured"},
		{"new", "policy", "no-force-push", "--set", "statement=nothing force-pushes main", "--set", "applies_to=push"},
	} {
		if code, out, errs := in(t, root, args...); code != exitOK || !strings.HasPrefix(out, "wrote ") {
			t.Fatalf("%v: exit %d\n%s%s", args, code, out, errs)
		}
	}
	for _, path := range []string{"decision/0001-check-in-ci.md", "decision/0002-second.md", "policy/no-force-push.md"} {
		if _, err := os.Stat(filepath.Join(root, "docs", filepath.FromSlash(path))); err != nil {
			t.Errorf("new did not write %s", path)
		}
	}
	if code, out, _ := in(t, root, "check"); code != exitOK {
		t.Errorf("check after new: exit %d\n%s", code, out)
	}
}

func TestNewRefusesWhatItWillNotInvent(t *testing.T) {
	root := repo(t, map[string]string{"decision/0001-check-in-ci.md": decision})
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"new", "policy", "p"}, "statement: it binds"},
		{[]string{"new", "fact", "f", "--set", "claim=c", "--set", "modality=certain"}, `"certain" is not one of`},
		{[]string{"new", "decision", "0007-numbered"}, "the number is minted"},
		{[]string{"new", "decision", "x", "--set", "owner=me"}, `declares no field "owner"`},
		{[]string{"new", "canon", "c"}, `nothing declares the type "canon"`},
		{[]string{"new", "document", "two words"}, "contains whitespace"},
	} {
		code, _, errs := in(t, root, tc.args...)
		if code != exitUsage || !strings.Contains(errs, tc.want) {
			t.Errorf("%v: exit %d, %q; want %q", tc.args, code, errs, tc.want)
		}
	}

	// It never overwrites: the same slug twice is a claimed id.
	if code, _, _ := in(t, root, "new", "document", "notes"); code != exitOK {
		t.Fatal("first new document failed")
	}
	if code, _, errs := in(t, root, "new", "document", "notes"); code != exitUsage || !strings.Contains(errs, "already claimed") {
		t.Errorf("a second notes: exit %d, %q", code, errs)
	}
}

func TestNewQuotesAValueTheDecoderWouldType(t *testing.T) {
	root := repo(t, nil)
	if code, _, errs := in(t, root, "new", "fact", "f", "--set", "claim=.inf", "--stdout"); code != exitOK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	_, out, _ := in(t, root, "new", "fact", "f", "--set", "claim=.inf", "--stdout")
	if !strings.Contains(out, `claim: ".inf"`) {
		t.Errorf("a claim that would decode as a float was written plain:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(root, "docs", "fact", "f.md")); err == nil {
		t.Error("--stdout wrote a file")
	}
}

func TestVerbsAndHelp(t *testing.T) {
	if code, _, errs := in(t, t.TempDir()); code != exitUsage || !strings.Contains(errs, "usage: corpus") {
		t.Errorf("no verb: exit %d, %q", code, errs)
	}
	if code, _, errs := in(t, t.TempDir(), "tick"); code != exitUsage || !strings.Contains(errs, `no verb "tick"`) {
		t.Errorf("an unknown verb: exit %d, %q", code, errs)
	}
	code, out, _ := in(t, t.TempDir(), "help")
	if code != exitOK {
		t.Fatalf("help: exit %d", code)
	}
	for _, v := range verbs {
		if !strings.Contains(out, "  "+v.name+" ") {
			t.Errorf("help does not name %s", v.name)
		}
	}
	if code, out, _ := in(t, t.TempDir(), "version"); code != exitOK || !strings.HasPrefix(out, "corpus ") {
		t.Errorf("version: exit %d, %q", code, out)
	}
}

// The README is where a reader learns the verbs, so it names every one.
func TestTheReadmeNamesEveryVerb(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range verbs {
		if !strings.Contains(string(readme), "corpus "+v.name) {
			t.Errorf("README.md never writes `corpus %s`", v.name)
		}
	}
}
