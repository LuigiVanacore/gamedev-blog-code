package main

import "testing"

var sinkX, sinkY float64

func TestOnlyTheBulletThatLeavesIsAnObject(t *testing.T) {
	stays := testing.AllocsPerRun(1000, func() { sinkX, sinkY = landing(10, 20, 0.5) })
	leaves := testing.AllocsPerRun(1000, func() { fire(10, 20) })
	t.Logf("landing: %v objects, fire: %v", stays, leaves)
	if stays != 0 || leaves != 1 {
		t.Errorf("landing makes %v objects, want 0; fire makes %v, want 1", stays, leaves)
	}
}
