package entities

import (
	"math"
	"strings"

	"mario/internal/engine"
	"mario/internal/level"
)

func init() {
	register("lift", func(_ *World, e level.Entity) Entity {
		kind, width := e.Arg, 48.0
		if s, ok := strings.CutSuffix(kind, "-short"); ok {
			kind, width = s, 32
		} else if s, ok := strings.CutSuffix(kind, "-tiny"); ok {
			kind, width = s, 24
		}
		l := &Lift{Base: at(e, width, 8), kind: kind, reach: float64(e.N) * tile / 2, link: e.N}
		l.X = e.X * tile
		l.Y = e.Y * tile
		l.homeX, l.homeY = l.X, l.Y
		return l
	})
	register("spring", func(_ *World, e level.Entity) Entity {
		return &Spring{Base: at(e, tile, tile)}
	})
	register("vine", func(_ *World, e level.Entity) Entity {
		return &Vine{Base: Base{Rect: engine.Rect{X: e.X*tile + 4, Y: e.Y * tile, W: 8}}, root: e.Y * tile, top: -tile}
	})
}

// Lift is a moving platform. Kinds:
//
//	h, v     sway to the right or down from the starting point, N tiles from
//	         end to end
//	up, down endless elevators that wrap around the screen
//	fall     drops once stepped on
//	slide    sets off to the right once stepped on
//	vanish   fades in and out
//	bal      one half of a pair of scales, N links the two halves
type Lift struct {
	Base
	kind         string
	reach        float64
	link         int
	homeX, homeY float64
	moving       bool
	broken       bool
	solid        bool
}

func (l *Lift) Clone() Entity { c := *l; return &c }

const (
	vanishPeriod = 200
	vanishSolid  = 130
)

func (l *Lift) Update(dt float64) {
	m := &l.w.Mario
	ridden := m.ride == l.ID
	x, y := l.X, l.Y
	l.solid = true
	switch l.kind {
	case "h":
		if l.link == 3 { // the kind the first eight worlds use: starts from the right
			l.X = l.homeX + l.reach + l.reach*math.Cos(float64(l.Age)/38)
			break
		}
		l.X = l.homeX + l.reach - l.reach*math.Cos(float64(l.w.Frame)/60)
	case "v":
		l.Y = l.homeY + l.reach - l.reach*math.Cos(float64(l.w.Frame)/60)
	case "up":
		if l.Y -= 1 * dt; l.Y < -8 {
			l.Y, y = engine.ScreenH, engine.ScreenH
			ridden = false
		}
	case "down":
		if l.Y += 1 * dt; l.Y > engine.ScreenH {
			l.Y, y = -8, -8
			ridden = false
		}
	case "fall":
		if ridden {
			l.VX = math.Min(l.VX+0.05, 2) // VX doubles as falling speed here
		} else {
			l.VX = math.Max(l.VX-0.05, 0)
		}
		l.Y += l.VX * dt
	case "slide":
		if ridden {
			l.moving = true
		}
		if l.moving {
			l.X += 1 * dt
		}
	case "vanish":
		l.solid = (l.w.Frame+int(l.homeX)*2)%vanishPeriod < vanishSolid
	case "bal":
		l.balance(ridden, dt)
	}
	l.VY = l.Y - y
	if l.kind == "fall" && l.Y > engine.ScreenH+40 {
		l.Dead = true
	}
	if ridden && l.solid && m.solid() {
		m.Y = l.Y - m.H
		if dx := l.X - x; dx != 0 {
			engine.MoveX(l.w, &m.Rect, dx)
		}
	}
}

func (l *Lift) balance(ridden bool, dt float64) {
	if l.broken {
		l.VX = math.Min(l.VX+0.15, 4)
		l.Y += l.VX * dt
		if l.Y > engine.ScreenH+20 {
			l.Dead = true
		}
		return
	}
	other := l.twin()
	if other == nil {
		return
	}
	const top = 3 * tile
	if ridden {
		l.VX = math.Min(l.VX+0.04, 1.6)
	} else {
		l.VX = math.Max(l.VX-0.04, 0)
	}
	l.Y += l.VX * dt
	other.Y -= l.VX * dt
	if other.Y <= top && l.VX > 0 {
		l.broken, other.broken = true, true
		l.w.Award(1000, l.X, l.Y)
	}
}

