package entities

import (
	"fmt"
	"math"
	"strings"

	"mario/internal/engine"
	"mario/internal/level"
)

func init() {
	register("firebar", func(_ *World, e level.Entity) Entity {
		b := &Firebar{Base: at(e, tile, tile), n: e.N, spin: 0.035}
		if b.n == 0 {
			b.n = 6
		}
		if strings.HasPrefix(e.Arg, "fast") {
			b.spin = 0.043
		}
		if strings.HasSuffix(e.Arg, "ccw") {
			b.spin = -b.spin
		}
		return b
	})
	register("podoboo", func(_ *World, e level.Entity) Entity {
		p := &Podoboo{Base: at(e, 12, 14), height: float64(e.N) * tile}
		if e.N == 0 {
			p.height = 9 * tile
		}
		p.Y = engine.ScreenH + 8
		p.wait = 30 + int(e.X*13)%60
		return p
	})
	register("bowser", newBowser)
	register("flames", func(_ *World, e level.Entity) Entity { return &FlameRain{Base: at(e, tile, tile)} })
	register("axe", func(_ *World, e level.Entity) Entity { return &Axe{Base: at(e, 14, 14)} })
	register("toad", func(_ *World, e level.Entity) Entity { return &Friend{Base: at(e, 14, 24), who: "toad"} })
	register("princess", func(_ *World, e level.Entity) Entity {
		return &Friend{Base: at(e, 14, 24), who: "princess", final: e.N == 1}
	})
}

// Firebar is a row of fireballs turning around a block.
type Firebar struct {
	Base
	n     int
	spin  float64
	angle float64
}

func (b *Firebar) Clone() Entity { c := *b; return &c }

func (b *Firebar) ball(i int) engine.Rect {
	r := float64(i) * 8
	a := b.angle - b.spin*b.w.lag()
	return engine.Rect{X: b.CX() + math.Cos(a)*r - 4, Y: b.CY() + math.Sin(a)*r - 4, W: 8, H: 8}
}

func (b *Firebar) Update(dt float64) {
	b.angle += b.spin * dt
	hit := b.w.Mario.hurtbox()
	if !b.w.Mario.solid() || math.Abs(hit.CX()-b.CX()) > float64(b.n*8+tile) {
		return
	}
	for i := range b.n {
		r := b.ball(i)
		r.X, r.Y, r.W, r.H = r.X+1, r.Y+1, 6, 6
		if r.Overlaps(hit) {
			b.w.Mario.Hurt()
			return
		}
	}
}

func (b *Firebar) Draw(c engine.Canvas) {
	for i := range b.n {
		r := b.ball(i)
		c.Sprite(fmt.Sprintf("fx/fireball%d", b.anim(4, 4)), r.X, r.Y, engine.DrawOpts{})
	}
}

// Podoboo leaps out of the lava.
type Podoboo struct {
	Base
	height float64
	wait   int
}

func (p *Podoboo) Clone() Entity { c := *p; return &c }
func (p *Podoboo) Layer() int    { return layerBack }

func (p *Podoboo) Update(dt float64) {
	const g = 0.1
	if p.wait > 0 {
		if p.wait--; p.wait == 0 {
			p.VY = -math.Sqrt(2 * g * p.height)
		}
		return
	}
	p.VY += g * dt
	p.Y += p.VY * dt
	if p.Y > engine.ScreenH+8 && p.VY > 0 {
		p.Y, p.wait = engine.ScreenH+8, 70
	}
	if p.w.Mario.solid() && p.Overlaps(p.w.Mario.hurtbox()) {
		p.w.Mario.Hurt()
	}
}

func (p *Podoboo) Draw(c engine.Canvas) {
	c.Sprite("podoboo", p.X-2, p.Y-1, engine.DrawOpts{FlipY: p.VY > 0})
}

// Bowser guards the bridge. Arg is a list of tricks joined with "+":
// "hammer" throws hammers, "boss" is the tougher version of the late worlds.
type Bowser struct {
	foe
	hp     int
	home   float64
	hammer bool
	boss   bool
	mercy  int
	mouth  int
	next   int // frames until the next flame
}

func newBowser(w *World, e level.Entity) Entity {
	b := &Bowser{foe: foe{Base: at(e, 28, 30), skin: "bowser", corpse: "walk1"}, hp: 5, next: 60}
	b.home = b.X
	b.hammer = strings.Contains(e.Arg, "hammer")
	b.boss = strings.Contains(e.Arg, "boss")
	if b.boss {
		b.hp = 12
		b.skin = "bowser_dark"
		if w.Segment(int(e.X)).Tileset == "snow" {
			b.skin = "bowser_ice"
		}
	}
	return b
}

