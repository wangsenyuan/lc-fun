package p4137

import (
	"container/heap"
	"slices"
)

func sortArray(nums []int, pre []int, cost []int) int {
	n := len(nums)
	src := make([]byte, n)
	dst := make([]byte, n)
	for i, v := range nums {
		src[i] = byte(v + '0')
		dst[i] = byte(i + '0')
	}

	expect := string(dst)

	var pq PQ
	heap.Push(&pq, node{id: string(src), dist: 0})

	dist := make(map[string]int)
	dist[string(src)] = 0

	for pq.Len() > 0 {
		cur := heap.Pop(&pq).(node)

		if cur.id == expect {
			return cur.dist
		}

		buf := []byte(cur.id)

		for i := range pre {
			slices.Reverse(buf[:pre[i]])
			next := string(buf)
			if d, ok := dist[next]; !ok || d > cur.dist+cost[i] {
				dist[next] = cur.dist + cost[i]
				heap.Push(&pq, node{id: next, dist: dist[next]})
			}
			slices.Reverse(buf[:pre[i]])
		}
	}

	return -1
}

type node struct {
	id   string
	dist int
}

type PQ []node

func (pq PQ) Len() int {
	return len(pq)
}

func (pq PQ) Less(i, j int) bool {
	return pq[i].dist < pq[j].dist
}

func (pq PQ) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PQ) Push(x any) {
	*pq = append(*pq, x.(node))
}

func (pq *PQ) Pop() any {
	old := *pq
	n := len(old)
	x := old[n-1]
	*pq = old[0 : n-1]
	return x
}
