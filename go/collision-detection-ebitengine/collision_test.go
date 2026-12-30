package main

import (
	"fmt"
	"math"
	"math/rand/v2"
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
	var w World
	a, b := &Body{Radius: 5}, &Body{X: 4, Radius: 5}
	w.Push(a, b)
	if a.X != -3 || b.X != 7 {
		t.Fatalf("a %v, b %v", a.X, b.X)
	}
	same := &Body{X: a.X, Radius: 5}
	w.Push(a, same)
	if overlap(a, same) {
		t.Fatal("two bodies in the same place did not separate")
	}
}

// A shot that goes through hurts each enemy once, however long it stays inside.
func TestShotGoesThrough(t *testing.T) {
	var w World
	damage := map[*Body]int{}
	hitsLeft := 2
	shot := &Body{X: -20, Radius: 2, Layer: LayerShot, Mask: LayerEnemy}
	shot.OnHit = func(enemy *Body) {
		shot.hitBefore = append(shot.hitBefore, enemy)
		hitsLeft--
		shot.Dead = hitsLeft == 0
	}
	w.Add(shot)
	for x := range 3 {
		enemy := &Body{X: float64(x * 30), Radius: 6, Layer: LayerEnemy, Mask: LayerShot}
		enemy.OnHit = func(*Body) { damage[enemy]++ }
		w.Add(enemy)
	}
	enemies := w.bodies[1:]
	for range 100 {
		shot.X++
		w.Collide()
	}
	if damage[enemies[0]] != 1 || damage[enemies[1]] != 1 || damage[enemies[2]] != 0 {
		t.Fatalf("damage %d, %d, %d", damage[enemies[0]], damage[enemies[1]], damage[enemies[2]])
	}
}

// Walking diagonally into a wall stops one axis and keeps the other.
func TestSlideAlongAWall(t *testing.T) {
	w := World{walls: []Wall{{X: 100, Y: 0, W: 20, H: 200}}}
	b := &Body{X: 90, Y: 50, Radius: 5}
	for range 60 {
		w.Move(b, 0.7, 0.7)
	}
	if b.X != 95 || b.Y < 91.9 || b.Y > 92.1 {
		t.Fatalf("body at %v, %v", b.X, b.Y)
	}
	w.Move(b, -1, 0)
	if b.X != 94 {
		t.Fatal("the wall should let it go")
	}
}

func TestWallStopsEverySide(t *testing.T) {
	w := World{walls: []Wall{{X: 100, Y: 100, W: 20, H: 20}}}
	for _, c := range []struct{ x, y, dx, dy, wantX, wantY float64 }{
		{90, 110, 8, 0, 95, 110}, {130, 110, -8, 0, 125, 110},
		{110, 90, 0, 8, 110, 95}, {110, 130, 0, -8, 110, 125},
	} {
		b := &Body{X: c.x, Y: c.y, Radius: 5}
		w.Move(b, c.dx, c.dy)
		if b.X != c.wantX || b.Y != c.wantY {
			t.Errorf("from %v, %v: ends at %v, %v", c.x, c.y, b.X, b.Y)
		}
	}
}

// Ten minutes of the real game, without a window: nobody ends inside a wall and
// no position becomes NaN.
func TestGameKeepsItsRules(t *testing.T) {
	g, err := NewGame()
	if err != nil {
		t.Fatal(err)
	}
	for tick := range 10 * 60 * 60 {
		angle := float64(tick) / 100
		g.step(math.Cos(angle), math.Sin(angle), 1.0/60)
		if len(g.world.bodies) != 1+len(g.enemies)+len(g.shots) {
			t.Fatalf("tick %d: %d bodies, %d enemies, %d shots", tick, len(g.world.bodies), len(g.enemies), len(g.shots))
		}
		for _, b := range g.world.bodies {
			if math.IsNaN(b.X) || math.IsNaN(b.Y) || g.world.Blocked(b) {
				t.Fatalf("tick %d: body at %v, %v", tick, b.X, b.Y)
			}
		}
	}
}

// How many of 100 shots, each starting a little further, hit an enemy in front.
func TestFastShots(t *testing.T) {
	const shotRadius, enemyRadius, tps = 2, 6, 60
	for _, speed := range []float64{300, 600, 900, 1200, 1800} {
		step := speed / tps
		plain, swept := 0, 0
		for shot := range 100 {
			enemy := &Body{X: 200, Radius: enemyRadius}
			x := step * float64(shot) / 100
			plainHit, sweptHit := false, false
			for x < 300 {
				plainHit = plainHit || overlap(&Body{X: x, Radius: shotRadius}, enemy)
				sweptHit = sweptHit || sweptOverlap(x, 0, x+step, 0, shotRadius, enemy)
				x += step
			}
			if plainHit {
				plain++
			}
			if sweptHit {
				swept++
			}
		}
		t.Logf("%4.0f px/s, %2.0f px per tick: plain %d of 100, swept %d of 100", speed, step, plain, swept)
		if swept != 100 {
			t.Errorf("swept test missed at %v", speed)
		}
	}
}

func crowd(enemies, shots int) []*Body {
	random := rand.New(rand.NewPCG(1, 2))
	var bodies []*Body
	ignore := func(*Body) {}
	add := func(count int, radius float64, layer, mask Layer) {
		for range count {
			bodies = append(bodies, &Body{X: random.Float64() * 1280, Y: random.Float64() * 720,
				Radius: radius, Layer: layer, Mask: mask, OnHit: ignore})
		}
	}
	add(1, 5, LayerHero, LayerEnemy)
	add(enemies, 6, LayerEnemy, LayerShot)
	add(shots, 2, LayerShot, LayerEnemy)
	return bodies
}

var sink int

// One list with masks: every pair is visited, even the ones that are ignored.
func BenchmarkOneList(b *testing.B) {
	for _, enemies := range []int{100, 500, 1000, 2000, 5000} {
		b.Run(fmt.Sprint(enemies), func(b *testing.B) {
			w := World{bodies: crowd(enemies, 50)}
			for b.Loop() {
				w.Collide()
			}
		})
	}
}

// One list for each kind: only the pairs that matter are visited.
func BenchmarkTwoLoops(b *testing.B) {
	for _, enemies := range []int{100, 500, 1000, 2000, 5000} {
		b.Run(fmt.Sprint(enemies), func(b *testing.B) {
			bodies := crowd(enemies, 50)
			hero, foes, shots := bodies[0], bodies[1:1+enemies], bodies[1+enemies:]
			for b.Loop() {
				hits := 0
				for _, enemy := range foes {
					if overlap(hero, enemy) {
						hits++
					}
					for _, shot := range shots {
						if overlap(shot, enemy) {
							hits++
						}
					}
				}
				sink = hits
			}
		})
	}
}

// Enemies that push each other: every pair matters, so nothing can be skipped.
func BenchmarkPushEnemies(b *testing.B) {
	for _, enemies := range []int{100, 500, 1000, 2000, 5000} {
		b.Run(fmt.Sprint(enemies), func(b *testing.B) {
			bodies := crowd(enemies, 0)[1:]
			for b.Loop() {
				hits := 0
				for i, a := range bodies {
					for _, other := range bodies[i+1:] {
						if overlap(a, other) {
							hits++
						}
					}
				}
				sink = hits
			}
		})
	}
}
