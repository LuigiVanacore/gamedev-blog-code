package main

import (
	"fmt"
	"slices"
	"testing"
)

const crowd = 1_000

func newCrowd() []*Enemy {
	enemies := make([]*Enemy, crowd)
	for i := range enemies {
		enemies[i] = &Enemy{ID: i, Health: 300 + i, X: float64(i * 37 % 640), Y: float64(i * 61 % 360)}
	}
	return enemies
}

var letters int

func drawText(s string)  { letters += len(s) }
func drawBytes(b []byte) { letters += len(b) }

// BenchmarkSources runs every pair. Read the columns B/op and allocs/op:
// one operation is one frame with 1,000 enemies.
func BenchmarkSources(b *testing.B) {
	enemies := newCrowd()
	var list []*Enemy
	cells := map[Cell][]*Enemy{}
	var events []Event
	var damage []Damage
	var buffer []byte

	for _, c := range []struct {
		name  string
		frame func()
	}{
		{"list/new", func() { list = visible(enemies, 640) }},
		{"list/reused", func() { list = visibleInto(list[:0], enemies, 640) }},
		{"grid/new", func() { cells = grid(enemies) }},
		{"grid/reused", func() { gridInto(cells, enemies) }},
		{"events/interface", func() { events = hitAll(events[:0], enemies) }},
		{"events/struct", func() { damage = hitAllTyped(damage[:0], enemies) }},
		{"text/Sprintf", func() { labels(enemies, drawText) }},
		{"text/buffer", func() { buffer = labelsInto(buffer, enemies, drawBytes) }},
		{"sort/copy", func() { list = sorted(enemies) }},
		{"sort/in-place", func() { sortInPlace(enemies) }},
	} {
		c.frame() // the first frame may fill the lists
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				c.frame()
			}
		})
	}
}

// The reused versions must give the same answers as the others.
func TestSameResults(t *testing.T) {
	enemies := newCrowd()
	if !slices.Equal(visible(enemies, 300), visibleInto(nil, enemies, 300)) {
		t.Error("the two lists are different")
	}
	reused := grid(enemies[:500])
	gridInto(reused, enemies)
	for cell, list := range grid(enemies) {
		if !slices.Equal(list, reused[cell]) {
			t.Errorf("cell %v is different", cell)
		}
	}
	var texts []string
	labels(enemies, func(s string) { texts = append(texts, s) })
	i := 0
	labelsInto(nil, enemies, func(b []byte) {
		if string(b) != texts[i] {
			t.Errorf("%q instead of %q", b, texts[i])
		}
		i++
	})
}

// No garbage once the lists are full: a test that keeps it so.
func TestReusedListsMakeNoGarbage(t *testing.T) {
	enemies := newCrowd()
	list := visibleInto(nil, enemies, 640)
	allocs := testing.AllocsPerRun(100, func() {
		list = visibleInto(list[:0], enemies, 640)
	})
	if allocs != 0 {
		t.Errorf("%v allocations in each frame, want 0", allocs)
	}
}

// The size of the garbage is known here: the meter must find it.
func TestGarbageMeter(t *testing.T) {
	var meter GarbageMeter
	for range 120 {
		update(1000) // 1,000 values of 16 bytes and a list of 8 KB: 24,192 bytes
		meter.Frame()
	}
	var kilobytes float64
	var objects int
	if _, err := fmt.Sscanf(meter.Text, "%f KB and %d objects", &kilobytes, &objects); err != nil {
		t.Fatal(err)
	}
	if kilobytes < 23 || kilobytes > 25 || objects < 1000 || objects > 1005 {
		t.Error(meter.Text)
	}
}
