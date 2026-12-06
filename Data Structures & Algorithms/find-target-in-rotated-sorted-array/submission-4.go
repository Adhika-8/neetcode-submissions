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
	    right --
		}else{
        left ++
		}
		
	}else {
      if n[m]<t && t<=n[right]{
	   left ++
	  }else{
    right --
	  }
	}
}

return -1
}




