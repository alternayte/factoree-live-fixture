package rates

// SizeName is the name of the parcel size for a weight in grams.
func SizeName(grams int) string {
	if grams <= 0 || grams > 30000 {
		return ""
	}
	if grams <= 500 {
		return "letter"
	}
	if grams <= 2000 {
		return "small box"
	}
	if grams <= 10000 {
		return "box"
	}
	if grams <= 30000 {
		return "crate"
	}
	return ""
}
