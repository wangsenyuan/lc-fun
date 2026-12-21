package p4149

func extremumRatioSum(nums []int) int64 {
	var ans int
	var cnt int
	for i, v := range nums {
		if i == 0 || v != nums[i-1] {
			cnt = 0
		}
		cnt++
		ans += cnt
	}
	return int64(ans)
}
