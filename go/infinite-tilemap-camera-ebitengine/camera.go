package main

import "math"

// Camera is a rectangle of the world. X and Y are its top left corner.
type Camera struct {
	X, Y          float64
	Width, Height int
}

// Follow moves the camera towards a point, which ends up in the middle of the
// view. A higher sharpness gets there sooner.
func (c *Camera) Follow(x, y, sharpness, dt float64) {
	t := 1 - math.Exp(-sharpness*dt)
	c.X += (x - float64(c.Width)/2 - c.X) * t
	c.Y += (y - float64(c.Height)/2 - c.Y) * t
}

// ToScreen converts a point of the world to a whole pixel of the screen.
func (c *Camera) ToScreen(x, y float64) (float64, float64) {
	return math.Floor(x) - math.Floor(c.X), math.Floor(y) - math.Floor(c.Y)
}

// ToWorld converts a point of the screen, such as the cursor, to the world.
func (c *Camera) ToWorld(x, y int) (float64, float64) {
	return float64(x) + math.Floor(c.X), float64(y) + math.Floor(c.Y)
}
