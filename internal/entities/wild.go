package entities

import (
	"fmt"
	"math"

	"mario/internal/engine"
	"mario/internal/level"
)

// Enemies of the later worlds.

func init() {
	register("firegoomba", func(_ *World, e level.Entity) Entity {
		g := &FireGoomba{Goomba: Goomba{foe: foe{Base: at(e, 14, 14), skin: "goomba_fire", corpse: "walk1", fireproof: true}}}
		g.VX = -0.6
		return g
	})
	register("icekoopa", func(_ *World, e level.Entity) Entity {
		k := &Koopa{foe: foe{Base: at(e, 14, 22), skin: "koopa_ice", corpse: "shell"}, careful: true, icy: true}
		k.VX = -walkSpeed
		return k
	})
	register("boo", func(_ *World, e level.Entity) Entity {
		return &Boo{foe: foe{Base: at(e, 12, 12), skin: "boo", corpse: "shy", fireproof: true}}
	})
	register("fish", func(_ *World, e level.Entity) Entity {
		f := &Fish{foe: foe{Base: at(e, 14, 10), skin: "fish", corpse: "fly1"}, swing: float64(e.N) * tile / 2}
		f.VX = -0.9
		f.home = f.Y
		if e.N == 0 {
			f.swing = 24
		}
		return f
	})
	register("miniboss", func(_ *World, e level.Entity) Entity {
		b := &MiniBoss{foe: foe{Base: at(e, 26, 26), skin: "miniboss", corpse: "walk1", fireproof: true}, hp: 3, key: e.Arg == "key"}
		b.VX, b.home = -0.6, b.X
		return b
	})
}

// FireGoomba hops and leaves burning ground behind.
type FireGoomba struct{ Goomba }

func (g *FireGoomba) Clone() Entity { c := *g; return &c }

func (g *FireGoomba) Update(dt float64) {
	g.Goomba.Update(dt)
	if g.flat > 0 || !g.Ground {
		return
	}
	if g.Age%90 == 60 {
		g.VY = -3.4
	}
	if g.Age%40 == 0 {
		f := &GroundFire{}
		f.Rect = engine.Rect{X: g.X + 2, Y: g.Bottom() - 8, W: 10, H: 8}
		g.w.add(f)
	}
}

// GroundFire burns out in a couple of seconds.
type GroundFire struct{ Base }

func (f *GroundFire) Clone() Entity { c := *f; return &c }

func (f *GroundFire) Update(float64) {
	if f.Dead = f.Age > 110; f.Dead {
		return
	}
	if f.w.Mario.solid() && f.Overlaps(f.w.Mario.hurtbox()) {
		f.w.Mario.Hurt()
	}
}

func (f *GroundFire) Draw(c engine.Canvas) {
	o := engine.DrawOpts{}
	if f.Age > 80 && f.Age/4%2 == 0 {
		o.Alpha = 0.4
	}
	c.Sprite(fmt.Sprintf("flame/ground%d", f.anim(2, 6)), f.X-3, f.Bottom()-tile, o)
}

// Boo creeps up from behind and hides its face when looked at.
type Boo struct {
	foe
	shy bool
}

func (b *Boo) Clone() Entity { c := *b; return &c }

func (b *Boo) Update(dt float64) {
	m := &b.w.Mario
	dx, dy := m.CX()-b.CX(), m.CY()-b.CY()
	b.shy = m.Dir*dx < 0
	if b.shy {
		b.VX, b.VY = approach(b.VX, 0, 0.08), approach(b.VY, 0, 0.08)
	} else {
		d := math.Max(1, math.Hypot(dx, dy))
		b.VX = approach(b.VX, dx/d*0.95, 0.03)
		b.VY = approach(b.VY, dy/d*0.95, 0.03)
		b.Dir = sign(dx)
	}
	b.drift(dt)
}

func (b *Boo) Stomp(m *Mario) { m.Hurt() }

func (b *Boo) Knock(dir float64, by Cause) bool { return by == ByStar && b.foe.Knock(dir, by) }

func (b *Boo) Draw(c engine.Canvas) {
	name, o := "boo/chase", b.flip()
	if b.shy {
		name, o.Alpha = "boo/shy", 0.6
	}
	c.Sprite(name, b.X-2, b.Y-2, o)
}

// Fish flies through the air along a sine wave.
type Fish struct {
	foe
	home, swing float64
}

func (f *Fish) Clone() Entity { c := *f; return &c }

func (f *Fish) Update(dt float64) {
	f.X += f.VX * dt
	f.Y = f.home + math.Sin(float64(f.Age)/28)*f.swing
}

func (f *Fish) Stomp(m *Mario) {
	m.bounce(&f.Base)
	f.tumble(0)
}

func (f *Fish) Draw(c engine.Canvas) {
	c.Sprite(fmt.Sprintf("fish/fly%d", f.anim(2, 7)), f.X-1, f.Y-3, f.flip())
}

// MiniBoss takes three stomps and gets angrier after each one.
type MiniBoss struct {
	foe
	hp    int
	mercy int
	key   bool // drops a key when beaten
	home  float64
}

func (b *MiniBoss) Clone() Entity { c := *b; return &c }

func (b *MiniBoss) Update(dt float64) {
	if b.mercy > 0 {
		b.mercy--
		b.fall(dt, foeGravity, fallLimit)
		return
	}
	if b.X < b.w.Cam.X+2 {
		b.X, b.Dir = b.w.Cam.X+2, 1
	}
	speed := 0.6 + 0.35*float64(3-b.hp)
	if b.Ground && b.ledge() {
		b.Dir = -b.Dir
	}
	b.VX = speed * b.Dir
	if b.fall(dt, 0.2, fallLimit) {
		b.turn()
	}
	if b.Ground && b.Age%120 == 119 {
		b.VY = -3.5 - 0.5*float64(3-b.hp)
		b.Dir = sign(b.w.Mario.CX() - b.CX())
	} else if b.Ground && b.VY == 0 && b.Age%120 == 0 {
		b.w.Cam.Shake = 2
	}
}

func (b *MiniBoss) Stomp(m *Mario) {
	if b.mercy > 0 {
		return
	}
	m.bounce(&b.Base)
	b.hp--
	b.w.Cam.Shake = 3
	b.w.Play("bosshit")
	b.VX, b.mercy = 0, 50
	if b.hp > 0 {
		return
	}
	b.tumble(0)
	b.w.Award(3000, b.X, b.Y)
	if b.key {
		k := &Item{kind: "key"}
		k.Rect = engine.Rect{X: b.CX() - 6, Y: b.Y, W: 12, H: 15}
		k.VY = -3
		b.w.add(k)
	}
}

func (b *MiniBoss) Touch(m *Mario) {
	if b.mercy == 0 {
		m.Hurt()
	}
}

// Knock never works: only boots do.
func (b *MiniBoss) Knock(float64, Cause) bool { return false }

func (b *MiniBoss) Draw(c engine.Canvas) {
	c.Sprite(fmt.Sprintf("miniboss/walk%d", b.anim(2, 12)), b.X-3, b.Bottom()-31, engine.DrawOpts{White: b.mercy/4%2 == 1})
}
