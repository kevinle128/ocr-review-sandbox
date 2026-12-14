package sandbox

import "testing"

func TestSumFirst(t *testing.T) {
	tests := []struct {
		name string
		xs   []int
		n    int
		want int
	}{
		{"nil", nil, 0, 0},
		{"nil positive n", nil, 3, 0},
		{"empty", []int{}, 0, 0},
		{"negative n", []int{1, 2, 3}, -1, 0},
		{"zero n", []int{1, 2, 3}, 0, 0},
		{"partial", []int{1, 2, 3}, 2, 3},
		{"all", []int{1, 2, 3}, 3, 6},
		{"n beyond len", []int{1, 2, 3}, 10, 6},
		{"negative values", []int{-4, 2, -1}, 2, -2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SumFirst(tt.xs, tt.n); got != tt.want {
				t.Errorf("SumFirst(%v, %d) = %d, want %d", tt.xs, tt.n, got, tt.want)
			}
		})
	}
}
