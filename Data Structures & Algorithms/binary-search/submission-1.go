func search(nums []int, k int) int {

	left :=0
	right:=len(nums)-1

	for left <=right{
		median :=(right+left)/2

		if nums[median]==k{
			return median

		}else if nums[median]<k{
			left ++
		}else{
			right --
		}
		
	}
	return -1

}
