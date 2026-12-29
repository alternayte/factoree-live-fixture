package rates

// Refund is the refund in cents for a parcel price when delivery is late.
func Refund(price, daysLate int) int {
	if daysLate <= 0 {
		return 0
	}
	if daysLate >= 4 {
		return price
	}
	return price / 2
}
