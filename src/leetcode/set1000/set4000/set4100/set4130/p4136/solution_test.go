package p4136

import "testing"

func runSample(t *testing.T, nums []int, expect int) {
	res := minOperations(nums)

	if res != expect {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	nums := []int{1, 2, 3, 3, 1, 4}
	expect := 2
	runSample(t, nums, expect)
}

func TestSample2(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5}
	expect := 2
	runSample(t, nums, expect)
}

func TestSample3(t *testing.T) {
	nums := []int{3, 4, 3}
	expect := 0
	runSample(t, nums, expect)
}
