func longestConsecutive(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	mp := make(map[int]int)
	maxLen := 1
	for i, num := range nums {
		mp[num] = i
	}

	for k, _ := range mp {
		if _, exists := mp[k-1]; !exists{
			length := 1
			i:=k+1
			for  {
				if _, exists := mp[i]; !exists {
					break
				}
				length += 1
				i += 1
				if length > maxLen {
					maxLen = length
				}
			}
		}
	}
	return maxLen
}
