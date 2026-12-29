func maxSlidingWindow(nums []int, k int) []int {

	arr := make([]int, 0 , len(nums))
	dq := []int{}

	for right := 0; right < len(nums); right++ {
		// Remove expired elements
		for len(dq) > 0 && dq[0] <= right - k {
			dq = dq[1:]
		}
		// if current number is greater or EQUAL than elemnts in dq, replace
		for len(dq) > 0 && nums[right] >= nums[dq[len(dq) - 1]] {
			dq = dq[:len(dq) - 1]
		}

		dq = append(dq, right)

		// At the end of the window, append the front most dq element
		if right >= k-1 {
			arr = append(arr, nums[dq[0]])
		}
		
	}
	
	return arr
}

