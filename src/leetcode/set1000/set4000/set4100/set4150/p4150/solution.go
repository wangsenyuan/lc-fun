package p4150

import "slices"

const mod = 1e9 + 7

func add(a int, b int) int {
	a += b
	if a >= mod {
		a -= mod
	}
	return a
}

func countGoodArrays(nums []int) int {
	w := slices.Max(nums)
	dp := make([]int, w+2)
	for i := 1; i <= nums[0]; i++ {
		dp[i]++
	}

	for r := 1; r < len(nums); r++ {
		v := nums[r]
		ndp := make([]int, w+2)
		for x := 1; x <= v+1; x++ {
			// x - 1, x, x + 1
			if x-1 > 0 && x-1 <= v {
				ndp[x-1] = add(ndp[x-1], dp[x])
			}
			if x > 0 && x <= v {
				ndp[x] = add(ndp[x], dp[x])
			}
			if x+1 <= v {
				ndp[x+1] = add(ndp[x+1], dp[x])
			}
		}
		copy(dp, ndp)
	}

	var ans int

	for _, v := range dp {
		ans = add(ans, v)
	}
	return ans
}
