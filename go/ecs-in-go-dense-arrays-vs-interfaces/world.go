package ecsbench

// Entity is what the rest of the game keeps. The generation tells a new entity
// from a dead one that had the same ID.
type Entity struct{ ID, Gen uint32 }

// World is the dense arrays plus the index that says who is where.
type World struct {
	DenseWorld
	index SparseSet
	gens  []uint32 // entity ID -> current generation
	free  []uint32 // IDs of dead entities, ready to be used again
}

func (w *World) Spawn(p Position, v Velocity, h Health, s Sprite) Entity {
	var id uint32
	if n := len(w.free); n > 0 {
		id = w.free[n-1]
		w.free = w.free[:n-1]
	} else {
		id = uint32(len(w.gens))
		w.gens = append(w.gens, 0)
	}
	w.index.Add(id)
	w.Positions = append(w.Positions, p)
	w.Velocities = append(w.Velocities, v)
	w.Healths = append(w.Healths, h)
	w.Sprites = append(w.Sprites, s)
	return Entity{ID: id, Gen: w.gens[id]}
}

// Index returns the place of e in every array, or false when e is dead.
func (w *World) Index(e Entity) (int, bool) {
	if int(e.ID) >= len(w.gens) || w.gens[e.ID] != e.Gen {
		return 0, false
	}
	return w.index.Index(e.ID)
}

// Despawn removes e and its data. It returns false when e is already dead.
func (w *World) Despawn(e Entity) bool {
	if _, ok := w.Index(e); !ok {
		return false
	}
	i, _ := w.index.Remove(e.ID)
	w.Positions = swapRemove(w.Positions, i)
	w.Velocities = swapRemove(w.Velocities, i)
	w.Healths = swapRemove(w.Healths, i)
	w.Sprites = swapRemove(w.Sprites, i)
	w.gens[e.ID]++
	w.free = append(w.free, e.ID)
	return true
}

// At returns the entity that has place i.
func (w *World) At(i int) Entity {
	id := w.index.dense[i]
	return Entity{ID: id, Gen: w.gens[id]}
}

// RemoveDead goes backwards: the entity that fills the hole was already checked.
func RemoveDead(w *World) {
	for i := len(w.Healths) - 1; i >= 0; i-- {
		if w.Healths[i].Current <= 0 {
			w.Despawn(w.At(i))
		}
	}
}
