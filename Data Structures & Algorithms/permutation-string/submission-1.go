func checkInclusion(s1 string, s2 string) bool {
	n := len(s1)
	m := len(s2)

	if n > m {
		return false
	}

	var arr1 [26]int

	for _, ch := range s1 {
		arr1[ch - 'a']++
	}

	left := 0
	right := left + n-1

	for right < m {
		var arr2 [26]int

		str := s2[left: right+1]
		for _, ch := range str {
			arr2[ch - 'a']++
		}
		if arr1 == arr2 {
			return true
		} else {
			left++
			right++
		}
	}
	return false
}


