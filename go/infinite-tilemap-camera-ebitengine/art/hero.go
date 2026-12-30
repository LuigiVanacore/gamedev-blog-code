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
	'w': {0xd8, 0xde, 0xea, 0xff}, // blade
}

// Seen from the side, looking right.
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

// The attack: ready, strike, recover.
var (
	armReady   = []string{"...wkvvvvvvk....", "..wksvvdvvvk....", "...kkvvdvvvk....", ".....kbbbbk....."}
	armStrike  = []string{"....kvvvvvvk....", "....kvvvvddswww.", "....kvvvvvvk....", ".....kbbbbk....."}
	armRecover = []string{"....kvvvvvvk....", "....kvvvdvdsk...", "....kvvvvddwk...", ".....kbbbbk.w..."}
)

// Seen from the front and from the back.
var (
	face = []string{
		".....kkkkkk.....",
		"....khhhhhhk....",
		"....khhhhhhk....",
		"....khsssshk....",
		"....kskssksk....",
		".....kssssk.....",
	}
	nape = []string{
		".....kkkkkk.....",
		"....khhhhhhk....",
		"....khhhhhhk....",
		"....khhhhhhk....",
		"....khhhhhhk....",
		".....khhhhk.....",
	}
	arms      = []string{"....kvvvvvvk....", "...kdvvvvvvdk...", "...ksvvvvvvsk...", ".....kbbbbk....."}
	leftStep  = []string{".....kppqqk.....", ".....kppkbk.....", ".....kbbkk......"}
	rightStep = []string{".....kqqppk.....", ".....kbkppk.....", "......kkbbk....."}
	standing  = []string{".....kppqqk.....", ".....kpkkqk.....", ".....kbkkbk....."}
)

// heroSheet draws five rows of four cells.
func heroSheet() *image.NRGBA {
	hero := image.NewNRGBA(image.Rect(0, 0, 4*size, 5*size))
	// Row 0: idle, two frames. The second one is a pixel lower, like a breath.
	draw(hero, 0, 0, 2, head, armDown, together)
	draw(hero, 1, 0, 3, head, armDown, together[1:])
	// Row 1: walk to the side, four frames.
	draw(hero, 0, 1, 2, head, armForward, stride)
	draw(hero, 1, 1, 1, head, armDown, together)
	draw(hero, 2, 1, 2, head, armBack, strideSwap)
	draw(hero, 3, 1, 1, head, armDown, together)
	// Rows 2 and 3: walk down and up. The second frame is also the pose at rest.
	for row, front := range [][]string{face, nape} {
		draw(hero, 0, 2+row, 2, front, arms, leftStep)
		draw(hero, 1, 2+row, 2, front, arms, standing)
		draw(hero, 2, 2+row, 2, front, arms, rightStep)
		draw(hero, 3, 2+row, 2, front, arms, standing)
	}
	// Row 4: attack to the side, three frames.
	draw(hero, 0, 4, 2, head, armReady, together)
	draw(hero, 1, 4, 2, head, armStrike, stride)
	draw(hero, 2, 4, 2, head, armRecover, together)
	return hero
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
