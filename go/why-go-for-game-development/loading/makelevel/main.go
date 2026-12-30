// Draws the map of the example: go run ./loading/makelevel
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"math/rand"
	"os"
)

const size = 4096

func main() {
	level := image.NewPaletted(image.Rect(0, 0, size, size), color.Palette{
		color.RGBA{0x1f, 0x4e, 0x79, 0xff}, // deep water
		color.RGBA{0x2f, 0x7a, 0xa8, 0xff}, // water
		color.RGBA{0xd9, 0xc2, 0x8a, 0xff}, // sand
		color.RGBA{0x5b, 0x9a, 0x4b, 0xff}, // grass
		color.RGBA{0x3d, 0x73, 0x38, 0xff}, // forest
		color.RGBA{0x8a, 0x86, 0x80, 0xff}, // rock
	})
	limits := []float64{0.36, 0.46, 0.50, 0.62, 0.72}
	noise := newNoise(7)
	for y := range size {
		for x := range size {
			height, part, scale := 0.0, 0.5, 1.0/200
			for range 5 {
				height += part * noise.at(float64(x)*scale, float64(y)*scale)
				part, scale = part/2, scale*2
			}
			kind := 0
			for kind < len(limits) && height > limits[kind] {
				kind++
			}
			level.Pix[y*level.Stride+x] = uint8(kind)
		}
	}
	file, err := os.Create("loading/level.png")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(file, level); err != nil {
		log.Fatal(err)
	}
}

// noise is a grid of random values, blended smoothly between them.
type noise [128][128]float64

func newNoise(seed int64) *noise {
	random := rand.New(rand.NewSource(seed))
	n := &noise{}
	for y := range n {
		for x := range n[y] {
			n[y][x] = random.Float64()
		}
	}
	return n
}

func (n *noise) at(x, y float64) float64 {
	ix, iy := int(x), int(y)
	tx, ty := smooth(x-math.Floor(x)), smooth(y-math.Floor(y))
	top := mix(n[iy%128][ix%128], n[iy%128][(ix+1)%128], tx)
	bottom := mix(n[(iy+1)%128][ix%128], n[(iy+1)%128][(ix+1)%128], tx)
	return mix(top, bottom, ty)
}

func smooth(t float64) float64    { return t * t * (3 - 2*t) }
func mix(a, b, t float64) float64 { return a + (b-a)*t }
