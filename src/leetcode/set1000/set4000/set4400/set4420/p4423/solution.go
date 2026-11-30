package p4423

import "slices"

func maxRevenue(positions []int, revenue []int, gap int, boost int) int64 {
	type city struct {
		pos int
		rev int
	}

	arr := make([]city, len(positions))

	for i, pos := range positions {
		arr[i] = city{pos, revenue[i]}
	}

	play := func(arr []city) []int {
		n := len(arr)
		dp := make([]int, n)
		var left int
		var best int
		for i, cur := range arr {
			for left < i && cur.pos-arr[left].pos >= gap {
				best = max(best, dp[left])
				left++
			}
			dp[i] = best + cur.rev
			if i > 0 {
				dp[i] = max(dp[i], dp[i-1])
			}
		}

		return dp
	}

	slices.SortFunc(arr, func(a city, b city) int {
		return a.pos - b.pos
	})

	dp := play(arr)

	for i := range arr {
		arr[i].pos *= -1
	}

	slices.Reverse(arr)

	fp := play(arr)

	slices.Reverse(fp)

	for i := range arr {
		arr[i].pos *= -1
	}
	slices.Reverse(arr)

	best := dp[len(dp)-1]
	l, r := -1, 0
	for i := range arr {
		for r < len(arr) && arr[r].pos-arr[i].pos < 2*gap {
			r++
		}
		for l+1 < i && arr[i].pos-arr[l+1].pos >= 2*gap {
			l++
		}
		cur := boost * arr[i].rev
		if l >= 0 {
			cur += dp[l]
		}
		if r < len(arr) {
			cur += fp[r]
		}
		best = max(best, cur)
	}

	return int64(best)
}
