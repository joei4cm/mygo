package main

import (
	"slices"
	"testing"
)

func TestMedian(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   []uint64
		want uint64
	}{
		{"one", []uint64{7}, 7},
		{"odd", []uint64{9, 1, 4}, 4},
		{"even", []uint64{9, 2, 5, 1}, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := slices.Clone(tc.in)
			if got := median(tc.in); got != tc.want {
				t.Errorf("median(%v) = %d, want %d", tc.in, got, tc.want)
			}
			if !slices.Equal(tc.in, original) {
				t.Errorf("median modified its input: got %v, want %v", tc.in, original)
			}
		})
	}
}
