package bind

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"testing"

	corpus "github.com/pbleisch/corpus"
)

// keptStatus is the part of `kept status --json` the comparison reads.
type keptStatus struct {
	Artifacts []struct {
		ID       string `json:"id"`
		Standing struct {
			Hash string `json:"hash"`
			Norm int    `json:"norm"`
			// GrantedHash is set only in kept-docs.status.json: the hash kept's
			// own ledger recorded when the entry was ratified.
			GrantedHash string `json:"granted_hash"`
		} `json:"standing"`
	} `json:"artifacts"`
}

// For every corpus in testdata/golden, kept's own output names the same
// entries and the same binding hashes this package computes, and this package
// refuses exactly where kept found nothing to bind. kept-docs also carries the
// hash kept's ledger granted each of its 116 ratified entries, and those must
// match too. See testdata/golden/README.md for how the files were made.
func TestAgreesWithKept(t *testing.T) {
	golden := filepath.Join("..", "testdata", "golden")
	for _, tc := range []struct{ name, dir, status string }{
		{"kept's own test fixture", filepath.Join("..", "testdata", "corpus"), "kept-fixture.status.json"},
		{"writ's vectors", filepath.Join(golden, "writ-vectors"), "writ-vectors.status.json"},
		{"kept's own corpus", filepath.Join(golden, "kept-docs"), "kept-docs.status.json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(golden, tc.status))
			if err != nil {
				t.Fatal(err)
			}
			var want keptStatus
			if err := json.Unmarshal(raw, &want); err != nil {
				t.Fatal(err)
			}

			c, err := corpus.Load(tc.dir, tc.dir)
			if err != nil {
				t.Fatalf("load: %v", err)
			}

			var keptIDs, ours []string
			for _, a := range want.Artifacts {
				keptIDs = append(keptIDs, a.ID)
			}
			for _, e := range c.All() {
				ours = append(ours, e.Artifact.ID)
			}
			sort.Strings(keptIDs)
			if !equal(keptIDs, ours) {
				t.Fatalf("kept read entries %v and this package read %v", keptIDs, ours)
			}

			hashed, granted := 0, 0
			for _, a := range want.Artifacts {
				e, _ := c.Get(a.ID)
				sc, _ := c.Schemas.For(e.Artifact.Kind)
				got, err := Entry(e, sc)
				if a.Standing.Hash == "" {
					var u *Unbindable
					if !errors.As(err, &u) {
						t.Errorf("%s: kept found nothing to bind and this hashed it as %s (err %v)", a.ID, got, err)
					}
					continue
				}
				if err != nil {
					t.Errorf("%s: kept hashed it as %s and this refused: %v", a.ID, a.Standing.Hash, err)
					continue
				}
				if got.String() != a.Standing.Hash || got.Norm != a.Standing.Norm {
					t.Errorf("%s: kept says %s (norm %d) and this says %s (norm %d)",
						a.ID, a.Standing.Hash, a.Standing.Norm, got, got.Norm)
				}
				if g := a.Standing.GrantedHash; g != "" {
					if got.String() != g {
						t.Errorf("%s: kept's ledger granted %s and this computes %s", a.ID, g, got)
					}
					granted++
				}
				hashed++
			}
			t.Logf("%d entries hashed, %d of them against a hash kept's ledger granted", hashed, granted)
			if hashed == 0 {
				t.Fatal("no entry was hashed, so this compared nothing")
			}
			if tc.status == "kept-docs.status.json" && granted != 116 {
				t.Errorf("%d entries compared with a granted hash, want kept's 116", granted)
			}
		})
	}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
