package util

// Abs 返回整数的绝对值。注意:最小值(如 math.MinInt64)会溢出,结果仍为负。
func Abs[T ~int | ~int32 | ~int64](n T) T {
	if n < 0 {
		return -n
	}
	return n
}
