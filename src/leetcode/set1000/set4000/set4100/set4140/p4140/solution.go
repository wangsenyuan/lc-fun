package p4140

func countPairs(nums []int, d int) int64 {
	var freq [100]int

	var ans int

	for i, v := range nums {
		s := digitSum(v)
		if i-d >= 0 {
			freq[digitSum(nums[i-d])]++
		}
		ans += freq[s]
	}

	return int64(ans)
}

func digitSum(num int) int {
	var ans int
	for num > 0 {
		ans += num % 10
		num /= 10
	}
	return ans
}
