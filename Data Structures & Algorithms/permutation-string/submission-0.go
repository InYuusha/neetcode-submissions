func checkInclusion(s1 string, s2 string) bool {
	n := len(s1)
	mp := make(map[rune]int)

	for _, ch := range s1 {
		mp[ch]++
	}
	left := 0
	right := n-1

	for right < len(s2) {
		mp1 := make(map[rune]int)
		str := s2[left:right+1]
		for _, ch := range str {
			mp1[ch]++
		}
		if isMapEqual(mp, mp1) {
			return true
		} else {
			left++
			right++
		}
	}
	return false
}

func isMapEqual(mp1, mp2 map[rune]int) bool {
	if len(mp1) != len(mp2) {
		return false
	}

	for k, v := range mp1 {
		if mp2[k] != v {
			return false
		}
	}
	return true
}
