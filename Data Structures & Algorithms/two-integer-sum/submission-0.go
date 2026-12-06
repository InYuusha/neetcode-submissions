func twoSum(nums []int, target int) []int {
    mp := make(map[int]int)
	var arr = []int {} 
	for i := 0; i < len(nums); i++ {
		if val, exists := mp[nums[i]]; exists {
			arr = append(arr, val, i)
			return arr
		}
		mp[target - nums[i]] = i;
	}
	return arr
}
