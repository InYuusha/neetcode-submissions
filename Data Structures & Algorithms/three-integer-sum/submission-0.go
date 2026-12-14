func threeSum(nums []int) [][]int {
	sort.Ints(nums)
	pArr := make([][]int, 0, 2)
	for i := 0; i < len(nums)-1; i++ {
		if i > 0 && nums[i] == nums[i-1] {
			continue
		}
		left := i+1
		right := len(nums) - 1

		for left < right {
			sum := nums[i] + nums[left] + nums[right]
			if sum == 0 {
				arr := make([]int, 0, 3)
				arr = append(arr, nums[i], nums[left], nums[right])
				pArr = append(pArr, arr)
				left++
				right--
				for left < right && nums[left] == nums[left-1] {
					left++
				}
				for left < right && nums[right] == nums[right+1] {
					right--
				}
			} else if sum < 0 {
				left++
			} else {
				right--
			}
		}

	}
	return pArr
}
