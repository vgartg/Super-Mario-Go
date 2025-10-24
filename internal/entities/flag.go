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
	// N is 1 for the big one.
	register("castle", func(_ *World, e level.Entity) Entity {
		return &Castle{Base: Base{Rect: engine.Rect{X: e.X * tile, Y: e.Y * tile, W: tile * 9, H: tile}}, big: e.N == 1}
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
	if f.rise > 0 {
		top, _, w := castleShape(f.w, f.X, f.Bottom()+tile, f.big)
		c.Sprite("obj/castleflag", f.castleX()+w/2-1, top-f.rise, engine.DrawOpts{})
	}
	drawCastle(c, f.w, f.castleX(), f.Bottom()+tile, f.big)
}

func castleShape(w *World, x, floor float64, big bool) (top float64, name string, width float64) {
	set := w.Segment(engine.TileAt(x)).Tileset
	if set == "underground" || set == "underwater" {
		set = "overworld"
	}
	if big {
		return floor - 176, "bg/bigcastle_" + set, 144
	}
	return floor - 80, "bg/castle_" + set, 80
}

func drawCastle(c engine.Canvas, w *World, x, floor float64, big bool) {
	top, name, _ := castleShape(w, x, floor, big)
	c.Sprite(name, x, top, engine.DrawOpts{})
}

// Castle is the one Mario has just left, at the beginning of a level.
type Castle struct {
	Base
	big bool
}

func (k *Castle) Clone() Entity  { c := *k; return &c }
func (k *Castle) Layer() int     { return layerBack }
func (k *Castle) Update(float64) {}

func (k *Castle) Draw(c engine.Canvas) { drawCastle(c, k.w, k.X, k.Bottom(), k.big) }

func (m *Mario) grabPole(f *Flag) {
	m.state, m.clock = stFlag, 0
	m.VX, m.VY, m.rim = 0, 0, 0
	m.Duck = false
	m.X = f.X - m.W + 2
	m.Dir = 1
	m.w.Play("flag")
	switch n := m.w.Time % 10; n {
	case 1, 3, 6:
		m.w.fireworks = n
	}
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
	door := m.X + 1 // right edge of the doorway
	for _, e := range w.zone().ents {
		if f, ok := e.(*Flag); ok {
			door = f.castleX() + 50
			if f.big {
				door = f.castleX() + 84
			}
			m.rim = door
		}
	}
	if m.X-2 >= door || m.clock > 400 {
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
	if w.fireworks > 0 {
		if m.clock%28 == 0 {
			w.fireworks--
			w.firework()
			m.clock = 0
		}
		return
	}
	if m.clock > 80 {
		w.Result = Cleared
	}
}

// firework goes off over the castle. There are 1, 3 or 6 of them when the last
// digit of the clock was the same at the pole.
func (w *World) firework() {
	spots := [...][2]float64{{0, 96}, {48, 64}, {96, 112}, {96, 64}, {0, 96}, {32, 48}}
	at := spots[w.fireworks%len(spots)]
	x, y := w.Mario.X-64+at[0], at[1]
	w.Score += 500
	w.Play("cannon")
	w.boom(x, y)
	for i := range 12 {
		a := float64(i) * math.Pi / 6
		w.emit(particle{kind: "fx/spark", x: x - 4, y: y - 4, vx: math.Cos(a) * 1.2, vy: math.Sin(a) * 1.2, g: 0.03, life: 24})
	}
}
