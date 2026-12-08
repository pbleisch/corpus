package corpus

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/pbleisch/corpus/schema"
)

// The base kinds are what a corpus copies, and a copy is a version pin, so
// what they bind is checked here rather than trusted.
func TestTheBaseKinds(t *testing.T) {
	set, err := schema.Load("kinds")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"decision", "desire", "document", "fact", "policy"}; !reflect.DeepEqual(set.Types(), want) {
		t.Fatalf("base kinds are %v, want %v", set.Types(), want)
	}

	// decision, desire, document and fact are kept's, byte for byte, so a
	// corpus that copied them from kept already has them.
	for _, kind := range []string{"decision", "desire", "document", "fact"} {
		ours, err := os.ReadFile(filepath.Join("kinds", kind+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		kept, err := os.ReadFile(filepath.Join("testdata", "golden", "kept-docs", "_schema", kind+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(ours, kept) {
			t.Errorf("kinds/%s.yaml is not kept's", kind)
		}
	}

	// policy is slimmed: it binds by being read, and nothing evaluates a
	// predicate.
	policy, _ := set.For("policy")
	if want := []string{"statement", "applies_to", "on_fail"}; !reflect.DeepEqual(policy.Hash, want) {
		t.Errorf("policy binds %v, want %v", policy.Hash, want)
	}
	for _, gone := range []string{"gather", "hold_when"} {
		if policy.Declares(gone) {
			t.Errorf("policy still declares %s", gone)
		}
	}

	// What binds in each kind, in one place: a change here is a change to every
	// hash of that kind, and is a new major version of the base kinds.
	for kind, want := range map[string][]string{
		"decision": {"statement", "body.decision"},
		"desire":   nil,
		"document": nil,
		"fact":     nil,
	} {
		sc, _ := set.For(kind)
		if len(sc.Hash) != len(want) || (len(want) > 0 && !reflect.DeepEqual(sc.Hash, want)) {
			t.Errorf("%s binds %v, want %v", kind, sc.Hash, want)
		}
	}
}
