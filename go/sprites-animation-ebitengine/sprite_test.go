package main

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func testAnimation(frames int, frameTime float64) *Animation {
	sheet := ebiten.NewImage(frames*frameSize, frameSize)
	return &Animation{Frames: cutRow(sheet, 0, frames, frameSize), FrameTime: frameTime}
}

// play returns the index of the frame shown after each tick.
func play(a *Animator, animation *Animation, ticks int, dt float64) []int {
	var shown []int
	for range ticks {
		a.Play(animation)
		a.Update(dt)
		for i, frame := range animation.Frames {
			if frame == a.Frame() {
				shown = append(shown, i)
			}
		}
	}
	return shown
}

func TestAnimationLoops(t *testing.T) {
	var a Animator
	shown := play(&a, testAnimation(4, 0.25), 5, 0.25)
	for i, want := range []int{1, 2, 3, 0, 1} {
		if shown[i] != want {
			t.Fatalf("frames %v", shown)
		}
	}
}

// The same second of walking must end on the same frame at 60 and at 30 ticks.
func TestSpeedDoesNotDependOnTPS(t *testing.T) {
	var fast, slow Animator
	walk := testAnimation(4, 0.12)
	at60 := play(&fast, walk, 60, 1.0/60)
	at30 := play(&slow, walk, 30, 1.0/30)
	if at60[59] != at30[29] {
		t.Fatalf("60 TPS ends on %d, 30 TPS on %d", at60[59], at30[29])
	}
}

func TestPlayRestartsOnlyOnChange(t *testing.T) {
	var a Animator
	walk, idle := testAnimation(4, 0.25), testAnimation(2, 0.25)
	play(&a, walk, 2, 0.25)
	if a.elapsed != 0.5 {
		t.Fatalf("playing the same animation restarted it: %v", a.elapsed)
	}
	a.Play(idle)
	if a.elapsed != 0 {
		t.Fatal("a new animation must start from its first frame")
	}
}

func TestSubImageKeepsTheCoordinatesOfTheSheet(t *testing.T) {
	sheet := ebiten.NewImage(64, 32)
	cell := image.Rect(16, 16, 32, 32)
	frame := sheet.SubImage(cell).(*ebiten.Image)
	if frame.Bounds() != cell {
		t.Fatalf("bounds %v", frame.Bounds())
	}
	if again := sheet.SubImage(cell); again != frame {
		t.Fatal("cutting the same rectangle twice gives two images")
	}
	if n := testing.AllocsPerRun(100, func() { sheet.SubImage(cell) }); n != 0 {
		t.Fatalf("%v allocations", n)
	}
}

func TestFlipKeepsTheSpriteInPlace(t *testing.T) {
	img := ebiten.NewImage(16, 16)
	for _, left := range []bool{false, true} {
		m := spriteGeoM(img, 100, 50, left)
		x, y := m.Apply(8, 16) // the middle of the feet
		if x != 100 || y != 50 {
			t.Fatalf("faceLeft=%v: feet at %v, %v", left, x, y)
		}
	}
	var wrong ebiten.GeoM
	wrong.Scale(-1, 1)
	wrong.Translate(100, 50)
	x0, _ := wrong.Apply(0, 0)
	x1, _ := wrong.Apply(16, 0)
	if x0 != 100 || x1 != 84 {
		t.Fatalf("flip without a pivot covers %v to %v", x1, x0)
	}
}
