package entities

import (
	"fmt"

	"mario/internal/engine"
	"mario/internal/level"
)

func init() {
	for _, kind := range []string{"mushroom", "oneup", "flower", "star", "feather", "shield", "magnet"} {
		register(kind, func(_ *World, e level.Entity) Entity {
			p := &Item{Base: at(e, 14, 14), kind: kind}
			p.Dir = 1
			if e.Arg == "block" {
				p.rise = tile
			}
			return p
		})
	}
	register("key", func(_ *World, e level.Entity) Entity {
		return &Item{Base: at(e, 12, 15), kind: "key"}
	})
}

// Item is anything useful Mario can pick up.
type Item struct {
	Base
	kind string
	rise float64 // pixels left to climb out of the block
}

func (p *Item) Clone() Entity { c := *p; return &c }

func (p *Item) Layer() int {
	if p.rise > 0 {
		return layerBack
	}
	return layerFront
}

const (
	starTime   = 600
	magnetTime = 1200
)

func (p *Item) Update(dt float64) {
	if p.rise > 0 {
		p.rise -= 0.5 * dt
		p.Y -= 0.5 * dt
		if p.rise <= 0 && (p.kind == "mushroom" || p.kind == "oneup" || p.kind == "star") {
			p.VX = 1
		}
		return
	}
	switch p.kind {
	case "mushroom", "oneup":
		if p.fall(dt, foeGravity, fallLimit) {
			p.turn()
		}
	case "star":
		if p.fall(dt, 0.14, 3) {
			p.turn()
		}
		if p.Ground {
			p.VY = -3.2
		}
	case "feather":
		// Glides down slowly, swaying a little.
		p.VX = 0.6 * float64(1-p.Age/40%2*2)
		p.fall(dt, 0.02, 0.6)
	case "key":
		p.fall(dt, foeGravity, fallLimit)
	}
}

// hop is called when the block under the item is hit.
func (p *Item) hop() {
	if p.rise <= 0 && p.kind != "key" {
		p.VY = -3
		p.turn()
	}
}

// Collect implements Pickup.
func (p *Item) Collect(m *Mario) {
	if p.rise > 0 {
		return
	}
	w := p.w
	p.Dead = true
	switch p.kind {
	case "oneup":
		w.OneUp(p.X, p.Y)
		return
	case "key":
		m.Keys++
		w.Play("key")
		w.Award(500, p.X, p.Y)
		return
	case "mushroom":
		m.Grow(Big)
	case "flower":
		if w.Power == Small {
			m.Grow(Big)
		} else {
			m.Grow(Fire)
		}
	case "star":
		m.Star = starTime
	case "feather":
		w.Feather = true
	case "shield":
		w.Shield = true
	case "magnet":
		w.Magnet = magnetTime
	}
	w.Play("powerup")
	w.Award(1000, p.X, p.Y)
	w.sparkle(p.X+4, p.Y+4)
}

func (p *Item) Draw(c engine.Canvas) {
	name := "item/" + p.kind
	if p.kind == "flower" || p.kind == "star" {
		name += fmt.Sprint(p.anim(4, 4))
	}
	c.Sprite(name, p.X-1, p.Bottom()-tile, engine.DrawOpts{})
}

// pullCoins lets the magnet collect every coin close to Mario.
func (w *World) pullCoins() {
	const reach = 4
	m := &w.Mario
	if w.Magnet <= 0 || !m.solid() {
		return
	}
	cx, cy := engine.TileAt(m.CX()), engine.TileAt(m.CY())
	for tx := cx - reach; tx <= cx+reach; tx++ {
		for ty := cy - reach; ty <= cy+reach; ty++ {
			if w.At(tx, ty) != level.Coin {
				continue
			}
			w.Set(tx, ty, level.Empty)
			w.AddCoin()
			x, y := float64(tx*tile+4), float64(ty*tile)
			w.emit(particle{kind: "coin/spin", frames: 4, x: x, y: y, vx: (m.CX() - x) / 12, vy: (m.CY() - y) / 12, life: 12})
		}
	}
}
