package main

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
)

const tileSize = 512

// LoadResult is the level cut into tiles, or the reason why there is none.
type LoadResult struct {
	Tiles []Tile
	Err   error
}

// Tile is one square of the level and the place of its top left corner.
type Tile struct {
	At     image.Point
	Pixels *image.RGBA
}

// loadLevel reads the file, decodes it and cuts it into tiles. It does not
// touch Ebitengine, so it can run in any goroutine.
func loadLevel(path string) ([]Tile, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("load level: %w", err)
	}
	defer file.Close()
	level, err := png.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("load level %s: %w", path, err)
	}
	var tiles []Tile
	size := level.Bounds()
	for y := size.Min.Y; y < size.Max.Y; y += tileSize {
		for x := size.Min.X; x < size.Max.X; x += tileSize {
			at := image.Pt(x, y)
			pixels := image.NewRGBA(image.Rect(0, 0, tileSize, tileSize))
			draw.Draw(pixels, pixels.Bounds(), level, at, draw.Src)
			tiles = append(tiles, Tile{At: at, Pixels: pixels})
		}
	}
	return tiles, nil
}

// loadLevelAsync returns at once. The result arrives later in the channel.
func loadLevelAsync(path string) <-chan LoadResult {
	done := make(chan LoadResult, 1) // room for one: the goroutine never waits
	go func() {
		tiles, err := loadLevel(path)
		done <- LoadResult{Tiles: tiles, Err: err}
	}()
	return done
}
