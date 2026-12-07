package sandbox

import "testing"

func TestSumFirst(t *testing.T) {
	cases := []struct {
		name string
		xs   []int
		n    int
		want int
	}{
		{"nil slice", nil, 3, 0},
		{"empty slice n zero", []int{}, 0, 0},
		{"negative n", []int{1, 2, 3}, -1, 0},
		{"n zero", []int{1, 2, 3}, 0, 0},
		{"n in range", []int{1, 2, 3}, 2, 3},
		{"n equals len", []int{1, 2, 3}, 3, 6},
		{"n beyond len", []int{1, 2, 3}, 10, 6},
	}
	for _, c := range cases {
		if got := SumFirst(c.xs, c.n); got != c.want {
			t.Errorf("%s: SumFirst(%v, %d) = %d, want %d", c.name, c.xs, c.n, got, c.want)
		}
	}
}
