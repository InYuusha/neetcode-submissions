func dailyTemperatures(temps []int) []int {
	n := len(temps)
	stack := []int{}
	arr := make([]int, n)

	for i := 0; i < n; i++ {
		for len(stack) > 0 && temps[i] > temps[stack[len(stack) - 1]] {
			idx := stack[len(stack) - 1]
			stack = stack[: len(stack) - 1]
			arr[idx] = i - idx

		}
		stack = append(stack, i)
	}
	return arr
}
