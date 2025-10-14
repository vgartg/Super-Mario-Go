package entities

import (
	"fmt"
	"strconv"

	"mario/internal/engine"
)

// particle is a purely decorative thing: it never affects the game.
type particle struct {
	kind       string // sprite prefix, or empty for a score popup
	text       string
	frames     int
	x, y       float64
	vx, vy, g  float64
	life, left int
	upside     bool
}

const maxParticles = 160

func (w *World) emit(p particle) {
	if w.Quiet || len(w.fx) >= maxParticles {
		return
	}
	p.left = p.life
	w.fx = append(w.fx, p)
}

func (w *World) updateFX(dt float64) {
	keep := w.fx[:0]
	for _, p := range w.fx {
		p.x += p.vx * dt
		p.y += p.vy * dt
		p.vy += p.g * dt
		if p.left--; p.left > 0 {
			keep = append(keep, p)
		}
	}
	w.fx = keep
	bumps := w.bumps[:0]
	for _, b := range w.bumps {
		if b.t++; b.t < 12 {
			bumps = append(bumps, b)
		}
	}
	w.bumps = bumps
}

func (w *World) popup(points int, x, y float64) {
	s := strconv.Itoa(points)
	if points < 0 {
		s = "1UP"
	}
	w.emit(particle{text: s, x: x, y: y - 8, vy: -0.7, life: 45})
}

func (w *World) puff(x, y float64) {
	w.emit(particle{kind: "fx/dust", x: x - 4, y: y, vx: w.fxRand() - 0.5, vy: -0.3, life: 14})
}

func (w *World) sparkle(x, y float64) {
	for i := range 4 {
		w.emit(particle{kind: "fx/spark", x: x, y: y, vx: float64(i%2*2-1) * 0.6, vy: float64(i/2*2-1) * 0.6, life: 14})
	}
}

func (w *World) bubble(x, y float64) {
	w.emit(particle{kind: "fx/bubble", x: x - 4, y: y, vy: -0.5, life: 120})
}

func (w *World) debris(tx, ty int) {
	x, y := float64(tx*tile), float64(ty*tile)
	for i := range 4 {
		w.emit(particle{
			kind: "fx/chunk", frames: 4,
			x: x + float64(i%2*8), y: y + float64(i/2*8),
			vx: float64(i%2*2-1) * 1.1, vy: -5 + float64(i/2)*1.8, g: 0.3, life: 90,
		})
	}
}

func (w *World) boom(x, y float64) {
	w.emit(particle{kind: "fx/boom", frames: 3, x: x - 8, y: y - 8, life: 18})
}

func (w *World) popCoin(tx, ty int) {
	w.emit(particle{kind: "coin/spin", frames: 4, x: float64(tx*tile + 4), y: float64(ty*tile - 16), vy: -5, g: 0.35, life: 28})
}

// fxRand keeps decoration from disturbing the game's own random numbers.
func (w *World) fxRand() float64 { return float64((w.Frame*7919+len(w.fx)*104729)%1000) / 1000 }

// draw shows a particle a fraction of a frame before its current place.
func (p *particle) draw(c engine.Canvas, lag float64) {
	x, y := p.x-p.vx*lag, p.y-(p.vy-p.g)*lag
	if p.text != "" {
		for i, r := range p.text {
			c.Sprite("font/small"+string(r), x+float64(i*5), y, engine.DrawOpts{})
		}
		return
	}
	name := p.kind
	if p.frames > 0 {
		f := (p.life - p.left) * p.frames / p.life
		if p.kind != "fx/boom" {
			f = (p.life - p.left) / 4 % p.frames
		}
		name += fmt.Sprint(f + 1)
	}
	c.Sprite(name, x, y, engine.DrawOpts{FlipY: p.upside})
}
