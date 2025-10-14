// Package ui draws the HUD, menus and text screens.
package ui

import (
	"fmt"
	"image/color"
	"math"

	"mario/internal/assets"
	"mario/internal/engine"
	"mario/internal/entities"
)

// Text colours.
var (
	White  = color.RGBA{252, 252, 252, 255}
	Gray   = color.RGBA{124, 124, 124, 255}
	Yellow = color.RGBA{248, 184, 0, 255}
	Orange = color.RGBA{252, 160, 68, 255}
	Black  = color.RGBA{0, 0, 0, 255}
)

// Center draws a line in the middle of the screen.
func Center(c *assets.Canvas, s string, y float64, col color.RGBA) {
	c.TextTint(s, math.Floor((c.W-float64(len(s)*8))/2), y, col)
}

// HUD spreads the four columns over the top of the screen.
func HUD(c *assets.Canvas, w *entities.World, name string, frame int) {
	at := func(x float64) float64 { return math.Floor(x * c.W / engine.ScreenW) }
	score, coins, world, clock := at(24), at(88), at(144), at(200)
	c.Text("MARIO", score, 8)
	c.Text(fmt.Sprintf("%06d", w.Score), score, 16)
	c.Sprite("ui/coin", coins, 16, engine.DrawOpts{})
	c.Text(fmt.Sprintf("x%02d", w.Coins), coins+8, 16)
	c.Text("WORLD", world, 8)
	c.Text(name, world+float64(40-len(name)*8)/2, 16)
	if w.Endless {
		c.Text("DIST", clock, 8)
		c.Text(fmt.Sprintf("%4d", int(w.Mario.X)/engine.Tile), clock, 16)
	} else {
		c.Text("TIME", clock, 8)
		col := White
		if w.Time <= 100 && frame/16%2 == 0 {
			col = Orange
		}
		c.TextTint(fmt.Sprintf(" %03d", w.Time), clock, 16, col)
	}
	x := score
	icon := func(on bool, name string) {
		if on {
			c.Sprite(name, x, 27, engine.DrawOpts{})
			x += 10
		}
	}
	icon(w.Feather, "ui/feather")
	icon(w.Shield, "ui/shield")
	icon(w.Magnet > 0 && (w.Magnet > 180 || frame/8%2 == 0), "ui/magnet")
	for range w.Mario.Keys {
		icon(true, "ui/key")
	}
}

// Box draws a framed panel.
func Box(c *assets.Canvas, x, y, w, h float64) {
	c.Rect(x, y, w, h, White)
	c.Rect(x+2, y+2, w-4, h-4, Black)
}

// Shade darkens the whole screen.
func Shade(c *assets.Canvas, alpha uint8) {
	c.Rect(c.OX, c.OY, c.Frame.View, engine.ScreenH, color.RGBA{0, 0, 0, alpha})
}

// Item is a menu line. Left and Right react to the arrows if set.
type Item struct {
	Label  string
	Value  func() string
	Pick   func()
	Adjust func(d int)
	Off    bool
}

// Menu is a vertical list with a mushroom cursor.
type Menu struct {
	Items  []Item
	Cursor int
	Beep   func(name string)
}

// Update moves the cursor and runs the chosen item.
func (m *Menu) Update(in *engine.Input) {
	step := 0
	if in.Pressed(engine.BtnDown) {
		step = 1
	} else if in.Pressed(engine.BtnUp) {
		step = -1
	}
	for i := 0; step != 0 && i < len(m.Items); i++ {
		m.Cursor = (m.Cursor + step + len(m.Items)) % len(m.Items)
		if !m.Items[m.Cursor].Off {
			m.Beep("select")
			break
		}
	}
	it := m.Items[m.Cursor]
	if it.Adjust != nil {
		if in.Pressed(engine.BtnLeft) {
			it.Adjust(-1)
			m.Beep("select")
		} else if in.Pressed(engine.BtnRight) {
			it.Adjust(1)
			m.Beep("select")
		}
	}
	if it.Pick != nil && in.Pressed(engine.BtnStart|engine.BtnJump) {
		m.Beep("coin")
		it.Pick()
	}
}

// Draw prints the items from x, y down.
func (m *Menu) Draw(c *assets.Canvas, x, y, gap float64) {
	for i, it := range m.Items {
		col := White
		if it.Off {
			col = Gray
		}
		s := it.Label
		if it.Value != nil {
			s += it.Value()
		}
		c.TextTint(s, x, y+float64(i)*gap, col)
		if i == m.Cursor {
			c.Sprite("ui/cursor", x-14, y+float64(i)*gap, engine.DrawOpts{})
		}
	}
}

// Bar shows a 0..10 value.
func Bar(v int) string {
	s := ""
	for i := range 10 {
		if i < v {
			s += "="
		} else {
			s += "-"
		}
	}
	return s
}

// Iris covers everything outside a circle, for level transitions.
func Iris(c *assets.Canvas, cx, cy, r float64) {
	step := 1 / c.Frame.Zoom
	full := func(y, h float64) {
		if h > 0 {
			c.Rect(c.OX, c.OY+y, c.Frame.View, h, Black)
		}
	}
	top := math.Max(0, math.Floor((cy-r)/step)*step)
	bottom := math.Min(engine.ScreenH, math.Ceil((cy+r)/step)*step)
	full(0, top)
	full(bottom, engine.ScreenH-bottom)
	for y := top; y < bottom; y += step {
		dy := y + step/2 - cy
		half := math.Sqrt(math.Max(0, r*r-dy*dy))
		if left := cx - half; left > 0 {
			c.Rect(c.OX, c.OY+y, left, step, Black)
		}
		if right := cx + half; right < c.Frame.View {
			c.Rect(c.OX+right, c.OY+y, c.Frame.View-right+1, step, Black)
		}
	}
}
