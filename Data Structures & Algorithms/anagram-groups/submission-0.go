func groupAnagrams(strs []string) [][]string {

m:=make(map[string][]string)
result:=make([][]string,0,len(m))

	if len(strs)!=0{

for _,str:=range strs{
	char:=strings.Split(str,"")
	sort.Strings(char)
	key:=strings.Join(char,"")
	m[key]=append(m[key],str)
}
for _,group:=range m{
	result=append(result,group)
}
	}
return result

}
