package entities

import (
	"fmt"
	"math"

	"mario/internal/engine"
	"mario/internal/level"
)

// Power is Mario's size and outfit.
type Power int

const (
	Small Power = iota
	Big
	Fire
)

type state int

const (
	stNormal state = iota
	stPipeDown
	stPipeRight
	stPipeUp
	stAutowalk
	stVine
	stClimbIn
	stFlag
	stCastle
	stAxe
	stDone
	stDying
)

// Movement constants, in pixels per frame. They follow the original game,
// which stores the same values as 4.12 fixed point numbers.
const (
	walkMin     = 0.0742
	walkMax     = 1.5
	runMax      = 2.5
	walkAccel   = 0.0371
	runAccel    = 0.0557
	release     = 0.0508
	skidDecel   = 0.1016
	skidTurn    = 0.5625
	fallLimit   = 4.0
	swimMax     = 1.0
	swimStroke  = 1.5
	swimRise    = 0.0508
	swimSink    = 0.0390
	stompBounce = 4.0
	coyote      = 4 // frames of grace after leaving a ledge
	jumpBuffer  = 5 // frames a jump press is remembered before landing
	ledge       = 5 // feet this many pixels too low still make it onto a ledge
)

// jumpArc is the initial speed and the two gravities of a jump. Which one is
// used depends on how fast Mario was going when he left the ground.
type jumpArc struct{ v, hold, drop float64 }

var arcs = [3]jumpArc{
	{4, 0.125, 0.4375},
	{4, 0.1172, 0.375},
	{5, 0.15625, 0.5625},
}

func arcFor(speed float64) jumpArc {
	switch {
	case speed < 1:
		return arcs[0]
	case speed < 1.5625:
		return arcs[1]
	}
	return arcs[2]
}

// Mario is the player.
type Mario struct {
	engine.Rect
	VX, VY float64
	Dir    float64
	Ground bool
	Duck   bool
	Star   int // frames of invincibility left
	Safe   int // frames of mercy after a hit
	Keys   int

	held, prev engine.Buttons
	up, hop    bool // the up key is down, and it means a jump
	state      state
	clock      int
	arc        jumpArc
	launch     float64 // horizontal speed at take-off
	skid       bool
	walk       float64 // walk cycle position
	throw      int
	swim       int
	air        int // frames since the last ground contact
	wish       int // jump buffer
	flapped    bool
	chain      int
	ride       int
	prevBottom float64
	px, py     float64 // position one frame ago
	exit       *level.Secret
	rim        float64 // edge of the pipe or door Mario goes behind
	morph      int     // transformation animation
	morphFrom  Power
	w          *World
}

const (
	smallH = 15
	bigH   = 28
	bodyW  = 12
)

func newMario(w *World) Mario {
	m := Mario{Dir: 1, w: w, arc: arcs[0]}
	m.W, m.H = bodyW, smallH
	if w.Power != Small {
		m.H = bigH
	}
	return m
}

func (m *Mario) input(in engine.Buttons) {
	fresh := in.Has(engine.BtnHop) && !m.up
	m.up = in.Has(engine.BtnHop)
	if fresh && m.state == stNormal && !m.w.vineAt(m) {
		m.hop = true
	}
	m.hop = m.hop && m.up
	if m.hop {
		in |= engine.BtnJump
	}
	m.prev, m.held = m.held, in
}

// vineAt reports whether Mario can grab a vine where he is.
func (w *World) vineAt(m *Mario) bool {
	for _, e := range w.zone().ents {
		if v, ok := e.(*Vine); ok && v.inReach(m) {
			return true
		}
	}
	return false
}

func (m *Mario) pressed(b engine.Buttons) bool { return m.held&^m.prev&b != 0 }

// Bounds implements engine.Collidable.
func (m *Mario) Bounds() engine.Rect { return m.Rect }

// solid reports whether Mario can touch things at the moment.
func (m *Mario) solid() bool {
	return m.state == stNormal || m.state == stAutowalk || m.state == stVine
}

// Dying reports whether the death animation is running.
func (m *Mario) Dying() bool { return m.state == stDying }

// hurtbox is a little smaller than the body, in the player's favour.
func (m *Mario) hurtbox() engine.Rect {
	return engine.Rect{X: m.X + 1, Y: m.Y + 2, W: m.W - 2, H: m.H - 2}
}

