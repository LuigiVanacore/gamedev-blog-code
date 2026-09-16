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
	'g': {0x62, 0xc3, 0x6b, 0xff}, // slime
	'l': {0xa8, 0xe8, 0xa0, 0xff}, // slime, light
	'n': {0x3e, 0x8f, 0x52, 0xff}, // slime, dark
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

var slime = [][]string{
	{
		"......kkkk......",
		"....kkllggkk....",
		"...kllggggggk...",
		"..klggkggkgggk..",
		"..kgggkggkgggk..",
		".kggggggggggggk.",
		".kgggggggggggnk.",
		".knggggggggnnnk.",
		"..kkkkkkkkkkkk..",
	},
	{
		"....kkkkkkkk....",
		"..kkllggggggkk..",
		".kllggkggkggggk.",
		"kllgggkggkgggggk",
		"kggggggggggggnnk",
		"knnggggggggnnnnk",
		".kkkkkkkkkkkkkk.",
	},
}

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

	enemy := image.NewNRGBA(image.Rect(0, 0, 2*size, size))
	draw(enemy, 0, 0, size-len(slime[0]), slime[0])
	draw(enemy, 1, 0, size-len(slime[1]), slime[1])
	save("slime.png", enemy)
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
