package stdlib

import (
	"math/rand"
	"time"
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

func RandomFloat() float64 {
	return rng.Float64()
}

func RandomInt(max int64) int64 {
	if max <= 0 {
		return 0
	}
	return rng.Int63n(max)
}

func RandomRange(min, max int64) int64 {
	if min >= max {
		return min
	}
	return min + rng.Int63n(max-min)
}

func Shuffle(arr []int64) []int64 {
	cp := make([]int64, len(arr))
	copy(cp, arr)
	rng.Shuffle(len(cp), func(i, j int) {
		cp[i], cp[j] = cp[j], cp[i]
	})
	return cp
}

func Sample(arr []int64, n int) []int64 {
	if n >= len(arr) {
		cp := make([]int64, len(arr))
		copy(cp, arr)
		return cp
	}
	shuffled := Shuffle(arr)
	return shuffled[:n]
}

func Choice(arr []int64) (int64, bool) {
	if len(arr) == 0 {
		return 0, false
	}
	return arr[rng.Intn(len(arr))], true
}

func Seed(s int64) {
	rng = rand.New(rand.NewSource(s))
}

func RandomBool() bool {
	return rng.Intn(2) == 1
}

func RandomString(length int, charset string) string {
	if charset == "" {
		charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	}
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rng.Intn(len(charset))]
	}
	return string(b)
}