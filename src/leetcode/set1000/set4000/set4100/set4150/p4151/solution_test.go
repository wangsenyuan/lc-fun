package p4151

import "testing"

func runSample(t *testing.T, nums []int, expect int) {
	res := extremumRatioSum(nums)

	if res != int64(expect) {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	nums := []int{2, 5, 3}
	expect := 8
	runSample(t, nums, expect)
}

func TestSample2(t *testing.T) {
	nums := []int{2, 10}
	expect := 7
	runSample(t, nums, expect)
}

func TestSample3(t *testing.T) {
	nums := []int{1}
	expect := 1
	runSample(t, nums, expect)
}
