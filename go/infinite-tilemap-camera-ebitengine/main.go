package main

import (
	_ "embed"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	screenWidth  = 320
	screenHeight = 240
	frameSize    = 16
	playerSpeed  = 80.0 // pixels per second

	cameraSharpness = 6.0
)

//go:embed hero.png
var heroPNG []byte

//go:embed tiles.png
var tilesPNG []byte

// The tiles, in the order of the image.
const (
	grass = iota
	tufts
	flowers
	path
)

// groundPattern is all the map there is: 8 by 8 cells that repeat forever.
var groundPattern = [][]int{
	{0, 0, 0, 1, 0, 0, 3, 0},
	{0, 1, 0, 0, 0, 0, 3, 0},
	{0, 0, 0, 0, 0, 0, 3, 3},
	{0, 0, 0, 0, 1, 0, 0, 3},
	{1, 0, 0, 0, 0, 0, 0, 3},
	{0, 0, 0, 0, 0, 0, 3, 3},
	{0, 0, 1, 0, 0, 0, 3, 0},
	{0, 0, 0, 0, 0, 1, 3, 0},
}

type Game struct {
	x, y       float64 // the middle of the feet
	faceLeft   bool
	idle, walk *Animation
	animator   Animator
	ground     *Tilemap
	camera     Camera
}

func NewGame() (*Game, error) {
	sheet, err := loadImage(heroPNG)
	if err != nil {
		return nil, err
	}
	tiles, err := loadImage(tilesPNG)
	if err != nil {
		return nil, err
	}
	return &Game{
		ground: &Tilemap{tiles: cutRow(tiles, 0, 4, frameSize), tileSize: frameSize, pattern: groundPattern},
		camera: Camera{X: -screenWidth / 2, Y: -screenHeight / 2, Width: screenWidth, Height: screenHeight},
		idle:   &Animation{Frames: cutRow(sheet, 0, 2, frameSize), FrameTime: 0.5},
		walk:   &Animation{Frames: cutRow(sheet, 1, 4, frameSize), FrameTime: 0.12},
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
	g.camera.Follow(g.x, g.y, cameraSharpness, dt)
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.ground.Draw(screen, &g.camera)
	x, y := g.camera.ToScreen(g.x, g.y)
	drawSprite(screen, g.animator.Frame(), x, y, g.faceLeft)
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
	ebiten.SetWindowTitle("An endless tilemap")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
