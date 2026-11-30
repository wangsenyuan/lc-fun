package p4474

import "testing"

func runSample(t *testing.T, n, k, expect int) {
	t.Helper()
	res := countValidStrings(n, k)
	if res != expect {
		t.Fatalf("Expected %d, but got %d", expect, res)
	}
}

func TestSample1(t *testing.T) {
	runSample(t, 3, 1, 16250)
}

func TestSample2(t *testing.T) {
	runSample(t, 3, 2, 16900)
}
