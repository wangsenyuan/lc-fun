package p4134

func simulateArray(nums []int, k int) []int {
	n := len(nums)
	updated := make([]int, n)
	for range k {
		clear(updated)
		for i := range n {
			if i > 0 && nums[i] > nums[i-1] {
				updated[i]++
			}
			if i+1 < n && nums[i] <= nums[i+1] {
				updated[i]--
			}
		}
		for i := range n {
			nums[i] += updated[i]
		}
	}
	return nums
}
