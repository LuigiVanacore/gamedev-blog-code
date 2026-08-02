package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 320
	screenHeight = 240
	playerSize   = 16
	playerSpeed  = 120.0 // pixels per second
)

type Game struct {
	x, y      float64
	showDebug bool
}

func (g *Game) Update() error {
	dt := 1.0 / float64(ebiten.TPS())

	var dx, dy float64
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) || ebiten.IsKeyPressed(ebiten.KeyA) {
		dx -= 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) || ebiten.IsKeyPressed(ebiten.KeyD) {
		dx += 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) || ebiten.IsKeyPressed(ebiten.KeyW) {
		dy -= 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) || ebiten.IsKeyPressed(ebiten.KeyS) {
		dy += 1
	}

	// Normalise so diagonal movement isn't 1.41x faster.
	if dx != 0 && dy != 0 {
		const invSqrt2 = 0.7071067811865476
		dx *= invSqrt2
		dy *= invSqrt2
	}

	g.x += dx * playerSpeed * dt
	g.y += dy * playerSpeed * dt

	g.x = clamp(g.x, 0, screenWidth-playerSize)
	g.y = clamp(g.y, 0, screenHeight-playerSize)

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0x12, 0x13, 0x17, 0xff})

	vector.FillRect(
		screen,
		float32(g.x), float32(g.y),
		playerSize, playerSize,
		color.RGBA{0x9a, 0x8c, 0xff, 0xff},
		false,
	)

	if g.showDebug {
		ebitenutil.DebugPrint(screen, fmt.Sprintf(
			"TPS %.1f  FPS %.1f", ebiten.ActualTPS(), ebiten.ActualFPS()))
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func main() {
	game := &Game{
		x:         screenWidth/2 - playerSize/2,
		y:         screenHeight/2 - playerSize/2,
		showDebug: true,
	}

	ebiten.SetWindowSize(screenWidth*3, screenHeight*3)
	ebiten.SetWindowTitle("First game loop")

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
