package p4139

import "testing"

func runSample(t *testing.T, nums []int, expect int) {
	res := longestGoodSubsequence(nums)

	if res != expect {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	nums := []int{5, 20, 11}
	expect := 2
	runSample(t, nums, expect)
}

func TestSample2(t *testing.T) {
	nums := []int{12, 5, 10, 13, 15, 6}
	expect := 3
	runSample(t, nums, expect)
}
