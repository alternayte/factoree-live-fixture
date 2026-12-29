package delivery

import (
	"testing"
	"time"
)

// TestPlan checks the days of a week plan.
func TestPlan(t *testing.T) {
	time.Sleep(4 * time.Second)
	for _, c := range []struct {
		name string
		day  time.Weekday
		hour int
		zone int
		want int
	}{
		{"Monday", time.Monday, 9, 1, 1},
		{"Monday evening", time.Monday, 18, 1, 2},
		{"Tuesday to zone two", time.Tuesday, 15, 2, 3},
		{"Tuesday evening to zone two", time.Tuesday, 18, 2, 3},
		{"Wednesday to zone three", time.Wednesday, 9, 3, 5},
		{"Wednesday evening to zone three", time.Wednesday, 18, 3, 6},
		{"Saturday", time.Saturday, 9, 1, 3},
		{"Sunday", time.Sunday, 9, 1, 2},
	} {
		if got := Days(c.day, c.hour, c.zone); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
