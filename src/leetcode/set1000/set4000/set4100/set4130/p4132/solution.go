package p4132

import "slices"

func rearrangeArray(nums []int, k int64) []int {
	if res := build(nums, k, true); len(res) != 0 {
		return res
	}
	return build(nums, k, false)
}

func build(nums []int, k int64, preferRight bool) []int {
	n := len(nums)
	minI := slices.Index(nums, slices.Min(nums))
	nums[minI], nums[0] = nums[0], nums[minI] // 最小值换到最左边

	maxI := slices.Index(nums, slices.Max(nums))
	nums[maxI], nums[n-1] = nums[n-1], nums[maxI] // 最大值换到最右边

	// 其余逻辑不变
	s := int64(0)
	for i, x := range nums {
		s += int64(x)
		if s < k {
			continue
		}
		if s == k {
			if i == n-1 || nums[0] == nums[n-1] {
				return nil
			}
			if nums[i] == nums[n-1] {
				nums[i], nums[0] = nums[0], nums[i]
			}
			nums[i], nums[n-1] = nums[n-1], nums[i]
		}
		break
	}
	return nums
}