// Update implements engine.Updatable.
func (m *Mario) Update(dt float64) {
	m.prevBottom = m.Bottom()
	if m.Star > 0 {
		m.Star--
	}
	if m.Safe > 0 {
		m.Safe--
	}
	if m.throw > 0 {
		m.throw--
	}
	if m.w.Magnet > 0 {
		m.w.Magnet--
	}
	switch m.state {
	case stNormal:
		m.play(dt)
	case stAutowalk:
		m.held = engine.BtnRight
		m.play(dt)
	case stPipeDown, stPipeRight, stPipeUp:
		m.updatePipe(dt)
	case stVine:
		m.updateVine(dt)
	case stClimbIn:
		m.updateClimbIn(dt)
	case stFlag, stCastle:
		m.updateFlag(dt)
	case stAxe:
		m.updateAxe(dt)
	case stDone:
		m.w.finish()
	}
}

func (m *Mario) play(dt float64) {
	w := m.w
	m.updateDuck()
	m.steer(dt)
	if w.Underwater() {
		m.updateSwim(dt)
	} else {
		m.updateJump(dt)
	}
	m.move(dt)
	if !w.Underwater() {
		m.fall(dt)
	}
	m.touchTiles()
	if m.state == stNormal {
		m.updateFire()
	}
	m.enterPipes()
	if m.Y > engine.ScreenH+8 && m.solid() && !w.hasFallExit() {
		m.Die()
	}
}

func (w *World) hasFallExit() bool {
	for _, s := range w.Secrets() {
		if s.Type == "fall" {
			return true
		}
	}
	return false
}

func (m *Mario) updateDuck() {
	if m.w.Power == Small {
		m.Duck = false
		return
	}
	want := m.Duck
	if m.Ground {
		want = m.held.Has(engine.BtnDown)
	}
	if want == m.Duck {
		return
	}
	r := m.Rect
	r.H = bigH
	if want {
		r.H = smallH
	}
	r.Y = m.Bottom() - r.H
	if !want && engine.Blocked(m.w, r) {
		return // no room to stand up
	}
	m.Rect, m.Duck = r, want
}

// slippery reports whether Mario stands on ice.
func (m *Mario) slippery() bool {
	return m.Ground && m.w.At(engine.TileAt(m.CX()), engine.TileAt(m.Bottom()+1)) == level.Ice
}

func (m *Mario) steer(dt float64) {
	left, right := m.held.Has(engine.BtnLeft), m.held.Has(engine.BtnRight)
	dir := 0.0
	if left != right {
		dir = 1
		if left {
			dir = -1
		}
	}
	if m.Duck && m.Ground {
		dir = 0
		if engine.Blocked(m.w, engine.Rect{X: m.X, Y: m.Bottom() - bigH, W: m.W, H: bigH}) && left != right {
			// Crawl out from under a low ceiling.
			m.VX = 0.75
			if left {
				m.VX = -0.75
			}
			return
		}
	}
	speed := math.Abs(m.VX)
	grip := 1.0
	if m.slippery() {
		grip = 0.22
	}
	if !m.Ground && !m.w.Underwater() {
		m.steerAir(dir, speed, dt)
		return
	}
	run := m.held&(engine.BtnRun|engine.BtnDash) != 0
	top, accel := walkMax, walkAccel
	if run {
		top, accel = runMax, runAccel
	}
	if m.w.Underwater() {
		top = swimMax
		if !m.Ground {
			top = walkMax
		}
	}
	m.skid = false
	switch {
	case dir == 0:
		m.VX = approach(m.VX, 0, release*grip*dt)
	case m.VX*dir < 0:
		m.skid = m.Ground
		m.Dir = dir
		m.VX = approach(m.VX, 0, skidDecel*grip*dt)
		if math.Abs(m.VX) < skidTurn && grip == 1 {
			m.VX = 0
		}
		if m.skid && m.w.Frame%6 == 0 {
			m.w.puff(m.CX(), m.Bottom()-6)
		}
	default:
		m.Dir = dir
		if speed < walkMin {
			m.VX = dir * walkMin
		}
		if speed > top {
			m.VX = approach(m.VX, dir*top, release*grip*dt)
		} else {
			m.VX = approach(m.VX, dir*top, accel*math.Max(grip, 0.5)*dt)
		}
	}
}

