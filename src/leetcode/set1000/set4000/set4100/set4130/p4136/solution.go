package p4136

import "slices"

func minOperations(nums []int) int {
	arr := slices.Clone(nums)
	slices.Sort(arr)
	arr = slices.Compact(arr)

	m := len(arr)
	n := len(nums)
	set := NewDSU(m)
	for i := 0; i < n/2; i++ {
		j := n - 1 - i
		if i == j {
			break
		}
		l, _ := slices.BinarySearch(arr, nums[i])
		r, _ := slices.BinarySearch(arr, nums[j])
		if l != r {
			set.Union(l, r)
		}
	}
	var ans int
	for i := range m {
		if i == set.Find(i) {
			ans += set.cnt[i] - 1
		}
	}
	return ans
}

type DSU struct {
	arr []int
	cnt []int
	sz  int
}

func NewDSU(n int) *DSU {
	arr := make([]int, n)
	cnt := make([]int, n)
	for i := 0; i < n; i++ {
		arr[i] = i
		cnt[i] = 1
	}
	return &DSU{arr, cnt, n}
}

func (this *DSU) Find(x int) int {
	if this.arr[x] != x {
		this.arr[x] = this.Find(this.arr[x])
	}
	return this.arr[x]
}

func (this *DSU) Union(x int, y int) bool {
	px := this.Find(x)
	py := this.Find(y)

	if px == py {
		return false
	}
	if this.cnt[px] < this.cnt[py] {
		px, py = py, px
	}
	this.cnt[px] += this.cnt[py]
	this.arr[py] = px
	this.sz--
	return true
}
