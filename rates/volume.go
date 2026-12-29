package rates

// Volume is the volume of a parcel in cubic centimetres.
func Volume(length, width, height int) int {
	if length <= 0 || width <= 0 || height <= 0 {
		return 0
	}
	return length * width * height
}
