package binarysearch

import "testing"

func TestBinarySearch(t *testing.T) {
	tests := []struct {
		name    string
		list    []int
		target  int
		wantIdx int
		wantOk  bool
	}{
		{
			name:    "target middle",
			list:    []int{1, 3, 5, 7, 9},
			target:  5,
			wantIdx: 2,
			wantOk:  true,
		},
		{
			name:    "target first",
			list:    []int{1, 3, 5, 7, 9},
			target:  1,
			wantIdx: 0,
			wantOk:  true,
		},
		{
			name:    "target last",
			list:    []int{1, 3, 5, 7, 9},
			target:  9,
			wantIdx: 4,
			wantOk:  true,
		},
		{
			name:    "target not found",
			list:    []int{1, 3, 5, 7, 9},
			target:  6,
			wantIdx: 0,
			wantOk:  false,
		},
		{
			name:    "target below range",
			list:    []int{1, 3, 5, 7, 9},
			target:  0,
			wantIdx: 0,
			wantOk:  false,
		},
		{
			name:    "target above range",
			list:    []int{1, 3, 5, 7, 9},
			target:  10,
			wantIdx: 0,
			wantOk:  false,
		},
		{
			name:    "empty list",
			list:    []int{},
			target:  5,
			wantIdx: 0,
			wantOk:  false,
		},
		{
			name:    "single element list found",
			list:    []int{5},
			target:  5,
			wantIdx: 0,
			wantOk:  true,
		},
		{
			name:    "single element list not found",
			list:    []int{5},
			target:  3,
			wantIdx: 0,
			wantOk:  false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotIdx, gotOk := binarySearch(tc.list, tc.target)
			if gotIdx != tc.wantIdx || gotOk != tc.wantOk {
				t.Errorf("binarySearch(%v, %d) = (%d, %v), want (%d, %v)", tc.list, tc.target, gotIdx, gotOk, tc.wantIdx, tc.wantOk)
			}
		})
	}
}
