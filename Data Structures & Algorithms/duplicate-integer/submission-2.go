func hasDuplicate(nums []int) bool {
    
temp:=make(map[int]int)

for _,v:=range nums{
    temp[v]++
}
for _,freq:=range temp{
    if freq>1{
return true
    }
}
return false
}

