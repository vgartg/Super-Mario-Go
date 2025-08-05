package entities

import "mario/internal/engine"

// chainScore is what each stomp in a row is worth before touching the ground.
var chainScore = [...]int{100, 200, 400, 500, 800, 1000, 2000, 4000, 5000, 8000}

// foe is the default enemy: hurts on touch, dies from anything.
type foe struct {
	Base
	skin      string // sprite prefix, for example "goomba"
	corpse    string // frame shown when it is knocked out
	fireproof bool
}

func (f *foe) Touch(m *Mario) { m.Hurt() }

func (f *foe) Knock(dir float64, by Cause) bool {
	if by == ByFire && f.fireproof {
		return false
	}
	f.tumble(dir)
	return true
}

// tumble throws the body off the screen.
func (f *foe) tumble(dir float64) {
	f.Dead = true
	name := f.skin
	if f.corpse != "" {
		name += "/" + f.corpse
	}
	f.w.emit(particle{
		kind: name, upside: true,
		x: f.X - 1, y: f.Bottom() - tile, vx: dir * 1.2, vy: -4, g: 0.25, life: 120,
	})
	f.w.Play("kick")
}

// bounce sends Mario up after a stomp and pays for it.
func (m *Mario) bounce(b *Base) {
	m.VY = -stompBounce
	m.arc = arcs[0]
	m.Ground, m.flapped = false, false
	m.w.Play("stomp")
	if m.chain >= len(chainScore) {
		m.w.OneUp(b.X, b.Y)
	} else {
		m.w.Award(chainScore[m.chain], b.X, b.Y)
	}
	m.chain++
}

// tinted picks the enemy colours used underground and in castles.
func (w *World) tinted(name string) string {
	switch w.Segment(engine.TileAt(w.Cam.X)).Tileset {
	case "underground", "cave":
		return name + "_blue"
	case "castle":
		return name + "_gray"
	}
	return name
}

const (
	foeGravity = 0.25
	walkSpeed  = 0.5
)
