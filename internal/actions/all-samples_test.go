package actions

import (
	"slices"
	"testing"
)

func TestEventProgress(t *testing.T) {
	for total, want := range map[int][]int{
		0:  nil,
		1:  {100},
		3:  {33, 66, 100},
		9:  {11, 22, 33, 44, 55, 66, 77, 88, 100},
		10: {10, 20, 30, 40, 50, 60, 70, 80, 90, 100},
		19: {10, 21, 31, 42, 52, 63, 73, 84, 94, 100},
	} {
		var got []int
		for written := 0; written <= total; written++ {
			if percent, report := eventProgress(written, total); report {
				got = append(got, percent)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%d events: got %v, want %v", total, got, want)
		}
	}
}
