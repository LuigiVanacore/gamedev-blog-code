package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Tilemap repeats a small pattern of tiles over the whole world.
type Tilemap struct {
	tiles    []*ebiten.Image
	tileSize int
	pattern  [][]int // pattern[row][col] is an index into tiles
}

// wrap brings any number into 0..n-1. The % of Go keeps the sign: -1 % 8 is -1.
func wrap(v, n int) int {
	return (v%n + n) % n
}

// tileAt returns the tile of a cell. Every cell exists, even the negative ones.
func (m *Tilemap) tileAt(col, row int) int {
	line := m.pattern[wrap(row, len(m.pattern))]
	return line[wrap(col, len(line))]
}

// visibleCells returns the first and the last cell seen from start to start+length.
func visibleCells(start float64, length, tileSize int) (first, last int) {
	first = int(math.Floor(start / float64(tileSize)))
	last = int(math.Floor((start + float64(length)) / float64(tileSize)))
	return first, last
}

func (m *Tilemap) Draw(screen *ebiten.Image, cam *Camera) {
	firstCol, lastCol := visibleCells(cam.X, cam.Width, m.tileSize)
	firstRow, lastRow := visibleCells(cam.Y, cam.Height, m.tileSize)

	op := &ebiten.DrawImageOptions{}
	for row := firstRow; row <= lastRow; row++ {
		for col := firstCol; col <= lastCol; col++ {
			x, y := cam.ToScreen(float64(col*m.tileSize), float64(row*m.tileSize))
			op.GeoM.Reset()
			op.GeoM.Translate(x, y)
			screen.DrawImage(m.tiles[m.tileAt(col, row)], op)
		}
	}
}
