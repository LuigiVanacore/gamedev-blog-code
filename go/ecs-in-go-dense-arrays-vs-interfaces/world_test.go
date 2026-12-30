package ecsbench

import (
	"math/rand"
	"testing"
)

func newTestWorld(n int) *World {
	w := &World{}
	for i := range n {
		w.Spawn(Position{X: float64(i)}, Velocity{X: 1}, Health{Current: 50, Max: 100}, Sprite{ID: uint32(i)})
	}
	return w
}

// Removing one entity must not change what the others find.
func TestDespawnKeepsTheOthers(t *testing.T) {
	w := newTestWorld(100)
	want := map[Entity]Position{}
	for i := range w.Positions {
		want[w.At(i)] = w.Positions[i]
	}

	dead := w.At(50)
	w.Despawn(dead)
	delete(want, dead)

	if _, ok := w.Index(dead); ok {
		t.Fatal("the dead entity is still there")
	}
	for e, p := range want {
		i, ok := w.Index(e)
		if !ok || w.Positions[i] != p {
			t.Fatalf("entity %v lost its position", e)
		}
	}
}

func TestRecycledIDIsAnotherEntity(t *testing.T) {
	w := newTestWorld(3)
	old := w.At(1)
	w.Despawn(old)
	fresh := w.Spawn(Position{}, Velocity{}, Health{}, Sprite{})
	if fresh.ID != old.ID {
		t.Fatalf("ID %d was not used again, got %d", old.ID, fresh.ID)
	}
	if _, ok := w.Index(old); ok {
		t.Fatal("the old handle finds the new entity")
	}
	if w.Despawn(old) {
		t.Fatal("the old handle removed the new entity")
	}
}

func TestRemoveDeadRemovesNeighbours(t *testing.T) {
	w := newTestWorld(10)
	for _, i := range []int{3, 4, 8, 9} {
		w.Healths[i].Current = 0
	}
	RemoveDead(w)
	if len(w.Healths) != 6 {
		t.Fatalf("%d entities left, want 6", len(w.Healths))
	}
}

// Random spawns and despawns, checked against a plain map after every step.
func TestWorldAgainstMap(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	w, want := &World{}, map[Entity]Sprite{}
	for step := range 5_000 {
		if len(w.Sprites) == 0 || r.Intn(5) < 3 {
			s := Sprite{ID: uint32(step)}
			want[w.Spawn(Position{}, Velocity{}, Health{}, s)] = s
		} else {
			e := w.At(r.Intn(len(w.Sprites)))
			w.Despawn(e)
			delete(want, e)
		}
		if len(w.Sprites) != len(want) {
			t.Fatalf("step %d: %d entities, want %d", step, len(w.Sprites), len(want))
		}
	}
	for e, s := range want {
		if i, ok := w.Index(e); !ok || w.Sprites[i] != s {
			t.Fatalf("entity %v lost its sprite", e)
		}
	}
}
