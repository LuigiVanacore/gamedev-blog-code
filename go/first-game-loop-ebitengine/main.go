package main

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 320
	screenHeight = 240
	playerSize   = 16
	playerSpeed  = 120.0 // pixels per second
)

type Game struct {
	x, y float64 // top left corner of the player
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}

	dt := 1.0 / float64(ebiten.TPS())
	dx, dy := direction()
	g.x += dx * playerSpeed * dt
	g.y += dy * playerSpeed * dt

	// Stay inside the screen.
	g.x = min(max(g.x, 0), screenWidth-playerSize)
	g.y = min(max(g.y, 0), screenHeight-playerSize)
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0x12, 0x13, 0x17, 0xff})
	vector.FillRect(screen, float32(g.x), float32(g.y), playerSize, playerSize,
		color.RGBA{0x9a, 0x8c, 0xff, 0xff}, false)
	drawDebug(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	game := &Game{
		x: (screenWidth - playerSize) / 2,
		y: (screenHeight - playerSize) / 2,
	}
	ebiten.SetWindowSize(screenWidth*3, screenHeight*3)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("First game loop")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
