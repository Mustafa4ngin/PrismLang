package stdlib

import "testing"

func isSortedSlice(arr []int64) bool {
	for i := 1; i < len(arr); i++ {
		if arr[i] < arr[i-1] { return false }
	}
	return true
}

func TestQuickSort(t *testing.T) {
	tests := [][]int64{
		{5, 3, 8, 1, 9, 2, 7, 4, 6},
		{1}, {}, {2, 1}, {1, 2, 3}, {3, 2, 1},
		{5, 5, 5, 5}, {-3, -1, -2, 0, 1},
	}
	for _, tt := range tests {
		result := QuickSort(tt)
		if !isSortedSlice(result) { t.Errorf("QuickSort(%v) = %v", tt, result) }
		if len(result) != len(tt) { t.Error("length mismatch") }
	}
}

func TestMergeSort(t *testing.T) {
	tests := [][]int64{
		{5, 3, 8, 1, 9, 2}, {}, {1}, {2, 1},
	}
	for _, tt := range tests {
		result := MergeSort(tt)
		if !isSortedSlice(result) { t.Errorf("MergeSort(%v) = %v", tt, result) }
	}
}

func TestInsertionSort(t *testing.T) {
	result := InsertionSort([]int64{9, 7, 5, 3, 1})
	if !isSortedSlice(result) { t.Error("not sorted") }
}

func TestSelectionSort(t *testing.T) {
	result := SelectionSort([]int64{4, 2, 7, 1, 3})
	if !isSortedSlice(result) { t.Error("not sorted") }
}

func TestBubbleSort(t *testing.T) {
	result := BubbleSort([]int64{3, 1, 4, 1, 5, 9})
	if !isSortedSlice(result) { t.Error("not sorted") }
}

func TestIsSorted(t *testing.T) {
	if !IsSorted([]int64{1, 2, 3, 4, 5}) { t.Error("should be sorted") }
	if IsSorted([]int64{5, 3, 1}) { t.Error("should not be sorted") }
	if !IsSorted([]int64{}) { t.Error("empty should be sorted") }
	if !IsSorted([]int64{1}) { t.Error("single should be sorted") }
}

func TestSortPreservesOriginal(t *testing.T) {
	orig := []int64{5, 3, 1}
	QuickSort(orig)
	if orig[0] != 5 { t.Error("QuickSort should not modify original") }
	MergeSort(orig)
	if orig[0] != 5 { t.Error("MergeSort should not modify original") }
}