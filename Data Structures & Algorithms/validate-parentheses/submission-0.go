func isValid(s string) bool {
    stack := []rune{}

	for _, ch := range s {
		
		if ch == '[' || ch == '(' || ch == '{' {
			stack = append(stack, ch)
		} else {
			if len(stack) == 0 {
				return false
			}
			el := stack[len(stack) - 1]
			stack = stack[:len(stack) - 1]
			if !match(el, ch) {
				return false
			}
		}	
	}
	if len(stack) > 0 {
		return false
	}
	return true
}

func match(el1, el2 rune) bool {
	if el1 == '[' && el2 == ']' {
		return true
	}
	if el1 == '(' && el2 == ')' {
		return true
	}
	if el1 == '{' && el2 == '}' {
		return true
	}
	return false
}
