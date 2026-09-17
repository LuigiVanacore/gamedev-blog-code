package main

// Layer says what a body is. Each one is a bit, so a mask can hold several.
type Layer uint8

const (
	LayerHero Layer = 1 << iota
	LayerEnemy
	LayerShot
)

// Body is a circle that can hit others.
type Body struct {
	X, Y, Radius float64
	Layer        Layer // what this body is
	Mask         Layer // what it wants to hear about
	OnHit        func(other *Body)
}

// overlap compares squared distances, so it needs no square root.
func overlap(a, b *Body) bool {
	dx, dy := b.X-a.X, b.Y-a.Y
	reach := a.Radius + b.Radius
	return dx*dx+dy*dy < reach*reach
}

// World holds every body.
type World struct {
	bodies []*Body
}

func (w *World) Add(b *Body) {
	w.bodies = append(w.bodies, b)
}

// Collide tests every pair once and tells each body about the hits it asked for.
func (w *World) Collide() {
	for i, a := range w.bodies {
		for _, b := range w.bodies[i+1:] {
			aWants := a.Mask&b.Layer != 0
			bWants := b.Mask&a.Layer != 0
			if !aWants && !bWants {
				continue
			}
			if !overlap(a, b) {
				continue
			}
			if aWants {
				a.OnHit(b)
			}
			if bWants {
				b.OnHit(a)
			}
		}
	}
}
