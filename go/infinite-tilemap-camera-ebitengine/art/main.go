// Command art draws the images of this example from text, so that every
// pixel in this folder has a source.
//
//	go run ./art
package main

import (
	"image"
	"image/color"
)

func main() {
	save("hero.png", heroSheet())
	save("tiles.png", tiles())
}

// tiles draws four tiles: grass, grass with tufts, flowers and path.
func tiles() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 4*size, size))
	grass := color.NRGBA{0x3f, 0x7d, 0x4c, 0xff}
	dark := color.NRGBA{0x36, 0x6e, 0x43, 0xff}
	light := color.NRGBA{0x5b, 0xa0, 0x5f, 0xff}
	petal := color.NRGBA{0xf4, 0xd3, 0x5e, 0xff}
	path := color.NRGBA{0xa9, 0x8a, 0x62, 0xff}
	stone := color.NRGBA{0x93, 0x76, 0x52, 0xff}
	for tile := range 4 {
		for y := range size {
			for x := range size {
				noise := (x*7 + y*13 + x*y*3 + tile*5) % 23
				c := grass
				if tile == 3 {
					c = path
					if (x*11+y*17+x*x*y)%29 == 5 {
						c = stone
					}
				} else if noise < 2 {
					c = dark
				}
				img.SetNRGBA(tile*size+x, y, c)
			}
		}
	}
	for _, p := range []image.Point{{3, 5}, {4, 4}, {5, 5}, {10, 11}, {11, 10}, {12, 11}} {
		img.SetNRGBA(size+p.X, p.Y, light)
		img.SetNRGBA(size+p.X, p.Y+1, light)
	}
	for _, p := range []image.Point{{4, 4}, {11, 9}} {
		for _, d := range []image.Point{{0, -1}, {-1, 0}, {1, 0}, {0, 1}} {
			img.SetNRGBA(2*size+p.X+d.X, p.Y+d.Y, petal)
		}
		img.SetNRGBA(2*size+p.X, p.Y, color.NRGBA{0xd9, 0x7b, 0x3f, 0xff})
		img.SetNRGBA(2*size+p.X, p.Y+2, light)
	}
	return img
}
