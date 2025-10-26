package entities

import (
	"math"
	"strings"
	"testing"

	"mario/internal/engine"
	"mario/internal/level"
)

const (
	left  = engine.BtnLeft
	right = engine.BtnRight
	down  = engine.BtnDown
	jump  = engine.BtnJump
	run   = engine.BtnRun
)

// room makes a world from the bottom rows of a map; the sky is added on top.
func room(t *testing.T, power Power, rows string, entities ...string) *World {
	t.Helper()
	lines := strings.Fields(rows)
	width := len(lines[0])
	var b strings.Builder
	b.WriteString("name: 1-1\ntime: 400\narea: test\nbiome: overworld\nmusic: overworld\nmap:\n")
	for range level.Height - len(lines) {
		b.WriteString(strings.Repeat(".", width) + "\n")
	}
	b.WriteString(strings.Join(lines, "\n") + "\nentities:\n" + strings.Join(entities, "\n") + "\n")
	l, err := level.ParseASCII(strings.NewReader(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	w := NewWorld(l, Session{Lives: 3, Power: power}, nil)
	step(w, 0, 5)
	return w
}

func step(w *World, b engine.Buttons, frames int) {
	for range frames {
		w.Update(b, 1)
	}
}

// until runs until the condition holds or gives up.
func until(t *testing.T, w *World, b engine.Buttons, what string, ok func() bool) {
	t.Helper()
	for range 900 {
		if ok() {
			return
		}
		w.Update(b, 1)
	}
	t.Fatalf("never happened: %s", what)
}

const flat = `................................................
################################################
################################################`

func find[T Entity](w *World) (T, bool) {
	for _, e := range w.Entities() {
		if v, ok := e.(T); ok {
			return v, true
		}
	}
	var none T
	return none, false
}

func TestSpeedLimits(t *testing.T) {
	w := room(t, Small, flat)
	step(w, right, 90)
	if v := w.Mario.VX; v != walkMax {
		t.Errorf("walking at %.3f, want %.3f", v, walkMax)
	}
	step(w, right|run, 60)
	if v := w.Mario.VX; v != runMax {
		t.Errorf("running at %.3f, want %.3f", v, runMax)
	}
	step(w, left, 5)
	if w.Mario.VX <= 0 || !w.Mario.skid {
		t.Error("turning around should skid first")
	}
}

func apex(w *World, hold int, b engine.Buttons) float64 {
	floor, top := w.Mario.Y, w.Mario.Y
	for i := range 90 {
		in := b
		if i < hold {
			in |= jump
		}
		w.Update(in, 1)
		top = math.Min(top, w.Mario.Y)
	}
	return floor - top
}

func TestJumpHeightDependsOnHolding(t *testing.T) {
	short := apex(room(t, Small, flat), 3, 0)
	long := apex(room(t, Small, flat), 60, 0)
	if short > 40 || long < 65 || long > 68 {
		t.Errorf("short hop %.0f px, full jump %.0f px", short, long)
	}
	w := room(t, Small, flat)
	step(w, right|run, 80)
	if h := apex(w, 60, right|run); h < long+8 {
		t.Errorf("a running jump (%.0f px) should beat a standing one (%.0f px)", h, long)
	}
}

func TestStompGoomba(t *testing.T) {
	w := room(t, Small, flat, "goomba 3 12")
	w.Mario.Y -= 60
	until(t, w, 0, "stomp", func() bool { return w.Score == 100 })
	if w.Mario.VY >= 0 {
		t.Error("Mario should bounce")
	}
	step(w, 0, 60)
	if _, ok := find[*Goomba](w); ok {
		t.Error("the goomba is still there")
	}
}

func TestShellIsKickedAndSweeps(t *testing.T) {
	w := room(t, Small, flat, "koopa 5 12", "goomba 14 12")
	w.Mario.X, w.Mario.Y = 4*tile-4, w.Mario.Y-60
	until(t, w, 0, "shell", func() bool { k, ok := find[*Koopa](w); return ok && k.shell })
	k, _ := find[*Koopa](w)
	until(t, w, right, "kick", func() bool { return k.VX > 2 })
	until(t, w, 0, "goomba swept", func() bool { _, ok := find[*Goomba](w); return !ok })
	if w.Mario.Dying() {
		t.Error("the kicked shell hurt Mario")
	}
}

func TestBlocks(t *testing.T) {
	const map1 = `..%......
.........
.........
.........
#########
#########`
	hit := func(c string, p Power) *World {
		w := room(t, p, strings.ReplaceAll(strings.Replace(map1, "%", c, 1), "\n", strings.Repeat(".", 12)+"\n"))
		w.Mario.X = 2*tile + 2
		step(w, jump, 30)
		return w
	}
	if w := hit("?", Small); w.Coins != 1 || w.At(2, 9) != level.Used {
		t.Error("? should give a coin and turn into a used block")
	}
	if w := hit("B", Small); w.At(2, 9) != level.Brick {
		t.Error("small Mario broke a brick")
	}
	if w := hit("B", Big); w.At(2, 9) != level.Empty {
		t.Error("big Mario did not break a brick")
	}
	if w := hit("h", Small); w.At(2, 9) != level.Used {
		t.Error("the hidden block stayed hidden")
	}
	item := func(w *World) string {
		if p, ok := find[*Item](w); ok {
			return p.kind
		}
		return ""
	}
	for _, c := range []struct {
		tile string
		p    Power
		want string
	}{{"M", Small, "mushroom"}, {"M", Big, "flower"}, {"*", Big, "star"}, {"1", Big, "oneup"}, {"Q", Small, "feather"}, {"s", Small, "shield"}, {"m", Small, "magnet"}} {
		if got := item(hit(c.tile, c.p)); got != c.want {
			t.Errorf("block %s gave %q, want %q", c.tile, got, c.want)
		}
	}
}

func TestPowerChain(t *testing.T) {
	w := room(t, Small, flat, "mushroom 4 12", "flower 9 12", "goomba 20 12")
	until(t, w, right, "big", func() bool { return w.Power == Big })
	if w.Mario.H != bigH {
		t.Error("Mario did not grow")
	}
	until(t, w, right, "fire", func() bool { return w.Power == Fire })
	step(w, 0, 90)
	step(w, run, 1)
	if _, ok := find[*Fireball](w); !ok {
		t.Fatal("no fireball")
	}
	until(t, w, 0, "goomba shot", func() bool { _, ok := find[*Goomba](w); return !ok })
}

func TestHurtShrinksThenKills(t *testing.T) {
	w := room(t, Fire, flat, "goomba 5 12", "goomba 12 12")
	until(t, w, 0, "shrink", func() bool { return w.Power == Small })
	if w.Mario.Dying() || w.Mario.Safe == 0 {
		t.Fatal("the first hit should only shrink Mario")
	}
	until(t, w, 0, "death", w.Mario.Dying)
	until(t, w, 0, "result", func() bool { return w.Result == Died })
}

func TestShieldTakesOneHit(t *testing.T) {
	w := room(t, Small, flat, "goomba 5 12")
	w.Shield = true
	until(t, w, 0, "shield lost", func() bool { return !w.Shield })
	if w.Mario.Dying() {
		t.Error("the shield did not help")
	}
}

func TestStarKillsOnTouch(t *testing.T) {
	w := room(t, Small, flat, "star 3 12", "goomba 9 12")
	until(t, w, right, "star", func() bool { return w.Mario.Star > 0 })
	until(t, w, right, "goomba gone", func() bool { _, ok := find[*Goomba](w); return !ok })
	if w.Mario.Dying() {
		t.Error("died with a star")
	}
}

func TestDoubleJump(t *testing.T) {
	single := apex(room(t, Small, flat), 60, 0)
	w := room(t, Small, flat)
	w.Feather = true
	floor, top := w.Mario.Y, w.Mario.Y
	for i := range 120 {
		in := jump
		if i == 28 {
			in = 0
		}
		w.Update(in, 1)
		top = math.Min(top, w.Mario.Y)
	}
	if floor-top < single*1.6 {
		t.Errorf("double jump reached %.0f px, single %.0f px", floor-top, single)
	}
}

func TestMagnetPullsCoins(t *testing.T) {
	w := room(t, Small, `....o...........................
................................
................................
################################
################################`, "magnet 3 12")
	until(t, w, right, "coin", func() bool { return w.Coins == 1 })
}

func TestPitAndTimerKill(t *testing.T) {
	w := room(t, Small, `....................
####................
####................`)
	until(t, w, right, "fall", w.Mario.Dying)
	w = room(t, Small, flat)
	w.Time = 2
	until(t, w, 0, "time up", w.Mario.Dying)
}

func TestKeyOpensDoor(t *testing.T) {
	const cave = `####################################
..................D.................
..................D.................
..................d.................
####################################
####################################`
	w := room(t, Small, cave)
	step(w, right|run, 300)
	if w.Mario.X > 18*tile {
		t.Fatal("walked through a locked door")
	}
	w = room(t, Small, cave, "key 8 12")
	step(w, right|run, 300)
	if w.Mario.X < 19*tile {
		t.Fatalf("the key did not open the door, Mario at %.1f", w.Mario.X/tile)
	}
}

func TestCameraWaitsForKey(t *testing.T) {
	w := room(t, Small, flat, "key 10 6")
	w.Set(10, 7, level.Hard)
	step(w, right|run, 600)
	if w.Cam.X > 10*tile {
		t.Error("the key scrolled off the screen")
	}
}

func TestIceIsSlippery(t *testing.T) {
	slide := func(w *World) float64 {
		step(w, right|run, 80)
		x := w.Mario.X
		step(w, 0, 200)
		return w.Mario.X - x
	}
	ground := slide(room(t, Small, flat))
	ice := slide(room(t, Small, strings.ReplaceAll(flat, "#", "I")))
	if ice < ground*2 {
		t.Errorf("slid %.0f px on ice and %.0f px on the ground", ice, ground)
	}
}

func TestIceKoopaFreezesGround(t *testing.T) {
	w := room(t, Small, flat, "icekoopa 12 12")
	step(w, 0, 60)
	if w.At(11, 13) != level.Ice {
		t.Error("no ice under the koopa")
	}
}

func TestBooStopsWhenWatched(t *testing.T) {
	w := room(t, Small, flat, "boo 12 9")
	step(w, 0, 60)
	b, _ := find[*Boo](w)
	x := b.X
	step(w, 0, 60)
	if b.X != x || !b.shy {
		t.Error("boo moved while Mario was looking")
	}
	w.Mario.Dir = -1
	step(w, 0, 60)
	if b.X >= x {
		t.Error("boo did not chase")
	}
}

func TestSpring(t *testing.T) {
	w := room(t, Small, flat, "spring 2 12")
	w.Mario.Y -= 40
	floor, top := w.Mario.Y, w.Mario.Y
	for range 120 {
		w.Update(jump, 1)
		top = math.Min(top, w.Mario.Y)
	}
	if floor-top < 60 {
		t.Errorf("the spring gave only %.0f px", floor-top)
	}
}

func TestLiftCarriesMario(t *testing.T) {
	w := room(t, Small, strings.ReplaceAll(flat, "#", "."), "lift 2 10 h 10")
	w.Mario.X, w.Mario.Y = 3*tile, 8*tile
	step(w, 0, 100)
	l, _ := find[*Lift](w)
	if w.Mario.ride != l.ID || math.Abs(w.Mario.Bottom()-l.Y) > 0.01 {
		t.Fatal("Mario fell off")
	}
	if w.Mario.X < 4*tile {
		t.Error("the lift moved without Mario")
	}
}

func TestMiniBossNeedsThreeStomps(t *testing.T) {
	w := room(t, Small, flat, "miniboss 10 12 key")
	b, _ := find[*MiniBoss](w)
	for i := range 3 {
		if b.Dead {
			t.Fatalf("beaten after %d stomps", i)
		}
		step(w, 0, 1)
		w.Mario.state, b.mercy = stNormal, 0
		w.Mario.X, w.Mario.Y, w.Mario.VY = b.CX()-6, b.Y-w.Mario.H-4, 2
		hp := b.hp
		until(t, w, 0, "hit", func() bool { return b.hp < hp })
	}
	if _, ok := find[*Item](w); !b.Dead || !ok {
		t.Error("the boss should drop its key")
	}
}

func TestAxeDropsBowser(t *testing.T) {
	w := room(t, Small, `.....................................
###..................................
###.............................#....
####::::::::::::::::::::::::::::#....
#...............................#....
#...............................#####
#...............................#####`, "bowser 26 10", "axe 32 9", "toad 35 12")
	w.Mario.X, w.Mario.Y = 32*tile, 8*tile
	w.Cam.X = 20 * tile
	until(t, w, 0, "message", func() bool { return len(w.Message) > 0 })
	until(t, w, 0, "clear", func() bool { return w.Result == Cleared })
	if _, ok := find[*Bowser](w); ok {
		t.Error("Bowser is still standing")
	}
}

func TestCloneIsIndependent(t *testing.T) {
	w := room(t, Small, flat, "goomba 10 12", "koopa 14 12")
	c := w.Clone()
	step(c, right|run|jump, 200)
	if w.Mario.X > 3*tile || len(w.Entities()) != 2 || w.Entities()[0].base().X < 9*tile {
		t.Error("running the copy changed the original")
	}
	a, b := w.Clone(), w.Clone()
	step(a, right|jump, 300)
	step(b, right|jump, 300)
	if a.Mario.X != b.Mario.X || a.Score != b.Score {
		t.Error("the same inputs gave different results")
	}
}

func TestStandingJumpClearsTallPipe(t *testing.T) {
	for _, power := range []Power{Small, Big} {
		w := room(t, power, `
			.....[]..............
			.....{}..............
			.....{}..............
			.....{}..............
			#####################
			#####################`)
		until(t, w, right, "the pipe", func() bool { return w.Mario.X > 66 })
		step(w, 0, 30)
		step(w, right|jump, 45)
		step(w, 0, 20)
		if m := w.Mario; !m.Ground || m.Bottom() != 9*tile {
			t.Errorf("power %d: feet at %.1f, want %d", power, m.Bottom(), 9*tile)
		}
	}
}

func TestAutoRun(t *testing.T) {
	w := room(t, Small, flat)
	step(w, right|engine.BtnDash, 90)
	if w.Mario.VX != runMax {
		t.Errorf("speed %.2f, want %.2f", w.Mario.VX, runMax)
	}
}

func TestFireworks(t *testing.T) {
	seen := map[int]bool{}
	for time := 351; time <= 360; time++ {
		w := room(t, Small, `
			.........................
			#########################
			#########################`, "flag 6 11")
		w.Time = time
		until(t, w, right, "the pole", func() bool { return w.Mario.state == stFlag })
		want := map[int]int{1: 1, 3: 3, 6: 6}[w.Time%10]
		seen[want] = true
		if w.fireworks != want {
			t.Errorf("clock %d: %d fireworks, want %d", w.Time, w.fireworks, want)
		}
		for n := 0; n < 1500 && w.Result == Running; n++ {
			w.Update(0, 1)
		}
		if w.Result != Cleared || w.fireworks != 0 {
			t.Errorf("clock %d: result %d, %d fireworks left", time, w.Result, w.fireworks)
		}
	}
	if len(seen) != 4 {
		t.Errorf("only %d of the 4 cases happened", len(seen))
	}
}

func TestDrawingDoesNotMoveAnything(t *testing.T) {
	w := room(t, Small, flat, "goomba 10 12")
	step(w, right, 20)
	x, cam := w.Mario.X, w.Cam
	var shown float64
	w.Show(427, 0.5, func(float64, float64) { shown = w.Mario.X })
	if w.Mario.X != x || w.Cam != cam {
		t.Error("the world changed")
	}
	if shown >= x || shown <= x-w.Mario.VX {
		t.Errorf("shown at %.2f, want something between %.2f and %.2f", shown, x-w.Mario.VX, x)
	}
}

// TestTunnels sends every walker through a gap one tile high.
func TestTunnels(t *testing.T) {
	for _, kind := range []string{"goomba", "koopa", "koopa red", "buzzy", "spiny", "firegoomba", "icekoopa"} {
		name, arg, _ := strings.Cut(kind, " ")
		if !Known(name) {
			t.Errorf("no %s", name)
			continue
		}
		w := room(t, Small, `
			....................
			....................
			....................
			......######........
			......######........
			......######........
			....................
			####################
			####################`)
		w.add(spawners[name](w, level.Entity{Type: name, Arg: arg, X: 14, Y: 12}))
		e := w.zone().ents[len(w.zone().ents)-1].base()
		if e.VX == 0 {
			e.VX = -walkSpeed
		}
		w.Mario.Star = 1 << 20
		w.Mario.X = 0
		for n := 0; n < 900 && e.X > 4*tile; n++ {
			w.Update(0, 1)
		}
		if e.X > 4*tile {
			t.Errorf("%s got no further than tile %.1f", kind, e.X/tile)
		}
	}
}

// TestUpJumps checks that the up key works as a second jump key and still
// climbs vines.
func TestUpJumps(t *testing.T) {
	up := engine.BtnUp | engine.BtnHop
	w := room(t, Small, flat)
	floor := w.Mario.Y
	step(w, 0, 5)
	top := floor
	for range 60 {
		w.Update(up, 1)
		top = math.Min(top, w.Mario.Y)
	}
	if floor-top < 4*tile {
		t.Errorf("jumped %.0f pixels high", floor-top)
	}
	if !w.Mario.Ground {
		t.Error("holding the key must not jump again")
	}

	v := &Vine{Base: Base{Rect: engine.Rect{X: w.Mario.CX() - 4, Y: 0, W: 8, H: 13 * tile}}, root: 13 * tile, top: 0}
	step(w, 0, 2)
	w.add(v)
	step(w, up, 30)
	if w.Mario.state != stVine || w.Mario.Y > floor-20 {
		t.Errorf("state %d at %.0f, want a climb", w.Mario.state, w.Mario.Y)
	}
}
