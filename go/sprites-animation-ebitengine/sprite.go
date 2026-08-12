package main

import (
	"bytes"
	"image"
	_ "image/png" // lets image.Decode read PNG files

	"github.com/hajimehoshi/ebiten/v2"
)

// loadImage turns the bytes of an embedded file into an image that can be drawn.
func loadImage(data []byte) (*ebiten.Image, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return ebiten.NewImageFromImage(img), nil
}

// cutRow returns the first count frames of a row of the sheet.
func cutRow(sheet *ebiten.Image, row, count, size int) []*ebiten.Image {
	frames := make([]*ebiten.Image, count)
	for i := range frames {
		cell := image.Rect(i*size, row*size, (i+1)*size, (row+1)*size)
		frames[i] = sheet.SubImage(cell).(*ebiten.Image)
	}
	return frames
}

// spriteGeoM places a sprite so that the middle of its feet is at (x, y).
func spriteGeoM(img *ebiten.Image, x, y float64) ebiten.GeoM {
	size := img.Bounds().Size()

	var m ebiten.GeoM
	m.Translate(-float64(size.X)/2, -float64(size.Y))
	m.Translate(x, y)
	return m
}

func drawSprite(screen, img *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM = spriteGeoM(img, x, y)
	screen.DrawImage(img, op)
}