// steerAir keeps momentum and gives weaker control than on the ground.
func (m *Mario) steerAir(dir, speed, dt float64) {
	m.skid = false
	if dir == 0 {
		return
	}
	accel := walkAccel
	if speed >= walkMax {
		accel = runAccel
	}
	if m.VX*dir < 0 {
		if speed < walkMax && m.launch >= 1.8125 {
			accel = release
		}
		m.VX += dir * accel * dt
		return
	}
	top := walkMax
	if m.launch > walkMax {
		top = runMax
	}
	if speed < top {
		m.VX = approach(m.VX, dir*top, accel*dt)
	}
}

func (m *Mario) updateJump(dt float64) {
	if m.pressed(engine.BtnJump) {
		m.wish = jumpBuffer
	} else if m.wish > 0 {
		m.wish--
	}
	if m.Ground {
		m.air, m.flapped, m.chain = 0, false, 0
	} else {
		m.air++
	}
	switch {
	case m.wish > 0 && m.air < coyote && m.VY >= 0:
		m.jump(arcFor(math.Abs(m.VX)))
		if m.w.Power == Small {
			m.w.Play("jump")
		} else {
			m.w.Play("bigjump")
		}
	case m.w.Feather && !m.flapped && m.pressed(engine.BtnJump) && !m.Ground:
		m.flapped = true
		m.jump(arcs[0])
		m.w.Play("jump")
		m.w.puff(m.CX(), m.Bottom()-4)
	}
}

// fall applies gravity. It runs after the move, so a jump starts with its full
// speed; the other way round Mario ends up four pixels short of a tall pipe.
func (m *Mario) fall(dt float64) {
	g := m.arc.drop
	if m.VY < 0 && m.held.Has(engine.BtnJump) {
		g = m.arc.hold
	}
	m.VY += g * dt
	if m.VY > fallLimit+0.5 {
		m.VY = fallLimit
	}
}

func (m *Mario) jump(a jumpArc) {
	m.arc, m.VY = a, -a.v
	m.launch = math.Abs(m.VX)
	m.wish, m.air, m.ride = 0, coyote, 0
	m.Ground = false
}

func (m *Mario) updateSwim(dt float64) {
	m.chain = 0
	if m.swim > 0 {
		m.swim--
	}
	if m.pressed(engine.BtnJump) {
		m.VY = -swimStroke
		m.swim = 24
		m.Ground = false
		m.w.Play("swim")
	}
	g := swimSink
	if m.VY < 0 && m.held.Has(engine.BtnJump) {
		g = swimRise
	}
	m.VY = math.Min(m.VY+g*dt, 1.5)
	if m.Y < 2*tile && m.VY < 0 {
		m.VY = 0.25
	}
	if m.w.Frame%90 == 0 {
		m.w.bubble(m.CX(), m.Y)
	}
}

func (m *Mario) move(dt float64) {
	w := m.w
	push := 0.0
	if wind := w.Wind(); wind != 0 {
		push = wind
		if m.Ground {
			push *= 0.35
		}
	}
	if from := m.Rect; engine.MoveX(w, &m.Rect, m.VX*dt) && !m.stepUp(from, m.VX*dt) {
		m.VX = 0
	}
	if push != 0 {
		engine.MoveX(w, &m.Rect, push*dt)
	}
	// The left edge of the screen is a wall.
	if m.X < w.Cam.X {
		m.X = w.Cam.X
		m.VX = math.Max(m.VX, 0)
	}
	edge := float64(w.Width()*tile) - m.W
	if m.state == stNormal {
		edge = math.Min(edge, w.right()-m.W)
	}
	if m.X > edge {
		m.X, m.VX = edge, 0
	}
	if m.VY < 0 {
		m.rise(dt)
		m.Ground = false
		return
	}
	m.Ground = engine.MoveY(w, &m.Rect, m.VY*dt)
	m.ride = 0
	if p := w.platformUnder(m, m.prevBottom); p != nil {
		m.Y = p.base().Y - m.H
		m.Ground = true
		m.ride = p.base().ID
		m.VY = 0
		p.Land(m)
	} else if m.Ground {
		m.VY = 0
	}
	if m.Ground {
		m.walk += math.Abs(m.VX) * dt
	}
}

