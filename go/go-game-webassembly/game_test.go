package main

import (
	"math"
	"testing"
)

func TestStickDirection(t *testing.T) {
	for _, c := range []struct{ dx, dy, wantX, wantY float64 }{
		{0, 0, 0, 0},
		{3, 0, 0, 0}, // a finger that trembles
		{stickRadius, 0, 1, 0},
		{0, -stickRadius / 2, 0, -0.5},
	} {
		x, y := (&Stick{active: true, dx: c.dx, dy: c.dy}).Direction()
		if x != c.wantX || y != c.wantY {
			t.Errorf("%v, %v: got %v, %v", c.dx, c.dy, x, y)
		}
	}
}

// A sound has two channels of 16 bits, and ends near silence, without a click.
func TestSweep(t *testing.T) {
	data := sweep(880, 440, 0.1, 0.5)
	if len(data) != sampleRate/10*4 {
		t.Fatalf("%d bytes", len(data))
	}
	last := int16(uint16(data[len(data)-2]) | uint16(data[len(data)-1])<<8)
	if math.Abs(float64(last)) > 100 {
		t.Errorf("the last sample is %d", last)
	}
}

// A hero that does not move must lose, and the game must stop there.
func TestStandingStillLoses(t *testing.T) {
	g, err := NewGame()
	if err != nil {
		t.Fatal(err)
	}
	g.best = math.MaxInt // do not write the score of a test
	for range 5 {
		g.start()
		g.playing = true
		tick := 0
		for g.playing {
			if tick++; tick > 60*180 {
				t.Fatal("still alive after three minutes")
			}
			g.step(0, 0, 1.0/60)
		}
		t.Logf("lost after %d seconds, %d slimes", tick/60, g.score)
	}
}
