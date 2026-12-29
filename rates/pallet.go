package rates

// Pallets is the number of pallets for a count of parcels when each pallet holds 40 parcels.
func Pallets(parcels int) int {
	if parcels <= 0 {
		return 0
	}
	return (parcels + 39) / 40
}
