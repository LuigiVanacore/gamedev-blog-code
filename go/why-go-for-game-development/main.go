package main

import (
	"fmt"
	"runtime"
	"runtime/metrics"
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

// pauseHistogram returns cumulative (bucketUpperSeconds -> count) for GC
// stop-the-world pauses. Go's buckets are coarse at the top end, so we report
// ranges rather than pretending to know an exact percentile.
func pauseHistogram() *metrics.Float64Histogram {
	s := []metrics.Sample{{Name: "/gc/pauses:seconds"}}
	metrics.Read(s)
	return s[0].Value.Float64Histogram()
}

func diffCounts(before, after *metrics.Float64Histogram) []uint64 {
	out := make([]uint64, len(after.Counts))
	for i := range after.Counts {
		out[i] = after.Counts[i] - before.Counts[i]
	}
	return out
}

// summarize prints how many pauses landed in each populated bucket range.
func summarize(h *metrics.Float64Histogram, counts []uint64) (total uint64) {
	type row struct {
		lo, hi float64
		n      uint64
	}
	var rows []row
	for i, n := range counts {
		if n == 0 {
			continue
		}
		rows = append(rows, row{h.Buckets[i], h.Buckets[i+1], n})
		total += n
	}
	for _, r := range rows {
		fmt.Printf("      %9s – %-9s  %6d pauses  (%5.1f%%)\n",
			fmtDur(r.lo), fmtDur(r.hi), r.n, 100*float64(r.n)/float64(total))
	}
	return total
}

func fmtDur(seconds float64) string {
	switch {
	case seconds <= 0:
		return "0"
	case seconds < 1e-6:
		return fmt.Sprintf("%.0fns", seconds*1e9)
	case seconds < 1e-3:
		return fmt.Sprintf("%.1fµs", seconds*1e6)
	default:
		return fmt.Sprintf("%.2fms", seconds*1e3)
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
	histBefore := pauseHistogram()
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
	histAfter := pauseHistogram()

	allocated := msAfter.TotalAlloc - msBefore.TotalAlloc
	cycles := msAfter.NumGC - msBefore.NumGC

	fmt.Printf("%s — garbage/frame ≈ %s\n", name, humanBytes(garbagePerFrame))
	fmt.Printf("    wall time for %d frames : %v  (%.3f ms/frame average)\n",
		frames, wall.Round(time.Millisecond), float64(wall.Microseconds())/float64(frames)/1000)
	fmt.Printf("    total allocated         : %.1f MB  (%.1f KB/frame)\n",
		float64(allocated)/(1024*1024), float64(allocated)/float64(frames)/1024)
	fmt.Printf("    GC cycles               : %d\n", cycles)
	fmt.Printf("    GC CPU fraction         : %.3f%% of total CPU time\n", msAfter.GCCPUFraction*100)
	fmt.Printf("    stop-the-world pauses   :\n")
	total := summarize(histAfter, diffCounts(histBefore, histAfter))
	fmt.Printf("      total                  %6d pauses over %d GC cycles\n\n", total, cycles)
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
