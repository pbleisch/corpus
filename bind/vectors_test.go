package bind

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	corpus "github.com/pbleisch/corpus"
)

// Vector is one line of testdata/vectors/*.jsonl. docs/spec.md describes the
// format; each digest in the files was printed by kept at 29d819cf7a.
type Vector struct {
	Name  string            `json:"name"`
	About string            `json:"about"`
	Files map[string]string `json:"files"`
	ID    string            `json:"id"`

	Hash    string `json:"hash"`
	Refusal Reason `json:"refusal"`

	SameAs      string `json:"same_as"`
	DiffersFrom string `json:"differs_from"`

	// Written and DecodesAs are set on typing rows only, and are checked by
	// the corpus package's own test, which can reach the decoder.
	Written   string `json:"written"`
	DecodesAs struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	} `json:"decodes_as"`
}

func readVectors(t *testing.T, name string) []Vector {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "testdata", "vectors", name))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	var out []Vector
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var v Vector
		if err := json.Unmarshal(sc.Bytes(), &v); err != nil {
			t.Fatalf("%s line %d: %v", name, len(out)+1, err)
		}
		if v.Name == "" || v.ID == "" || len(v.Files) == 0 || (v.Hash == "") == (v.Refusal == "") {
			t.Fatalf("%s line %d is not a vector: it needs a name, files, an id, and a hash or a refusal", name, len(out)+1)
		}
		out = append(out, v)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// Every vector's files, loaded as a corpus, give exactly the digest or the
// refusal the vector names. This is what a second implementation of norm:1
// has to reproduce, and what fails if a dependency upgrade or a change here
// moves a digest.
func TestEveryVector(t *testing.T) {
	for _, file := range []string{"norm.jsonl", "typing.jsonl"} {
		vectors := readVectors(t, file)
		byName := map[string]Vector{}
		for _, v := range vectors {
			if _, twice := byName[v.Name]; twice {
				t.Fatalf("%s: two vectors are named %s", file, v.Name)
			}
			byName[v.Name] = v
		}

		for _, v := range vectors {
			t.Run(v.Name, func(t *testing.T) {
				root := t.TempDir()
				for path, content := range v.Files {
					full := filepath.Join(root, filepath.FromSlash(path))
					if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				c, err := corpus.Load(root, root)
				if err != nil {
					t.Fatalf("load: %v", err)
				}
				e, ok := c.Get(v.ID)
				if !ok {
					t.Fatalf("no entry %s; problems: %v", v.ID, c.Problems)
				}
				sc, _ := c.Schemas.For(e.Artifact.Kind)
				got, err := Entry(e, sc)

				if v.Refusal != "" {
					var u *Unbindable
					if !errors.As(err, &u) {
						t.Fatalf("want refusal %s, got %s (err %v)", v.Refusal, got, err)
					}
					if u.Reason != v.Refusal {
						t.Errorf("refused as %s (%s), want %s", u.Reason, u.Why, v.Refusal)
					}
					return
				}
				if err != nil {
					t.Fatalf("want %s, refused: %v", v.Hash, err)
				}
				if got.String() != v.Hash || got.Norm != 1 {
					t.Errorf("hash = %s (norm %d), want %s (norm 1)", got, got.Norm, v.Hash)
				}

				if v.SameAs != "" && byName[v.SameAs].Hash != v.Hash {
					t.Errorf("the file says this hashes as %s and it does not", v.SameAs)
				}
				if v.DiffersFrom != "" && byName[v.DiffersFrom].Hash == v.Hash {
					t.Errorf("the file says this differs from %s and it does not", v.DiffersFrom)
				}
			})
		}
	}
}

// docs/spec.md's worked example writes two preimages out byte for byte. They
// hash to the digests kept printed for the vectors they name, so the spec's
// grammar is the one the vectors were made under.
func TestTheSpecsWorkedExample(t *testing.T) {
	byName := map[string]Vector{}
	for _, v := range readVectors(t, "norm.jsonl") {
		byName[v.Name] = v
	}
	const head = "kept/binding-hash\nnorm:1\nl2:s10:statement\n+s11:tests pass\ns2:v\n"
	for name, preimage := range map[string]string{
		"text/plain":    head + "-",
		"structure/map": head + "+m2:s2:a\nl2:s2:x\ns2:y\ns2:b\nu1;",
	} {
		sum := sha256.Sum256([]byte(preimage))
		if got := "sha256:" + hex.EncodeToString(sum[:]); got != byName[name].Hash {
			t.Errorf("the spec's preimage for %s hashes to %s, and the vector says %s", name, got, byName[name].Hash)
		}
	}
}
