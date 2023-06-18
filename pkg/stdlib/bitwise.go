package stdlib

func BitAnd(a, b int64) int64 { return a & b }
func BitOr(a, b int64) int64  { return a | b }
func BitXor(a, b int64) int64 { return a ^ b }
func BitNot(a int64) int64    { return ^a }
func BitShiftLeft(a int64, n int) int64  { return a << uint(n) }
func BitShiftRight(a int64, n int) int64 { return a >> uint(n) }

func PopCount(n int64) int {
	count := 0
	un := uint64(n)
	for un != 0 {
		count += int(un & 1)
		un >>= 1
	}
	return count
}

func LeadingZeros(n int64) int {
	if n == 0 {
		return 64
	}
	count := 0
	un := uint64(n)
	for i := 63; i >= 0; i-- {
		if un&(1<<uint(i)) != 0 {
			break
		}
		count++
	}
	return count
}

func TrailingZeros(n int64) int {
	if n == 0 {
		return 64
	}
	count := 0
	un := uint64(n)
	for un&1 == 0 {
		count++
		un >>= 1
	}
	return count
}

func IsPowerOfTwo(n int64) bool {
	return n > 0 && (n&(n-1)) == 0
}

func NextPowerOfTwo(n int64) int64 {
	if n <= 1 {
		return 1
	}
	n--
	n |= n >> 1
	n |= n >> 2
	n |= n >> 4
	n |= n >> 8
	n |= n >> 16
	n |= n >> 32
	return n + 1
}

func RotateLeft(val int64, n int) int64 {
	uval := uint64(val)
	n = n % 64
	return int64((uval << uint(n)) | (uval >> uint(64-n)))
}

func RotateRight(val int64, n int) int64 {
	return RotateLeft(val, 64-n)
}