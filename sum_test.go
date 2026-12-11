package sandbox

import "testing"

func TestSumFirst(t *testing.T) {
	tests := []struct {
		name string
		xs   []int
		n    int
		want int
	}{
		{"zero of non-empty", []int{1, 2, 3}, 0, 0},
		{"proper prefix", []int{1, 2, 3}, 2, 3},
		{"whole slice", []int{1, 2, 3}, 3, 6},
		{"empty slice", []int{}, 0, 0},
		{"nil slice", nil, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SumFirst(tt.xs, tt.n); got != tt.want {
				t.Errorf("SumFirst(%v, %d) = %d, want %d", tt.xs, tt.n, got, tt.want)
			}
		})
	}
}

func TestSumFirstPanicsOutOfRange(t *testing.T) {
	tests := []struct {
		name string
		xs   []int
		n    int
	}{
		{"negative count", []int{1, 2, 3}, -1},
		{"count above length", []int{1, 2, 3}, 4},
		{"negative count on nil", nil, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("SumFirst(%v, %d) did not panic", tt.xs, tt.n)
				}
			}()
			SumFirst(tt.xs, tt.n)
		})
	}
}
