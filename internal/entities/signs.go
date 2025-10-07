package entities

import (
	"cmp"
	"math"

	"mario/internal/engine"
	"mario/internal/level"
)

func init() {
	register("hint", func(_ *World, e level.Entity) Entity {
		return &hintSign{Base: at(e, tile, tile), name: e.Arg}
	})
	register("checkpoint", func(_ *World, e level.Entity) Entity {
		return &Checkpoint{Base: at(e, 10, tile), tx: int(e.X), ty: int(e.Y)}
	})
}

var hints = map[string]string{
	"move":   "ARROWS OR A/D TO WALK",
	"jump":   "HOLD SPACE TO JUMP HIGHER",
	"block":  "HIT ? BLOCKS FROM BELOW",
	"run":    "HOLD SHIFT TO RUN",
	"pipe":   "PRESS DOWN ON THIS PIPE",
	"key":    "FIND THE KEY TO OPEN THE DOOR",
	"ice":    "ICE IS SLIPPERY. BRAKE EARLY",
	"wind":   "THE WIND PUSHES YOU IN GUSTS",
	"spring": "HOLD JUMP ON A SPRING",
	"boo":    "LOOK AT BOO AND IT STOPS",
	"boss":   "THREE STOMPS WILL DO",
}

// touchHints replaces the lines that name keys.
var touchHints = map[string]string{
	"move": "LEFT AND RIGHT TO WALK",
	"jump": "HOLD A TO JUMP HIGHER",
	"run":  "HOLD B TO RUN",
}

// hintSign shows a tutorial line while Mario is near.
type hintSign struct {
	Base
	name string
}

func (s *hintSign) Clone() Entity { c := *s; return &c }

func (s *hintSign) Update(float64) {
	if s.w.Hints && math.Abs(s.w.Mario.CX()-s.CX()) < 3.5*tile {
		s.w.Hint = engine.Prompt(hints[s.name], cmp.Or(touchHints[s.name], hints[s.name]))
	}
}

func (s *hintSign) Draw(engine.Canvas) {}

// Checkpoint is a flag that turns red once touched.
type Checkpoint struct {
	Base
	tx, ty int
	on     bool
}

func (p *Checkpoint) Clone() Entity { c := *p; return &c }
func (p *Checkpoint) Layer() int    { return layerBack }

func (p *Checkpoint) Update(float64) {
	m := &p.w.Mario
	if p.on || !m.solid() || m.Right() < p.X {
		return
	}
	p.on = true
	if m.X < p.Right()+tile {
		p.w.Play("checkpoint")
		p.w.sparkle(p.X, p.Y)
	}
	p.w.Mid = &Spot{p.w.cur, p.tx, p.ty}
}

func (p *Checkpoint) Draw(c engine.Canvas) {
	name := "obj/checkpoint1"
	if p.on {
		name = "obj/checkpoint2"
	}
	c.Sprite(name, p.X-3, p.Bottom()-tile, engine.DrawOpts{})
}
