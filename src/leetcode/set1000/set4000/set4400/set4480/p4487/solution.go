package p4487

func findMirrorException(nums []int) int {
	vis := make(map[int]int)
	for _, num := range nums {
		vis[num]++
	}

	for _, num := range nums {
		tmp := reverse(num)
		if vis[tmp] == 0 {
			return num
		}
	}

	return -1
}

func reverse(num int) int {
	var res int
	for num > 0 {
		res = res*10 + num%10
		num /= 10
	}
	return res
}
