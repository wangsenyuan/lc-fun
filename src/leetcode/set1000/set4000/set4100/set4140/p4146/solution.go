package p4146

const inf = 1 << 60

func maxScore(events [][]int, transitionCost [][]int, decay []int) int64 {
	dp := make([][]int, 3)
	for i := range 3 {
		dp[i] = make([]int, 2)
		for w := range 2 {
			dp[i][w] = -inf
		}
		dp[i][1] = events[0][i]
	}

	for r := 1; r < len(events); r++ {
		evt := events[r]
		ndp := make([][]int, 3)
		for i := range 3 {
			ndp[i] = make([]int, r+2)
			for w := range r + 2 {
				ndp[i][w] = -inf
			}
		}
		for prev := range 3 {
			for k := 1; k <= r; k++ {
				for cur := range 3 {
					if prev != cur {
						ndp[cur][1] = max(ndp[cur][1], dp[prev][k]+evt[cur]-transitionCost[prev][cur])
					} else {
						ndp[cur][k+1] = max(ndp[cur][k+1], dp[prev][k]+evt[cur]-decay[cur]*k)
					}
				}
			}
		}
		dp = ndp
	}

	ans := -inf
	for i := range 3 {
		for _, cur := range dp[i] {
			ans = max(ans, cur)
		}
	}
	return int64(ans)
}
