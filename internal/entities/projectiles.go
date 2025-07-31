package entities

import (
	"fmt"

	"mario/internal/engine"
)

func init() {
	shootFireball = func(m *Mario) bool {
		n := 0
		for _, e := range m.w.zone().ents {
			if _, ok := e.(*Fireball); ok {
				n++
			}
		}
		if n >= 2 {
			return false
		}
		f := &Fireball{}
		f.Rect = engine.Rect{X: m.CX() + m.Dir*6 - 4, Y: m.Y + 6, W: 8, H: 8}
		f.Dir = m.Dir
		f.VX, f.VY = 4*m.Dir, 2
		m.w.add(f)
		return true
	}
}

// Fireball bounces along the ground until it meets a wall or an enemy.
type Fireball struct{ Base }

func (f *Fireball) Clone() Entity { c := *f; return &c }

func (f *Fireball) Update(dt float64) {
	if f.fall(dt, 0.4, 3.5) || engine.Blocked(f.w, f.Rect) {
		f.burst()
		f.w.Play("bump")
		return
	}
	if f.Ground {
		f.VY = -3
	}
	if f.X < f.w.Cam.X-8 || f.X > f.w.Cam.X+engine.ScreenW {
		f.Dead = true
		return
	}
	for _, e := range f.w.zone().ents {
		en, ok := e.(Enemy)
		if !ok || en.base().Dead || !f.Overlaps(en.base().Rect) {
			continue
		}
		b := en.base()
		if en.Knock(f.Dir, ByFire) {
			f.w.Award(200, b.X, b.Y)
		} else {
			f.w.Play("bump")
		}
		f.burst()
		return
	}
}

func (f *Fireball) burst() {
	f.Dead = true
	f.w.boom(f.CX(), f.CY())
}

func (f *Fireball) Draw(c engine.Canvas) {
	c.Sprite(fmt.Sprintf("fx/fireball%d", f.anim(4, 3)), f.X, f.Y, f.flip())
}
