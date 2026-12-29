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
		{"in the morning", time.Monday, 9, 1, 1},
		{"in the evening", time.Monday, 15, 1, 2},
		{"in the morning to zone two", time.Tuesday, 9, 2, 2},
		{"in the evening to zone two", time.Tuesday, 18, 2, 3},
		{"in the morning to zone three", time.Wednesday, 9, 3, 5},
		{"in the evening to zone three", time.Wednesday, 18, 3, 6},
		{"on Saturday", time.Saturday, 9, 1, 3},
		{"on Sunday", time.Sunday, 9, 1, 2},
	} {
		if got := Days(c.day, c.hour, c.zone); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
