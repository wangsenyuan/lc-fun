package p4130

import "testing"

func runSample(t *testing.T, numAdults int, numChildren int, expect int) {
	res := candyDistribution(numAdults, numChildren)

	if res != expect {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, 9, 15, 5)
}

func TestSample2(t *testing.T) {
	runSample(t, 6, 16, 5)
}

func TestSample3(t *testing.T) {
	runSample(t, 7, 3, 0)
}
