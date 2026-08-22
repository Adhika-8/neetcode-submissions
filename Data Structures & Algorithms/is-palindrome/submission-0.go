func isPalindrome(s string) bool {
 
    s = strings.ToLower(s) 
    
    left := 0
    right := len(s) - 1

    for left < right {

        for left < right && !alphaNumeric(s[left]) {
            left++
        }
        for left < right && !alphaNumeric(s[right]) {
            right--
        }
        
        if s[left] != s[right] {
            return false
        }
        left++
        right--
    }
    return true
}

func alphaNumeric(b byte) bool {

    if (b >= 'a' && b <= 'z') ||
        (b >= '0' && b <= '9') ||
        (b >= 'A' && b <= 'Z') {
        return true
    }
    return false
}