package p4147

import "math"

func extremumRatioSum(nums []int) (res float64) {
	var play func(l int, r int)

	play = func(l int, r int) {
		if l+1 == r {
			res++
			return
		}
		mid := (l + r) >> 1
		play(l, mid)
		play(mid, r)
		size := r - mid
		rMax := make([]int, size+1)
		rMin := make([]int, size+1)
		sumMax := make([]int, size+1)
		sumMin := make([]float64, size+1)
		sumMaxMin := make([]float64, size+1)
		mx, mn := 0, math.MaxInt

		for i := 1; i <= size; i++ {
			x := nums[mid+i-1]
			mx = max(mx, x)
			mn = min(mn, x)
			rMax[i] = mx
			rMin[i] = mn
			sumMax[i] = sumMax[i-1] + mx
			sumMin[i] = sumMin[i-1] + 1/float64(mn)
			sumMaxMin[i] = sumMaxMin[i-1] + float64(mx)/float64(mn)
		}

		var p, q int
		mx, mn = 0, math.MaxInt

		for i := mid - 1; i >= l; i-- {
			mx = max(mx, nums[i])
			for p < size && rMax[p+1] <= mx {
				p++
			}

			mn = min(mn, nums[i])
			for q < size && rMin[q+1] >= mn {
				q++
			}

			// 最大值和最小值都来自左半
			res += float64(min(p, q)*mx) / float64(mn)
			if p < q {
				// 最大值来自右半，最小值来自左半
				res += float64(sumMax[q]-sumMax[p]) / float64(mn)
			} else if q < p {
				// 最大值来自左半，最小值来自右半
				res += float64(mx) * (sumMin[p] - sumMin[q])
			}
			// 最大值和最小值都来自右半
			res += sumMaxMin[size] - sumMaxMin[max(p, q)]
		}
	}

	play(0, len(nums))

	return
}
