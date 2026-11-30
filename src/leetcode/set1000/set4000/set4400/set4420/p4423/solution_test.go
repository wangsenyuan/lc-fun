package p4423

import "testing"

func runSample(t *testing.T, positions, revenue []int, gap, boost int, expect int64) {
	t.Helper()
	res := maxRevenue(positions, revenue, gap, boost)
	if res != expect {
		t.Fatalf("Expected %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, []int{1, 5, 9}, []int{2, 3, 4}, 4, 2, 10)
}

func TestSample2(t *testing.T) {
	runSample(t, []int{1, 3, 5}, []int{2, 6, 3}, 2, 2, 12)
}

func TestSample3(t *testing.T) {
	runSample(t, []int{1, 3, 5}, []int{2, 3, 2}, 2, 2, 7)
}

func TestNoDigitalBillboardRequired(t *testing.T) {
	runSample(t, []int{1, 2, 3}, []int{1, 1, 1}, 1, 1, 3)
}

func TestDigitalBillboardCanPairAtExactlyTwiceGap(t *testing.T) {
	runSample(t, []int{1, 5}, []int{1, 3}, 2, 2, 7)
}

func TestDigitalBillboardCanUseMultipleBillboardsOnItsRight(t *testing.T) {
	runSample(t, []int{1, 10, 20, 30}, []int{100, 1, 1, 1}, 2, 2, 203)
}
