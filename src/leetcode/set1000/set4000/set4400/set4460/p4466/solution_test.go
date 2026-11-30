package p4466

import (
	"reflect"
	"testing"
)

func runSample(t *testing.T, nums []int, queries [][]int, expect []int64) {
	t.Helper()
	res := rangeWeightedSum(nums, queries)
	if !reflect.DeepEqual(res, expect) {
		t.Fatalf("Expected %v, but got %v", expect, res)
	}
}

func TestSample1(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5}
	queries := [][]int{{2, 0, 2}, {1, 2, 6}, {2, 1, 3}, {2, 3, 4}}
	expect := []int64{14, 26, 14}
	runSample(t, nums, queries, expect)
}

func TestSample2(t *testing.T) {
	nums := []int{10, 20}
	queries := [][]int{{1, 0, 5}, {1, 1, 15}}
	runSample(t, nums, queries, nil)
}

func TestSample3(t *testing.T) {
	nums := []int{2, 3, 3, 6}
	queries := [][]int{{2, 0, 3}, {2, 3, 3}, {1, 3, 4}, {2, 0, 3}, {2, 1, 3}}
	expect := []int64{41, 6, 33, 21}
	runSample(t, nums, queries, expect)
}
