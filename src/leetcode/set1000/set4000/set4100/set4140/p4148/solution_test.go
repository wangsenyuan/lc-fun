package p4148

import "testing"

func runSample(t *testing.T, word string, chars string, limits []int, expect int) {
	res := calculateScore(word, chars, limits)

	if res != expect {
		t.Fatalf("Sample expect %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	word := "aabbc"
	chars := "abc"
	limits := []int{2, 1, 3}
	expect := 4
	runSample(t, word, chars, limits, expect)
}

func TestSample2(t *testing.T) {
	word := "aba"
	chars := "abc"
	limits := []int{1, 2, 5}
	expect := 2
	runSample(t, word, chars, limits, expect)
}

func TestSample3(t *testing.T) {
	word := "leetcode"
	chars := "etc"
	limits := []int{2, 1, 2}
	expect := 4
	runSample(t, word, chars, limits, expect)
}
