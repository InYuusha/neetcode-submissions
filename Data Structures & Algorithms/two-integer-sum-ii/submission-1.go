func twoSum(numbers []int, target int) []int {
 i := 0
 j := len(numbers) - 1 
 
 arr := make([]int, 0, 2)
 for i < j {
	if numbers[i] + numbers[j] > target {
		j-=1
	}
	if numbers[i] + numbers[j] < target {
		i+=1
	}
	if numbers[i] + numbers[j] == target {
		arr = append(arr, i+1, j+1)
		return arr
	}
 }
 return arr
}
 