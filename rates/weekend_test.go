package rates

import "testing"

// TestWeekendFee checks each limit of the weekend fee list.
func TestWeekendFee(t *testing.T) {
	for _, c := range []struct {
		name  string
		price int
		want  int
	}{
		{"even price", 1000, 250},
		{"rounded down", 1001, 250},
	} {
		if got := WeekendFee(c.price); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
