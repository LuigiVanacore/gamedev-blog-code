package main

import (
	_ "embed"
	"image"
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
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
	x, y       float64 // the middle of the feet, in the world
	faceLeft   bool
	idle, walk *Animation
	animator   Animator

	ground *Tilemap
	camera Camera
	cursor image.Point   // the cell under the mouse
	view   *ebiten.Image // what the camera sees, before the zoom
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
	g := &Game{
		idle: &Animation{Frames: cutRow(sheet, 0, 2, frameSize), FrameTime: 0.5},
		walk: &Animation{Frames: cutRow(sheet, 1, 4, frameSize), FrameTime: 0.12},
		ground: &Tilemap{
			tiles:    cutRow(tiles, 0, 4, frameSize),
			tileSize: frameSize,
			pattern:  groundPattern,
			changed:  map[image.Point]int{},
		},
		view: ebiten.NewImage(screenWidth, screenHeight),
	}
	g.camera.SetZoom(1) // also sets its size, with (0, 0) in the middle
	return g, nil
}

func (g *Game) Update() error {
	dt := 1.0 / float64(ebiten.TPS())

	// 1. The player moves.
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

	// 2. The camera goes after the player.
	if inpututil.IsKeyJustPressed(ebiten.KeyZ) {
		g.camera.SetZoom(math.Mod(g.camera.Zoom, 3) + 1) // 1, 2, 3, 1...
	}
	g.camera.Follow(g.x, g.y, cameraSharpness, dt)

	// 3. The mouse, now that the camera is in its final place.
	g.cursor = g.ground.cellAt(g.camera.ToWorld(ebiten.CursorPosition()))
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		g.ground.changed[g.cursor] = path
	}
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
		delete(g.ground.changed, g.cursor)
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.ground.Draw(g.view, &g.camera)

	x, y := g.camera.ToScreen(float64(g.cursor.X*frameSize), float64(g.cursor.Y*frameSize))
	vector.StrokeRect(g.view, float32(x)+0.5, float32(y)+0.5, frameSize-1, frameSize-1,
		1, color.White, false)

	x, y = g.camera.ToScreen(g.x, g.y)
	drawSprite(g.view, g.animator.Frame(), x, y, g.faceLeft)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(g.camera.Zoom, g.camera.Zoom)
	screen.DrawImage(g.view, op)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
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
