package main

import "testing"

var (
	sinkText  string
	sinkBytes []byte
)

func frameStats(i int) Stats {
	return Stats{FPS: 58.5 + float64(i%30)/10, Entities: 20_000 + i%100, X: float64(i%640) + 0.25, Y: float64(i%480) + 0.25}
}

func TestOverlaysAgree(t *testing.T) {
	var kept Overlay
	for i := range 2_000 {
		want := overlayText(frameStats(i))
		if got := string(appendOverlay(nil, frameStats(i))); got != want {
			t.Fatalf("append: %q, want %q", got, want)
		}
		if got := kept.Text(frameStats(i)); got != want {
			t.Fatalf("kept: %q, want %q", got, want)
		}
	}
}

func BenchmarkOverlaySprintf(b *testing.B) {
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		sinkText = overlayText(frameStats(i))
	}
}

func BenchmarkOverlayBuffer(b *testing.B) {
	b.ReportAllocs()
	var buffer []byte
	for i := 0; b.Loop(); i++ {
		buffer = appendOverlay(buffer[:0], frameStats(i))
	}
	sinkBytes = buffer
}

// The numbers change once every 60 frames, as in a real overlay that is
// refreshed once a second.
func BenchmarkOverlayKept(b *testing.B) {
	b.ReportAllocs()
	var kept Overlay
	for i := 0; b.Loop(); i++ {
		sinkText = kept.Text(frameStats(i / 60))
	}
}
