// Command art draws the images of this example from text, so that every
// pixel in this folder has a source.
//
//	go run ./art
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
)

const size = 16

var palette = map[rune]color.NRGBA{
	'k': {0x1b, 0x1c, 0x2a, 0xff}, // outline
	'h': {0x8a, 0x5a, 0x34, 0xff}, // hair
	's': {0xf2, 0xc6, 0x9b, 0xff}, // skin
	'v': {0x9a, 0x8c, 0xff, 0xff}, // tunic
	'd': {0x6f, 0x61, 0xd6, 0xff}, // tunic, dark
	'p': {0x3f, 0x45, 0x70, 0xff}, // trousers
	'q': {0x2d, 0x31, 0x52, 0xff}, // trousers, dark
	'b': {0x5c, 0x3d, 0x2a, 0xff}, // boots and belt
}

var head = []string{
	".....kkkkkk.....",
	"....khhhhhhk....",
	"....khhhhhhk....",
	"....khhssksk....",
	"....khssssssk...",
	".....ksssssk....",
}

var (
	armForward = []string{"....kvvvvvvk....", "....kvvvdvdsk...", "....kvvvvddsk...", ".....kbbbbk....."}
	armBack    = []string{"....kvvvvvvk....", "...ksdvdvvvk....", "...ksddvvvvk....", ".....kbbbbk....."}
	armDown    = []string{"....kvvvvvvk....", "....kvvdvvvk....", "....kvvdsvvk....", ".....kbbbbk....."}
)

var (
	stride     = []string{"....kppkkqqk....", "...kppk..kqqk...", "...kbbk..kbbk..."}
	strideSwap = []string{"....kqqkkppk....", "...kqqk..kppk...", "...kbbk..kbbk..."}
	together   = []string{".....kpppqk.....", ".....kpppqk.....", ".....kbbbbk....."}
)

func main() {
	hero := image.NewNRGBA(image.Rect(0, 0, 4*size, 2*size))
	// Row 0: idle, two frames. The second one is a pixel lower, like a breath.
	draw(hero, 0, 0, 2, head, armDown, together)
	draw(hero, 1, 0, 2, together2()...)
	// Row 1: walk, four frames.
	draw(hero, 0, 1, 2, head, armForward, stride)
	draw(hero, 1, 1, 1, head, armDown, together)
	draw(hero, 2, 1, 2, head, armBack, strideSwap)
	draw(hero, 3, 1, 1, head, armDown, together)
	save("hero.png", hero)

	save("tiles.png", tiles())
}

func together2() [][]string {
	return [][]string{{"................"}, head, armDown, together[1:]}
}

// draw writes the rows of the parts one under the other, from line top of a cell.
func draw(img *image.NRGBA, col, row, top int, parts ...[]string) {
	y := top
	for _, part := range parts {
		for _, line := range part {
			for x, char := range line {
				if c, ok := palette[char]; ok {
					img.SetNRGBA(col*size+x, row*size+y, c)
				}
			}
			y++
		}
	}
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

func save(path string, img image.Image) {
	file, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, img); err != nil {
		log.Fatal(err)
	}
}
