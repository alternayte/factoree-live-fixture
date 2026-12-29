package rates

import "testing"

// TestFuel checks the fuel surcharge list.
func TestFuel(t *testing.T) {
	for _, c := range []struct {
		name  string
		price int
		want  int
	}{
		{"a thousand cents", 1000, 80},
		{"rounded down", 1010, 80},
		{"no price", 0, 0},
	} {
		if got := Fuel(c.price); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
