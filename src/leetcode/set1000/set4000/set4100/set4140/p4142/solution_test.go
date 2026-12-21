package p4142

import (
	"slices"
	"testing"
)

func runSample(t *testing.T, s string, queries []string, expect []int) {
	res := balancedSplits(s, queries)

	if !slices.Equal(res, expect) {
		t.Fatalf("Sample expect %v, but got %v", expect, res)
	}
}

func TestSample1(t *testing.T) {
	s := "abcba"
	queries := []string{"ac", "aa", "bb", "yz"}
	expect := []int{-1, 0, 1, 0}
	runSample(t, s, queries, expect)
}

func TestSample2(t *testing.T) {
	s := "aabbc"
	queries := []string{"ac", "ab", "cc", "dz"}
	expect := []int{2, 1, -1, 0}
	runSample(t, s, queries, expect)
}

func TestSample3(t *testing.T) {
	s := "ab"
	queries := []string{"ab", "aa", "yz"}
	expect := []int{0, -1, 0}
	runSample(t, s, queries, expect)
}

func TestSample4(t *testing.T) {
	s := "sd"
	queries := []string{"bs"}
	expect := []int{0}
	runSample(t, s, queries, expect)
}
