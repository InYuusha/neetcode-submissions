func minWindow(s string, t string) string {
	if len(s) == 0 || len(t) == 0 {
		return ""
	}

	left := 0
	str := ""
	shortest_len := 99999999
	need := make(map[byte]int)
	win := make(map[byte]int)

	for i := 0; i < len(t); i++ {
		need[t[i]]++
	}

	for right := 0; right < len(s); right++ {
		// Add only relevant elements
		if need[s[right]] > 0 {
			win[s[right]]++
		}
		
		for isValid(need, win) {

			curr_len := right - left + 1
			if curr_len < shortest_len {
				shortest_len = curr_len
				str = s[left : right + 1]
			}
			if win[s[left]] > 0 {
				win[s[left]]--
			}
			left++
			
		}
	}
	return str
}

func isValid(need, mp2 map[byte]int) bool{
	for k, v := range need {
		if mp2[k] < v {
			return false
		}
	}
	return true
}