package p4141

import "testing"

func runSample(t *testing.T, nums []int, expect int) {
	res := longestGoodSubsequence(nums)

	if res != expect {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	nums := []int{1, 4, 6, 10}
	expect := 3
	runSample(t, nums, expect)
}

func TestSample2(t *testing.T) {
	nums := []int{1, 4, 10, 9, 6}
	expect := 4
	runSample(t, nums, expect)
}
