package ecsbench

import (
	"fmt"
	"runtime"
	"testing"
)

var sizes = []int{1_000, 10_000, 100_000, 1_000_000}

func BenchmarkSweep(b *testing.B) {
	for _, n := range sizes {
		b.Run(fmt.Sprintf("InterfaceSlice/%d", n), func(b *testing.B) {
			es := NewSliceWorld(n)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				MoveSlice(es)
			}
		})
		b.Run(fmt.Sprintf("Map/%d", n), func(b *testing.B) {
			es := NewMapWorld(n)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				MoveMap(es)
			}
		})
		b.Run(fmt.Sprintf("DenseArrays/%d", n), func(b *testing.B) {
			w := NewDenseWorld(n)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				MoveDense(w)
			}
		})
	}
}

// TestHeapFootprint reports how much live heap each layout needs for the same
// number of entities. Run with: go test -run TestHeapFootprint -v
func TestHeapFootprint(t *testing.T) {
	const n = 100_000

	measure := func(name string, build func() any) {
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)

		world := build()

		runtime.GC()
		runtime.ReadMemStats(&after)

		used := after.HeapAlloc - before.HeapAlloc
		t.Logf("%-16s %8.2f MB  (%5.1f bytes/entity)  objects: %d",
			name,
			float64(used)/(1024*1024),
			float64(used)/float64(n),
			after.HeapObjects-before.HeapObjects,
		)
		runtime.KeepAlive(world)
	}

	measure("InterfaceSlice", func() any { return NewSliceWorld(n) })
	measure("Map", func() any { return NewMapWorld(n) })
	measure("DenseArrays", func() any { return NewDenseWorld(n) })
}
