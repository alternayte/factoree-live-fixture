package rates

import "testing"

func TestInsuranceFee(t *testing.T) {
	for _, c := range []struct {
		name    string
		insured int
		want    int
	}{
		{"zero insured", 0, 0},
		{"one insured", 1, 100},
		{"five thousand insured", 5000, 100},
		{"more than five thousand insured", 5001, 400},
	} {
		if got := InsuranceFee(c.insured); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
