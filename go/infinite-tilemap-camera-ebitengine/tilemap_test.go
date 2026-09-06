package main

import (
	"math"
	"testing"
)

func TestWrap(t *testing.T) {
	for v, want := range map[int]int{0: 0, 7: 7, 8: 0, -1: 7, -8: 0, -9: 7} {
		if got := wrap(v, 8); got != want {
			t.Errorf("wrap(%d, 8) = %d, want %d", v, got, want)
		}
	}
	if minus := -1; minus%8 != -1 {
		t.Error("the % of Go should keep the sign")
	}
}

// The visible cells must cover the whole view, wherever the camera is.
func TestVisibleCellsCoverTheView(t *testing.T) {
	const length, size = 320, 16
	for start := -100.0; start < 100; start += 0.25 {
		first, last := visibleCells(start, length, size)
		if float64(first*size) > start || float64((last+1)*size) < start+length {
			t.Fatalf("camera at %v: cells %d to %d leave a gap", start, first, last)
		}
		if last-first > length/size {
			t.Fatalf("camera at %v: %d cells are too many", start, last-first+1)
		}
	}
}

// int() cuts towards zero, so left of the origin it starts one cell too late.
func TestTruncationLeavesAGap(t *testing.T) {
	start := -8.0
	if first := int(start / 16); first != 0 {
		t.Fatalf("first cell %d", first)
	}
	if first := int(math.Floor(start / 16)); first != -1 {
		t.Fatalf("first cell %d", first)
	}
}