// stepUp puts Mario on top of a ledge his feet almost cleared.
func (m *Mario) stepUp(from engine.Rect, dx float64) bool {
	if m.VY < 0 || m.Ground || m.w.Underwater() {
		return false
	}
	top := float64(engine.TileAt(from.Bottom()-0.001) * tile)
	if d := from.Bottom() - top; d <= 0 || d > ledge {
		return false
	}
	r := from
	r.Y = top - r.H
	if engine.Blocked(m.w, r) || engine.MoveX(m.w, &r, dx) {
		return false
	}
	m.Rect = r
	return true
}

// rise moves up, bumping blocks. A head that only clips a corner slides past
// it instead of stopping.
func (m *Mario) rise(dt float64) {
	w := m.w
	top := m.Y
	if !engine.MoveY(w, &m.Rect, m.VY*dt) {
		// Hidden blocks become real only for a head coming from below.
		tx, ty := engine.TileAt(m.CX()), engine.TileAt(m.Y)
		if level.IsHidden(w.At(tx, ty)) && top >= float64((ty+1)*tile)-1 {
			m.Y = float64((ty + 1) * tile)
			w.hitBlock(tx, ty, m)
			m.VY = 1
		}
		return
	}
	ty := engine.TileAt(m.Y - 1)
	cx := engine.TileAt(m.CX())
	if !w.Solid(cx, ty) {
		const nudge = 5
		x0, x1 := engine.Span(m.X, m.W)
		if w.Solid(x0, ty) && x0 != cx {
			if d := float64((x0+1)*tile) - m.X; d <= nudge {
				engine.MoveX(w, &m.Rect, d)
				return
			}
			cx = x0
		} else if w.Solid(x1, ty) && x1 != cx {
			if d := m.Right() - float64(x1*tile); d <= nudge {
				engine.MoveX(w, &m.Rect, -d)
				return
			}
			cx = x1
		}
	}
	w.hitBlock(cx, ty, m)
	m.VY = 1
}

// touchTiles collects coins and reacts to lava, spikes and doors.
func (m *Mario) touchTiles() {
	w := m.w
	x0, x1 := engine.Span(m.X, m.W)
	y0, y1 := engine.Span(m.Y, m.H)
	for ty := y0; ty <= y1; ty++ {
		for tx := x0; tx <= x1; tx++ {
			switch w.At(tx, ty) {
			case level.Coin:
				w.Set(tx, ty, level.Empty)
				w.AddCoin()
				w.sparkle(float64(tx*tile+4), float64(ty*tile+4))
			case level.LavaTop, level.Lava:
				if m.Bottom() > float64(ty*tile+8) {
					m.Die()
					return
				}
			case level.Spike:
				if m.Bottom() > float64(ty*tile+6) && m.Right()-3 > float64(tx*tile) && m.X+3 < float64((tx+1)*tile) {
					m.Hurt()
				}
			}
		}
	}
	if m.Keys > 0 {
		tx := engine.TileAt(m.Right() + 2)
		ty := engine.TileAt(m.Bottom() - 4)
		if t := w.At(tx, ty); t == level.DoorTop || t == level.DoorLock {
			m.Keys--
			for y := 0; y < level.Height; y++ {
				if t := w.At(tx, y); t == level.DoorTop || t == level.DoorLock {
					w.Set(tx, y, level.Empty)
					w.puff(float64(tx*tile+4), float64(y*tile+4))
				}
			}
			w.Play("door")
		}
	}
}

func (m *Mario) updateFire() {
	if m.w.Power != Fire || !m.pressed(engine.BtnRun) || m.Duck {
		return
	}
	if shootFireball != nil && shootFireball(m) {
		m.throw = 10
		m.w.Play("fireball")
	}
}

// shootFireball is set by the projectiles file.
var shootFireball func(m *Mario) bool

// Grow gives a power-up and plays the flicker.
func (m *Mario) Grow(p Power) {
	w := m.w
	if p <= w.Power {
		return
	}
	m.morphFrom, w.Power = w.Power, p
	if m.H < bigH && !m.Duck {
		m.Y -= bigH - m.H
		m.H = bigH
		if engine.Blocked(w, m.Rect) {
			m.Y += bigH - smallH
			m.H = smallH
			m.Duck = true
		}
	}
	m.morph = 50
	w.freeze = 50
}

