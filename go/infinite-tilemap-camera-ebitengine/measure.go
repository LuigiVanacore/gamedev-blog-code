//go:build measure

package main

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// The numbers of the article. Runs instead of the game, for about 20 seconds:
//
//	go run -tags measure .
func init() {
	game, err := NewGame()
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowSize(screenWidth*2, screenHeight*2)
	ebiten.SetVsyncEnabled(false)
	options := &ebiten.RunGameOptions{InitUnfocused: true}
	if err := ebiten.RunGameWithOptions(&measure{ground: game.ground}, options); err != nil {
		log.Fatal(err)
	}
	os.Exit(0)
}

const (
	rounds    = 3
	roundTime = 3 * time.Second
	mapSize   = 256
)

type measure struct {
	ground   *Tilemap
	gapsDone bool
	round    int // even rounds draw the visible cells, odd ones the whole map
	start    time.Time
	frames   int
	drawing  time.Duration
}

func (m *measure) Update() error {
	if m.round == rounds*2 {
		return ebiten.Termination
	}
	return nil
}

func (m *measure) Layout(int, int) (int, int) { return screenWidth, screenHeight }

func (m *measure) Draw(screen *ebiten.Image) {
	if !m.gapsDone {
		m.gapsDone = true
		countGaps(screen)
		m.start = time.Now()
		return
	}
	if m.round == rounds*2 {
		return
	}
	cam := &Camera{X: -screenWidth / 2, Y: -screenHeight / 2, Width: screenWidth, Height: screenHeight}
	name := "visible cells"
	before := time.Now()
	if m.round%2 == 0 {
		m.ground.Draw(screen, cam)
	} else {
		name = "whole map"
		m.drawAll(screen, cam)
	}
	m.drawing += time.Since(before)
	m.frames++
	if time.Since(m.start) > roundTime {
		average := m.drawing / time.Duration(m.frames)
		fmt.Printf("%-14s %8.2f ms in Draw\n", name, average.Seconds()*1000)
		m.round++
		m.start, m.frames, m.drawing = time.Now(), 0, 0
	}
}

func (m *measure) drawAll(screen *ebiten.Image, cam *Camera) {
	op := &ebiten.DrawImageOptions{}
	for row := -mapSize / 2; row < mapSize/2; row++ {
		for col := -mapSize / 2; col < mapSize/2; col++ {
			x, y := cam.ToScreen(float64(col*frameSize), float64(row*frameSize))
			op.GeoM.Reset()
			op.GeoM.Translate(x, y)
			screen.DrawImage(m.ground.tiles[m.ground.tileAt(col, row)], op)
		}
	}
}

// countGaps draws white tiles over magenta, at positions between two pixels, and
// counts the pixels that are not white.
func countGaps(screen *ebiten.Image) {
	sheet := ebiten.NewImage(4*frameSize, frameSize)
	sheet.Fill(color.White)
	tile := cutRow(sheet, 0, 4, frameSize)[1]
	pixels := make([]byte, 4*screenWidth*screenHeight)
	view := ebiten.NewImage(screenWidth, screenHeight)

	for name, filter := range map[string]ebiten.Filter{"nearest": ebiten.FilterNearest, "linear": ebiten.FilterLinear} {
		for _, zoom := range []float64{1, 1.3, 1.5, 2} {
			worst, worstView := 0, 0
			for step := range 20 {
				offset := float64(step) / 20
				screen.Fill(color.RGBA{0xff, 0, 0xff, 0xff})
				for row := -2; row < 20; row++ {
					for col := -2; col < 25; col++ {
						op := &ebiten.DrawImageOptions{Filter: filter}
						op.GeoM.Translate(float64(col*frameSize)-offset, float64(row*frameSize)-offset)
						op.GeoM.Scale(zoom, zoom)
						screen.DrawImage(tile, op)
					}
				}
				worst = max(worst, notWhite(screen, pixels))

				// The same tiles on whole pixels of an image, and one zoom.
				screen.Fill(color.RGBA{0xff, 0, 0xff, 0xff})
				view.Clear()
				for row := -2; row < 20; row++ {
					for col := -2; col < 25; col++ {
						op := &ebiten.DrawImageOptions{}
						op.GeoM.Translate(math.Floor(float64(col*frameSize)-offset), math.Floor(float64(row*frameSize)-offset))
						view.DrawImage(tile, op)
					}
				}
				op := &ebiten.DrawImageOptions{Filter: filter}
				op.GeoM.Scale(zoom, zoom)
				screen.DrawImage(view, op)
				worstView = max(worstView, notWhite(screen, pixels))
			}
			fmt.Printf("%-8s zoom %.1f: up to %d of %d pixels show the background, %d with one image\n",
				name, zoom, worst, screenWidth*screenHeight, worstView)
		}
	}
}

// notWhite looks at the green of each pixel, which the background does not have.
func notWhite(screen *ebiten.Image, pixels []byte) int {
	screen.ReadPixels(pixels)
	count := 0
	for i := 1; i < len(pixels); i += 4 {
		if pixels[i] != 0xff {
			count++
		}
	}
	return count
}
