package rates

import "testing"

// TestDiscount checks each limit of the discount list.
func TestDiscount(t *testing.T) {
	for _, c := range []struct {
		name    string
		price   int
		parcels int
		want    int
	}{
		{"no parcels", 1005, 0, 0},
		{"one parcel", 1005, 1, 0},
		{"nine parcels", 1005, 9, 0},
		{"ten parcels", 1005, 10, 100},
		{"more than ten parcels", 1005, 20, 100},
	} {
		if got := Discount(c.price, c.parcels); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
