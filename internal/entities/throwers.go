package entities

import (
	"fmt"
	"math"

	"mario/internal/engine"
	"mario/internal/level"
)

func init() {
	register("hammerbro", func(w *World, e level.Entity) Entity {
		h := &HammerBro{foe: foe{Base: at(e, 14, 22), skin: "hammerbro", corpse: "walk1"}}
		h.home = h.X
		if w.tinted("") != "" {
			h.skin = "hammerbro_blue"
		}
		return h
	})
	register("lakitu", func(_ *World, e level.Entity) Entity {
		l := &Lakitu{foe: foe{Base: at(e, 14, 20), skin: "lakitu", corpse: "idle"}, until: float64(e.N) * tile}
		return l
	})
	register("spiny", func(_ *World, e level.Entity) Entity {
		s := &Spiny{foe: foe{Base: at(e, 14, 14), skin: "spiny", corpse: "walk1"}}
		s.VX = -walkSpeed
		return s
	})
	register("cannon", func(_ *World, e level.Entity) Entity {
		return &Cannon{Base: at(e, tile, tile), next: 40}
	})
	register("bills", func(_ *World, e level.Entity) Entity {
		return &BillRain{Base: at(e, tile, tile), until: float64(e.N) * tile}
	})
}

// HammerBro hops between two floors and throws hammers in volleys.
type HammerBro struct {
	foe
	home  float64
	ghost int // frames spent passing through blocks
	throw int
}

func (h *HammerBro) Clone() Entity { c := *h; return &c }

func (h *HammerBro) Update(dt float64) {
	w := h.w
	h.Dir = sign(w.Mario.CX() - h.CX())
	h.VX = 0.4
	if h.Age/50%2 == 0 {
		h.VX = -0.4
	}
	if h.Age > 900 {
		h.VX = 0.6 * h.Dir // runs out of patience
	}
	if h.ghost > 0 {
		h.ghost--
		h.VY += 0.2 * dt
		h.drift(dt)
	} else {
		h.fall(dt, 0.2, fallLimit)
	}
	if h.Ground && h.Age%170 == 169 {
		h.hopFloor()
	}
	if h.throw > 0 {
		h.throw--
	}
	if h.Age%28 == 0 && h.Age/112%2 == 0 {
		h.throw = 12
		w.throwHammer(h.CX(), h.Y, h.Dir*(1.1+w.rand()*0.6))
	}
}

func (h *HammerBro) hopFloor() {
	tx, ty := engine.TileAt(h.CX()), engine.TileAt(h.Bottom()+1)
	h.Ground = false
	for y := ty - 1; y >= ty-5 && y > 2; y-- {
		if h.w.Solid(tx, y) && !h.w.Solid(tx, y-1) {
			h.VY, h.ghost = -5.4, 34
			return
		}
	}
	h.VY = -2.5
	for y := ty + 1; y <= ty+5 && y < 14; y++ {
		if h.w.Solid(tx, y) && !h.w.Solid(tx, y-1) {
			h.ghost = 32
			return
		}
	}
}

func (h *HammerBro) Stomp(m *Mario) {
	m.bounce(&h.Base)
	h.w.Score += 900
	h.tumble(0)
}

func (h *HammerBro) Draw(c engine.Canvas) {
	c.Sprite(fmt.Sprintf("%s/walk%d", h.skin, h.anim(2, 10)), h.X-1, h.Bottom()-24, h.flip())
	if h.throw > 0 {
		c.Sprite("hammer1", h.X-1, h.Y-12, engine.DrawOpts{})
	}
}

func (w *World) throwHammer(x, y, vx float64) {
	h := &Hammer{}
	h.Rect = engine.Rect{X: x - 5, Y: y - 6, W: 10, H: 10}
	h.VX, h.VY, h.Dir = vx, -4, sign(vx)
	w.add(h)
}

// Hammer flies in an arc through everything.
type Hammer struct{ Base }

func (h *Hammer) Clone() Entity { c := *h; return &c }

func (h *Hammer) Update(dt float64) {
	h.VY += 0.16 * dt
	h.drift(dt)
	if h.Y > engine.ScreenH {
		h.Dead = true
	}
	if h.w.Mario.solid() && h.Overlaps(h.w.Mario.hurtbox()) {
		h.w.Mario.Hurt()
	}
}

func (h *Hammer) Draw(c engine.Canvas) {
	c.Sprite(fmt.Sprintf("hammer%d", h.anim(4, 4)), h.X-3, h.Y-3, h.flip())
}

// Lakitu rides a cloud over Mario and drops spiny eggs.
type Lakitu struct {
	foe
	until float64 // gives up past this point
	throw int
}

func (l *Lakitu) Clone() Entity { c := *l; return &c }

