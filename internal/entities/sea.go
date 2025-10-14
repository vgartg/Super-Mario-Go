package entities

import (
	"fmt"
	"math"

	"mario/internal/engine"
	"mario/internal/level"
)

func init() {
	register("blooper", func(_ *World, e level.Entity) Entity {
		return &Blooper{foe: foe{Base: at(e, 12, 20), skin: "blooper", corpse: "closed"}}
	})
	register("cheep", func(_ *World, e level.Entity) Entity {
		c := &Cheep{foe: foe{Base: at(e, 14, 12), skin: "cheep", corpse: "swim1"}}
		c.VX = -0.7
		if e.Arg == "gray" {
			c.skin, c.VX = "cheep_gray", -0.45
		}
		return c
	})
	register("shoal", func(_ *World, e level.Entity) Entity {
		return &Shoal{Base: at(e, tile, tile), until: float64(e.N) * tile}
	})
	register("cheeps", func(_ *World, e level.Entity) Entity {
		return &CheepRain{Base: at(e, tile, tile), until: float64(e.N) * tile}
	})
}

// Blooper swims in jerks: up and towards Mario, then slowly down.
type Blooper struct {
	foe
	thrust int
}

func (b *Blooper) Clone() Entity { c := *b; return &c }

func (b *Blooper) Update(dt float64) {
	m := &b.w.Mario
	if b.thrust > 0 {
		b.thrust--
		b.VX = approach(b.VX, 1.2*b.Dir, 0.1)
		b.VY = approach(b.VY, -1.2, 0.1)
	} else {
		b.VX = approach(b.VX, 0, 0.1)
		b.VY = approach(b.VY, 0.6, 0.1)
		if b.Y > m.Y-8 && b.Age%20 == 0 || b.Y > 11*tile {
			b.thrust = 30
			b.Dir = sign(m.CX() - b.CX())
		}
	}
	b.drift(dt)
	b.Y = math.Max(b.Y, 3*tile)
}

func (b *Blooper) Stomp(m *Mario) { m.Hurt() }

func (b *Blooper) Draw(c engine.Canvas) {
	name := "blooper/closed"
	if b.thrust > 0 {
		name = "blooper/open"
	}
	c.Sprite(name, b.X-2, b.Bottom()-23, engine.DrawOpts{})
}

// Cheep swims in the water, or leaps over bridges when launched by CheepRain.
type Cheep struct {
	foe
	leaping bool
}

func (f *Cheep) Clone() Entity { c := *f; return &c }

func (f *Cheep) Update(dt float64) {
	if f.leaping {
		f.VY += 0.09 * dt
		f.drift(dt)
		f.Dead = f.Y > engine.ScreenH+16 && f.VY > 0
		return
	}
	f.VY = math.Sin(float64(f.Age)/30) * 0.25
	f.drift(dt)
}

func (f *Cheep) Stomp(m *Mario) {
	if !f.leaping {
		m.Hurt()
		return
	}
	m.bounce(&f.Base)
	f.tumble(0)
}

func (f *Cheep) Draw(c engine.Canvas) {
	c.Sprite(fmt.Sprintf("%s/swim%d", f.skin, f.anim(2, 8)), f.X-1, f.Y-2, f.flip())
}

// Shoal sends cheep cheeps from the right edge, one after another.
type Shoal struct {
	Base
	until float64
}

func (s *Shoal) Clone() Entity        { c := *s; return &c }
func (s *Shoal) Draw(_ engine.Canvas) {}

func (s *Shoal) Update(float64) {
	w := s.w
	if s.Dead = w.right() > s.until; s.Dead || !w.Mario.solid() {
		return
	}
	s.X = w.right()
	if s.Age%80 != 79 {
		return
	}
	n := 0
	for _, e := range w.zone().ents {
		if _, ok := e.(*Cheep); ok {
			n++
		}
	}
	if n >= 3+int(w.Cam.View)/engine.ScreenW {
		return
	}
	e := level.Entity{Type: "cheep", X: w.right()/tile + 0.5, Y: float64(3 + int(w.rand()*9))}
	if w.rand() < 0.5 {
		e.Arg = "gray"
	}
	w.add(spawners["cheep"](w, e))
}

// CheepRain keeps throwing cheep cheeps out of the water below a bridge.
type CheepRain struct {
	Base
	until float64
}

func (r *CheepRain) Clone() Entity { c := *r; return &c }

func (r *CheepRain) Update(float64) {
	w := r.w
	if w.Mario.X > r.until {
		r.Dead = true
		return
	}
	r.X = w.right()
	if !w.Mario.solid() || r.Age%48 != 47 {
		return
	}
	f := &Cheep{foe: foe{skin: "cheep", corpse: "swim1"}, leaping: true}
	f.Rect = engine.Rect{X: w.Cam.X + w.rand()*w.Cam.View, Y: engine.ScreenH, W: 14, H: 12}
	f.VX = (0.5 + w.rand()*1.3) * sign(w.Mario.CX()-f.X)
	f.VY = -5.2 - w.rand()*0.8
	f.Dir = sign(f.VX)
	w.add(f)
}

func (r *CheepRain) Draw(engine.Canvas) {}
