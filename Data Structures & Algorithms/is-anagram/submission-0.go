func isAnagram(s string, t string) bool {
if len(s) != len(t) {
	return false
}
mp1 := make(map[rune]int)
mp2 := make(map[rune]int)

for _, char := range s {
	mp1[char]++
}

for _, char := range t {
	mp2[char]++
}

for key, val1 := range mp1 {
	if val2, exists := mp2[key]; !(exists && val1 == val2) {
		return false
	}
}
return true

}
