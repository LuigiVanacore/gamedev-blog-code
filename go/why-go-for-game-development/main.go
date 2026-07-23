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
	sinkBytes  []byte
	sinkSlice  []*Position
)

func simulateWork() {
	for i := range positions {
		positions[i].X += velocities[i].X
		positions[i].Y += velocities[i].Y
	}
}

func runScenario(name string, garbagePerFrame int) {
	positions = make([]Position, entities)
	velocities = make([]Velocity, entities)
	for i := range positions {
		positions[i] = Position{X: float64(i), Y: float64(i)}
		velocities[i] = Velocity{X: 1, Y: 0.5}
	}

	runtime.GC()
	var msBefore runtime.MemStats
	runtime.ReadMemStats(&msBefore)

	wallStart := time.Now()
	for f := 0; f < frames; f++ {
		simulateWork()

		if garbagePerFrame > 0 {
			b := make([]byte, garbagePerFrame)
			b[0] = byte(f)
			sinkBytes = b

			// Pointer-rich garbage is the expensive kind: the collector has to
			// trace every one of these.
			ptrs := make([]*Position, garbagePerFrame/256)
			for i := range ptrs {
				ptrs[i] = &Position{X: float64(i), Y: float64(f)}
			}
			sinkSlice = ptrs
		}
	}
	wall := time.Since(wallStart)

	var msAfter runtime.MemStats
	runtime.ReadMemStats(&msAfter)

	allocated := msAfter.TotalAlloc - msBefore.TotalAlloc
	cycles := msAfter.NumGC - msBefore.NumGC

	fmt.Printf("%s — garbage/frame ≈ %s\n", name, humanBytes(garbagePerFrame))
	fmt.Printf("    wall time for %d frames : %v  (%.3f ms/frame average)\n",
		frames, wall.Round(time.Millisecond), float64(wall.Microseconds())/float64(frames)/1000)
	fmt.Printf("    total allocated         : %.1f MB  (%.1f KB/frame)\n",
		float64(allocated)/(1024*1024), float64(allocated)/float64(frames)/1024)
	fmt.Printf("    GC cycles               : %d\n", cycles)
	fmt.Printf("    GC CPU fraction         : %.3f%% of total CPU time\n\n", msAfter.GCCPUFraction*100)
}

func humanBytes(n int) string {
	switch {
	case n == 0:
		return "nothing"
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%d KB", n/1024)
	default:
		return fmt.Sprintf("%d MB", n/(1024*1024))
	}
}

func main() {
	fmt.Printf("Go %s  %s/%s  %d CPUs\n\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU())

	runScenario("A. no per-frame allocation", 0)
	runScenario("B. light per-frame garbage", 64*1024)
	runScenario("C. heavy per-frame garbage", 1024*1024)
}
