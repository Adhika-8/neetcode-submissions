func isValid(str string) bool {
stack := []rune{}
bracketMap := map[rune]rune{
'}': '{',
']': '[',
')': '(',
}
for _, v := range str {
if isOpening(v) {
stack = append(stack, v)
} else if isClosing(v) {
if len(stack) == 0 || stack[len(stack)-1] != bracketMap[v] {
return false
}
stack = stack[:len(stack)-1]
}
}
return len(stack) == 0
}
func isOpening(s rune) bool {
return s == '{' || s == '[' || s == '('
}
func isClosing(s rune) bool {
return s == '}' || s == ']' || s == ')'
}
