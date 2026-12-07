package collections

import (
	"slices"
	"testing"
)

func TestRotateLeft(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		k    int
		want []int
	}{
		{"normal", []int{1, 2, 3, 4, 5}, 2, []int{3, 4, 5, 1, 2}},
		{"zero", []int{1, 2, 3}, 0, []int{1, 2, 3}},
		{"k equals length", []int{1, 2, 3}, 3, []int{1, 2, 3}},
		{"k larger than length", []int{1, 2, 3}, 4, []int{2, 3, 1}},
		{"negative k", []int{1, 2, 3, 4}, -1, []int{4, 1, 2, 3}},
		{"single element", []int{7}, 5, []int{7}},
		{"empty", []int{}, 3, []int{}},
		{"nil", nil, 1, []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RotateLeft(tt.in, tt.k)
			if !slices.Equal(got, tt.want) {
				t.Errorf("RotateLeft(%v, %d) = %v, want %v", tt.in, tt.k, got, tt.want)
			}
		})
	}
}

func TestRotateLeftDoesNotChangeInput(t *testing.T) {
	in := []int{1, 2, 3, 4}
	got := RotateLeft(in, 1)
	got[0] = 99

	if !slices.Equal(in, []int{1, 2, 3, 4}) {
		t.Errorf("input was modified: %v", in)
	}
}

func TestUnique(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{"normal", []string{"a", "b", "a", "c", "b"}, []string{"a", "b", "c"}},
		{"no duplicates", []string{"x", "y"}, []string{"x", "y"}},
		{"all same", []string{"a", "a", "a"}, []string{"a"}},
		{"case sensitive", []string{"Go", "go"}, []string{"Go", "go"}},
		{"empty", []string{}, []string{}},
		{"nil", nil, []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Unique(tt.in)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Unique(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
