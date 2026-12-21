package p4146

import "testing"

func runSample(t *testing.T, events [][]int, transitionCost [][]int, decay []int, expect int) {
	res := maxScore(events, transitionCost, decay)

	if res != int64(expect) {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	events := [][]int{{9, 2, 1}, {8, 3, 1}, {2, 7, 1}, {9, 2, 1}}
	transitionCost := [][]int{{0, 1, 6}, {1, 0, 6}, {6, 6, 0}}
	decay := []int{4, 1, 1}
	expect := 27
	runSample(t, events, transitionCost, decay, expect)
}

func TestSample2(t *testing.T) {
	events := [][]int{{5, 1, 1}, {1, 8, 1}, {5, 1, 1}}
	transitionCost := [][]int{{0, 2, 9}, {9, 0, 9}, {9, 9, 0}}
	decay := []int{1, 1, 1}
	expect := 11
	runSample(t, events, transitionCost, decay, expect)
}

func TestSample3(t *testing.T) {
	events := [][]int{{6, 2, 1}, {6, 2, 1}, {6, 2, 1}}
	transitionCost := [][]int{{0, 9, 9}, {9, 0, 9}, {9, 9, 0}}
	decay := []int{1, 1, 1}
	expect := 15
	runSample(t, events, transitionCost, decay, expect)
}

func TestSample4(t *testing.T) {
	events := [][]int{{-1, -4, -4}, {-1, -4, -4}}
	transitionCost := [][]int{{0, 5, 5}, {5, 0, 5}, {5, 5, 0}}
	decay := []int{3, 3, 3}
	expect := -5
	runSample(t, events, transitionCost, decay, expect)
}
