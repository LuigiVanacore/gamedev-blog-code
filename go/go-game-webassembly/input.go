package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	stickRadius = 24.0 // pixels of the game, not of the phone
	stickDead   = 4.0  // a finger never stays perfectly still
)

// Stick is a joystick that appears where the finger goes down.
type Stick struct {
	active bool
	id     ebiten.TouchID
	x, y   float64 // where the finger went down
	dx, dy float64 // how far it is now, never more than stickRadius
}

func (s *Stick) Update() {
	if !s.active {
		ids := inpututil.AppendJustPressedTouchIDs(nil)
		if len(ids) == 0 {
			return
		}
		x, y := ebiten.TouchPosition(ids[0])
		*s = Stick{active: true, id: ids[0], x: float64(x), y: float64(y)}
		return
	}
	if inpututil.IsTouchJustReleased(s.id) {
		*s = Stick{}
		return
	}
	x, y := ebiten.TouchPosition(s.id)
	s.dx, s.dy = float64(x)-s.x, float64(y)-s.y
	if length := math.Hypot(s.dx, s.dy); length > stickRadius {
		s.dx *= stickRadius / length
		s.dy *= stickRadius / length
	}
}

// Direction goes from 0 to 1, like the direction of the keys.
func (s *Stick) Direction() (dx, dy float64) {
	if math.Hypot(s.dx, s.dy) < stickDead {
		return 0, 0
	}
	return s.dx / stickRadius, s.dy / stickRadius
}

func (s *Stick) Draw(screen *ebiten.Image) {
	if !s.active {
		return
	}
	pale := color.RGBA{0x50, 0x50, 0x50, 0x50}
	vector.StrokeCircle(screen, float32(s.x), float32(s.y), stickRadius, 1, pale, true)
	vector.FillCircle(screen, float32(s.x+s.dx), float32(s.y+s.dy), 9, pale, true)
}

// pressed tells if the player has just clicked, tapped or pressed Enter.
func pressed() bool {
	return inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) ||
		inpututil.IsKeyJustPressed(ebiten.KeyEnter) ||
		len(inpututil.AppendJustPressedTouchIDs(nil)) > 0
}

// direction reads the stick, the arrow keys and WASD.
func direction(stick *Stick) (dx, dy float64) {
	if stick.active {
		return stick.Direction()
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) || ebiten.IsKeyPressed(ebiten.KeyA) {
		dx--
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) || ebiten.IsKeyPressed(ebiten.KeyD) {
		dx++
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) || ebiten.IsKeyPressed(ebiten.KeyW) {
		dy--
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) || ebiten.IsKeyPressed(ebiten.KeyS) {
		dy++
	}
	return unit(dx, dy)
}
