func topKFrequent(nums []int, k int) []int {

t:=make(map[int]int)
result:=make([]int,0,k)


for _,n:=range nums{
	t[n]++
}

for i:=0;i<k;i++{
maxFreq,maxNum:=0,0
for n,c:=range t{
	if c>maxFreq{
		maxFreq=c
		maxNum=n
	}
}
result =append(result,maxNum)
delete(t,maxNum)
}	
	return result
}
