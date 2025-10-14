package engine

import "math"

// Camera follows the player to the right and never scrolls back.
type Camera struct {
	X     float64
	View  float64 // width of the visible part in pixels
	Shake float64 // current shake amplitude in pixels
	width float64 // width of the area in pixels
}

// NewCamera makes a camera for an area.
func NewCamera(view, width float64) Camera {
	c := Camera{View: view}
	c.Resize(width)
	return c
}

// Anchor is how far from the left edge the player is kept while running.
func Anchor(view float64) float64 { return view * 112 / ScreenW }

// maxScroll smooths out the jump after the camera was held back.
const maxScroll = 4

// Resize tells the camera how wide the area is.
func (c *Camera) Resize(width float64) {
	c.width = width
	if c.limit() < c.min() || c.X < c.min() {
		c.X = c.min()
	}
}

// min is negative in rooms narrower than the screen: those sit in the middle.
func (c *Camera) min() float64 { return math.Min(0, (c.width-c.View)/2) }

func (c *Camera) limit() float64 { return math.Max(c.min(), c.width-c.View) }

// Right is the right edge of the visible part.
func (c *Camera) Right() float64 { return c.X + c.View }

// Follow scrolls towards a player at world position px.
func (c *Camera) Follow(px float64) {
	want := math.Min(math.Min(px-Anchor(c.View), c.limit()), c.X+maxScroll)
	c.X = math.Max(c.X, want)
	if c.Shake > 0 {
		c.Shake = math.Max(0, c.Shake-0.15)
	}
}

// Jump places the camera for a fresh start at px.
func (c *Camera) Jump(px float64) {
	c.X = math.Max(c.min(), math.Min(px-Anchor(c.View)/2, c.limit()))
}

// Zoom changes the visible width and keeps the player where they were on the
// screen, relative to its size.
func (c *Camera) Zoom(view float64) {
	x := c.X + Anchor(c.View) - Anchor(view)
	c.View = view
	c.X = math.Max(c.min(), math.Min(x, c.limit()))
}

// Offset is the draw offset including shake.
func (c *Camera) Offset(frame int) (x, y float64) {
	if c.Shake <= 0 {
		return c.X, 0
	}
	return c.X + math.Sin(float64(frame)*1.9)*c.Shake, math.Cos(float64(frame)*2.7) * c.Shake
}
