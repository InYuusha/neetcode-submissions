type MinStack struct {
	Stack []int
	MinStack []int
}

func Constructor() MinStack {
	return MinStack {
		Stack: []int{},
		MinStack: []int{},
	}
}

func (this *MinStack) Push(val int) {
	n := len(this.MinStack) - 1

	if len(this.Stack) > 0 && this.MinStack[n] < val {
		this.Stack = append(this.Stack, val)
		this.MinStack = append(this.MinStack, this.MinStack[n])
		return
	} 
	this.Stack = append(this.Stack, val)
	this.MinStack = append(this.MinStack, val)
	return
}

func (this *MinStack) Pop() {
	this.Stack = this.Stack[:len(this.Stack) - 1]
	this.MinStack = this.MinStack[:len(this.MinStack) - 1]
}

func (this *MinStack) Top() int {
	el := this.Stack[len(this.Stack) - 1]
	return el
}

func (this *MinStack) GetMin() int {
	return this.MinStack[len(this.MinStack) - 1]
}
