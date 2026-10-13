package ecsbench

import "testing"

const N = 10000

var sink float64

func BenchmarkMove_InterfaceSlice(b *testing.B) {
	es := NewSliceWorld(N)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		MoveSlice(es)
	}
	b.StopTimer()
	for _, c := range es[0].Components {
		if p, ok := c.(*Position); ok {
			sink = p.X
		}
	}
}

func BenchmarkMove_Map(b *testing.B) {
	es := NewMapWorld(N)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		MoveMap(es)
	}
	b.StopTimer()
	sink = es[0].Components[KindPosition].(*Position).X
}
