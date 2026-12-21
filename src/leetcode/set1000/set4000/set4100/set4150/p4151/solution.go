package p4151

func extremumRatioSum(nums []int) int64 {
	left, right := smallerBounds(nums)
	tree := buildSeg(nums)

	var ans int64
	for i, v := range nums {
		lo := left[i] + 1
		hi := right[i]
		pairs := int64(i-lo+1) * int64(hi-i)
		qmax := tree.max(lo, hi) / v
		var contrib int64
		for q := 1; q <= qmax; q++ {
			t := q * v
			aCount := 1
			if lo < i {
				p := tree.rightmost(lo, i, t)
				if p < 0 {
					p = lo - 1
				}
				aCount = i - p
			}
			bCount := 1
			if i+1 < hi {
				s := tree.leftmost(i+1, hi, t)
				if s < 0 {
					s = hi
				}
				bCount = s - i
			}
			contrib += pairs - int64(aCount)*int64(bCount)
		}
		ans += contrib + 1
	}
	return ans
}

func smallerBounds(nums []int) ([]int, []int) {
	n := len(nums)
	left := make([]int, n)
	right := make([]int, n)
	stack := make([]int, 0, n)
	for i, v := range nums {
		for len(stack) > 0 && nums[stack[len(stack)-1]] > v {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			left[i] = -1
		} else {
			left[i] = stack[len(stack)-1]
		}
		stack = append(stack, i)
	}
	stack = stack[:0]
	for i := n - 1; i >= 0; i-- {
		v := nums[i]
		for len(stack) > 0 && nums[stack[len(stack)-1]] > v {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			right[i] = n
		} else {
			right[i] = stack[len(stack)-1]
		}
		stack = append(stack, i)
	}
	return left, right
}

type seg []int

func buildSeg(nums []int) seg {
	n := len(nums)
	t := make(seg, 4*n)
	var build func(id, l, r int)
	build = func(id, l, r int) {
		if l+1 == r {
			t[id] = nums[l]
			return
		}
		m := (l + r) >> 1
		build(id*2, l, m)
		build(id*2+1, m, r)
		t[id] = max(t[id*2], t[id*2+1])
	}
	build(1, 0, n)
	return t
}

func (t seg) max(ql, qr int) int {
	n := len(t) / 4
	var walk func(id, l, r int) int
	walk = func(id, l, r int) int {
		if r <= ql || l >= qr {
			return 0
		}
		if ql <= l && r <= qr {
			return t[id]
		}
		m := (l + r) >> 1
		return max(walk(id*2, l, m), walk(id*2+1, m, r))
	}
	return walk(1, 0, n)
}

func (t seg) leftmost(ql, qr, threshold int) int {
	n := len(t) / 4
	var walk func(id, l, r int) int
	walk = func(id, l, r int) int {
		if r <= ql || l >= qr || t[id] < threshold {
			return -1
		}
		if l+1 == r {
			return l
		}
		m := (l + r) >> 1
		if res := walk(id*2, l, m); res >= 0 {
			return res
		}
		return walk(id*2+1, m, r)
	}
	return walk(1, 0, n)
}

func (t seg) rightmost(ql, qr, threshold int) int {
	n := len(t) / 4
	var walk func(id, l, r int) int
	walk = func(id, l, r int) int {
		if r <= ql || l >= qr || t[id] < threshold {
			return -1
		}
		if l+1 == r {
			return l
		}
		m := (l + r) >> 1
		if res := walk(id*2+1, m, r); res >= 0 {
			return res
		}
		return walk(id*2, l, m)
	}
	return walk(1, 0, n)
}
