package main

// Bullet is small, and where it lives depends on who keeps it.
type Bullet struct{ X, Y, SpeedX, SpeedY float64 }

var flying *Bullet

// landing uses a bullet and forgets it: it never leaves the function.
func landing(x, y, seconds float64) (float64, float64) {
	b := &Bullet{X: x, Y: y, SpeedX: 300}
	return b.X + b.SpeedX*seconds, b.Y + b.SpeedY*seconds
}

// fire gives the bullet to somebody who keeps it after the function is over.
func fire(x, y float64) {
	flying = &Bullet{X: x, Y: y, SpeedX: 300}
}
