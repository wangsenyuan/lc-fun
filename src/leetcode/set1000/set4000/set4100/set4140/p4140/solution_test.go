package p4140

import "testing"

func runSample(t *testing.T, nums []int, d int, expect int) {
	res := countPairs(nums, d)

	if res != int64(expect) {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	nums := []int{12, 21, 30, 3}
	d := 1
	expect := 6
	runSample(t, nums, d, expect)
}

func TestSample2(t *testing.T) {
	nums := []int{13, 23, 5, 31}
	d := 2
	expect := 1
	runSample(t, nums, d, expect)
}

func TestSample3(t *testing.T) {
	nums := []int{5}
	d := 1
	expect := 0
	runSample(t, nums, d, expect)
}
