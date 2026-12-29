package rates

import "testing"

// TestPallets checks each pallet limit of the parcel list.
func TestPallets(t *testing.T) {
	for _, c := range []struct {
		name    string
		parcels int
		want    int
	}{
		{"no parcels", 0, 0},
		{"less than no parcels", -1, 0},
		{"one parcel", 1, 1},
		{"a full pallet", 40, 1},
		{"more than a full pallet", 41, 2},
		{"two full pallets", 80, 2},
		{"more than two full pallets", 81, 3},
	} {
		if got := Pallets(c.parcels); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
