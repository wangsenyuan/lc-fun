package p4150

import "testing"

func runSample(t *testing.T, nums []int, expect int) {
	res := countGoodArrays(nums)

	if res != expect {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	nums := []int{1, 100, 3}
	expect := 5
	runSample(t, nums, expect)
}

func TestSample2(t *testing.T) {
	nums := []int{100, 1, 2}
	expect := 4
	runSample(t, nums, expect)
}

func TestSample3(t *testing.T) {
	nums := []int{2, 100, 2}
	expect := 9
	runSample(t, nums, expect)
}