func (l *Lakitu) Update(dt float64) {
	w := l.w
	m := &w.Mario
	if l.until > 0 && m.X > l.until {
		l.VX = -1.5
		l.drift(dt)
		return
	}
	goal := m.CX() + m.VX*30 + math.Sin(float64(l.Age)/50)*50
	l.VX = approach(l.VX, math.Max(-2.8, math.Min(2.8, (goal-l.CX())/20)), 0.08)
	l.X += l.VX * dt
	l.Y += math.Sin(float64(l.Age)/20) * 0.2
	l.Dir = sign(m.CX() - l.CX())
	if l.throw > 0 {
		if l.throw--; l.throw == 0 {
			s := &Spiny{foe: foe{skin: "spiny", corpse: "walk1"}, egg: true}
			s.Rect = engine.Rect{X: l.X, Y: l.Y - 4, W: 14, H: 14}
			s.VX, s.VY = l.Dir*(0.3+w.rand()*0.5), -2.5
			w.add(s)
		}
		return
	}
	if l.Age%130 == 129 && w.countSpinies() < 3 {
		l.throw = 24
	}
}

func (w *World) countSpinies() (n int) {
	for _, e := range w.zone().ents {
		if _, ok := e.(*Spiny); ok {
			n++
		}
	}
	return n
}

func (l *Lakitu) Stomp(m *Mario) {
	m.bounce(&l.Base)
	l.w.Score += 700
	l.tumble(0)
}

func (l *Lakitu) Draw(c engine.Canvas) {
	name := "lakitu/idle"
	if l.throw > 0 {
		name = "lakitu/throw"
	}
	c.Sprite(name, l.X-1, l.Bottom()-24, l.flip())
}

// Spiny cannot be stomped. It starts as an egg when Lakitu throws it.
type Spiny struct {
	foe
	egg bool
}

func (s *Spiny) Clone() Entity { c := *s; return &c }

func (s *Spiny) Update(dt float64) {
	if s.fall(dt, 0.18, 3) {
		s.turn()
	}
	if s.egg && s.Ground {
		s.egg = false
		s.Dir = sign(s.w.Mario.X - s.X)
		s.VX = walkSpeed * s.Dir
	}
}

func (s *Spiny) Stomp(m *Mario) { m.Hurt() }

func (s *Spiny) Draw(c engine.Canvas) {
	name := fmt.Sprintf("spiny/walk%d", s.anim(2, 10))
	if s.egg {
		name = fmt.Sprintf("spiny/egg%d", s.anim(2, 5))
	}
	c.Sprite(name, s.X-1, s.Bottom()-tile+1, s.flip())
}

// Bullet flies straight.
type Bullet struct{ foe }

func (b *Bullet) Clone() Entity { c := *b; return &c }

func (b *Bullet) Update(dt float64) {
	b.drift(dt)
	if b.X > b.w.Cam.X+engine.ScreenW+64 {
		b.Dead = true
	}
}

func (b *Bullet) Stomp(m *Mario) {
	m.bounce(&b.Base)
	b.tumble(0)
}

func (b *Bullet) Draw(c engine.Canvas) { c.Sprite("bullet", b.X-1, b.Y-1, b.flip()) }

func (w *World) shootBullet(x, y, dir float64) {
	b := &Bullet{foe: foe{skin: "bullet", corpse: "", fireproof: true}}
	if w.Sky() == skies["night"] {
		b.skin = "bullet_dark"
	}
	b.Rect = engine.Rect{X: x, Y: y, W: 14, H: 12}
	b.Dir, b.VX = dir, 1.4*dir
	w.add(b)
}

// Cannon fires bullets while Mario is on the screen but not right beside it.
type Cannon struct {
	Base
	next int
}

func (k *Cannon) Clone() Entity { c := *k; return &c }

func (k *Cannon) Update(float64) {
	w := k.w
	if k.next--; k.next > 0 {
		return
	}
	d := w.Mario.CX() - k.CX()
	if math.Abs(d) < 2.5*tile || k.Right() < w.Cam.X || k.X > w.Cam.X+engine.ScreenW || !w.Mario.solid() {
		return
	}
	k.next = 130 + int(w.rand()*90)
	dir := sign(d)
	w.shootBullet(k.CX()-7+dir*12, k.Y+2, dir)
	w.Play("cannon")
}

func (k *Cannon) Draw(engine.Canvas) {}

// BillRain sends bullets from beyond the right edge of the screen.
type BillRain struct {
	Base
	until float64
}

func (r *BillRain) Clone() Entity { c := *r; return &c }

func (r *BillRain) Update(float64) {
	w := r.w
	if w.Mario.X > r.until || !w.Mario.solid() {
		r.Dead = w.Mario.X > r.until
		return
	}
	r.X = w.Cam.X + engine.ScreenW // stay alive while the camera moves
	if r.Age%150 == 149 {
		y := math.Max(4*tile, math.Min(12*tile, w.Mario.Y+(w.rand()-0.5)*5*tile))
		w.shootBullet(w.Cam.X+engine.ScreenW+8, y, -1)
		w.Play("cannon")
	}
}

func (r *BillRain) Draw(engine.Canvas) {}
