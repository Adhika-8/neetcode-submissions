func twoSum(nums []int, target int) []int {
seen:= make(map[int]int)
for i,_:=range nums{
	complement :=target -nums[i]

	if idx,ok:=seen[complement];ok{
		return []int{idx,i}
	}
	seen[nums[i]]=i

}
return []int{}
    
}
