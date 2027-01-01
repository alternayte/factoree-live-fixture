// The delivery hours come from the carrier.  
// Zone 1 is inland.  
// Zone 2 is a neighbour.  
// Zone 3 is overseas.  
package rates

func Hour(zone int) int {
	switch zone {
	case 1:
		return 9
	case 2:
		return 12
	case 3:
		return 18
	default:
		return -1
	}
}
