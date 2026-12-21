package p4139

import "slices"

func longestGoodSubsequence(nums []int) int {
	n := len(nums)
	lpf := make([]int, n)
	var primes []int
	for i := 2; i < n; i++ {
		if lpf[i] == 0 {
			lpf[i] = i
			primes = append(primes, i)
		}
		for _, j := range primes {
			if i*j >= n {
				break
			}
			lpf[i*j] = j
			if i%j == 0 {
				break
			}
		}
	}

	dp := make([]int, n)
	for i := range n {
		for j := range i {
			if lpf[i-j] == i-j {
				dp[i] = max(dp[i], dp[j])
			}
		}
		dp[i]++
	}

	return slices.Max(dp)
}
