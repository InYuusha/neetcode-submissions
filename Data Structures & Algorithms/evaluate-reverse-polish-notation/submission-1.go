func evalRPN(tokens []string) int {
	stack := []int{}

	for _, ch := range tokens {
		if ch == "+" || ch == "-" || ch == "/" || ch == "*" {
			op2 := stack[len(stack) - 1]
			stack = stack[:len(stack) - 1]
			op1 := stack[len(stack) - 1]
			stack = stack[:len(stack) - 1]

			res := 0
			if ch == "+" {
				res = op1 + op2
			}
			if ch == "-" {
				res = op1 - op2
			}
			if ch == "/" && op2 != 0 {
				res = op1 / op2
			}
			if ch == "*" {
				res = op1 * op2
			}
			stack = append(stack, res)
		} else {
			num, _ := strconv.Atoi(ch)
			stack = append(stack, num)
		}

	}
	return stack[0]

}