func (b *Bowser) Clone() Entity { c := *b; return &c }

func (b *Bowser) Update(dt float64) {
	w := b.w
	if b.mercy > 0 {
		b.mercy--
	}
	if b.mouth > 0 {
		b.mouth--
	}
	m := &w.Mario
	b.Dir = sign(m.CX() - b.CX())
	if b.Ground {
		// Pace back and forth, jump now and then.
		switch {
		case b.X < b.home-3*tile:
			b.VX = 0.4
		case b.X > b.home+tile || b.VX == 0:
			b.VX = -0.4
		}
		every := 150
		if b.boss {
			every = 100
		}
		if b.Age%every == every-1 {
			b.VY = -3.4
			if b.boss {
				b.VY = -4.4 - w.rand()
			}
			b.Ground = false
		}
	}
	b.fall(dt, 0.12, 4)
	if !m.solid() || math.Abs(m.CX()-b.CX()) > 260 {
		return
	}
	if b.next--; b.next <= 0 {
		b.next = 110 + int(w.rand()*70)
		if b.boss {
			b.next = 80 + int(w.rand()*50)
		}
		b.mouth = 30
		b.breathe()
	}
	pace := 9
	if b.boss {
		pace = 15 // he has enough other tricks
	}
	if b.hammer && b.Age%pace == 0 && b.Age/90%2 == 0 {
		w.throwHammer(b.CX(), b.Y, b.Dir*(0.9+w.rand()*0.8))
	}
}

func (b *Bowser) breathe() {
	w := b.w
	w.Play("bowserfire")
	n := 1
	if b.boss && b.hp <= 6 {
		n = 2
	}
	for i := range n {
		f := &BowserFlame{}
		f.Rect = engine.Rect{X: b.CX() + b.Dir*18 - 11, Y: b.Y + 6, W: 22, H: 6}
		f.Dir, f.VX = b.Dir, b.Dir*(1.3+0.5*float64(i))
		f.goal = w.Mario.Bottom() - 10 - float64(i*28) - w.rand()*20
		w.add(f)
	}
}

func (b *Bowser) Stomp(m *Mario) {
	if !b.boss {
		m.Hurt()
		return
	}
	if b.mercy > 0 {
		return
	}
	m.bounce(&b.Base)
	b.damage(3, m.Dir)
}

func (b *Bowser) Knock(dir float64, by Cause) bool {
	switch by {
	case ByStar:
		if b.mercy == 0 {
			b.damage(2, dir)
		}
	case ByFire, ByShell:
		b.damage(1, dir)
	}
	return b.Dead
}

func (b *Bowser) damage(n int, dir float64) {
	b.hp -= n
	b.mercy = 40
	b.w.Cam.Shake = 3
	b.w.Play("bosshit")
	if b.hp <= 0 {
		b.tumble(dir)
		b.w.Award(5000, b.X, b.Y)
		b.w.Cam.Shake = 5
	}
}

func (b *Bowser) Draw(c engine.Canvas) {
	name := fmt.Sprintf("%s/walk%d", b.skin, b.anim(2, 14))
	if b.mouth > 0 {
		name = fmt.Sprintf("%s/fire%d", b.skin, b.anim(2, 14))
	}
	c.Sprite(name, b.X-2, b.Bottom()-32, engine.DrawOpts{FlipX: b.Dir > 0, White: b.mercy/4%2 == 1})
}

// BowserFlame flies straight, drifting to the height Mario had.
type BowserFlame struct {
	Base
	goal float64
}

func (f *BowserFlame) Clone() Entity { c := *f; return &c }

func (f *BowserFlame) Update(dt float64) {
	f.Y = approach(f.Y, f.goal, 0.5*dt)
	f.X += f.VX * dt
	if f.X < f.w.Cam.X-40 || f.X > f.w.right()+40 {
		f.Dead = true
	}
	if f.w.Mario.solid() && f.Overlaps(f.w.Mario.hurtbox()) {
		f.w.Mario.Hurt()
	}
}

func (f *BowserFlame) Draw(c engine.Canvas) {
	c.Sprite(fmt.Sprintf("bowser/flame%d", f.anim(2, 4)), f.X-1, f.Y-1, f.flip())
}

// FlameRain is Bowser breathing fire from far away: flames keep coming from
// beyond the edge of the screen until he shows up himself.
type FlameRain struct {
	Base
	next int
}

