package main

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Tilemap repeats a small pattern of tiles over the whole world.
type Tilemap struct {
	tiles    []*ebiten.Image
	tileSize int
	pattern  [][]int             // pattern[row][col] is an index into tiles
	changed  map[image.Point]int // only the cells that differ from the pattern
}

// wrap brings any number into 0..n-1. The % of Go keeps the sign: -1 % 8 is -1.
func wrap(v, n int) int {
	return (v%n + n) % n
}

// tileAt returns the tile of a cell. Every cell exists, even the negative ones.
func (m *Tilemap) tileAt(col, row int) int {
	if tile, ok := m.changed[image.Pt(col, row)]; ok {
		return tile
	}
	line := m.pattern[wrap(row, len(m.pattern))]
	tile := line[wrap(col, len(line))]
	if tile == grass && cellHash(col, row)%19 == 0 {
		return flowers
	}
	return tile
}

// cellHash gives a number that looks random but is always the same for a cell.
func cellHash(col, row int) uint32 {
	h := uint32(col)*374761393 + uint32(row)*668265263
	h = (h ^ h>>13) * 1274126177
	return h ^ h>>16
}

// visibleCells returns the first and the last cell seen from start to start+length.
func visibleCells(start float64, length, tileSize int) (first, last int) {
	first = int(math.Floor(start / float64(tileSize)))
	last = int(math.Floor((start + float64(length)) / float64(tileSize)))
	return first, last
}

// cellAt returns the cell under a point of the world.
func (m *Tilemap) cellAt(x, y float64) image.Point {
	size := float64(m.tileSize)
	return image.Pt(int(math.Floor(x/size)), int(math.Floor(y/size)))
}

// Draw draws the cells that the camera sees, and no others.
func (m *Tilemap) Draw(view *ebiten.Image, cam *Camera) {
	firstCol, lastCol := visibleCells(cam.X, cam.Width, m.tileSize)
	firstRow, lastRow := visibleCells(cam.Y, cam.Height, m.tileSize)

	op := &ebiten.DrawImageOptions{}
	for row := firstRow; row <= lastRow; row++ {
		for col := firstCol; col <= lastCol; col++ {
			x, y := cam.ToScreen(float64(col*m.tileSize), float64(row*m.tileSize))
			op.GeoM.Reset()
			op.GeoM.Translate(x, y)
			view.DrawImage(m.tiles[m.tileAt(col, row)], op)
		}
	}
}
