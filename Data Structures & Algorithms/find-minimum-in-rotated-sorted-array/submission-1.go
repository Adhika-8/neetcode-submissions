func findMin(n []int) int {

	left :=0
	right :=len(n)-1

  for left <right {

    m:=(right+left)/2

	if n[m]>n[right]{
		left =m+1
	}else{
		right =m
	}



   }
   return n[left]
}
