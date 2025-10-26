package entities

import (
	"fmt"
	"math"

	"mario/internal/engine"
	"mario/internal/level"
)

func init() {
	register("goomba", func(w *World, e level.Entity) Entity {
		g := &Goomba{foe: foe{Base: at(e, 14, 14), skin: w.tinted("goomba"), corpse: "walk1"}}
		g.VX = -walkSpeed
		return g
	})
	register("koopa", newKoopa)
	register("buzzy", func(w *World, e level.Entity) Entity {
		k := &Koopa{foe: foe{Base: at(e, 14, 14), skin: "buzzy", corpse: "shell", fireproof: true}, armour: true}
		switch w.tinted("") {
		case "_gray":
			k.skin = "buzzy_gray"
		case "":
			if w.Sky() != skies["night"] {
				k.skin = "buzzy_dark"
			}
		}
		k.VX = -walkSpeed
		return k
	})
}

// Goomba walks until something stops it.
type Goomba struct {
	foe
	flat int // frames left as a pancake
}

func (g *Goomba) Clone() Entity { c := *g; return &c }

func (g *Goomba) Update(dt float64) {
	if g.flat > 0 {
		if g.flat--; g.flat == 0 {
			g.Dead = true
		}
		return
	}
	if g.fall(dt, foeGravity, fallLimit) {
		g.turn()
	}
}

func (b *Base) turn() {
	b.Dir = -b.Dir
	b.VX = math.Abs(b.VX) * b.Dir
}

func (g *Goomba) Stomp(m *Mario) {
	if g.flat > 0 {
		return
	}
	g.flat, g.VX = 30, 0
	m.bounce(&g.Base)
}

func (g *Goomba) Touch(m *Mario) {
	if g.flat == 0 {
		m.Hurt()
	}
}

func (g *Goomba) Knock(dir float64, by Cause) bool {
	return g.flat == 0 && g.foe.Knock(dir, by)
}

func (g *Goomba) Draw(c engine.Canvas) {
	name := fmt.Sprintf("%s/walk%d", g.skin, g.anim(2, 10))
	if g.flat > 0 {
		name = g.skin + "/flat"
	}
	c.Sprite(name, g.X-1, g.Bottom()-tile, engine.DrawOpts{})
}

// Koopa covers the whole turtle family: walking, winged, inside a shell and
// the beetle, whose shell is the same but fireproof.
type Koopa struct {
	foe
	wings   string // "", "hop", "float" up and down or "glide" left and right
	careful bool   // turns around at ledges
	shell   bool
	armour  bool // beetle proportions
	icy     bool // freezes the ground it walks on
	rest    int  // frames before it climbs out again
	grace   int  // frames during which a fresh kick is harmless
	home    float64
	combo   int
}

func newKoopa(w *World, e level.Entity) Entity {
	k := &Koopa{foe: foe{Base: at(e, 14, 22), skin: "koopa", corpse: "shell"}}
	k.VX = -walkSpeed
	switch e.Arg {
	case "red":
		k.careful = true
	case "fly":
		k.wings = "hop"
	case "glide":
		k.wings = "glide"
		k.VX = 0
	case "redfly":
		k.wings, k.careful = "float", true
		k.VX = 0
	}
	if k.careful {
		k.skin = "koopa_red"
	} else if w.tinted("") != "" {
		k.skin = "koopa_blue"
	}
	k.home = k.Y
	return k
}

func (k *Koopa) Clone() Entity { c := *k; return &c }

func (k *Koopa) Update(dt float64) {
	if k.grace > 0 {
		k.grace--
	}
	if k.wings == "float" {
		k.VY = math.Sin(float64(k.Age)/45) * 1.1
		k.Y += k.VY * dt
		k.Dir = sign(k.w.Mario.X - k.X)
		return
	}
	if k.wings == "glide" {
		t := float64(k.Age) / 46
		k.VX = -1.15 * math.Sin(t)
		k.VY = 0.35 * math.Cos(t*2)
		k.X += k.VX * dt
		k.Y += k.VY * dt
		k.Dir = sign(k.VX)
		return
	}
	if k.shell {
		k.updateShell(dt)
		return
	}
	if k.fall(dt, foeGravity, fallLimit) {
		k.turn()
	}
	if k.Ground {
		switch {
		case k.wings == "hop":
			k.VY = -3.6
		case k.careful && k.ledge():
			k.turn()
		}
		if k.icy {
			k.w.freezeTile(engine.TileAt(k.CX()), engine.TileAt(k.Bottom()+1))
		}
	}
}

