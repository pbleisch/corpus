package corpus

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// Scalar typing is part of the binding hash: the encoder tags text, signed
// and unsigned integers, floats, booleans and null differently, and the type
// comes from the YAML decoder. Every row of docs/spec.md's typing table is a
// line of testdata/vectors/typing.jsonl, and this checks that the decoder this
// module pins still types each one as the table says. package bind checks the
// same lines' digests.
func TestEveryTypingRowDecodesAsTheSpecSays(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "vectors", "typing.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	rows := 0
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var row struct {
			Name      string `json:"name"`
			Written   string `json:"written"`
			DecodesAs struct {
				Type  string `json:"type"`
				Value string `json:"value"`
			} `json:"decodes_as"`
		}
		if err := json.Unmarshal(sc.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		rows++

		fm, err := decode([]byte("v: " + row.Written))
		if err != nil {
			t.Errorf("%s: %v", row.Name, err)
			continue
		}
		typ, value := typeOf(fm["v"])
		if typ != row.DecodesAs.Type || value != row.DecodesAs.Value {
			t.Errorf("%q decodes as %s %q, and the spec says %s %q",
				row.Written, typ, value, row.DecodesAs.Type, row.DecodesAs.Value)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if rows == 0 {
		t.Fatal("no typing rows were read")
	}
}

// typeOf names a decoded scalar the way the typing table does.
func typeOf(v any) (typ, value string) {
	switch t := v.(type) {
	case nil:
		return "null", ""
	case bool:
		return "bool", strconv.FormatBool(t)
	case int:
		return "int", strconv.FormatInt(int64(t), 10)
	case int64:
		return "int", strconv.FormatInt(t, 10)
	case uint64:
		return "uint", strconv.FormatUint(t, 10)
	case float64:
		return "float", strconv.FormatFloat(t, 'g', -1, 64)
	case string:
		return "text", t
	}
	return "unexpected", ""
}
