func productExceptSelf(nums []int) []int {
	pre := make([]int, 0, len(nums))
	post := make([]int, len(nums))
	arr := make([]int, len(nums))
	// Prefix product
	preProd := 1
	for i := 0; i < len(nums); i++ {
		pre = append(pre, preProd)
		preProd *= nums[i]
	}

	postProd := 1
	for i := len(nums) - 1; i >= 0; i-- {
		post[i] = postProd
		postProd *= nums[i]
	}

	for i := 0; i < len(nums); i++ {
		arr[i] = pre[i] * post[i]
	}
	return arr

}
