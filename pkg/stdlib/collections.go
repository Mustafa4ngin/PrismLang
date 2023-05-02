package stdlib

import "sort"

func IntSliceSum(arr []int64) int64 {
	sum := int64(0)
	for _, v := range arr { sum += v }
	return sum
}

func IntSliceProduct(arr []int64) int64 {
	if len(arr) == 0 { return 0 }
	prod := int64(1)
	for _, v := range arr { prod *= v }
	return prod
}

func IntSliceMax(arr []int64) (int64, bool) {
	if len(arr) == 0 { return 0, false }
	m := arr[0]
	for _, v := range arr[1:] {
		if v > m { m = v }
	}
	return m, true
}

func IntSliceMin(arr []int64) (int64, bool) {
	if len(arr) == 0 { return 0, false }
	m := arr[0]
	for _, v := range arr[1:] {
		if v < m { m = v }
	}
	return m, true
}

func IntSliceSort(arr []int64) []int64 {
	cp := make([]int64, len(arr))
	copy(cp, arr)
	sort.Slice(cp, func(i, j int) bool { return cp[i] < cp[j] })
	return cp
}

func IntSliceReverse(arr []int64) []int64 {
	cp := make([]int64, len(arr))
	for i, v := range arr { cp[len(arr)-1-i] = v }
	return cp
}

func IntSliceUnique(arr []int64) []int64 {
	seen := make(map[int64]bool)
	result := make([]int64, 0)
	for _, v := range arr {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

func IntSliceContains(arr []int64, val int64) bool {
	for _, v := range arr {
		if v == val { return true }
	}
	return false
}

func IntSliceIndexOf(arr []int64, val int64) int {
	for i, v := range arr {
		if v == val { return i }
	}
	return -1
}

func IntSliceCount(arr []int64, val int64) int {
	count := 0
	for _, v := range arr {
		if v == val { count++ }
	}
	return count
}

func IntSliceFilter(arr []int64, pred func(int64) bool) []int64 {
	result := make([]int64, 0)
	for _, v := range arr {
		if pred(v) { result = append(result, v) }
	}
	return result
}

func IntSliceMap(arr []int64, f func(int64) int64) []int64 {
	result := make([]int64, len(arr))
	for i, v := range arr { result[i] = f(v) }
	return result
}

func IntSliceReduce(arr []int64, init int64, f func(int64, int64) int64) int64 {
	acc := init
	for _, v := range arr { acc = f(acc, v) }
	return acc
}

func IntSliceFlatten(nested [][]int64) []int64 {
	result := make([]int64, 0)
	for _, inner := range nested {
		result = append(result, inner...)
	}
	return result
}

func IntSliceChunk(arr []int64, size int) [][]int64 {
	if size <= 0 { return nil }
	var chunks [][]int64
	for i := 0; i < len(arr); i += size {
		end := i + size
		if end > len(arr) { end = len(arr) }
		chunk := make([]int64, end-i)
		copy(chunk, arr[i:end])
		chunks = append(chunks, chunk)
	}
	return chunks
}

func IntSliceZip(a, b []int64) [][2]int64 {
	n := len(a)
	if len(b) < n { n = len(b) }
	result := make([][2]int64, n)
	for i := 0; i < n; i++ {
		result[i] = [2]int64{a[i], b[i]}
	}
	return result
}

func IntSliceRotate(arr []int64, k int) []int64 {
	if len(arr) == 0 { return arr }
	k = k % len(arr)
	if k < 0 { k += len(arr) }
	result := make([]int64, len(arr))
	for i, v := range arr {
		newIdx := (i + k) % len(arr)
		result[newIdx] = v
	}
	return result
}

func IntSliceBinarySearch(sorted []int64, target int64) int {
	lo, hi := 0, len(sorted)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if sorted[mid] == target { return mid }
		if sorted[mid] < target { lo = mid + 1 } else { hi = mid - 1 }
	}
	return -1
}

type StringSet struct {
	items map[string]struct{}
}

func NewStringSet() *StringSet {
	return &StringSet{items: make(map[string]struct{})}
}

func (s *StringSet) Add(val string)      { s.items[val] = struct{}{} }
func (s *StringSet) Remove(val string)   { delete(s.items, val) }
func (s *StringSet) Contains(val string) bool { _, ok := s.items[val]; return ok }
func (s *StringSet) Len() int            { return len(s.items) }

func (s *StringSet) ToSlice() []string {
	result := make([]string, 0, len(s.items))
	for k := range s.items { result = append(result, k) }
	return result
}

func (s *StringSet) Union(other *StringSet) *StringSet {
	result := NewStringSet()
	for k := range s.items { result.Add(k) }
	for k := range other.items { result.Add(k) }
	return result
}

func (s *StringSet) Intersection(other *StringSet) *StringSet {
	result := NewStringSet()
	for k := range s.items {
		if other.Contains(k) { result.Add(k) }
	}
	return result
}

func (s *StringSet) Difference(other *StringSet) *StringSet {
	result := NewStringSet()
	for k := range s.items {
		if !other.Contains(k) { result.Add(k) }
	}
	return result
}