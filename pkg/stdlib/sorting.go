package stdlib

func QuickSort(arr []int64) []int64 {
	cp := make([]int64, len(arr))
	copy(cp, arr)
	quickSortHelper(cp, 0, len(cp)-1)
	return cp
}

func quickSortHelper(arr []int64, low, high int) {
	if low >= high {
		return
	}
	pivot := arr[high]
	i := low
	for j := low; j < high; j++ {
		if arr[j] <= pivot {
			arr[i], arr[j] = arr[j], arr[i]
			i++
		}
	}
	arr[i], arr[high] = arr[high], arr[i]
	quickSortHelper(arr, low, i-1)
	quickSortHelper(arr, i+1, high)
}

func MergeSort(arr []int64) []int64 {
	if len(arr) <= 1 {
		cp := make([]int64, len(arr))
		copy(cp, arr)
		return cp
	}
	mid := len(arr) / 2
	left := MergeSort(arr[:mid])
	right := MergeSort(arr[mid:])
	return mergeSorted(left, right)
}

func mergeSorted(a, b []int64) []int64 {
	result := make([]int64, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

func InsertionSort(arr []int64) []int64 {
	cp := make([]int64, len(arr))
	copy(cp, arr)
	for i := 1; i < len(cp); i++ {
		key := cp[i]
		j := i - 1
		for j >= 0 && cp[j] > key {
			cp[j+1] = cp[j]
			j--
		}
		cp[j+1] = key
	}
	return cp
}

func IsSorted(arr []int64) bool {
	for i := 1; i < len(arr); i++ {
		if arr[i] < arr[i-1] {
			return false
		}
	}
	return true
}

func SelectionSort(arr []int64) []int64 {
	cp := make([]int64, len(arr))
	copy(cp, arr)
	for i := 0; i < len(cp)-1; i++ {
		minIdx := i
		for j := i + 1; j < len(cp); j++ {
			if cp[j] < cp[minIdx] {
				minIdx = j
			}
		}
		cp[i], cp[minIdx] = cp[minIdx], cp[i]
	}
	return cp
}

func BubbleSort(arr []int64) []int64 {
	cp := make([]int64, len(arr))
	copy(cp, arr)
	n := len(cp)
	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-i-1; j++ {
			if cp[j] > cp[j+1] {
				cp[j], cp[j+1] = cp[j+1], cp[j]
				swapped = true
			}
		}
		if !swapped {
			break
		}
	}
	return cp
}