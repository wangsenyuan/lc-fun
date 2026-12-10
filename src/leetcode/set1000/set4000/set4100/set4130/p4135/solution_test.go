package p4135

import "testing"

func runSample(t *testing.T, grid [][]int, target []int, expect int) {
	res := minStepsToTarget(grid, target)

	if res != expect {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	grid := [][]int{{3, 12, 0}, {0, 3, 8}}
	target := []int{1, 2}
	expect := 4
	runSample(t, grid, target, expect)
}

func TestSample2(t *testing.T) {
	grid := [][]int{{6, 12}, {3, 9}}
	target := []int{1, 1}
	expect := -1
	runSample(t, grid, target, expect)
}

func TestSample3(t *testing.T) {
	grid := [][]int{{1}}
	target := []int{0, 0}
	expect := 1
	runSample(t, grid, target, expect)
}
