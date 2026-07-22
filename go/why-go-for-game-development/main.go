package main

import (
	"fmt"
	"runtime"
	"time"
)

const (
	frames   = 3600 // 60 seconds at 60 FPS
	entities = 20000
)

type Position struct{ X, Y float64 }
type Velocity struct{ X, Y float64 }

var (
	positions  []Position
	velocities []Velocity
)

func simulateWork() {
	for i := range positions {
		positions[i].X += velocities[i].X
		positions[i].Y += velocities[i].Y
	}
}

func runScenario(name string) {
	positions = make([]Position, entities)
	velocities = make([]Velocity, entities)
	for i := range positions {
		positions[i] = Position{X: float64(i), Y: float64(i)}
		velocities[i] = Velocity{X: 1, Y: 0.5}
	}

	wallStart := time.Now()
	for f := 0; f < frames; f++ {
		simulateWork()
	}
	wall := time.Since(wallStart)

	fmt.Printf("%s\n", name)
	fmt.Printf("    wall time for %d frames : %v  (%.3f ms/frame average)\n",
		frames, wall.Round(time.Millisecond), float64(wall.Microseconds())/float64(frames)/1000)
	fmt.Println()
}

func main() {
	fmt.Printf("Go %s  %s/%s  %d CPUs\n\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU())

	runScenario("no per-frame allocation")
}
