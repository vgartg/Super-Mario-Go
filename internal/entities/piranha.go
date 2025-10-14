package entities

import (
	"fmt"
	"math"

	"mario/internal/engine"
	"mario/internal/level"
)

func init() {
	// X and Y point at the top left tile of the pipe.
	register("piranha", func(w *World, e level.Entity) Entity {
		p := &Piranha{foe: foe{skin: "piranha", corpse: "bite1"}}
		p.Rect = engine.Rect{X: e.X*tile + 10, Y: e.Y * tile, W: 12, H: 22}
		p.mouth = e.Y * tile
		if w.tinted("") != "" {
			p.skin = "piranha_blue"
		}
		return p
	})
}

// Piranha lives in a pipe and stays there while Mario is next to it.
type Piranha struct {
	foe
	mouth float64 // top of the pipe
	out   float64 // how far it has come out
	was   float64 // the same, one frame ago
	wait  int
	down  bool
}

func (p *Piranha) Clone() Entity { c := *p; return &c }
func (p *Piranha) Layer() int    { return layerBack }

func (p *Piranha) Update(dt float64) {
	p.was = p.out
	if p.wait > 0 {
		p.wait--
		return
	}
	const reach = 24
	if p.down {
		p.out = math.Max(0, p.out-0.75*dt)
		if p.out == 0 {
			p.down, p.wait = false, 70
		}
	} else {
		if p.out == 0 && math.Abs(p.w.Mario.CX()-p.CX()) < 32 {
			return
		}
		p.out = math.Min(reach, p.out+0.75*dt)
		if p.out == reach {
			p.down, p.wait = true, 60
		}
	}
	p.Y = p.mouth - p.out + 2
	if p.out == 0 {
		p.Y = p.mouth + 8 // out of reach
	}
}

func (p *Piranha) Stomp(m *Mario) { p.Touch(m) }

func (p *Piranha) Touch(m *Mario) {
	if p.out > 6 {
		m.Hurt()
	}
}

func (p *Piranha) Knock(dir float64, by Cause) bool {
	if p.out < 6 || by == ByBump {
		return false
	}
	p.Dead = true
	p.w.boom(p.CX(), p.CY())
	return true
}

func (p *Piranha) Draw(c engine.Canvas) {
	if p.out > 0 {
		c.Sprite(fmt.Sprintf("%s/bite%d", p.skin, p.anim(2, 8)), p.X-2, p.mouth-p.out+(p.out-p.was)*p.w.lag(), engine.DrawOpts{})
	}
}
