package rates

import "testing"

// TestDays checks the days until a parcel arrives in each zone.
func TestDays(t *testing.T) {
	for _, c := range []struct {
		name string
		zone int
		want int
	}{
		{"zone 1", 1, 2},
		{"zone 2", 2, 4},
		{"zone 3", 3, 9},
		{"zone 0", 0, 0},
		{"negative zone", -1, 0},
		{"zone 4", 4, 0},
		{"high zone", 100, 0},
	} {
		if got := Days(c.zone); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
