type Solution struct {

}

func (s *Solution) Encode(strs []string) string {
var encoded strings.Builder
for _,str:=range strs{
	encoded.WriteString(fmt.Sprintf("%d#%s",len(str),str))

}
	return encoded.String()

}

func (s *Solution) Decode(str string) []string {
  var result []string
   i := 0
 for i < len(str) {
	 j := i
        for str[j] != '#' {
            j++
        }
		   length, _ := strconv.Atoi(str[i:j])
		    start := j + 1
       end := start + length
        result = append(result, str[start:end])
		    i = end
 }
   return result
}

