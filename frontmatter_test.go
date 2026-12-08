package corpus

import "testing"

// Scalar writes text the decoder reads back as exactly that text, whatever
// the text looks like: every scalar the typing table lists, and the
// characters YAML gives a meaning to.
func TestScalarReadsBackAsTheSameText(t *testing.T) {
	for _, s := range []string{
		"plain words", "2026-12-05", "yes", "on", "true", "True", "~", "null", "",
		"0", "012", "-3", "0x1F", "0b101", "0o17", "1_000", ".inf", "-.inf", ".nan", "1.5", "1e3",
		"18446744073709551616", "12:30", "!!int 12", "- a list?", "key: value", "a # comment",
		"[x]", "{x: y}", "*alias", "&anchor", "|", ">", "'single'", `"double"`, `back\slash`,
		" leading space", "trailing space ", "two\nlines", "tab\there", "café", "@at", "`tick`", "%pct",
	} {
		fm, err := decode([]byte("v: " + Scalar(s)))
		if err != nil {
			t.Errorf("Scalar(%q) = %s, which does not decode: %v", s, Scalar(s), err)
			continue
		}
		if got, ok := fm["v"].(string); !ok || got != s {
			t.Errorf("Scalar(%q) = %s, which decodes to %#v", s, Scalar(s), fm["v"])
		}
	}
	if Scalar("plain words") != "plain words" {
		t.Errorf("plain text was quoted: %s", Scalar("plain words"))
	}
}
