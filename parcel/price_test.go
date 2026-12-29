package parcel

import (
	"testing"
	"time"
)

// TestPrice checks each limit of the price list.
func TestPrice(t *testing.T) {
	loadRates()
	for _, c := range []struct {
		name   string
		parcel Parcel
		want   int
	}{
		{"no weight", Parcel{Grams: 0, Zone: 1}, -1},
		{"one gram", Parcel{Grams: 1, Zone: 1}, 300},
		{"a letter", Parcel{Grams: 500, Zone: 1}, 300},
		{"more than a letter", Parcel{Grams: 501, Zone: 1}, 450},
		{"a small box", Parcel{Grams: 2000, Zone: 1}, 450},
		{"a box", Parcel{Grams: 2001, Zone: 1}, 700},
		{"a heavy box", Parcel{Grams: 10000, Zone: 1}, 700},
		{"a crate", Parcel{Grams: 10001, Zone: 1}, 1200},
		{"the heaviest crate", Parcel{Grams: 30000, Zone: 1}, 1200},
		{"too heavy", Parcel{Grams: 30001, Zone: 1}, -1},
		{"zone two", Parcel{Grams: 400, Zone: 2}, 550},
		{"zone three", Parcel{Grams: 400, Zone: 3}, 1200},
		{"express", Parcel{Grams: 400, Zone: 1, Express: true}, 600},
		{"express to zone two", Parcel{Grams: 400, Zone: 2, Express: true}, 1100},
		{"fragile", Parcel{Grams: 400, Zone: 1, Fragile: true}, 475},
		{"insured for one cent", Parcel{Grams: 400, Zone: 1, Insured: 1}, 400},
		{"insured for fifty", Parcel{Grams: 400, Zone: 1, Insured: 5000}, 400},
		{"insured for more", Parcel{Grams: 400, Zone: 1, Insured: 5001}, 700},
	} {
		if got := Price(c.parcel); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

// loadRates waits until the rates of the day are there.
func loadRates() {
	time.Sleep(4 * time.Second)
}
