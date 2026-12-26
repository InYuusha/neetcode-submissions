func trap(heights []int) int {

	n := len(heights)
	pre := make([]int, n)
	post := make([]int, n)
	totalWater := 0

	maxm := heights[0]
	for i := 0; i < n; i++ {
		maxm = max(maxm, heights[i])
		pre[i] = maxm
	}
	maxm = heights[n-1]
	for i := n - 1; i >= 0; i-- {
		maxm = max(maxm, heights[i])
		post[i] = maxm
	}
	for i := 0; i < n; i++ {
		water := min(pre[i], post[i]) - heights[i]
		totalWater += water
	}
	return totalWater
}
