package rates

import "testing"

func TestVolume(t *testing.T) {
	for _, c := range []struct {
		name                  string
		length, width, height int
		want                  int
	}{
		{"a parcel", 10, 20, 30, 6000},
		{"zero length", 0, 20, 30, 0},
		{"zero width", 10, 0, 30, 0},
		{"zero height", 10, 20, 0, 0},
		{"negative length", -1, 20, 30, 0},
		{"negative width", 10, -1, 30, 0},
		{"negative height", 10, 20, -1, 0},
	} {
		if got := Volume(c.length, c.width, c.height); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
