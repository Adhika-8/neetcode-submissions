func isAnagram(s string, t string) bool {

    temp:=make(map[rune]int)
 if (len(s) == 0 && len(t) == 0){
  return true
 }
  if  (len(s) != len(t)) {
	return false
  }
		
	
	for _,v:=range s{
		temp[v]++
	}
	for _,v:=range t{
	temp[v]--
	if temp[v]<0{
		return false
	
	}

	}
		return true
}
