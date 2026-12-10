func characterReplacement(s string, k int) int {

	left := 0
	maxLen:=0
	maxFreq:=0
	tempMap:=make(map[byte]int)

	for right :=0;right <len(s);right++ {

		tempMap[s[right]]++

		if tempMap[s[right]]>maxFreq{

			maxFreq = tempMap[s[right]]
		}

		for (right-left+1)-maxFreq >k{
			tempMap[s[left]] --
			left++

		}
		if (right -left+1)>maxLen {

			maxLen =right -left+1
		}


	}

	return maxLen

}
