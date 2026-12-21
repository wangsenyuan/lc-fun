package p4142

import "slices"

func balancedSplits(s string, queries []string) []int {
	first := make([]int, 26)
	last := make([]int, 26)
	for i := range 26 {
		first[i] = -1
		last[i] = -1
	}
	for i := range len(s) {
		x := int(s[i] - 'a')
		if first[x] == -1 {
			first[x] = i
		}
		last[x] = i
	}

	result := make([][]int, 26)
	for i := range 26 {
		result[i] = make([]int, 26)
		for j := range result[i] {
			result[i][j] = -2
		}
	}

	play := func(a int, b int) (ans int) {
		if result[a][b] != -2 {
			return result[a][b]
		}
		defer func() {
			result[a][b] = ans
		}()

		ans = -1

		var pts []int
		for i := a; i <= b; i++ {
			if first[i] != -1 {
				pts = append(pts, first[i], last[i])
			}
		}
		slices.Sort(pts)
		pts = slices.Compact(pts)

		m := len(pts)
		if m == 0 {
			return 0
		}
		dp := make([]int, m+1)
		fp := make([]int, m)

		for u := a; u <= b; u++ {
			if first[u] < 0 {
				continue
			}
			i, _ := slices.BinarySearch(pts, first[u])
			dp[i]++
			j, _ := slices.BinarySearch(pts, last[u])
			fp[j]++
		}
		for i := m - 1; i >= 0; i-- {
			dp[i] += dp[i+1]
		}

		for i := 0; i < m; i++ {
			if i > 0 {
				fp[i] += fp[i-1]
			}
			if fp[i] == dp[i+1] {
				ans = pts[i]
				break
			}
		}

		return
	}

	ans := make([]int, len(queries))

	for i, cur := range queries {
		a := int(cur[0] - 'a')
		b := int(cur[1] - 'a')
		ans[i] = play(a, b)
	}
	return ans
}
