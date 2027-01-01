package main

// Add returns the sum of two vectors.
func (v Vec) Add(w Vec) Vec { return Vec{X: v.X + w.X, Y: v.Y + w.Y} }

// Scale makes a vector longer or shorter.
func (v Vec) Scale(k float64) Vec { return Vec{X: v.X * k, Y: v.Y * k} }

// fall moves something that has a speed and a weight, for dt seconds.
func fall(pos, vel, gravity Vec, dt float64) Vec {
	return pos.Add(vel.Scale(dt)).Add(gravity.Scale(0.5 * dt * dt))
}

// fallInSteps does the same, with a name for every piece.
func fallInSteps(pos, vel, gravity Vec, dt float64) Vec {
	bySpeed := vel.Scale(dt)
	byGravity := gravity.Scale(0.5 * dt * dt)
	return pos.Add(bySpeed).Add(byGravity)
}
