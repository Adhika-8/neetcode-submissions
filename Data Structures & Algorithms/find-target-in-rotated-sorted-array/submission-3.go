func search(n []int, t int) int {

left :=0
right :=len(n)-1

for left <=right {
	m :=(right+left)/2

	if n[m]==t{
		return m
	}

	if n[left]<=n[m]{
		if n[left]<=t && t<n[m]{
	    right = m - 1
		}else{
        left = m + 1
		}
		
	}else {
      if n[m]<t && t<=n[right]{
	   left = m + 1
	  }else{
    right = m - 1
	  }
	}
}

return -1
}




