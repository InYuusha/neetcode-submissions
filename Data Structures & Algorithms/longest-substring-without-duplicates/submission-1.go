func lengthOfLongestSubstring(s string) int {
	max_len := 0
	mp := make(map[byte]int)
	
	left := 0

	for right := 0; right < len(s); right++ {
		if idx, exists := mp[s[right]]; exists && idx >= left {
			left = idx + 1
		}
		mp[s[right]] = right
		length := right - left + 1
		max_len = max(length, max_len)

	}
	return max_len;
}
