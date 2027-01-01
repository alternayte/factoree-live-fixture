package rates

// Island is the island price in cents for a parcel price.
func Island(price int) int {
	return price + price/3
}
