package ecsbench

// ─────────────────────────────────────────────────────────────
// Four ways to store components, benchmarked against each other.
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
			&Health{Current: 50, Max: 100},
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
			KindHealth:   &Health{Current: 50, Max: 100},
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

// ── 3. Slice of plain structs (array of structs) ─────────────
// No interfaces and no pointers: every entity has every component inside.

type EntityStruct struct {
	ID       uint32
	Position Position
	Velocity Velocity
	Health   Health
	Sprite   Sprite
}

func NewStructWorld(n int) []EntityStruct {
	es := make([]EntityStruct, n)
	for i := range es {
		es[i] = EntityStruct{
			ID:       uint32(i),
			Position: Position{X: float64(i), Y: float64(i)},
			Velocity: Velocity{X: 1, Y: 0.5},
			Health:   Health{Current: 50, Max: 100},
			Sprite:   Sprite{ID: uint32(i % 32), W: 16, H: 16},
		}
	}
	return es
}

func MoveStructs(es []EntityStruct) {
	for i := range es {
		e := &es[i]
		e.Position.X += e.Velocity.X
		e.Position.Y += e.Velocity.Y
	}
}

// CountHurtStructs reads one small component: 4 bytes out of 56.
func CountHurtStructs(es []EntityStruct) int {
	hurt := 0
	for i := range es {
		if es[i].Health.Current < 100 {
			hurt++
		}
	}
	return hurt
}

// ── 4. Dense arrays (struct of arrays) ───────────────────────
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
		w.Healths[i] = Health{Current: 50, Max: 100}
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

func CountHurtDense(w *DenseWorld) int {
	hurt := 0
	for i := range w.Healths {
		if w.Healths[i].Current < 100 {
			hurt++
		}
	}
	return hurt
}
