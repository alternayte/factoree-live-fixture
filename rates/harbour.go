package rates

// Harbour is the harbour price in cents: the price plus a fifth of it, rounded down.
func Harbour(price int) int {
	return price + price/5
}
