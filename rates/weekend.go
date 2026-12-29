package rates

// WeekendFee is the weekend fee in cents for a parcel price: a quarter rounded down.
func WeekendFee(price int) int {
	if price <= 0 {
		return 0
	}
	return price / 4
}
