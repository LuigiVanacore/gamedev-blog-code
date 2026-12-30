package ecsbench

import (
	"fmt"
	"math/rand"
	"runtime"
	"testing"
)

// sink keeps the results: a result nobody reads may never be computed.
var sink int

var sizes = []int{1_000, 10_000, 100_000, 1_000_000}

func BenchmarkMove(b *testing.B) {
	for _, n := range sizes {
		b.Run(fmt.Sprintf("interfaces/%d", n), func(b *testing.B) {
			es := NewSliceWorld(n)
			for b.Loop() {
				MoveSlice(es)
			}
		})
		b.Run(fmt.Sprintf("shuffled/%d", n), func(b *testing.B) {
			es := NewSliceWorld(n)
			shuffleComponents(es)
			for b.Loop() {
				MoveSlice(es)
			}
		})
		b.Run(fmt.Sprintf("map/%d", n), func(b *testing.B) {
			es := NewMapWorld(n)
			for b.Loop() {
				MoveMap(es)
			}
		})
		b.Run(fmt.Sprintf("structs/%d", n), func(b *testing.B) {
			es := NewStructWorld(n)
			for b.Loop() {
				MoveStructs(es)
			}
		})
		b.Run(fmt.Sprintf("dense/%d", n), func(b *testing.B) {
			w := NewDenseWorld(n)
			for b.Loop() {
				MoveDense(w)
			}
		})
	}
}

// shuffleComponents gives every entity the components of another one. The work
// is the same, but the pointers no longer go through memory in order, as in a
// game that has been creating and removing entities for a while.
func shuffleComponents(es []EntitySlice) {
	r := rand.New(rand.NewSource(1))
	r.Shuffle(len(es), func(i, j int) {
		es[i].Components, es[j].Components = es[j].Components, es[i].Components
	})
}

// BenchmarkCountHurt reads one small component instead of two big ones.
func BenchmarkCountHurt(b *testing.B) {
	for _, n := range sizes {
		b.Run(fmt.Sprintf("structs/%d", n), func(b *testing.B) {
			es := NewStructWorld(n)
			for b.Loop() {
				sink = CountHurtStructs(es)
			}
		})
		b.Run(fmt.Sprintf("dense/%d", n), func(b *testing.B) {
			w := NewDenseWorld(n)
			for b.Loop() {
				sink = CountHurtDense(w)
			}
		})
	}
}

// ── Random access: one pass is 10,000 lookups ────────────────

const lookups = 10_000

func BenchmarkLookup(b *testing.B) {
	for _, n := range sizes {
		ids := make([]uint32, lookups)
		r := rand.New(rand.NewSource(42))
		for i := range ids {
			ids[i] = uint32(r.Intn(n))
		}
		b.Run(fmt.Sprintf("map/%d", n), func(b *testing.B) {
			index := make(map[uint32]int, n)
			for i := range n {
				index[uint32(i)] = i
			}
			for b.Loop() {
				sink = findAllMap(index, ids)
			}
		})
		b.Run(fmt.Sprintf("sparse/%d", n), func(b *testing.B) {
			var index SparseSet
			for i := range n {
				index.Add(uint32(i))
			}
			for b.Loop() {
				sink = findAllSparse(&index, ids)
			}
		})
	}
}

func findAllMap(index map[uint32]int, ids []uint32) int {
	total := 0
	for _, id := range ids {
		if i, ok := index[id]; ok {
			total += i
		}
	}
	return total
}

func findAllSparse(index *SparseSet, ids []uint32) int {
	total := 0
	for _, id := range ids {
		if i, ok := index.Index(id); ok {
			total += i
		}
	}
	return total
}

// BenchmarkSpawnDespawn removes one entity from the middle and adds a new one.
func BenchmarkSpawnDespawn(b *testing.B) {
	w := newTestWorld(10_000)
	i := 0
	for b.Loop() {
		i = (i + 7919) % len(w.Positions)
		w.Despawn(w.At(i))
		w.Spawn(Position{}, Velocity{X: 1, Y: 0.5}, Health{50, 100}, Sprite{})
	}
}

// ── Correctness: every layout must give the same answer ──────

func TestLayoutsAgree(t *testing.T) {
	const n = 100
	slice, maps, structs, dense := NewSliceWorld(n), NewMapWorld(n), NewStructWorld(n), NewDenseWorld(n)
	for range 10 {
		MoveSlice(slice)
		MoveMap(maps)
		MoveStructs(structs)
		MoveDense(dense)
	}
	for i := range n {
		want := Position{X: float64(i) + 10, Y: float64(i) + 5}
		got := []Position{
			*slice[i].Components[2].(*Position),
			*maps[i].Components[KindPosition].(*Position),
			structs[i].Position,
			dense.Positions[i],
		}
		for layout, p := range got {
			if p != want {
				t.Fatalf("entity %d, layout %d: %v, want %v", i, layout+1, p, want)
			}
		}
	}
	if CountHurtStructs(structs) != n || CountHurtDense(dense) != n {
		t.Fatal("the two CountHurt do not agree")
	}
}

// TestHeapFootprint prints how much live memory each layout needs.
// Run it with: go test -run TestHeapFootprint -v
func TestHeapFootprint(t *testing.T) {
	const n = 100_000
	measure := func(name string, build func() any) {
		var before, after runtime.MemStats
		runtime.GC()
		runtime.GC() // the second one finishes what the first one started
		runtime.ReadMemStats(&before)
		world := build()
		runtime.GC()
		runtime.ReadMemStats(&after)
		used := after.HeapAlloc - before.HeapAlloc
		t.Logf("%-10s %6.2f MB  %6.1f bytes per entity  %7d objects", name,
			float64(used)/(1024*1024), float64(used)/n, int64(after.HeapObjects)-int64(before.HeapObjects))
		runtime.KeepAlive(world)
	}
	measure("interfaces", func() any { return NewSliceWorld(n) })
	measure("map", func() any { return NewMapWorld(n) })
	measure("structs", func() any { return NewStructWorld(n) })
	measure("dense", func() any { return NewDenseWorld(n) })
}
