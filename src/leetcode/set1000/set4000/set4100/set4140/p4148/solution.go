package p4148

func calculateScore(word string, chars string, limits []int) int {
	var freq [26]int
	for i := range word {
		freq[word[i]-'a']++
	}

	ans := 0
	for i := range chars {
		ans += min(freq[chars[i]-'a'], limits[i])
	}
	return ans
}
