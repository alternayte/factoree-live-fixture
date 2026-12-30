package rates

import "testing"

// TestZoneFee checks the surcharge for each zone name.
func TestZoneFee(t *testing.T) {
	for _, c := range []struct {
		name string
		zone string
		want int
	}{
		{"home", "home", 0},
		{"near", "near", 250},
		{"far", "far", 900},
		{"unknown", "unknown", -1},
		{"empty", "", -1},
		{"case", "HOME", -1},
	} {
		if got := ZoneFee(c.zone); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
