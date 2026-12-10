package main

import (
	"math"
	"slices"
)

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
	Dead         bool    // removed at the end of the tick
	hitBefore    []*Body // for shots that go through: never hit twice
}

// overlap compares squared distances, so it needs no square root.
func overlap(a, b *Body) bool {
	dx, dy := b.X-a.X, b.Y-a.Y
	reach := a.Radius + b.Radius
	return dx*dx+dy*dy < reach*reach
}

// World holds every body, and the walls that stop them.
type World struct {
	bodies []*Body
	walls  []Wall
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
			if a.Dead || b.Dead || !overlap(a, b) {
				continue
			}
			if slices.Contains(a.hitBefore, b) || slices.Contains(b.hitBefore, a) {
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

// RemoveDead runs after Collide, when nobody is reading the list.
func (w *World) RemoveDead() {
	w.bodies = slices.DeleteFunc(w.bodies, func(b *Body) bool { return b.Dead })
}

// Wall is a rectangle. X and Y are its top left corner.
type Wall struct {
	X, Y, W, H float64
}

// touches treats the body as a square, which is what fits in a corridor.
func (w Wall) touches(b *Body) bool {
	return b.X+b.Radius > w.X && b.X-b.Radius < w.X+w.W &&
		b.Y+b.Radius > w.Y && b.Y-b.Radius < w.Y+w.H
}

// Move moves a body and stops it at the walls, one axis at a time.
func (w *World) Move(b *Body, dx, dy float64) {
	b.X += dx
	for _, wall := range w.walls {
		if dx > 0 && wall.touches(b) {
			b.X = wall.X - b.Radius
		} else if dx < 0 && wall.touches(b) {
			b.X = wall.X + wall.W + b.Radius
		}
	}
	b.Y += dy
	for _, wall := range w.walls {
		if dy > 0 && wall.touches(b) {
			b.Y = wall.Y - b.Radius
		} else if dy < 0 && wall.touches(b) {
			b.Y = wall.Y + wall.H + b.Radius
		}
	}
}

// Blocked tells if a body is inside a wall.
func (w *World) Blocked(b *Body) bool {
	return slices.ContainsFunc(w.walls, func(wall Wall) bool { return wall.touches(b) })
}

// Push moves two bodies apart by half of the overlap each.
func (w *World) Push(a, b *Body) {
	dx, dy := b.X-a.X, b.Y-a.Y
	distance := math.Hypot(dx, dy)
	overlapping := a.Radius + b.Radius - distance
	if overlapping <= 0 {
		return
	}
	if distance == 0 {
		dx, distance = 1, 1 // same place: any direction will do
	}
	moveX := dx / distance * overlapping / 2
	moveY := dy / distance * overlapping / 2
	w.Move(a, -moveX, -moveY)
	w.Move(b, moveX, moveY)
}

// sweptOverlap tells if a circle that moves from (x0, y0) to (x1, y1) touches b
// at any point of the way.
func sweptOverlap(x0, y0, x1, y1, radius float64, b *Body) bool {
	dx, dy := x1-x0, y1-y0
	t := 0.0
	if length := dx*dx + dy*dy; length > 0 {
		t = ((b.X-x0)*dx + (b.Y-y0)*dy) / length
		t = min(max(t, 0), 1)
	}
	closest := Body{X: x0 + dx*t, Y: y0 + dy*t, Radius: radius}
	return overlap(&closest, b)
}
