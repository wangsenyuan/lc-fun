package p4131

import "testing"

func runSample(t *testing.T, s string, expect string) {
	res := decryptMessage(s)

	if res != expect {
		t.Fatalf("Sample expect %s, but got %s", expect, res)
	}
}

func TestSample1(t *testing.T) {
	s := "abc#1"
	expect := "zab"
	runSample(t, s, expect)
}

func TestSample2(t *testing.T) {
	s := "az#2 bcd#27"
	expect := "yx abc"
	runSample(t, s, expect)
}
