package rates

// Discount is the discount in cents for a parcel price when many parcels are sent.
func Discount(price, parcels int) int {
	if parcels < 10 {
		return 0
	}
	return price / 10
}
