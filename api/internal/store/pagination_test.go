package store

import (
	"slices"
	"testing"
)

func TestSplitPage(t *testing.T) {
	for _, tc := range []struct {
		name     string
		rows     []int
		wantPage []int
		wantMore bool
	}{
		{"empty", nil, nil, false},
		{"exactly full", []int{1, 2}, []int{1, 2}, false},
		{"one extra", []int{1, 2, 3}, []int{1, 2}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page, more := splitPage(tc.rows, 2)
			if !slices.Equal(page, tc.wantPage) || more != tc.wantMore {
				t.Errorf("splitPage(%v, 2) = %v, %t, want %v, %t", tc.rows, page, more, tc.wantPage, tc.wantMore)
			}
		})
	}
}
