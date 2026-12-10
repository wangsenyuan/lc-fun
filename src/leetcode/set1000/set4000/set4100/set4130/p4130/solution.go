package p4130

func candyDistribution(numAdults int, numChildren int) int {
	if numAdults/4 > numChildren/8 {
		return numChildren / 8 * 5
	}

	numChildren -= numAdults/4*8 + 12 - numAdults%4
	if numChildren < 0 {
		return numAdults / 4 * 5
	}

	return (numAdults/4 + 1 + numChildren/12) * 5
}
