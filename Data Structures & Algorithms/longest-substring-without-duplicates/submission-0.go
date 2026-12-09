func lengthOfLongestSubstring(s string) int {

	charMap :=make(map[byte]bool)
	left:=0
	maxLen:=0

	for right:=0; right <len(s);right ++ {

      for charMap[s[right]]{
       delete(charMap,s[left])
	   left++
	  }
	  charMap[s[right]]=true

      currentLen := right -left+1 
	 
	  if currentLen >maxLen {

		maxLen =currentLen
	  } 


	}
	return maxLen

	
}

