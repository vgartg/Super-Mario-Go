package engine

import "math"

// Camera follows the player to the right and never scrolls back.
type Camera struct {
	X     float64
	Limit float64 // rightmost value of X
	Shake float64 // current shake amplitude in pixels
}

// anchor is where on the screen the player ends up while running.
const anchor = 112

// maxScroll smooths out the jump after the camera was held back.
const maxScroll = 4

// Follow scrolls towards a player at world position px.
func (c *Camera) Follow(px float64) {
	want := math.Min(math.Min(px-anchor, c.Limit), c.X+maxScroll)
	c.X = math.Max(c.X, want)
	c.X = math.Max(c.X, 0)
	if c.Shake > 0 {
		c.Shake = math.Max(0, c.Shake-0.15)
	}
}

// Jump places the camera for a fresh start at px.
func (c *Camera) Jump(px float64) {
	c.X = math.Max(0, math.Min(px-anchor/2, math.Max(0, c.Limit)))
}

// Offset is the draw offset including shake.
func (c *Camera) Offset(frame int) (x, y float64) {
	if c.Shake <= 0 {
		return c.X, 0
	}
	return c.X + math.Sin(float64(frame)*1.9)*c.Shake, math.Cos(float64(frame)*2.7) * c.Shake
}
