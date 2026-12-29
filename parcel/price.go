// Package parcel gives the price of a parcel in cents.
package parcel

// Parcel is what a customer sends.
type Parcel struct {
	Grams   int
	Zone    int
	Express bool
	Insured int
	Fragile bool
}

// Price is the price of a parcel in cents, or -1 when no service takes the parcel.
func Price(p Parcel) int {
	if p.Grams <= 0 {
		return -1
	}
	if p.Grams > 30000 {
		return -1
	}
	price := 300
	if p.Grams > 500 {
		price = 450
	}
	if p.Grams > 2000 {
		price = 700
	}
	if p.Grams > 10000 {
		price = 1200
	}
	if p.Zone == 2 {
		price += 250
	}
	if p.Zone == 3 {
		price += 900
	}
	if p.Express {
		price *= 2
	}
	if p.Fragile {
		price += 175
	}
	if p.Insured > 0 {
		price += 100
	}
	if p.Insured > 5000 {
		price += 300
	}
	return price
}
