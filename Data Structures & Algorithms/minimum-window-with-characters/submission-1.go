func minWindow(s string, t string) string {
	if len(s) == 0 || len(t) == 0 {
		return ""
	}

	left := 0
	str := ""
	shortest_len := len(s) + 1
	need := make(map[byte]int)
	win := make(map[byte]int)
	formed := 0

	for i := 0; i < len(t); i++ {
		need[t[i]]++
	}

	required := len(need)

	for right := 0; right < len(s); right++ {
		// Add only relevant elements
		if need[s[right]] > 0 {
			win[s[right]]++
		}

		// update formed
		if need[s[right]] > 0 && win[s[right]] == need[s[right]] {
			formed++
		}
		
		for formed == required {

			curr_len := right - left + 1
			if curr_len < shortest_len {
				shortest_len = curr_len
				str = s[left : right + 1]
			}
			if win[s[left]] > 0 {
				rm_ch := s[left]
				win[s[left]]--
				// decrement formed as well
				if need[s[left]] > 0 && win[rm_ch] < need[rm_ch] {
					formed--
				}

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