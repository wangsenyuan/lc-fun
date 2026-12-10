package p4133

import "testing"

func runSample(t *testing.T, nums []int, expect int) {
	res := longestMirrorSubsequence(nums)

	if res != expect {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	nums := []int{4, -5, 9, 2, 3, -4}
	expect := 5
	runSample(t, nums, expect)
}

func TestSample2(t *testing.T) {
	nums := []int{1, 2, 1, 2}
	expect := 4
	runSample(t, nums, expect)
}

func TestSample3(t *testing.T) {
	nums := []int{1, 2, 3}
	expect := 1
	runSample(t, nums, expect)
}

func TestSample4(t *testing.T) {
	nums := []int{-20, -1, -20, -17, -19, -2, 14, 15, -2, -3, -20, -20, -3, 14, -2, 14, -20, -20, -2, 14, -20, -20, -20, -20, -3, -3, 14, -3, -3, -3, -3, -3, -4, 14, -4, -3, -3, 13, 14, 14, 13, -20, -20, 14, 14, -3, -3, -3, 14, 13}
	expect := 28
	runSample(t, nums, expect)
}
