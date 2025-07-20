package entities

import (
	"math"

	"mario/internal/engine"
	"mario/internal/level"
)

func init() {
	register("flag", func(_ *World, e level.Entity) Entity {
		f := &Flag{Base: at(e, 4, 9*tile), big: e.N == 1}
		f.drop = f.Y
		return f
	})
}

// Flag is the pole at the end of a level together with the castle behind it.
type Flag struct {
	Base
	big   bool
	drop  float64 // where the flag hangs now
	taken bool
	rise  float64 // little flag over the castle
}

func (f *Flag) Clone() Entity { c := *f; return &c }
func (f *Flag) Layer() int    { return layerBack }

const castleGap = 4 // tiles between the pole and the castle

func (f *Flag) Update(dt float64) {
	m := &f.w.Mario
	if m.state == stNormal && m.Right() >= f.X && m.X < f.Right()+castleGap*tile {
		f.taken = true
		h := f.Bottom() - m.Bottom()
		points := 100
		for _, s := range []struct{ h, pts float64 }{{128, 5000}, {96, 2000}, {58, 800}, {18, 400}} {
			if h >= s.h {
				points = int(s.pts)
				break
			}
		}
		f.w.Award(points, f.X+8, m.Y)
		m.grabPole(f)
	}
	if f.taken {
		f.drop = math.Min(f.drop+2*dt, f.Bottom()-tile)
	}
	if m.state == stDone && f.rise < 16 {
		f.rise += 0.5 * dt
	}
}

func (f *Flag) castleX() float64 { return f.X - 6 + castleGap*tile }

func (f *Flag) Draw(c engine.Canvas) {
	x := f.X - 6
	for y := f.Y; y < f.Bottom(); y += tile {
		c.Sprite("obj/pole", x, y, engine.DrawOpts{})
	}
	c.Sprite("obj/poletop", x, f.Y-tile, engine.DrawOpts{})
	c.Sprite("obj/flag", x-8, f.drop+1, engine.DrawOpts{})
	set := f.w.Segment(engine.TileAt(f.X)).Tileset
	if set == "underground" || set == "underwater" {
		set = "overworld"
	}
	top, name, w := f.Bottom()+tile-80, "bg/castle_"+set, 40.0
	if f.big {
		top, name, w = f.Bottom()+tile-176, "bg/bigcastle_"+set, 72
	}
	if f.rise > 0 {
		c.Sprite("obj/castleflag", f.castleX()+w-1, top-f.rise, engine.DrawOpts{})
	}
	c.Sprite(name, f.castleX(), top, engine.DrawOpts{})
}

func (m *Mario) grabPole(f *Flag) {
	m.state, m.clock = stFlag, 0
	m.VX, m.VY = 0, 0
	m.Duck = false
	m.X = f.X - m.W + 2
	m.Dir = 1
	m.w.Play("flag")
}

// updateFlag slides down the pole, walks into the castle and counts the
// remaining time.
func (m *Mario) updateFlag(dt float64) {
	w := m.w
	m.clock++
	if m.state == stFlag {
		m.walk += 0.5
		before := m.Y
		if engine.MoveY(w, &m.Rect, 2*dt) || m.Y == before {
			m.walk = 0
			if m.clock > 60 {
				m.X += 14
				m.state, m.clock = stCastle, 0
				w.Play("clear")
			}
		}
		return
	}
	m.VX = 1.2
	m.walk += m.VX * dt
	engine.MoveX(w, &m.Rect, m.VX*dt)
	m.VY = math.Min(m.VY+0.4, 4)
	if m.Ground = engine.MoveY(w, &m.Rect, m.VY*dt); m.Ground {
		m.VY = 0
	}
	door := m.X + 1
	for _, e := range w.zone().ents {
		if f, ok := e.(*Flag); ok {
			door = f.castleX() + 34
			if f.big {
				door = f.castleX() + 66
			}
		}
	}
	if m.X >= door || m.clock > 400 {
		m.state, m.clock = stDone, 0
	}
}

// finish drains the clock into the score once Mario is inside the castle.
func (w *World) finish() {
	m := &w.Mario
	m.clock++
	if w.Time > 0 {
		step := min(w.Time, 3)
		w.Time -= step
		w.Score += step * 50
		if w.Frame%4 == 0 {
			w.Play("tick")
		}
		m.clock = 0
		return
	}
	if m.clock > 80 {
		w.Result = Cleared
	}
}
