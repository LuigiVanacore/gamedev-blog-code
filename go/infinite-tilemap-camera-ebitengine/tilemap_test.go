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

func TestSameCellSameTile(t *testing.T) {
	m := &Tilemap{pattern: groundPattern}
	count, extra := 0, 0
	for row := -500; row < 500; row++ {
		for col := -500; col < 500; col++ {
			tile := m.tileAt(col, row)
			if tile != m.tileAt(col, row) {
				t.Fatal("a cell changed tile")
			}
			count++
			if tile == flowers {
				extra++
			}
		}
	}
	t.Logf("flowers on %d of %d cells", extra, count)
}

func TestCameraRoundTrip(t *testing.T) {
	cam := Camera{X: -37.6, Y: 12.3, Width: 320, Height: 240}
	x, y := cam.ToWorld(100, 50)
	if sx, sy := cam.ToScreen(x, y); sx != 100 || sy != 50 {
		t.Fatalf("back to %v, %v", sx, sy)
	}
}

// One second of following gives the same place at 30, 60 and 120 ticks.
func TestFollowDoesNotDependOnTPS(t *testing.T) {
	var want float64
	for i, tps := range []int{30, 60, 120} {
		cam := Camera{Width: 320, Height: 240}
		for range tps {
			cam.Follow(500, 500, cameraSharpness, 1/float64(tps))
		}
		if i == 0 {
			want = cam.X
		} else if math.Abs(cam.X-want) > 1e-6 {
			t.Fatalf("%d TPS: %v, want %v", tps, cam.X, want)
		}
	}
}
