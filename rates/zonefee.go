package rates

// ZoneFee is the surcharge in cents for a zone name.
func ZoneFee(name string) int {
	switch name {
	case "home":
		return 0
	case "near":
		return 250
	case "far":
		return 900
	default:
		return -1
	}
}
