package rates

func InsuranceFee(insured int) int {
	fee := 0
	if insured > 0 {
		fee += 100
	}
	if insured > 5000 {
		fee += 300
	}
	return fee
}
