package stdlib

func Identity[T any](x T) T {
	return x
}

func Constant[T any](x T) func() T {
	return func() T { return x }
}

func Apply(f func(int64) int64, x int64) int64 {
	return f(x)
}

func Compose(f, g func(int64) int64) func(int64) int64 {
	return func(x int64) int64 {
		return f(g(x))
	}
}

func Pipe(x int64, fns ...func(int64) int64) int64 {
	result := x
	for _, f := range fns {
		result = f(result)
	}
	return result
}

func MapInts(arr []int64, f func(int64) int64) []int64 {
	result := make([]int64, len(arr))
	for i, v := range arr {
		result[i] = f(v)
	}
	return result
}

func FilterInts(arr []int64, pred func(int64) bool) []int64 {
	var result []int64
	for _, v := range arr {
		if pred(v) {
			result = append(result, v)
		}
	}
	return result
}

func ReduceInts(arr []int64, init int64, f func(int64, int64) int64) int64 {
	acc := init
	for _, v := range arr {
		acc = f(acc, v)
	}
	return acc
}

func ForEach(arr []int64, f func(int64)) {
	for _, v := range arr {
		f(v)
	}
}

func Any(arr []int64, pred func(int64) bool) bool {
	for _, v := range arr {
		if pred(v) {
			return true
		}
	}
	return false
}

func All(arr []int64, pred func(int64) bool) bool {
	for _, v := range arr {
		if !pred(v) {
			return false
		}
	}
	return true
}

func None(arr []int64, pred func(int64) bool) bool {
	return !Any(arr, pred)
}

func CountIf(arr []int64, pred func(int64) bool) int {
	n := 0
	for _, v := range arr {
		if pred(v) {
			n++
		}
	}
	return n
}

func Partition(arr []int64, pred func(int64) bool) ([]int64, []int64) {
	var trueArr, falseArr []int64
	for _, v := range arr {
		if pred(v) {
			trueArr = append(trueArr, v)
		} else {
			falseArr = append(falseArr, v)
		}
	}
	return trueArr, falseArr
}

func GroupBy(arr []int64, key func(int64) int64) map[int64][]int64 {
	result := make(map[int64][]int64)
	for _, v := range arr {
		k := key(v)
		result[k] = append(result[k], v)
	}
	return result
}