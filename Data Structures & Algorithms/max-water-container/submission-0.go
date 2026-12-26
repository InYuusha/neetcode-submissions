func maxArea(heights []int) int {
	n := len(heights) -1
	i := 0 
	j:= n 
	area := 1 
	var maxArea int

	for i < j {
		width :=  j - i
		h := min(heights[i], heights[j])
		area =  width * h
		maxArea = max(area, maxArea)
		if heights[i] < heights[j] {
			i++
		} else {
			j--
		}
	}
	return maxArea
	
}
