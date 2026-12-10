package p4133

func longestMirrorSubsequence(nums []int) int {
	n := len(nums)
	offset := 20 * n
	width := 2*offset + 1
	neg := -n

	dp := make([]int, n*n*width)
	for i := range dp {
		dp[i] = neg
	}

	at := func(l, r, k int) int {
		return (l*n+r)*width + k + offset
	}

	for r := range n {
		for l := r; l >= 0; l-- {
			if l == r {
				dp[at(l, r, 0)] = 1
				continue
			}

			for k := -offset; k <= offset; k++ {
				cur := at(l, r, k)
				dp[cur] = max(dp[cur], dp[at(l+1, r, k)], dp[at(l, r-1, k)])

				next := k + nums[l] - nums[r]
				if next < -offset || next > offset {
					continue
				}
				dst := at(l, r, next)
				if l+1 > r-1 {
					if k == 0 {
						dp[dst] = max(dp[dst], 2)
					}
					continue
				}
				inner := dp[at(l+1, r-1, k)]
				if inner > neg {
					dp[dst] = max(dp[dst], inner+2)
				}
			}
		}
	}

	return max(1, dp[at(0, n-1, 0)])
}
