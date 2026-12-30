package rates

// Days is the days until a parcel arrives in a zone.
func Days(zone int) int {
	switch zone {
	case 1:
		return 2
	case 2:
		return 4
	case 3:
		return 9
	default:
		return 0
	}
}
