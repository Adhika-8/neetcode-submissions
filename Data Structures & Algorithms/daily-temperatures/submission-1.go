func dailyTemperatures(t []int) []int {
	res := make([]int, len(t))
	stack :=[]int{}

	for i:=0;i<len(t);i++{

		for len(stack)>0 && t[i]>t[stack[len(stack)-1]]{
			prevIndex :=stack[len(stack)-1]
			stack =stack[:len(stack)-1]
			res[prevIndex]=i-prevIndex
		}
		stack=append(stack,i)
	}
	return res
	
}