package main

import (
	"os"
	"runtime/metrics"
	"runtime/trace"
	"time"
)

// meter reads what the runtime knows about its own garbage collector.
type meter struct {
	cycles, allocated uint64
	assist            float64 // seconds of processor spent helping the collector
}

func readMeter() meter {
	samples := []metrics.Sample{
		{Name: "/gc/cycles/total:gc-cycles"},
		{Name: "/gc/heap/allocs:bytes"},
		{Name: "/cpu/classes/gc/mark/assist:cpu-seconds"},
	}
	metrics.Read(samples)
	return meter{
		cycles:    samples[0].Value.Uint64(),
		allocated: samples[1].Value.Uint64(),
		assist:    samples[2].Value.Float64(),
	}
}

// memory returns the bytes that count for GOMEMLIMIT: everything the runtime
// took from the system, less what it gave back.
func memory() uint64 {
	samples := []metrics.Sample{
		{Name: "/memory/classes/total:bytes"},
		{Name: "/memory/classes/heap/released:bytes"},
	}
	metrics.Read(samples)
	return samples[0].Value.Uint64() - samples[1].Value.Uint64()
}

// record writes an execution trace, the only place with exact pauses on
// Windows. It returns the function that closes the file.
func record(name string) (func(), error) {
	file, err := os.Create(name)
	if err != nil {
		return nil, err
	}
	if err := trace.Start(file); err != nil {
		return nil, err
	}
	return func() { trace.Stop(); file.Close() }, nil
}

func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }
