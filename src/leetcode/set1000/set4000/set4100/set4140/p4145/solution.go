package p4145

func countSubarrays(nums []int) int {
	var ans int
	vis := make(map[int]bool)
	for _, v := range nums {
		if vis[v] {
			ans++
		}
		vis[v] = true
	}
	return ans
}
