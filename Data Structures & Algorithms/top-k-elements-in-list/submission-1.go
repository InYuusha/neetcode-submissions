import (
	"slices"
	"cmp"
)
type KeyValue struct {
	Num int
	Freq int
}
func topKFrequent(nums []int, k int) []int {
	mp := make(map[int]int)
	
	for i := 0; i < len(nums); i++ {
		mp[nums[i]]++
	}

	arr := make([]KeyValue,0, len(mp))
	for key, val := range mp{
		arr = append(arr, KeyValue{Num: key, Freq: val})
	}

	slices.SortFunc(arr, func(a, b KeyValue) int {
		return cmp.Compare(b.Freq, a.Freq)
	})

	resp := make([]int, 0, k)
	for i := 0; i < k; i++ {
		resp = append(resp, arr[i].Num)
	}
	return resp;

}
