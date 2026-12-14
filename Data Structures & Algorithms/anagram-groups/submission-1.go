// func groupAnagrams(strs []string) [][]string {

// 	mp := make(map[[26]int][]string)
// 	res := [][]string{}
// 	for _, str := range strs {
// 		arr := [26]int{}
// 		for _, ch := range str {
// 			arr[ch - 'a']++
// 		}
// 		mp[arr] = append(mp[arr], str)
// 	}
// 	for _, v := range mp {
// 		res = append(res, v)
// 	}
// 	return res
// }


func groupAnagrams(strs []string) [][]string {
	mp := make(map[string][]string)
	res := [][]string{}
	for _, str := range strs {
		arr := []byte(str)
		slices.Sort(arr)
		sortedStr := string(arr)

		mp[sortedStr] = append(mp[sortedStr], str)
	}

	for _, v := range mp {
		res = append(res, v)
	}
	return res
}