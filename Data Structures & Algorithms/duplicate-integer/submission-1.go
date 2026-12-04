func hasDuplicate(nums []int) bool {
    
temp:=make(map[int]bool)

for _,n:=range nums{

    if temp[n]{
        return true
    }
    temp[n]=true
    
}
return false
}

