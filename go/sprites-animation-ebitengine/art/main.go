// Command art draws the images of this example from text, so that every
// pixel in this folder has a source.
//
//	go run ./art
package main

func main() {
	save("hero.png", heroSheet())
}