func (l *Lift) twin() *Lift {
	for _, e := range l.w.zone().ents {
		if o, ok := e.(*Lift); ok && o != l && o.kind == "bal" && o.link == l.link {
			return o
		}
	}
	return nil
}

// Land implements Platform.
func (l *Lift) Land(*Mario) {}

// Gone reports whether a vanishing lift can be stood on right now.
func (l *Lift) Gone() bool { return !l.solid }

func (l *Lift) Draw(c engine.Canvas) {
	name := "obj/lift"
	o := engine.DrawOpts{}
	switch l.kind {
	case "vanish":
		name = "obj/vanish"
		t := (l.w.Frame + int(l.homeX)*2) % vanishPeriod
		switch {
		case !l.solid:
			o.Alpha = 0.15
		case t > vanishSolid-40 && t/4%2 == 0:
			o.Alpha = 0.5
		}
	case "bal":
		if !l.broken {
			c.Rect(l.CX(), 3*tile-4, 1, l.Y-3*tile+4, rgb(0xFCFCFC))
			if t := l.twin(); t != nil && t.X > l.X {
				c.Rect(l.CX(), 3*tile-4, t.CX()-l.CX(), 2, rgb(0xFCFCFC))
			}
		}
	}
	if set := l.w.Segment(engine.TileAt(l.X)).Tileset; set == "sky" && l.kind != "vanish" {
		for x := 0.0; x < l.W; x += tile {
			c.Sprite("obj/cloudlift", l.X+x, l.Y, o)
		}
		return
	}
	for x := 0.0; x < l.W; x += 8 {
		c.Sprite(name, l.X+x, l.Y, o)
	}
}

// Spring throws Mario up, much higher when jump is held.
type Spring struct {
	Base
	press int
}

func (s *Spring) Clone() Entity { c := *s; return &c }

const springTime = 12

func (s *Spring) Update(float64) {
	if s.press == 0 {
		return
	}
	s.press--
	m := &s.w.Mario
	if m.ride != s.ID {
		return
	}
	if s.press == 0 {
		a := jumpArc{5, 0.1563, 0.4375}
		if m.held.Has(engine.BtnJump) {
			a.v = 7.5
		}
		m.jump(a)
		s.w.Play("spring")
	}
}

// Land implements Platform.
func (s *Spring) Land(m *Mario) {
	if s.press == 0 {
		s.press = springTime
	}
	m.VX *= 0.9
}

func (s *Spring) Draw(c engine.Canvas) {
	name := "obj/spring1"
	switch {
	case s.press > 8 || s.press > 0 && s.press < 4:
		name = "obj/spring2"
	case s.press > 0:
		name = "obj/spring3"
	}
	c.Sprite(name, s.X, s.Y, engine.DrawOpts{})
}

// Vine grows out of a block up to the clouds.
type Vine struct {
	Base
	root float64
	top  float64 // where it stops growing
}

func (v *Vine) Clone() Entity { c := *v; return &c }
func (v *Vine) Layer() int    { return layerBack }

func (v *Vine) Update(dt float64) {
	if v.Y > v.top {
		v.Y -= 1 * dt
		v.H = v.root - v.Y
	}
	m := &v.w.Mario
	if m.state == stNormal && m.held.Has(engine.BtnUp) && v.inReach(m) {
		m.state, m.hop = stVine, false
		m.X = v.CX() - m.W/2
		m.Duck = false
	}
}

func (v *Vine) inReach(m *Mario) bool {
	return v.Overlaps(m.Rect) && math.Abs(m.CX()-v.CX()) < 9
}

func (v *Vine) Draw(c engine.Canvas) {
	c.Sprite("obj/vinetop", v.X-4, v.Y, engine.DrawOpts{})
	for y := v.Y + tile; y < v.root; y += tile {
		c.Sprite("obj/vine", v.X-4, y, engine.DrawOpts{})
	}
}
