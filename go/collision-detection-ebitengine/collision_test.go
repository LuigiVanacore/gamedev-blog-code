package main

import (
	"fmt"
	"testing"
)

func TestOverlap(t *testing.T) {
	a := &Body{Radius: 5}
	if !overlap(a, &Body{X: 9, Radius: 5}) {
		t.Error("9 apart, reach 10: should touch")
	}
	if overlap(a, &Body{X: 10, Radius: 5}) {
		t.Error("exactly 10 apart: should not touch")
	}
	if overlap(a, &Body{X: 8, Y: 8, Radius: 5}) {
		t.Error("the corners of two squares would touch here, two circles do not")
	}
}

func TestMask(t *testing.T) {
	var hits []string
	add := func(w *World, name string, layer, mask Layer) {
		w.Add(&Body{Radius: 5, Layer: layer, Mask: mask, OnHit: func(*Body) { hits = append(hits, name) }})
	}
	var w World
	add(&w, "hero", LayerHero, LayerEnemy)
	add(&w, "enemy", LayerEnemy, LayerShot)
	add(&w, "shot", LayerShot, LayerEnemy)
	w.Collide()
	if got := fmt.Sprint(hits); got != "[hero enemy shot]" {
		t.Fatalf("hits %v", got)
	}
}

// A shot dies on the first enemy, even when it touches two.
func TestDeadBodiesStopHitting(t *testing.T) {
	var w World
	kills := 0
	shot := &Body{Radius: 5, Layer: LayerShot, Mask: LayerEnemy}
	shot.OnHit = func(enemy *Body) { shot.Dead, enemy.Dead = true, true; kills++ }
	w.Add(shot)
	for range 2 {
		w.Add(&Body{Radius: 5, Layer: LayerEnemy})
	}
	w.Collide()
	w.RemoveDead()
	if kills != 1 || len(w.bodies) != 1 {
		t.Fatalf("%d kills, %d bodies left", kills, len(w.bodies))
	}
}

// Removing from the list while reading it: a blast that touches three enemies
// misses one.
func TestRemovingInsideTheLoopSkips(t *testing.T) {
	blast := &Body{Radius: 50}
	enemies := []*Body{{X: 1, Radius: 5}, {X: 2, Radius: 5}, {X: 3, Radius: 5}}
	kills := 0
	for i := 0; i < len(enemies); i++ {
		if overlap(blast, enemies[i]) {
			kills++
			last := len(enemies) - 1
			enemies[i] = enemies[last]
			enemies = enemies[:last]
		}
	}
	if kills != 2 || len(enemies) != 1 {
		t.Fatalf("%d kills, %d left", kills, len(enemies))
	}
}

func TestPush(t *testing.T) {
	a, b := &Body{Radius: 5}, &Body{X: 4, Radius: 5}
	push(a, b)
	if a.X != -3 || b.X != 7 {
		t.Fatalf("a %v, b %v", a.X, b.X)
	}
	same := &Body{X: a.X, Radius: 5}
	push(a, same)
	if overlap(a, same) {
		t.Fatal("two bodies in the same place did not separate")
	}
}
