package sandbox

// SumFirst returns the sum of the first n values of xs.
// n is clamped to [0, len(xs)]: n <= 0 returns 0, n > len(xs) sums all of xs.
func SumFirst(xs []int, n int) int {
	return Sum(xs[:Clamp(n, 0, len(xs))])
}
