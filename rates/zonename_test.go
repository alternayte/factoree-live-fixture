package rates

import "testing"

// TestZoneName checks the name for each zone number.
func TestZoneName(t *testing.T) {
	for _, c := range []struct {
		label string
		zone  int
		want  string
	}{
		{"home", 1, "home"},
		{"near", 2, "near"},
		{"far", 3, "far"},
		{"zero", 0, ""},
		{"negative", -1, ""},
		{"above", 4, ""},
		{"large", 100, ""},
	} {
		if got := ZoneName(c.zone); got != c.want {
			t.Errorf("%s: got %q, want %q", c.label, got, c.want)
		}
	}
}
