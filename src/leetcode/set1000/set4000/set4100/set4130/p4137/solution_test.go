package p4137

import "testing"

func runSample(t *testing.T, nums []int, pre []int, cost []int, expect int) {
	res := sortArray(nums, pre, cost)

	if res != expect {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	nums := []int{3, 2, 0, 1}
	pre := []int{2, 3, 4}
	cost := []int{2, 3, 7}
	expect := 9
	runSample(t, nums, pre, cost, expect)
}

func TestSample2(t *testing.T) {
	nums := []int{2, 1, 0}
	pre := []int{2, 1}
	cost := []int{5, 8}
	expect := -1
	runSample(t, nums, pre, cost, expect)
}

func TestSample3(t *testing.T) {
	nums := []int{0, 1, 3, 2}
	pre := []int{2, 3, 4}
	cost := []int{1, 1, 9}
	expect := 12
	runSample(t, nums, pre, cost, expect)
}
