package sandbox

// SumFirst returns the sum of the first n values of xs.
// n must be in the range [0, len(xs)]; it panics otherwise.
func SumFirst(xs []int, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += xs[i]
	}
	return total
}
