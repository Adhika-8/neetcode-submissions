func maxSubArray(n []int) int {
    
    maxSum:=n[0]
	currentSum:=n[0]
	for i:=1; i<len(n); i++ {

      if currentSum + n[i] < n[i] {

       currentSum =n[i]

     }else {

      currentSum +=n[i]

     }

      if currentSum >maxSum {
		maxSum =currentSum
	  }

	}
	
	return maxSum
}
