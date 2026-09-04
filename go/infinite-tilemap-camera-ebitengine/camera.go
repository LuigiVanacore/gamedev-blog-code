package main

import "math"

// Camera is a rectangle of the world. X and Y are its top left corner.
type Camera struct {
	X, Y          float64
	Width, Height int
}

// ToScreen converts a point of the world to a whole pixel of the screen.
func (c *Camera) ToScreen(x, y float64) (float64, float64) {
	return math.Floor(x) - math.Floor(c.X), math.Floor(y) - math.Floor(c.Y)
}
