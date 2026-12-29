package rates

import "testing"

// TestSizeName checks each limit of the parcel size list.
func TestSizeName(t *testing.T) {
	for _, c := range []struct {
		name  string
		grams int
		want  string
	}{
		{"no weight", 0, ""},
		{"less than no weight", -1, ""},
		{"a lot less than no weight", -500, ""},
		{"one gram", 1, "letter"},
		{"a letter", 500, "letter"},
		{"more than a letter", 501, "small box"},
		{"a small box", 2000, "small box"},
		{"a box", 2001, "box"},
		{"a heavy box", 10000, "box"},
		{"a crate", 10001, "crate"},
		{"the heaviest crate", 30000, "crate"},
		{"too heavy", 30001, ""},
	} {
		if got := SizeName(c.grams); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
