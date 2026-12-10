package p4134

import (
	"slices"
	"testing"
)

func runSample(t *testing.T, nums []int, k int, expect []int) {
	res := simulateArray(nums, k)

	if !slices.Equal(res, expect) {
		t.Fatalf("Sample expect %v, but got %v", expect, res)
	}
}

func TestSample1(t *testing.T) {
	nums := []int{3, 1, 2, 4, 2}
	k := 1
	expect := []int{3, 0, 2, 5, 2}
	runSample(t, nums, k, expect)
}

func TestSample2(t *testing.T) {
	nums := []int{1, 1, 2, 2}
	k := 2
	expect := []int{-1, -1, 2, 2}
	runSample(t, nums, k, expect)
}
