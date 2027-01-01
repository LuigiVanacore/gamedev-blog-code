// A program that carries its own map. Build it, move it to another folder, and it still works.
package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/png"
	"log"
)

//go:embed level.png
var levelPNG []byte

func main() {
	level, err := png.DecodeConfig(bytes.NewReader(levelPNG))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("a level of %d x %d pixels, from inside the program\n", level.Width, level.Height)
}
