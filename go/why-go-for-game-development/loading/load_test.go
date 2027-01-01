package main

import (
	"runtime"
	"testing"
)

// megabytes is the memory in use after a full garbage collection.
func megabytes() float64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.HeapAlloc) / 1024 / 1024
}

// What sendTiles does with the list, without the graphics card.
func TestTilesThatAreGoneLeaveTheMemory(t *testing.T) {
	for _, clear := range []bool{false, true} {
		before := megabytes()
		waiting, err := loadLevel("level.png")
		if err != nil {
			t.Fatal(err)
		}
		loaded := megabytes()
		for len(waiting) > 0 {
			if clear {
				waiting[0] = Tile{}
			}
			waiting = waiting[1:]
		}
		after := megabytes()
		runtime.KeepAlive(waiting)
		t.Logf("clear %v: %.1f MB before, %.1f loaded, %.1f when the list is empty", clear, before, loaded, after)
		if kept := after - before; clear && kept > 1 {
			t.Errorf("%.1f MB are still in memory", kept)
		}
	}
}