func (k *Koopa) updateShell(dt float64) {
	if k.VX == 0 {
		if k.rest--; k.rest <= 0 {
			k.shell = false
			k.Y -= k.stand() - k.H
			k.H = k.stand()
			k.Dir = sign(k.w.Mario.X - k.X)
			k.VX = walkSpeed * k.Dir
			return
		}
	}
	vx := k.VX
	if k.fall(dt, foeGravity, fallLimit) {
		x := engine.TileAt(k.X - 2)
		if vx > 0 {
			x = engine.TileAt(k.Right() + 2)
		}
		if y := engine.TileAt(k.CY()); level.IsBrick(k.w.At(x, y)) || level.IsQuestion(k.w.At(x, y)) {
			k.w.hitBlock(x, y, nil)
		} else if k.X > k.w.Cam.X && k.X < k.w.right() {
			k.w.Play("bump")
		}
		k.turn()
	}
	if vx == 0 {
		return
	}
	for _, e := range k.w.zone().ents {
		o, ok := e.(Enemy)
		if !ok || o.base() == &k.Base || o.base().Dead || !k.Overlaps(o.base().Rect) {
			continue
		}
		if o.Knock(sign(vx), ByShell) {
			k.w.Award(chainScore[min(k.combo+2, len(chainScore)-1)], o.base().X, o.base().Y)
			k.combo++
		}
	}
}

func (k *Koopa) stand() float64 {
	if k.armour {
		return 14
	}
	return 22
}

func (k *Koopa) Stomp(m *Mario) {
	if k.grace > 0 {
		return
	}
	switch {
	case k.wings != "":
		k.wings = ""
		k.VY = 0
		k.VX = walkSpeed * sign(m.X-k.X)
		k.Dir = sign(k.VX)
		m.bounce(&k.Base)
		k.grace = 10
	case !k.shell || k.VX != 0:
		k.hide()
		m.bounce(&k.Base)
	default:
		k.kick(m)
		m.VY = -2
	}
}

func (k *Koopa) hide() {
	if !k.shell {
		k.Y += k.H - 14
		k.H = 14
	}
	k.shell, k.VX, k.rest, k.grace, k.combo = true, 0, 420, 12, 0
}

func (k *Koopa) kick(m *Mario) {
	k.Dir = sign(k.CX() - m.CX())
	k.VX = 3 * k.Dir
	k.grace = 14
	k.combo = 0
	k.w.Play("kick")
	k.w.Award(400, k.X, k.Y)
}

func (k *Koopa) Touch(m *Mario) {
	switch {
	case k.grace > 0:
	case k.shell && k.VX == 0:
		k.kick(m)
	default:
		m.Hurt()
	}
}

func (k *Koopa) Knock(dir float64, by Cause) bool {
	if by == ByBump && !k.shell && k.wings == "" {
		k.hide()
		k.VY = -3
		return true
	}
	return k.foe.Knock(dir, by)
}

func (k *Koopa) Draw(c engine.Canvas) {
	if k.shell {
		name := "/shell"
		if !k.armour && k.VX == 0 && k.rest < 120 && k.rest/8%2 == 0 {
			name = "/wake"
		}
		c.Sprite(k.skin+name, k.X-1, k.Bottom()-tile+1, engine.DrawOpts{})
		return
	}
	h := 24.0
	if k.armour {
		h = tile
	}
	c.Sprite(fmt.Sprintf("%s/walk%d", k.skin, k.anim(2, 10)), k.X-1, k.Bottom()-h, k.flip())
	if k.wings != "" {
		x := k.X + 7
		if k.Dir > 0 {
			x = k.X - 1
		}
		c.Sprite(fmt.Sprintf("%s/wing%d", k.skin, k.anim(2, 6)), x, k.Bottom()-22, k.flip())
	}
}

// freezeTile turns walkable ground into ice.
func (w *World) freezeTile(tx, ty int) {
	switch w.At(tx, ty) {
	case level.Ground, level.Hard, level.TreeL, level.TreeM, level.TreeR, level.Cloud:
		w.Set(tx, ty, level.Ice)
		w.sparkle(float64(tx*tile+4), float64(ty*tile))
	}
}
