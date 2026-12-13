func isPalindrome(s string) bool {
i := 0
j := len(s)-1

for i < j {
	for i<j && !unicode.IsDigit(rune(s[j])) && !unicode.IsLetter(rune(s[j])){
		j-=1
	}
	for i< j && !unicode.IsDigit(rune(s[i])) && !unicode.IsLetter(rune(s[i])){
		i+=1
	}
	if unicode.ToLower(rune(s[i])) != unicode.ToLower(rune(s[j])) {
		return false
	} else {
		i+=1
		j-=1
	}
}
return true
}    
