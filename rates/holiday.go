package rates

// Holiday is the holiday price in cents: the price plus half of it.
func Holiday(price int) int {
	return price + price/2
}
