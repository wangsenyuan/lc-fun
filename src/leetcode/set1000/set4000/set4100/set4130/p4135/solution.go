package p4135

func minStepsToTarget(grid [][]int, target []int) int {
	n := len(grid)
	m := len(grid[0])
	dist := make([][]int, n)
	for i := range n {
		dist[i] = make([]int, m)
		for j := range m {
			dist[i][j] = -1
		}
	}

	var que [][]int
	dist[target[0]][target[1]] = 0
	que = append(que, []int{target[0], target[1]})

	dd := []int{-1, 0, 1, 0, -1}

	for len(que) > 0 {
		r, c := que[0][0], que[0][1]
		que = que[1:]
		for i := range 4 {
			if (grid[r][c]>>i)&1 == 1 {
				nr, nc := r+dd[i], c+dd[i+1]
				if nr < 0 || nr >= n || nc < 0 || nc >= m {
					// r, c 是边
					return dist[r][c] + 1
				}
				if nr >= 0 && nr < n && nc >= 0 && nc < m && dist[nr][nc] == -1 {
					dist[nr][nc] = dist[r][c] + 1
					que = append(que, []int{nr, nc})
				}
			}
		}
	}

	return -1
}
