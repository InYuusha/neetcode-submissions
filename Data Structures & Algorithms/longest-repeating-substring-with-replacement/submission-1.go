func characterReplacement(s string, k int) int {

	left := 0
	mp := make(map[byte]int)
	max_len := 0
	max_freq := 0

	for right := 0; right <	len(s); right++ {
		mp[s[right]]++

		length := right - left + 1

		max_freq = max(max_freq, mp[s[right]])

		if length - max_freq > k {
			mp[s[left]]--
			left++
		} else {
			max_len = max(length, max_len)
		}

	}
	return max_len
}
