// The same simulation three times, with more garbage per frame every time.
package main

import (
	"flag"
	"fmt"
	"runtime"
	"slices"
	"time"
)

const (
	entities = 20_000
	budget   = time.Second / 60
)

type Vec struct{ X, Y float64 }

var (
	positions  = make([]Vec, entities)
	velocities = make([]Vec, entities)
	garbage    []*Vec // a package variable, so the compiler cannot remove the work
)

// update is one frame: move everything, then throw away `objects` small values.
func update(objects int) {
	for i := range positions {
		positions[i].X += velocities[i].X
		positions[i].Y += velocities[i].Y
	}
	garbage = make([]*Vec, objects)
	for i := range garbage {
		garbage[i] = &Vec{X: float64(i)}
	}
}

func run(objects, frames int, paced bool) {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)

	times := make([]time.Duration, frames)
	late := 0
	total := now()
	for f := range times {
		start := now()
		update(objects)
		times[f] = now() - start
		if times[f] > budget {
			late++
		}
		if paced {
			time.Sleep(budget - times[f])
		}
	}
	total = now() - total
	runtime.ReadMemStats(&after)

	slices.Sort(times)
	fmt.Printf("%6d objects %4.0f KB/frame %5d cycles %6.0f ms   frame: middle %4.0f µs, 99th %5.0f µs, slowest %6.0f µs, late %d\n",
		objects, float64(after.TotalAlloc-before.TotalAlloc)/float64(frames)/1024, after.NumGC-before.NumGC, ms(total),
		ms(times[frames/2])*1000, ms(times[frames*99/100])*1000, ms(times[frames-1])*1000, late)
}

func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }

func main() {
	frames := flag.Int("frames", 3600, "how many frames, 3600 is one minute at 60 FPS")
	paced := flag.Bool("paced", false, "wait for the next frame, as a game does")
	flag.Parse()
	for _, objects := range []int{0, 2_500, 40_000} {
		run(objects, *frames, *paced)
	}
}
