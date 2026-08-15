package main

import (
	_ "embed"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	screenWidth  = 320
	screenHeight = 240
	frameSize    = 16
	playerSpeed  = 80.0 // pixels per second
)

//go:embed hero.png
var heroPNG []byte

type Game struct {
	x, y       float64 // the middle of the feet
	faceLeft   bool
	idle, walk *Animation
	animator   Animator
}

func NewGame() (*Game, error) {
	sheet, err := loadImage(heroPNG)
	if err != nil {
		return nil, err
	}
	return &Game{
		x:    screenWidth / 2,
		y:    screenHeight / 2,
		idle: &Animation{Frames: cutRow(sheet, 0, 2, frameSize), FrameTime: 0.5},
		walk: &Animation{Frames: cutRow(sheet, 1, 4, frameSize), FrameTime: 0.12},
	}, nil
}

func (g *Game) Update() error {
	dt := 1.0 / float64(ebiten.TPS())

	dx, dy := direction()
	g.x += dx * playerSpeed * dt
	g.y += dy * playerSpeed * dt

	if dx != 0 {
		g.faceLeft = dx < 0
	}
	if dx != 0 || dy != 0 {
		g.animator.Play(g.walk)
	} else {
		g.animator.Play(g.idle)
	}
	g.animator.Update(dt)
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0x12, 0x13, 0x17, 0xff})
	drawSprite(screen, g.animator.Frame(), g.x, g.y, g.faceLeft)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

// direction reads the arrow keys and WASD. Diagonals have length 1 too.
func direction() (dx, dy float64) {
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
	if dx != 0 && dy != 0 {
		const invSqrt2 = 0.7071067811865476
		dx *= invSqrt2
		dy *= invSqrt2
	}
	return dx, dy
}

func main() {
	game, err := NewGame()
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowSize(screenWidth*3, screenHeight*3)
	ebiten.SetWindowTitle("Sprites and animation")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
