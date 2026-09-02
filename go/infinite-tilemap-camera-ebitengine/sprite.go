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

// Animation is a list of frames, each shown for the same time.
type Animation struct {
	Frames    []*ebiten.Image
	FrameTime float64 // seconds
}

// Animator plays one animation at a time.
type Animator struct {
	current *Animation
	elapsed float64
}

// Play starts an animation. Calling it again with the same one changes nothing,
// so it is safe to call it on every tick.
func (a *Animator) Play(next *Animation) {
	if a.current == next {
		return
	}
	a.current = next
	a.elapsed = 0
}

func (a *Animator) Update(dt float64) {
	a.elapsed += dt
}

func (a *Animator) Frame() *ebiten.Image {
	index := int(a.elapsed/a.current.FrameTime) % len(a.current.Frames)
	return a.current.Frames[index]
}

// spriteGeoM places a sprite so that the middle of its feet is at (x, y).
func spriteGeoM(img *ebiten.Image, x, y float64, faceLeft bool) ebiten.GeoM {
	size := img.Bounds().Size()

	var m ebiten.GeoM
	m.Translate(-float64(size.X)/2, -float64(size.Y))
	if faceLeft {
		m.Scale(-1, 1)
	}
	m.Translate(x, y)
	return m
}

func drawSprite(screen, img *ebiten.Image, x, y float64, faceLeft bool) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM = spriteGeoM(img, x, y, faceLeft)
	screen.DrawImage(img, op)
}
