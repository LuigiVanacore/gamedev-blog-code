// A small simulation to see what GOGC and GOMEMLIMIT do to the frames.
//
//	go build -o budget.exe .
//	GOGC=400 ./budget.exe -live 50 -objects 2500
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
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

func main() {
	live := flag.Int("live", 0, "megabytes of level that stay in memory")
	objects := flag.Int("objects", 2_500, "objects thrown away in every frame")
	frames := flag.Int("frames", 3600, "how many frames, 3600 is one minute at 60 FPS")
	paced := flag.Bool("paced", false, "wait for the next frame, as a game does")
	flat := flag.Bool("flat", false, "a level without pointers")
	percent := flag.Int("percent", 100, "GOGC, if the player has not set it")
	traceFile := flag.String("trace", "", "write an execution trace to this file")
	flag.Parse()

	relax(*percent)
	var tiles []*Tile
	var flatTiles []FlatTile
	if *flat {
		flatTiles = newFlatLevel(*live)
	} else {
		tiles = newLevel(*live)
	}
	// The level is ready and the player still sees "Loading": a good moment.
	start := now()
	runtime.GC()
	cleaning := now() - start
	if *traceFile != "" {
		stop, err := record(*traceFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer stop()
	}

	times := make([]time.Duration, *frames)
	late, peak := 0, uint64(0)
	before, begin := readMeter(), now()
	for f := range times {
		start := now()
		update(*objects)
		times[f] = now() - start
		if times[f] > budget {
			late++
		}
		if f%60 == 0 {
			peak = max(peak, memory())
		}
		if *paced {
			time.Sleep(budget - times[f])
		}
	}
	total, after := now()-begin, readMeter()
	runtime.KeepAlive(tiles)
	runtime.KeepAlive(flatTiles)

	slices.Sort(times)
	fmt.Printf("GOGC %-4s limit %-7s %4.0f KB/frame | %5d cycles, %4d MB, %6.0f ms, assist %3.0f%% | middle %5.0f µs, 99th %6.0f µs, slowest %6.0f µs, late %d | first cycle %.1f ms\n",
		setting("GOGC", strconv.Itoa(*percent)), setting("GOMEMLIMIT", "none"),
		float64(after.allocated-before.allocated)/float64(*frames)/1024,
		after.cycles-before.cycles, peak>>20, ms(total),
		100*(after.assist-before.assist)/total.Seconds(),
		1000*ms(times[*frames/2]), 1000*ms(times[*frames*99/100]), 1000*ms(times[*frames-1]), late, ms(cleaning))
}

// relax makes the collector work less often, for more memory. It leaves alone a
// value chosen by the player. Without any setting GOGC is 100.
func relax(percent int) {
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(percent)
	}
}

func setting(name, otherwise string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return otherwise
}
