package main

import (
	"math"
	"runtime"
	"sync"
)

// job is a system: it updates the entities from `from` to `to`.
type job func(from, to int)

// move is the cheapest useful system.
func move(from, to int) {
	for i := from; i < to; i++ {
		positions[i].X += velocities[i].X
		positions[i].Y += velocities[i].Y
	}
}

// steer costs about 40 times more: every entity turns towards the nearest of 64 targets.
func steer(from, to int) {
	for i := from; i < to; i++ {
		p, best, target := positions[i], math.MaxFloat64, Vec{}
		for _, t := range targets {
			dx, dy := t.X-p.X, t.Y-p.Y
			if d := dx*dx + dy*dy; d < best {
				best, target = d, t
			}
		}
		length := math.Sqrt(best) + 1
		velocities[i] = Vec{X: (target.X - p.X) / length, Y: (target.Y - p.Y) / length}
	}
}

var targets = func() []Vec {
	t := make([]Vec, 64)
	for i := range t {
		t[i] = Vec{X: float64(i * 37 % 640), Y: float64(i * 91 % 480)}
	}
	return t
}()

// sequential is the boring loop.
func sequential(n int, run job) { run(0, n) }

// perEntity starts one goroutine for every entity.
func perEntity(n int, run job) {
	var group sync.WaitGroup
	for i := range n {
		group.Go(func() { run(i, i+1) })
	}
	group.Wait()
}

// chunks starts one goroutine for each processor, with an equal part of the entities.
func chunks(n int, run job) {
	parts := runtime.GOMAXPROCS(0)
	var group sync.WaitGroup
	for p := range parts {
		group.Go(func() { run(n*p/parts, n*(p+1)/parts) })
	}
	group.Wait()
}
