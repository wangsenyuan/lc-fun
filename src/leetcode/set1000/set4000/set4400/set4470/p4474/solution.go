package p4474

const mod = 1e9 + 7

func mul(a int, b int) int {
	return a * b % mod
}

func pow(a int, b int) int {
	r := 1
	for b > 0 {
		if b&1 == 1 {
			r = mul(r, a)
		}
		a = mul(a, a)
		b >>= 1
	}
	return r
}

func countValidStrings(n int, k int) int {
	return mul(pow(26, k), pow(25, n-k))
}
