package sandbox

// SumFirst returns the sum of the first n values of xs.
// n is clamped to [0, len(xs)].
func SumFirst(xs []int, n int) int {
	return Sum(xs[:Clamp(n, 0, len(xs))])
}
