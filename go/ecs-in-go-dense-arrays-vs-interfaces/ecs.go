package ecsbench

// ─────────────────────────────────────────────────────────────
// Three ways to store components, benchmarked against each other.
// ─────────────────────────────────────────────────────────────

type Kind uint8

const (
	KindPosition Kind = iota
	KindVelocity
	KindHealth
	KindSprite
)

type Component interface{ Kind() Kind }

type Position struct{ X, Y float64 }
type Velocity struct{ X, Y float64 }
type Health struct{ Current, Max int32 }
type Sprite struct {
	ID   uint32
	W, H uint16
}

func (*Position) Kind() Kind { return KindPosition }
func (*Velocity) Kind() Kind { return KindVelocity }
func (*Health) Kind() Kind   { return KindHealth }
func (*Sprite) Kind() Kind   { return KindSprite }

// ── 1. Slice of interfaces ───────────────────────────────────
// The version almost everyone writes first.

type EntitySlice struct {
	ID         uint32
	Components []Component
}

func NewSliceWorld(n int) []EntitySlice {
	es := make([]EntitySlice, n)
	for i := range es {
		es[i].ID = uint32(i)
		es[i].Components = []Component{
			&Health{Current: 100, Max: 100},
			&Sprite{ID: uint32(i % 32), W: 16, H: 16},
			&Position{X: float64(i), Y: float64(i)},
			&Velocity{X: 1, Y: 0.5},
		}
	}
	return es
}

func MoveSlice(es []EntitySlice) {
	for i := range es {
		var p *Position
		var v *Velocity
		for _, c := range es[i].Components {
			switch t := c.(type) {
			case *Position:
				p = t
			case *Velocity:
				v = t
			}
		}
		if p != nil && v != nil {
			p.X += v.X
			p.Y += v.Y
		}
	}
}

// ── 2. Map per entity ────────────────────────────────────────
// The version people move to when the slice scan feels wrong.

type EntityMap struct {
	ID         uint32
	Components map[Kind]Component
}

func NewMapWorld(n int) []EntityMap {
	es := make([]EntityMap, n)
	for i := range es {
		es[i].ID = uint32(i)
		es[i].Components = map[Kind]Component{
			KindHealth:   &Health{Current: 100, Max: 100},
			KindSprite:   &Sprite{ID: uint32(i % 32), W: 16, H: 16},
			KindPosition: &Position{X: float64(i), Y: float64(i)},
			KindVelocity: &Velocity{X: 1, Y: 0.5},
		}
	}
	return es
}

func MoveMap(es []EntityMap) {
	for i := range es {
		p, ok := es[i].Components[KindPosition].(*Position)
		if !ok {
			continue
		}
		v, ok := es[i].Components[KindVelocity].(*Velocity)
		if !ok {
			continue
		}
		p.X += v.X
		p.Y += v.Y
	}
}

// ── 3. Dense arrays (struct of arrays) ───────────────────────
// One flat slice per component type. Systems walk them linearly.

type DenseWorld struct {
	Positions  []Position
	Velocities []Velocity
	Healths    []Health
	Sprites    []Sprite
}

func NewDenseWorld(n int) *DenseWorld {
	w := &DenseWorld{
		Positions:  make([]Position, n),
		Velocities: make([]Velocity, n),
		Healths:    make([]Health, n),
		Sprites:    make([]Sprite, n),
	}
	for i := 0; i < n; i++ {
		w.Positions[i] = Position{X: float64(i), Y: float64(i)}
		w.Velocities[i] = Velocity{X: 1, Y: 0.5}
		w.Healths[i] = Health{Current: 100, Max: 100}
		w.Sprites[i] = Sprite{ID: uint32(i % 32), W: 16, H: 16}
	}
	return w
}

func MoveDense(w *DenseWorld) {
	pos := w.Positions
	vel := w.Velocities[:len(pos)] // one bounds check instead of len(pos) of them
	for i := range pos {
		pos[i].X += vel[i].X
		pos[i].Y += vel[i].Y
	}
}

// ─────────────────────────────────────────────────────────────
// Random access: map vs sparse set
// ─────────────────────────────────────────────────────────────

type MapIndex map[uint32]int

func NewMapIndex(n int) MapIndex {
	m := make(MapIndex, n)
	for i := 0; i < n; i++ {
		m[uint32(i)] = i
	}
	return m
}

// SparseSet maps entity IDs to dense array indices in O(1) with no hashing.
type SparseSet struct {
	sparse []int32  // entity ID -> dense index, -1 when absent
	dense  []uint32 // dense index -> entity ID
}

func NewSparseSet(capacity int) *SparseSet {
	s := &SparseSet{sparse: make([]int32, capacity)}
	for i := range s.sparse {
		s.sparse[i] = -1
	}
	return s
}

func (s *SparseSet) Add(id uint32) int {
	if s.sparse[id] >= 0 {
		return int(s.sparse[id])
	}
	idx := len(s.dense)
	s.dense = append(s.dense, id)
	s.sparse[id] = int32(idx)
	return idx
}

func (s *SparseSet) Index(id uint32) (int, bool) {
	if int(id) >= len(s.sparse) {
		return 0, false
	}
	i := s.sparse[id]
	if i < 0 {
		return 0, false
	}
	return int(i), true
}

// Remove uses swap-remove so the dense array stays contiguous.
func (s *SparseSet) Remove(id uint32) {
	i := s.sparse[id]
	if i < 0 {
		return
	}
	last := len(s.dense) - 1
	moved := s.dense[last]
	s.dense[i] = moved
	s.sparse[moved] = i
	s.dense = s.dense[:last]
	s.sparse[id] = -1
}