// Hurt takes one hit.
func (m *Mario) Hurt() {
	w := m.w
	if m.Star > 0 || m.Safe > 0 || !m.solid() {
		return
	}
	if w.Shield {
		w.Shield = false
		m.Safe = 90
		w.Play("shield")
		return
	}
	w.Feather = false
	w.Magnet = 0
	if w.Power == Small {
		m.Die()
		return
	}
	m.morphFrom, w.Power = w.Power, Small
	m.Y += m.H - smallH
	m.H, m.Duck = smallH, false
	m.Safe = 150
	m.morph = 50
	w.freeze = 50
	w.Play("pipe")
}

// Die ends the attempt whatever Mario is wearing.
func (m *Mario) Die() {
	if m.state == stDying {
		return
	}
	m.state, m.clock = stDying, 0
	m.VX, m.VY = 0, 0
	m.w.Power, m.w.Feather, m.w.Shield, m.w.Magnet = Small, false, false, 0
	m.w.Play("death")
}

func (m *Mario) updateDying(dt float64) {
	m.clock++
	pit := m.Y > engine.ScreenH
	if m.clock == 30 && !pit {
		m.VY = -5
	}
	if m.clock > 30 && !(pit && m.VY == 0) {
		m.VY = math.Min(m.VY+0.16*dt, 4)
		m.Y += m.VY * dt
	}
	if m.clock > 170 {
		m.w.Result = Died
	}
}

func (m *Mario) enterPipes() {
	if !m.Ground || m.state != stNormal && m.state != stAutowalk {
		return
	}
	secrets := m.w.Secrets()
	for i := range secrets {
		s := &secrets[i]
		if s.Type != "pipe" && s.Type != "warp" {
			continue
		}
		x, y := float64(s.X*tile), float64(s.Y*tile)
		if s.Arg == "right" {
			if m.held.Has(engine.BtnRight) && math.Abs(m.Right()-x) < 1.5 && math.Abs(m.Bottom()-y-2*tile) < 2 {
				m.exit, m.state, m.clock = s, stPipeRight, 0
				m.rim = x + tile/2
				m.w.Play("pipe")
			}
			continue
		}
		if m.held.Has(engine.BtnDown) && math.Abs(m.Bottom()-y) < 1 && math.Abs(m.CX()-x-tile) < 9 {
			m.exit, m.state, m.clock = s, stPipeDown, 0
			m.rim = y + tile/2
			m.VX = 0
			m.w.Play("pipe")
		}
	}
}

func (m *Mario) updatePipe(dt float64) {
	m.clock++
	switch m.state {
	case stPipeUp:
		m.Y -= 0.5 * dt
		if float64(m.clock)*0.5 >= m.H {
			m.state = stNormal
			m.Ground = true
		}
		return
	case stPipeDown:
		m.X = approach(m.X, float64((m.exit.X+1)*tile)-m.W/2, 1)
		m.Y += 0.6 * dt
	case stPipeRight:
		m.X += 0.5 * dt
		m.walk += 0.5 * dt
	}
	if m.clock < 60 {
		return
	}
	s := m.exit
	if s.Type == "warp" {
		m.w.Result, m.w.WarpTo = Warped, s.N
		return
	}
	m.w.enter(s.Area, s.TX, s.TY)
}

// updateVine climbs. The vine entity itself puts Mario into this state.
func (m *Mario) updateVine(dt float64) {
	m.VX, m.VY = 0, 0
	switch {
	case m.held.Has(engine.BtnUp):
		m.Y -= 1 * dt
		m.walk += 0.6 * dt
	case m.held.Has(engine.BtnDown):
		m.Y += 1.5 * dt
		m.walk += 0.6 * dt
		if engine.Blocked(m.w, m.Rect) {
			m.Y -= 1.5 * dt
			m.state = stNormal
		}
	case m.pressed(engine.BtnJump):
		m.state = stNormal
	}
	if m.Y > -m.H {
		return
	}
	for _, s := range m.w.Secrets() {
		if s.Type == "vine" {
			m.w.enter(s.Area, s.TX, s.TY)
			m.w.climbIn()
			return
		}
	}
	m.state = stNormal
}

