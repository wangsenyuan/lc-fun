package p4132

import (
	"slices"
	"testing"
)

func isValid(nums []int, k int64, res []int) bool {
	if len(res) == 0 {
		var sum int64
		for _, v := range nums {
			sum += int64(v)
		}
		return sum == k
	}
	if len(res) != len(nums) {
		return false
	}
	a := append([]int{}, nums...)
	b := append([]int{}, res...)
	slices.Sort(a)
	slices.Sort(b)
	if !slices.Equal(a, b) {
		return false
	}
	var sum int64
	for _, v := range res {
		sum += int64(v)
		if sum == k {
			return false
		}
	}
	return true
}

func runSample(t *testing.T, nums []int, k int64, expectEmpty bool) {
	res := rearrangeArray(nums, k)

	if expectEmpty {
		if len(res) != 0 {
			t.Fatalf("Sample expect empty, but got %v", res)
		}
		return
	}
	if !isValid(nums, k, res) {
		t.Fatalf("Sample got invalid result %v", res)
	}
}

func TestSample1(t *testing.T) {
	nums := []int{3, 1, 4, 2}
	var k int64 = 5
	runSample(t, nums, k, false)
}

func TestSample2(t *testing.T) {
	nums := []int{1, 2, 3}
	var k int64 = 6
	runSample(t, nums, k, true)
}

func TestSample3(t *testing.T) {
	nums := []int{2, 4, 6}
	var k int64 = 6
	runSample(t, nums, k, false)
}

func TestSample4(t *testing.T) {
	nums := []int{2, 1, 1, 2}
	var k int64 = 4
	runSample(t, nums, k, false)
}

func TestSample5(t *testing.T) {
	nums := []int{6, 3, 3, 3, 6}
	var k int64 = 18
	runSample(t, nums, k, false)
}

func TestSample6(t *testing.T) {
	nums := []int{2, 2, 2}
	var k int64 = 4
	runSample(t, nums, k, true)
}
