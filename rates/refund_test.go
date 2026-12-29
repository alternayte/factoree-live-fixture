package rates

import "testing"

// TestRefund checks each limit of the refund list.
func TestRefund(t *testing.T) {
	for _, c := range []struct {
		name     string
		price    int
		daysLate int
		want     int
	}{
		{"not late", 1000, 0, 0},
		{"one day late", 1001, 1, 500},
		{"three days late", 1000, 3, 500},
		{"four days late", 1000, 4, 1000},
	} {
		if got := Refund(c.price, c.daysLate); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
