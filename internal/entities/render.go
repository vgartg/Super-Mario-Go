package entities

import (
	"image/color"
	"math"

	"mario/internal/engine"
	"mario/internal/level"
)

func rgb(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

var skies = map[string]color.RGBA{
	"overworld":   rgb(0x6888FC),
	"night":       rgb(0x000000),
	"underground": rgb(0x000000),
	"castle":      rgb(0x000000),
	"underwater":  rgb(0x0078F8),
	"desert":      rgb(0x6888FC),
	"snow":        rgb(0x3CBCFC),
	"forest":      rgb(0x3CBCFC),
	"cave":        rgb(0x000000),
	"sky":         rgb(0x6888FC),
}

// Sky is the background colour behind the camera.
func (w *World) Sky() color.RGBA {
	return skies[w.Segment(engine.TileAt(w.Cam.X+engine.ScreenW/2)).Biome]
}

// decor repeats every 48 tiles, like the scenery of the original.
type decor struct {
	sprite string
	x      int     // tile inside the period
	y      float64 // top edge, or height above the ground when negative
	drift  float64 // parallax: 0 is glued to the level
}

const decorPeriod = 48

func clouds(suffix string) []decor {
	return []decor{
		{"bg/cloud1" + suffix, 8, 40, 0}, {"bg/cloud1" + suffix, 19, 24, 0},
		{"bg/cloud3" + suffix, 27, 40, 0}, {"bg/cloud2" + suffix, 36, 24, 0},
	}
}

var scenery = map[string][]decor{
	"overworld": append(clouds(""),
		decor{"bg/hill_big", 0, -35, 0}, decor{"bg/hill_small", 16, -19, 0},
		decor{"bg/bush3", 11, -16, 0}, decor{"bg/bush1", 23, -16, 0}, decor{"bg/bush2", 41, -16, 0}),
	"night": append(clouds(""),
		decor{"bg/hill_big_gray", 0, -35, 0}, decor{"bg/pine_small", 13, -32, 0},
		decor{"bg/pine_big", 21, -48, 0}, decor{"bg/fence", 24, -16, 0}, decor{"bg/fence", 25, -16, 0},
		decor{"bg/bush2", 41, -16, 0}),
	"desert": append(clouds(""),
		decor{"bg/pyramid", 2, -48, 0.3}, decor{"bg/hill_small_sand", 16, -19, 0},
		decor{"bg/cactus", 12, -40, 0}, decor{"bg/cactus", 29, -40, 0}, decor{"bg/hill_big_sand", 35, -35, 0}),
	"snow": append(clouds(""),
		decor{"bg/hill_big_white", 0, -35, 0}, decor{"bg/pine_big_white", 13, -48, 0},
		decor{"bg/pine_small_white", 16, -32, 0}, decor{"bg/bush_white2", 24, -16, 0},
		decor{"bg/fence_white", 31, -16, 0}, decor{"bg/fence_white", 32, -16, 0}, decor{"bg/pine_big_white", 40, -48, 0}),
	"forest": append(clouds(""),
		decor{"bg/tree", 1, -56, 0}, decor{"bg/pine_big", 7, -48, 0}, decor{"bg/bush3", 11, -16, 0},
		decor{"bg/tree", 18, -56, 0}, decor{"bg/pine_small", 23, -32, 0}, decor{"bg/tree", 30, -56, 0},
		decor{"bg/bush2", 35, -16, 0}, decor{"bg/pine_big", 43, -48, 0}),
	"cave": {
		{"bg/stalactite", 4, 64, 0}, {"bg/stalactite", 9, 64, 0}, {"bg/stalactite", 17, 64, 0},
		{"bg/stalactite", 26, 64, 0}, {"bg/stalactite", 33, 64, 0}, {"bg/stalactite", 41, 64, 0},
	},
	"sky": append(clouds(""),
		decor{"bg/cloud2", 3, 120, 0.4}, decor{"bg/cloud1", 14, 160, 0.4},
		decor{"bg/cloud3", 22, 100, 0.4}, decor{"bg/cloud1", 44, 140, 0.4}),
	"underwater": {
		{"fx/bubble", 6, 90, 0.2}, {"fx/bubble", 21, 140, 0.2}, {"fx/bubble", 37, 70, 0.2},
	},
}

// Draw renders the visible part of the world on a canvas whose offset is
// already set to the camera.
func (w *World) Draw(c engine.Canvas) {
	x0 := engine.TileAt(w.Cam.X)
	w.drawDecor(c, x0)
	z := w.zone()
	for _, e := range z.ents {
		if e.Layer() == layerBack {
			e.Draw(c)
		}
	}
	m := &w.Mario
	inPipe := m.state == stPipeDown || m.state == stPipeUp || m.state == stPipeRight
	if inPipe {
		m.Draw(c)
	}
	for tx := x0 - 1; tx <= x0+engine.ScreenW/tile+1; tx++ {
		set := w.Segment(tx).Tileset
		for ty := 0; ty < level.Height; ty++ {
			w.drawTile(c, set, tx, ty)
		}
	}
	for _, e := range z.ents {
		if e.Layer() == layerFront {
			e.Draw(c)
		}
	}
	if !inPipe {
		m.Draw(c)
	}
	for i := range w.fx {
		w.fx[i].draw(c)
	}
	w.drawWeather(c)
	w.drawWarpText(c)
}

func (w *World) drawDecor(c engine.Canvas, x0 int) {
	biome := w.Segment(x0 + 8).Biome
	for _, d := range scenery[biome] {
		shift := w.Cam.X * d.drift
		first := int(math.Floor((w.Cam.X-shift)/tile/decorPeriod)) - 1
		for p := first; p <= first+2; p++ {
			tx := p*decorPeriod + d.x
			x := float64(tx*tile) + shift
			if tx < 0 || x > w.Cam.X+engine.ScreenW || x < w.Cam.X-100 {
				continue
			}
			y := d.y
			if d.sprite == "bg/stalactite" && (!w.Solid(tx, 3) || w.Solid(tx, 4)) {
				continue // nothing to hang from
			}
			if y < 0 {
				if d.drift == 0 && !w.flatAt(tx, d.sprite) {
					continue
				}
				y += 13 * tile
			}
			c.Sprite(d.sprite, x, y, engine.DrawOpts{})
		}
	}
}

// flatAt keeps hills and bushes away from pits.
func (w *World) flatAt(tx int, sprite string) bool {
	n := 1
	switch {
	case len(sprite) > 11 && sprite[:11] == "bg/hill_big":
		n = 5
	case sprite[:7] == "bg/hill", sprite[:7] == "bg/tree", sprite == "bg/bush2":
		n = 3
	case sprite == "bg/bush3":
		n = 4
	case sprite[:7] == "bg/pine", sprite == "bg/bush1":
		n = 2
	}
	for i := range n {
		if !w.Solid(tx+i, 13) {
			return false
		}
	}
	return true
}

func (w *World) drawTile(c engine.Canvas, set string, tx, ty int) {
	t := w.At(tx, ty)
	name := level.Defs[t].Sprite
	if name == "" {
		return
	}
	x, y := float64(tx*tile), float64(ty*tile)
	blink := [...]int{1, 1, 1, 2, 3, 2}[w.Frame/8%6]
	switch {
	case t == level.Ground:
		if !level.IsSolid(w.At(tx, ty-1)) {
			name = "ground_top"
		}
	case level.IsBrick(t):
		name = "brick2"
		if w.At(tx, ty-1) == level.Empty {
			name = "brick1"
		}
	case level.IsQuestion(t):
		name += string(rune('0' + blink))
	case t == level.Coin:
		c.Sprite("coin/idle"+string(rune('0'+blink)), x, y, engine.DrawOpts{})
		return
	case t == level.LavaTop || t == level.WaterTop:
		name += string(rune('1' + w.Frame/16%2))
	}
	for _, b := range w.bumps {
		if b.x == tx && b.y == ty {
			y -= math.Sin(float64(b.t)/12*math.Pi) * 8
		}
	}
	c.Sprite("tile/"+set+"/"+name, x, y, engine.DrawOpts{})
}

func (w *World) drawWarpText(c engine.Canvas) {
	shown := false
	for _, s := range w.Area().Secrets {
		if s.Type != "warp" {
			continue
		}
		c.Text(string(rune('0'+s.N)), float64(s.X*tile+12), float64(s.Y*tile-24))
		if !shown {
			c.Text("WELCOME TO WARP ZONE!", float64(s.X*tile-20), float64(s.Y*tile-56))
			shown = true
		}
	}
}
