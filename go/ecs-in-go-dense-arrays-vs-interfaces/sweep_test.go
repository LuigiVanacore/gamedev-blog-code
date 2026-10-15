package ecsbench

import (
	"fmt"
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
