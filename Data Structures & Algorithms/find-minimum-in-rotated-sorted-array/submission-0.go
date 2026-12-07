func findMin(n []int) int {

	min:=n[0]

	for _,v:=range n {

		if v<min{
			min =v
			
		}
	}
return min
}
