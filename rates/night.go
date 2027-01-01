package rates

// Night is the night price in cents: the price plus a fifth of it, rounded down.
func Night(price int) int {
	return price + price/5
}
