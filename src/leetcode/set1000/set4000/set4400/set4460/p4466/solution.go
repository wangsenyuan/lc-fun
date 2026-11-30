package p4466

func rangeWeightedSum(nums []int, queries [][]int) []int64 {
	tr := build(nums)

	var ans []int64

	for _, cur := range queries {
		if cur[0] == 1 {
			i, x := cur[1], cur[2]
			tr.set(i, x)
		} else {
			l, r := cur[1], cur[2]
			d := tr.get(l, r+1)
			sum := d.s2 - d.s1*l
			ans = append(ans, int64(sum))
		}
	}
	return ans
}

type node struct {
	s1 int
	s2 int
}

func merge(a node, b node) node {
	return node{
		s1: a.s1 + b.s1,
		s2: a.s2 + b.s2,
	}
}

type tree []node

func build(a []int) tree {
	n := len(a)
	tr := make(tree, 4*n)
	var f func(i int, l int, r int)
	f = func(i int, l int, r int) {
		if l+1 == r {
			tr[i] = node{
				s1: a[l],
				s2: a[l] * r,
			}
			return
		}
		mid := (l + r) >> 1
		f(i*2, l, mid)
		f(i*2+1, mid, r)
		tr[i] = merge(tr[i*2], tr[i*2+1])
	}
	f(1, 0, n)
	return tr
}

func (tr tree) set(pos int, v int) {
	var f func(i int, l int, r int)
	f = func(i int, l int, r int) {
		if l+1 == r {
			tr[i] = node{v, v * r}
			return
		}
		mid := (l + r) >> 1
		if pos < mid {
			f(i*2, l, mid)
		} else {
			f(i*2+1, mid, r)
		}
		tr[i] = merge(tr[i*2], tr[i*2+1])
	}
	n := len(tr) / 4
	f(1, 0, n)
}

func (tr tree) get(L int, R int) node {
	var f func(i int, l int, r int, L int, R int) node
	f = func(i int, l int, r int, L int, R int) node {
		if l == L && r == R {
			return tr[i]
		}
		mid := (l + r) >> 1
		if R <= mid {
			return f(i*2, l, mid, L, R)
		}
		if mid <= L {
			return f(i*2+1, mid, r, L, R)
		}
		return merge(f(i*2, l, mid, L, mid), f(i*2+1, mid, r, mid, R))
	}
	n := len(tr) / 4
	return f(1, 0, n, L, R)
}
