package main

import "math"

// Camera is a rectangle of the world. X and Y are its top left corner.
type Camera struct {
	X, Y          float64
	Width, Height int     // how much of the world it sees
	Zoom          float64 // screen pixels for each pixel of the world
}

// ToScreen converts a point of the world to a whole pixel of the view.
func (c *Camera) ToScreen(x, y float64) (float64, float64) {
	return math.Floor(x) - math.Floor(c.X), math.Floor(y) - math.Floor(c.Y)
}

// ToWorld converts a point of the screen, such as the cursor, to the world.
func (c *Camera) ToWorld(x, y int) (float64, float64) {
	return math.Floor(float64(x)/c.Zoom) + math.Floor(c.X),
		math.Floor(float64(y)/c.Zoom) + math.Floor(c.Y)
}

// Follow moves the camera towards a point, which ends up in the middle of the
// view. A higher sharpness gets there sooner.
func (c *Camera) Follow(x, y, sharpness, dt float64) {
	t := 1 - math.Exp(-sharpness*dt)
	c.X += (x - float64(c.Width)/2 - c.X) * t
	c.Y += (y - float64(c.Height)/2 - c.Y) * t
}

// SetZoom changes how much of the world fits in the screen. The center stays.
func (c *Camera) SetZoom(zoom float64) {
	centerX, centerY := c.X+float64(c.Width)/2, c.Y+float64(c.Height)/2
	c.Zoom = zoom
	c.Width = int(math.Ceil(screenWidth / zoom))
	c.Height = int(math.Ceil(screenHeight / zoom))
	c.X, c.Y = centerX-float64(c.Width)/2, centerY-float64(c.Height)/2
}

// ClampTo keeps the camera inside a map that goes from (0, 0) to (width, height).
func (c *Camera) ClampTo(width, height float64) {
	c.X = clampView(c.X, float64(c.Width), width)
	c.Y = clampView(c.Y, float64(c.Height), height)
}

func clampView(start, view, world float64) float64 {
	if world < view {
		return (world - view) / 2 // a small map goes in the middle
	}
	return min(max(start, 0), world-view)
}
