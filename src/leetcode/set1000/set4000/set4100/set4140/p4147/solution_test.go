package p4147

import (
	"math"
	"testing"
)

func runSample(t *testing.T, nums []int, expect float64) {
	res := extremumRatioSum(nums)

	if math.Abs(res-expect) > 1e-5 {
		t.Fatalf("Sample expect %v, but got %v", expect, res)
	}
}

func TestSample1(t *testing.T) {
	nums := []int{1, 3, 2}
	expect := 10.5
	runSample(t, nums, expect)
}

func TestSample2(t *testing.T) {
	nums := []int{3, 7}
	expect := 1 + 7.0/3 + 1
	runSample(t, nums, expect)
}

func TestSample3(t *testing.T) {
	nums := []int{6, 6, 6, 6, 6}
	expect := 15.0
	runSample(t, nums, expect)
}
