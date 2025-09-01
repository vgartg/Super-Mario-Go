// Package ui draws the HUD, menus and text screens.
package ui

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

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
	c.TextTint(s, float64(engine.ScreenW-len(s)*8)/2, y, col)
}

// HUD draws the four columns at the top.
func HUD(c *assets.Canvas, w *entities.World, name string, frame int) {
	c.Text("MARIO", 24, 8)
	c.Text(fmt.Sprintf("%06d", w.Score), 24, 16)
	c.Sprite("ui/coin", 88, 16, engine.DrawOpts{})
	c.Text(fmt.Sprintf("x%02d", w.Coins), 96, 16)
	c.Text("WORLD", 144, 8)
	c.Text(name, 144+float64(40-len(name)*8)/2, 16)
	if w.Endless {
		c.Text("DIST", 200, 8)
		c.Text(fmt.Sprintf("%4d", int(w.Mario.X)/engine.Tile), 200, 16)
	} else {
		c.Text("TIME", 200, 8)
		col := White
		if w.Time <= 100 && frame/16%2 == 0 {
			col = Orange
		}
		c.TextTint(fmt.Sprintf(" %03d", w.Time), 200, 16, col)
	}
	x := 24.0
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
	c.Rect(0, 0, engine.ScreenW, engine.ScreenH, color.RGBA{0, 0, 0, alpha})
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
func Iris(dst *ebiten.Image, cx, cy, r float64) {
	for y := range engine.ScreenH {
		dy := float64(y) + 0.5 - cy
		half := 0.0
		if math.Abs(dy) < r {
			half = math.Sqrt(r*r - dy*dy)
		}
		left, right := cx-half, cx+half
		if left > 0 {
			vector.FillRect(dst, 0, float32(y), float32(left), 1, Black, false)
		}
		if right < engine.ScreenW {
			vector.FillRect(dst, float32(right), float32(y), float32(engine.ScreenW-right), 1, Black, false)
		}
	}
}
