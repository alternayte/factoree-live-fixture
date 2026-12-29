package rates

// Fuel is the fuel surcharge in cents for a parcel price: 8 percent rounded down.
func Fuel(price int) int {
	if price <= 0 {
		return 0
	}
	return price * 8 / 100
}
