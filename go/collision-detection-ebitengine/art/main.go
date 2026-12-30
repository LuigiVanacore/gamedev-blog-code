// Command art draws the images of this example from text, so that every
// pixel in this folder has a source.
//
//	go run ./art
package main

import (
	"image"
	"image/color"
)

func init() {
	palette['g'] = color.NRGBA{0x62, 0xc3, 0x6b, 0xff} // slime
	palette['l'] = color.NRGBA{0xa8, 0xe8, 0xa0, 0xff} // slime, light
	palette['n'] = color.NRGBA{0x3e, 0x8f, 0x52, 0xff} // slime, dark
}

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
	save("hero.png", heroSheet())

	enemy := image.NewNRGBA(image.Rect(0, 0, 2*size, size))
	draw(enemy, 0, 0, size-len(slime[0]), slime[0])
	draw(enemy, 1, 0, size-len(slime[1]), slime[1])
	save("slime.png", enemy)
}
