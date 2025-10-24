// Package engine contains the pieces that know nothing about Mario himself:
// the fixed-step loop, input, camera and tile collisions.
package engine

import "image/color"

const (
	ScreenW = 256 // width of the original screen, the visible part can be wider
	ScreenH = 240
	Tile    = 16
	TPS     = 60
)

// Updatable is anything that advances with the simulation. dt is measured in
// frames, so the normal value is 1.
type Updatable interface {
	Update(dt float64)
}

// Drawable is anything that can render itself.
type Drawable interface {
	Draw(c Canvas)
}

// Collidable is anything with a hitbox in the world.
type Collidable interface {
	Bounds() Rect
}

// DrawOpts tweaks how a sprite is drawn.
type DrawOpts struct {
	FlipX, FlipY bool
	Alpha        float64 // 0 means opaque
	White        bool    // draw as a solid white silhouette
	Clip         Rect    // draw only inside this box, unless it is empty
}

// Canvas is the only drawing API entities see. Keeping it an interface lets
// the whole simulation run without a window, which the tests rely on.
type Canvas interface {
	Sprite(name string, x, y float64, o DrawOpts)
	Rect(x, y, w, h float64, c color.RGBA)
	Text(s string, x, y float64)
}

// Rect is an axis-aligned box in world pixels.
type Rect struct{ X, Y, W, H float64 }

func (r Rect) Right() float64  { return r.X + r.W }
func (r Rect) Bottom() float64 { return r.Y + r.H }
func (r Rect) CX() float64     { return r.X + r.W/2 }
func (r Rect) CY() float64     { return r.Y + r.H/2 }

// Overlaps reports whether two boxes share any area.
func (r Rect) Overlaps(o Rect) bool {
	return r.X < o.Right() && o.X < r.Right() && r.Y < o.Bottom() && o.Y < r.Bottom()
}
