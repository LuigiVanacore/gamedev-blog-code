// A level that loads while the game keeps drawing.
//
//	go run ./loading               in a goroutine, then two tiles per frame
//	go run ./loading -tiles 64     in a goroutine, then all the tiles in one frame
//	go run ./loading -block        the file is read inside Update; add -tiles 64 for the worst case
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 640
	screenHeight = 360
)

type Game struct {
	path          string
	block         bool
	tilesPerFrame int

	loading <-chan LoadResult // nil when nothing is loading
	waiting []Tile            // loaded, but not yet in the graphics card
	level   []LevelTile
	ready   bool
	err     error
	ticks   int

	lastDraw, longestGap time.Duration
	started              time.Time
}

// LevelTile is a tile that can be drawn.
type LevelTile struct {
	At    image.Point
	Image *ebiten.Image
}

func (g *Game) Update() error {
	g.ticks++
	if g.ticks == 60 { // one second of normal game first
		if g.block {
			tiles, err := loadLevel(g.path)
			g.onLoaded(LoadResult{Tiles: tiles, Err: err})
		} else {
			g.loading = loadLevelAsync(g.path)
		}
	}
	select {
	case result := <-g.loading:
		g.loading = nil
		g.onLoaded(result)
	default:
		// Not ready, or nothing to wait for: the frame goes on.
	}
	g.sendTiles()
	return nil
}

func (g *Game) onLoaded(result LoadResult) {
	g.waiting, g.err = result.Tiles, result.Err
}

// sendTiles copies a few tiles to the graphics card in every frame.
func (g *Game) sendTiles() {
	for range min(g.tilesPerFrame, len(g.waiting)) {
		tile := g.waiting[0]
		g.waiting[0] = Tile{} // or the pixels stay in memory for the whole game
		g.waiting = g.waiting[1:]
		sent := ebiten.NewImageFromImage(tile.Pixels)
		g.level = append(g.level, LevelTile{At: tile.At, Image: sent})
		g.ready = len(g.waiting) == 0
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.measure()
	screen.Fill(color.RGBA{0x12, 0x13, 0x17, 0xff})
	switch {
	case g.err != nil:
		ebitenutil.DebugPrint(screen, g.err.Error())
	case !g.ready:
		drawSpinner(screen, g.ticks)
	default:
		for _, tile := range g.level {
			options := &ebiten.DrawImageOptions{}
			options.GeoM.Translate(float64(tile.At.X-g.ticks), float64(tile.At.Y-g.ticks/2))
			screen.DrawImage(tile.Image, options)
		}
	}
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("longest frame: %d ms", g.longestGap.Milliseconds()), 8, screenHeight-20)
}

// drawSpinner draws eight dots in a circle, the brightest one goes round.
func drawSpinner(screen *ebiten.Image, ticks int) {
	for i := range 8 {
		angle := float64(i) / 8 * 2 * math.Pi
		x := screenWidth/2 + 40*math.Cos(angle)
		y := screenHeight/2 + 40*math.Sin(angle)
		age := (ticks/6 - i) & 7 // 0 is the dot that was lit last
		vector.FillCircle(screen, float32(x), float32(y), 7, color.Gray{Y: uint8(255 - age*28)}, true)
	}
}

// measure keeps the longest time between two frames, after the first half second.
func (g *Game) measure() {
	now := time.Since(g.started)
	if g.ticks > 30 {
		g.longestGap = max(g.longestGap, now-g.lastDraw)
	}
	g.lastDraw = now
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	game := &Game{started: time.Now()}
	flag.StringVar(&game.path, "level", "loading/level.png", "the map to load")
	flag.BoolVar(&game.block, "block", false, "load inside Update")
	flag.IntVar(&game.tilesPerFrame, "tiles", 2, "tiles sent to the graphics card per frame")
	flag.Parse()

	ebiten.SetWindowSize(screenWidth*2, screenHeight*2)
	ebiten.SetWindowTitle("Background loading")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
