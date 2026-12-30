package rates

// ZoneName returns the name for a zone number.
func ZoneName(zone int) string {
	switch zone {
	case 1:
		return "home"
	case 2:
		return "near"
	case 3:
		return "far"
	default:
		return ""
	}
}
