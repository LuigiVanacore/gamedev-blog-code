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
