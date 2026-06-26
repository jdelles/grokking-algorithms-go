package selectionsort

import (
	"slices"
	"testing"
)

var sortTests = []struct {
	name  string
	input []int
	want  []int
}{
	{
		name:  "empty list",
		input: []int{},
		want:  []int{},
	},
	{
		name:  "already sorted list",
		input: []int{1, 2, 3},
		want:  []int{1, 2, 3},
	},
	{
		name:  "reverse list",
		input: []int{3, 2, 1},
		want:  []int{1, 2, 3},
	},
	{
		name:  "single element",
		input: []int{1},
		want:  []int{1},
	},
	{
		name:  "all duplicates",
		input: []int{1, 1, 1, 1},
		want:  []int{1, 1, 1, 1},
	},
	{
		name:  "mixed unsorted",
		input: []int{5, 1, 2, 6, 4, 3, 12},
		want:  []int{1, 2, 3, 4, 5, 6, 12},
	},
	{
		name:  "negatives",
		input: []int{-5, -1, -2, -6, -4, -3, -12},
		want:  []int{-12, -6, -5, -4, -3, -2, -1},
	},
}

func TestSelectionSort(t *testing.T) {
	for _, tc := range sortTests {
		t.Run(tc.name, func(t *testing.T) {
			got := selectionSort(tc.input)
			if !slices.Equal(got, tc.want) {
				t.Errorf("selectionSort(%v) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

func TestSelectionSortInPlace(t *testing.T) {
	for _, tc := range sortTests {
		t.Run(tc.name, func(t *testing.T) {
			// copy tc.in so we don't mutate the shared table!
			in := append([]int(nil), tc.input...)
			selectionSortInPlace(in)
			if !slices.Equal(in, tc.want) {
				t.Errorf("selectionSort(%v) = %v, want %v", tc.input, in, tc.want)
			}
		})
	}
}