func (r *FlameRain) Clone() Entity        { c := *r; return &c }
func (r *FlameRain) Draw(_ engine.Canvas) {}

func (r *FlameRain) Update(float64) {
	w := r.w
	for _, e := range w.zone().ents {
		if b, ok := e.(*Bowser); ok && b.X < w.right() {
			r.Dead = true
			return
		}
	}
	r.X = w.right() // stay alive while the camera moves
	if r.next++; r.next < 160 || !w.Mario.solid() {
		return
	}
	r.next = int(w.rand() * 60)
	f := &BowserFlame{}
	f.goal = float64(7+int(w.rand()*4))*tile + 5
	f.Rect = engine.Rect{X: w.right() + 4, Y: f.goal, W: 22, H: 6}
	f.Dir, f.VX = -1, -1.3
	w.add(f)
	w.Play("bowserfire")
}

// Axe cuts the bridge.
type Axe struct{ Base }

func (a *Axe) Clone() Entity  { c := *a; return &c }
func (a *Axe) Update(float64) {}

// Collect implements Pickup.
func (a *Axe) Collect(m *Mario) {
	a.Dead = true
	m.state, m.clock = stAxe, 0
	m.VX = 0
	a.w.cut = 0
	a.w.Play("bridge")
}

func (a *Axe) Draw(c engine.Canvas) {
	c.Sprite("obj/axe"+string(rune('0'+[...]int{1, 1, 2, 3}[a.Age/8%4])), a.X-1, a.Y-1, engine.DrawOpts{})
}

// updateAxe drops the bridge tile by tile and walks Mario to whoever waits
// behind the wall.
func (m *Mario) updateAxe(dt float64) {
	w := m.w
	m.clock++
	if w.cut == 0 {
		if m.clock%4 != 0 {
			return
		}
		if !w.cutBridge() && m.clock > 40 {
			w.cut = 1
			w.Play("castleclear")
			for _, e := range w.zone().ents {
				if b, ok := e.(*Bowser); ok && !b.Dead && b.Y < 10*tile {
					b.tumble(1)
				}
			}
		}
		return
	}
	if w.cut == 1 {
		m.VX = 1.3
		m.walk += m.VX * dt
		stuck := engine.MoveX(w, &m.Rect, m.VX*dt)
		m.VY = math.Min(m.VY+0.35, 4)
		if m.Ground = engine.MoveY(w, &m.Rect, m.VY*dt); m.Ground {
			m.VY = 0
		}
		for _, e := range w.zone().ents {
			if f, ok := e.(*Friend); ok && (m.Right() > f.X-20 || stuck && m.Ground) {
				w.Message = f.speech()
				m.VX = 0
				w.cut = 2
			}
		}
		if w.cut == 1 && m.clock > 900 {
			w.cut = 2
		}
		return
	}
	w.cut++
	if w.cut > 260 {
		m.state, m.clock = stDone, 0
	}
}

// cutBridge removes the rightmost bridge tile.
func (w *World) cutBridge() bool {
	z := w.zone()
	for tx := z.width - 1; tx >= engine.TileAt(w.Cam.X); tx-- {
		for ty := range level.Height {
			switch w.At(tx, ty) {
			case level.CastleBridge, level.Chain:
				w.Set(tx, ty, level.Empty)
				w.puff(float64(tx*tile+8), float64(ty*tile))
				w.Play("tick")
				if w.At(tx, ty) == level.Empty {
					return true
				}
			}
		}
	}
	return false
}

// Friend waits at the end of a castle.
type Friend struct {
	Base
	who   string
	final bool
}

func (f *Friend) Clone() Entity  { c := *f; return &c }
func (f *Friend) Update(float64) {}

func (f *Friend) speech() []string {
	switch {
	case f.who == "toad":
		return []string{"THANK YOU MARIO!", "", "BUT OUR PRINCESS IS IN", "ANOTHER CASTLE!"}
	case f.final:
		return []string{"THANK YOU MARIO!", "", "PEACE HAS COME", "TO EVERY KINGDOM."}
	}
	return []string{"THANK YOU MARIO!", "", "BOWSER FLED TO THE DESERT.", "NEW LANDS NEED YOUR HELP!"}
}

func (f *Friend) Draw(c engine.Canvas) {
	c.Sprite("npc/"+f.who, f.X-1, f.Bottom()-24, engine.DrawOpts{FlipX: f.who == "princess"})
}
