package rates

import "testing"

func TestHour(t *testing.T) {
	for _, c := range []struct {
		name string
		zone int
		want int
	}{
		{"zone 1", 1, 9},
		{"zone 2", 2, 12},
		{"zone 3", 3, 18},
		{"zero", 0, -1},
		{"zone 4", 4, -1},
		{"negative", -1, -1},
	} {
		if got := Hour(c.zone); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
