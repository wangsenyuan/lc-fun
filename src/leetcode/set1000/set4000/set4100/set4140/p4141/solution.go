package p4141

import "slices"

func longestGoodSubsequence(nums []int) int {
	u := slices.Min(nums)
	w := slices.Max(nums)
	diff := w - u
	lpf := make([]int, diff+1)
	var primes []int
	for i := 2; i <= diff; i++ {
		if lpf[i] == 0 {
			lpf[i] = i
			primes = append(primes, i)
		}
		for _, j := range primes {
			if i*j > diff {
				break
			}
			lpf[i*j] = j
			if i%j == 0 {
				break
			}
		}
	}

	n := len(nums)
	dp := make([]int, n)
	for i := range nums {
		for j := range i {
			v := abs(nums[i] - nums[j])
			if v > 0 && lpf[v] == v {
				dp[i] = max(dp[i], dp[j])
			}
		}
		dp[i]++
	}

	return slices.Max(dp)
}

func abs(num int) int {
	return max(num, -num)
}
