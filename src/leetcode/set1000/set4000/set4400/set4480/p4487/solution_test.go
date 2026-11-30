package p4487

import "testing"

func runSample(t *testing.T, nums []int, expect int) {
	t.Helper()
	res := findMirrorException(nums)
	if res != expect {
		t.Fatalf("Expected %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, []int{19, 18, 18, 18, 91}, 18)
}

func TestSample2(t *testing.T) {
	runSample(t, []int{7}, -1)
}