// vineGap is the column where the clouds leave room for the vine.
const vineGap = 4

// climbIn continues the climb from below the clouds.
func (w *World) climbIn() {
	if w.Solid(vineGap, 13) {
		return
	}
	v := &Vine{Base: Base{Rect: engine.Rect{X: vineGap*tile + 4, Y: engine.ScreenH, W: 8}}, root: engine.ScreenH, top: 9 * tile}
	w.add(v)
	m := &w.Mario
	m.X, m.Y = v.CX()-m.W/2, engine.ScreenH+8
	m.state = stClimbIn
	w.Settle()
}

func (m *Mario) updateClimbIn(dt float64) {
	m.Y -= 1 * dt
	m.walk += 0.6 * dt
	if m.Bottom() < 12*tile {
		m.state = stNormal
		m.VX, m.VY = 1.4, -2.5
		m.Dir = 1
		m.launch, m.arc = m.VX, arcs[0]
	}
}

func (m *Mario) set() string {
	set := "small"
	switch m.w.Power {
	case Big:
		set = "big"
	case Fire:
		set = "fire"
	}
	if m.morph > 0 && m.morph/5%2 == 0 {
		set = [...]string{"small", "big", "fire"}[m.morphFrom]
	}
	if m.Star > 0 {
		speed := 3
		if m.Star < 120 {
			speed = 8
		}
		if n := m.Star / speed % 4; n > 0 {
			if set == "fire" {
				set = "big"
			}
			set = fmt.Sprintf("%s_star%d", set, n)
		}
	}
	return set
}

func (m *Mario) pose() string {
	small := m.w.Power == Small
	cycle := int(m.walk/9)%3 + 1
	switch {
	case m.state == stDying:
		return "death"
	case m.state == stVine || m.state == stClimbIn || m.state == stFlag:
		return fmt.Sprintf("climb%d", int(m.walk/4)%2+1)
	case m.state == stPipeRight:
		return fmt.Sprintf("walk%d", cycle)
	case m.Duck:
		return "duck"
	case m.throw > 0 && !small:
		return "throw"
	case !m.Ground && m.w.Underwater():
		if m.swim > 0 {
			return fmt.Sprintf("swim%d", m.swim/8%2+1)
		}
		return "swim1"
	case !m.Ground && m.state != stPipeDown && m.state != stPipeUp:
		return "jump"
	case m.skid:
		return "skid"
	case math.Abs(m.VX) > 0.1:
		return fmt.Sprintf("walk%d", cycle)
	}
	return "idle"
}

// Draw implements engine.Drawable.
func (m *Mario) Draw(c engine.Canvas) {
	if m.state == stDone || m.Safe > 0 && m.w.Frame/3%2 == 0 && m.morph == 0 {
		return
	}
	pose, set := m.pose(), m.set()
	if pose == "death" {
		set = "small"
	}
	h := 32.0
	switch {
	case pose == "duck" && set != "small":
		h = 22
	case len(set) >= 5 && set[:5] == "small":
		h = 16
		if pose == "duck" || pose == "throw" {
			pose = "idle"
		}
	}
	c.Sprite("mario/"+set+"/"+pose, m.X-2, m.Bottom()-h+0.5, engine.DrawOpts{FlipX: m.Dir < 0, Clip: m.visible()})
	if m.w.Shield {
		c.Sprite("item/shield", m.CX()-8+math.Cos(float64(m.w.Frame)/12)*16, m.CY()-8, engine.DrawOpts{Alpha: 0.8, Clip: m.visible()})
	}
}

// visible is the part of the world Mario can be seen in while he goes through a
// pipe or a door. The tiles alone don't hide him: pipes are a little narrower
// than their rims.
func (m *Mario) visible() engine.Rect {
	const far = 1000
	switch m.state {
	case stPipeDown, stPipeUp:
		return engine.Rect{X: m.X - far, Y: m.rim - far, W: 2 * far, H: far}
	case stPipeRight, stCastle:
		if m.rim > 0 {
			return engine.Rect{X: m.rim - far, Y: -far, W: far, H: 2 * far}
		}
	}
	return engine.Rect{}
}

func approach(v, to, by float64) float64 {
	if v < to {
		return math.Min(v+by, to)
	}
	return math.Max(v-by, to)
}
