package main

import (
	"fmt"
	"runtime/metrics"
)

// GarbageMeter tells how much a game throws away. Call Frame once in each
// Update and draw Text in a corner of the screen.
type GarbageMeter struct {
	Text   string
	frames uint64
	last   [3]uint64 // bytes, objects, cycles
}

func (m *GarbageMeter) Frame() {
	m.frames++
	if m.frames < 60 {
		return
	}
	samples := []metrics.Sample{
		{Name: "/gc/heap/allocs:bytes"},
		{Name: "/gc/heap/allocs:objects"},
		{Name: "/gc/cycles/total:gc-cycles"},
	}
	metrics.Read(samples)
	var now [3]uint64
	for i, sample := range samples {
		now[i] = sample.Value.Uint64()
	}
	m.Text = fmt.Sprintf("%.1f KB and %d objects per frame, %d cycles",
		float64(now[0]-m.last[0])/60/1024, (now[1]-m.last[1])/60, now[2]-m.last[2])
	m.last, m.frames = now, 0
}
