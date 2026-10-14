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

func BenchmarkMove_DenseArrays(b *testing.B) {
	w := NewDenseWorld(N)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		MoveDense(w)
	}
	b.StopTimer()
	sink = w.Positions[0].X
}

// ── Correctness: the three approaches must agree ─────────────

func TestApproachesAgree(t *testing.T) {
	const n = 100
	slice := NewSliceWorld(n)
	mp := NewMapWorld(n)
	dense := NewDenseWorld(n)

	for i := 0; i < 10; i++ {
		MoveSlice(slice)
		MoveMap(mp)
		MoveDense(dense)
	}

	var slicePos *Position
	for _, c := range slice[7].Components {
		if p, ok := c.(*Position); ok {
			slicePos = p
		}
	}
	mapPos := mp[7].Components[KindPosition].(*Position)
	densePos := dense.Positions[7]

	if *slicePos != *mapPos || *mapPos != densePos {
		t.Fatalf("mismatch: slice=%v map=%v dense=%v", *slicePos, *mapPos, densePos)
	}
	if densePos.X != float64(7)+10 {
		t.Fatalf("unexpected X: %v", densePos.X)
	}
}
