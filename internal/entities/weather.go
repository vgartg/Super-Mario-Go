package entities

import (
	"math"

	"mario/internal/engine"
)

// drawWeather fills the air with whatever suits the biome. It is computed from
// the frame number, so nothing has to be stored.
func (w *World) drawWeather(c engine.Canvas) {
	biome := w.Segment(engine.TileAt(w.Cam.X) + 8).Biome
	wind := w.Wind()
	n, sprite := 0, ""
	vx, vy := 0.0, 0.0
	switch biome {
	case "snow":
		n, sprite, vx, vy = 26, "fx/snow", -0.3, 0.6
	case "castle":
		n, sprite, vx, vy = 6, "fx/ember", 0.1, -0.35
	case "desert", "sky":
		if wind == 0 {
			return
		}
		n, sprite = 14, "fx/dust"
	default:
		return
	}
	if w.Area().Wind != 0 {
		vx += w.Area().Wind * 3
	}
	n = n * int(w.Cam.View) / engine.ScreenW
	for i := range n {
		f := float64(w.Frame) - w.lag()
		x := math.Mod(float64(i*97)+f*vx*(1+float64(i%3)*0.3)-w.Cam.X*0.5, w.Cam.View)
		y := math.Mod(float64(i*61)+f*vy*(1+float64(i%4)*0.2), engine.ScreenH)
		if x < 0 {
			x += w.Cam.View
		}
		if y < 0 {
			y += engine.ScreenH
		}
		c.Sprite(sprite, w.Cam.X+x, y+math.Sin(f/20+float64(i))*3, engine.DrawOpts{Alpha: 0.8})
	}
}
