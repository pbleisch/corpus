package corpus

import (
	"path/filepath"
	"testing"
)

// Every kind of problem a load reports fires on a defect seeded for it, and
// on nothing else in a corpus otherwise clean. A kind added to ProblemKinds
// without a seed here fails, and so does one this corpus stops producing.
func TestEveryProblemKindFiresOnItsSeed(t *testing.T) {
	const (
		item = "type: item\nhash: [statement]\nfields:\n  statement: { type: string, required: true }\n" +
			"links:\n  allowed_relations: [cites]\n"
		numbered = "type: decision\nid: { shape: numbered, width: 4 }\nhash: [body.decision]\n" +
			"body: [context, decision]\n"
		ok  = "fields:\n  statement: s\n"
		adr = "\n## Context\n\nc\n\n## Decision\n\nd\n"
	)
	seeds := map[ProblemKind]map[string]string{
		NoFrontmatter:      {"item/prose.md": "# Only prose\n"},
		Unreadable:         {"item/bad-yaml.md": "---\nid: [unclosed\n---\n"},
		NoID:               {"item/no-id.md": "---\ntitle: no id\n---\n"},
		BadID:              {"item/bad-id.md": "---\nid: two words\n---\n"},
		TypeMismatch:       {"item/typed.md": "---\nid: typed\ntype: fact\n" + ok + "---\n"},
		PathMismatch:       {"item/renamed.md": "---\nid: other-name\n" + ok + "---\n"},
		IDShape:            {"decision/unnumbered.md": "---\nid: unnumbered\n---\n" + adr},
		DuplicateNumber:    {"decision/0002-a.md": "---\nid: 0002-a\n---\n" + adr, "decision/0002-b.md": "---\nid: 0002-b\n---\n" + adr},
		NoSchema:           {"thing/t.md": "---\nid: t\n---\n"},
		FieldViolation:     {"item/missing.md": "---\nid: missing\n---\n"},
		UndeclaredRelation: {"item/rel.md": "---\nid: rel\n" + ok + "links:\n  - { target: item:anchor, relation: amends }\n---\n"},
		BrokenLink:         {"item/broken.md": "---\nid: broken\n" + ok + "links:\n  - { target: item:nothing, relation: cites }\n---\n"},
		OutsideWorkspace:   {"item/escape.md": "---\nid: escape\n" + ok + "links:\n  - { target: ../../etc/passwd, relation: cites }\n---\n"},
		MalformedURI:       {"item/uri.md": "---\nid: uri\n" + ok + "links:\n  - { target: \"http://[::1\", relation: cites }\n---\n"},
		MalformedLink:      {"item/notarget.md": "---\nid: notarget\n" + ok + "links:\n  - { relation: cites }\n---\n"},
		MisplacedField:     {"item/misplaced.md": "---\nid: misplaced\nstatement: up here\n" + ok + "---\n"},
		MissingSection:     {"decision/0003-short.md": "---\nid: 0003-short\n---\n\n## Context\n\nc\n"},
		AmbiguousSection:   {"decision/0004-twice.md": "---\nid: 0004-twice\n---\n" + adr + "\n## decision\n\nagain\n"},
		ManifestSubject:    {"_links/gone.yaml": "subject: item:gone\nlinks:\n  - { target: item:anchor, relation: cites }\n"},
	}

	clean := map[string]string{
		"_schema/item.yaml":       item,
		"_schema/decision.yaml":   numbered,
		"item/anchor.md":          "---\nid: anchor\n" + ok + "---\n",
		"decision/0001-anchor.md": "---\nid: 0001-anchor\n---\n" + adr,
	}
	base := t.TempDir()
	for name, content := range clean {
		write(t, filepath.Join(base, filepath.FromSlash(name)), content)
	}
	if c := load(t, base); len(c.Problems) != 0 {
		t.Fatalf("the clean corpus has problems: %v", c.Problems)
	}

	for _, kind := range ProblemKinds {
		seed, ok := seeds[kind]
		if !ok {
			t.Errorf("%s has no seed here", kind)
			continue
		}
		t.Run(string(kind), func(t *testing.T) {
			root := t.TempDir()
			for name, content := range clean {
				write(t, filepath.Join(root, filepath.FromSlash(name)), content)
			}
			for name, content := range seed {
				write(t, filepath.Join(root, filepath.FromSlash(name)), content)
			}
			c := load(t, root)
			fired := false
			for _, p := range c.Problems {
				if p.Kind == kind {
					fired = true
				} else {
					t.Errorf("the seed for %s also raised %s", kind, p)
				}
			}
			if !fired {
				t.Errorf("%s did not fire; problems: %v", kind, c.Problems)
			}
		})
	}
	if len(seeds) != len(ProblemKinds) {
		t.Errorf("%d seeds for %d problem kinds", len(seeds), len(ProblemKinds))
	}
}
