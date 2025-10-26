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
	return skies[w.Segment(engine.TileAt(w.right()/2)).Biome]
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
	"clouds": clouds(""),
	"trees": append(clouds(""),
		decor{"bg/pine_small", 11, -32, 0}, decor{"bg/pine_big", 13, -48, 0}, decor{"bg/pine_small", 14, -32, 0},
		decor{"bg/fence", 16, -16, 0}, decor{"bg/fence", 17, -16, 0}, decor{"bg/fence", 18, -16, 0}, decor{"bg/fence", 19, -16, 0},
		decor{"bg/pine_big", 21, -48, 0}, decor{"bg/pine_big", 23, -48, 0}, decor{"bg/fence", 24, -16, 0}, decor{"bg/fence", 25, -16, 0},
		decor{"bg/pine_big", 39, -48, 0}, decor{"bg/pine_small", 41, -32, 0}, decor{"bg/fence", 42, -16, 0}, decor{"bg/fence", 43, -16, 0},
		decor{"bg/pine_small", 45, -32, 0}),
	"desert": append(clouds(""),
		decor{"bg/pyramid", 2, -48, 0}, decor{"bg/hill_small_sand", 16, -19, 0},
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

// jumpy is the longest way anything moves in a frame. Longer ones are
// teleports, and those should not be smoothed.
const jumpy = 12

// Show calls draw with the world as it looks between its last two frames:
// blend 0 is the previous one, 1 is the current one. View is the visible width,
// which may differ from the one the world runs with.
func (w *World) Show(view, blend float64, draw func(camX, camY float64)) {
	mix := func(from, to float64) float64 {
		if math.Abs(to-from) > jumpy {
			return to
		}
		return from + (to-from)*blend
	}
	cam := w.Cam
	m := &w.Mario
	mx, my := m.X, m.Y
	ents := w.zone().ents
	at := make([][2]float64, len(ents))
	for i, e := range ents {
		b := e.base()
		at[i] = [2]float64{b.X, b.Y}
		b.X, b.Y = mix(b.px, b.X), mix(b.py, b.Y)
	}
	m.X, m.Y = mix(m.px, m.X), mix(m.py, m.Y)
	w.Cam.X = mix(w.camX, w.Cam.X)
	if view != w.Cam.View {
		w.Cam.Zoom(view)
	}
	w.blend = blend

	draw(w.Cam.Offset(w.Frame))

	w.blend = 1
	w.Cam = cam
	m.X, m.Y = mx, my
	for i, e := range ents {
		b := e.base()
		b.X, b.Y = at[i][0], at[i][1]
	}
}

// lag is how much of the last frame has not been shown yet.
func (w *World) lag() float64 { return 1 - w.blend }

// Draw renders the visible part of the world on a canvas whose offset is
// already set to the camera.
func (w *World) Draw(c engine.Canvas) {
	x0 := engine.TileAt(w.Cam.X)
	x1 := engine.TileAt(w.right()) + 1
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
	for tx := x0 - 1; tx <= x1; tx++ {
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
		w.fx[i].draw(c, w.lag())
	}
	w.drawWeather(c)
	w.drawWarpText(c)
}

func (w *World) drawDecor(c engine.Canvas, x0 int) {
	biome := w.Segment(x0 + 8).Biome
	if d := w.Area().Decor; d != "" {
		biome = d
	}
	last := int(w.Cam.View)/tile/decorPeriod + 2
	for _, d := range scenery[biome] {
		shift := w.Cam.X * d.drift
		first := int(math.Floor((w.Cam.X-shift)/tile/decorPeriod)) - 1
		for p := first; p <= first+last; p++ {
			tx := p*decorPeriod + d.x
			x := float64(tx*tile) + shift
			if tx < 0 || x > w.right() || x < w.Cam.X-100 {
				continue
			}
			y := d.y
			if d.sprite == "bg/stalactite" && (!w.Solid(tx, 3) || w.Solid(tx, 4)) {
				continue // nothing to hang from
			}
			if y < 0 {
				if !w.flatAt(tx, d.sprite) {
					continue
				}
				y += 13 * tile
			}
			c.Sprite(d.sprite, x, y, engine.DrawOpts{})
		}
	}
}

// flatAt keeps hills and bushes away from pits, spikes, castles and the pole.
func (w *World) flatAt(tx int, sprite string) bool {
	n := 1
	switch {
	case sprite == "bg/pyramid":
		n = 6
	case len(sprite) > 11 && sprite[:11] == "bg/hill_big":
		n = 5
	case sprite[:7] == "bg/hill", sprite[:7] == "bg/tree", sprite == "bg/bush2", sprite == "bg/bush_white2":
		n = 3
	case sprite == "bg/bush3":
		n = 4
	case sprite[:7] == "bg/pine", sprite == "bg/bush1":
		n = 2
	}
	for i := range n {
		if !w.Solid(tx+i, 13) || w.At(tx+i, 12) == level.Spike {
			return false
		}
	}
	x0, x1 := float64(tx*tile), float64((tx+n)*tile)
	for _, e := range w.Area().Entities {
		if e.Type != "castle" && e.Type != "flag" {
			continue
		}
		from := e.X * tile
		_, _, width := castleShape(w, from, 0, e.N == 1)
		to := from + width
		if e.Type == "flag" {
			from, to = from-tile, to+castleGap*tile
		}
		if x0 < to && x1 > from {
			return false
		}
	}
	return true
}

// tileNames keeps the sprite names ready: joining strings for every tile of
// every frame costs more than drawing them.
var tileNames = map[string]*[256][4]string{}

func namesOf(set string) *[256][4]string {
	n := tileNames[set]
	if n != nil {
		return n
	}
	n = new([256][4]string)
	for t, d := range level.Defs {
		if d.Sprite == "" {
			continue
		}
		for v := range n[t] {
			name := d.Sprite
			switch id := level.Tile(t); {
			case id == level.Coin:
				n[t][v] = "coin/idle" + string(rune('1'+min(v, 2)))
				continue
			case id == level.Ground && v == 1:
				name = "ground_top"
			case level.IsBrick(id):
				name = "brick" + string(rune('1'+min(v, 1)))
			case level.IsQuestion(id):
				name += string(rune('1' + min(v, 2)))
			case id == level.LavaTop || id == level.WaterTop:
				name += string(rune('1' + min(v, 1)))
			}
			n[t][v] = "tile/" + set + "/" + name
		}
	}
	tileNames[set] = n
	return n
}

// frame is how many columns of wall are drawn around a room that is narrower
// than the screen. It is dark behind them.
const frame = 2

// look returns the tile to draw at a column. Rooms narrower than the screen
// are framed by copies of their left wall, open places just go on.
func (w *World) look(tx, ty int) level.Tile {
	if width := w.Width(); (tx < 0 || tx >= width) && float64(width*tile) < w.Cam.View {
		if w.Solid(0, level.Height/2) && (tx < -frame || tx >= width+frame) {
			return level.Empty
		}
		tx = 0
	}
	return w.At(tx, ty)
}

func (w *World) drawTile(c engine.Canvas, set string, tx, ty int) {
	t := w.look(tx, ty)
	if level.Defs[t].Sprite == "" {
		return
	}
	x, y := float64(tx*tile), float64(ty*tile)
	v := 0
	switch {
	case t == level.Ground:
		if !level.IsSolid(w.look(tx, ty-1)) {
			v = 1
		}
	case level.IsBrick(t):
		if w.look(tx, ty-1) != level.Empty {
			v = 1
		}
	case t == level.Coin || level.IsQuestion(t):
		v = [...]int{0, 0, 0, 1, 2, 1}[w.Frame/8%6]
	case t == level.LavaTop || t == level.WaterTop:
		v = w.Frame / 16 % 2
	}
	for _, b := range w.bumps {
		if b.x == tx && b.y == ty {
			y -= math.Sin((float64(b.t)-w.lag())/12*math.Pi) * 8
		}
	}
	c.Sprite(namesOf(set)[t][v], x, y, engine.DrawOpts{})
}

func (w *World) drawWarpText(c engine.Canvas) {
	const welcome = "WELCOME TO WARP ZONE!"
	first, last, y := 0, 0, 0
	for _, s := range w.Secrets() {
		if s.Type != "warp" {
			continue
		}
		c.Text(string(rune('0'+s.N)), float64(s.X*tile+12), float64(s.Y*tile-24))
		if y == 0 {
			first, y = s.X, s.Y
		}
		last = s.X
	}
	if y > 0 {
		middle := float64(first+last+2) / 2 * tile
		c.Text(welcome, middle-float64(len(welcome)*4), float64(y*tile-56))
	}
}
