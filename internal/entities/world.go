package entities

import (
	"math"

	"mario/internal/engine"
	"mario/internal/level"
)

// Result is how a level ended.
type Result int

const (
	Running Result = iota
	Cleared
	Died
	Warped
)

// Session survives from level to level.
type Session struct {
	Score, Coins, Lives int
	Power               Power
	Feather, Shield     bool
	Magnet              int
	Tally               int  // coins taken in this stage
	NoExtra             bool // too few coins earlier: hidden 1-ups stay away
}

// Spot is a place to start from.
type Spot struct{ Area, X, Y int }

// Segment switches scenery part-way through an area. Only the endless mode
// has more than one.
type Segment struct {
	X                     int
	Biome, Tileset, Music string
}

type bump struct {
	x, y, t int
}

// zone is the live state of one area, kept while Mario is elsewhere.
type zone struct {
	area   *level.Area
	secs   []level.Secret // differs from the area's own list once a maze has looped
	shift  int            // tiles added by the maze so far
	width  int
	tiles  []level.Tile
	spawns []level.Entity
	next   int
	ents   []Entity
	camX   float64
	ready  bool
}

// World runs one level.
type World struct {
	Session
	Level *level.Level
	Mario Mario
	Cam   engine.Camera

	Time     int
	Frame    int
	Result   Result
	WarpTo   int
	Mid      *Spot // checkpoint reached so far
	Segments []Segment
	Message  []string // dialogue shown in the middle of the screen
	Hint     string   // tutorial line at the bottom
	Quiet    bool     // skip sounds and particles
	Hints    bool     // show tutorial signs
	Endless  bool

	Sounds []string // played and cleared by whoever runs the world

	zones     []*zone
	cur       int
	freeze    int
	bumps     []bump
	fx        []particle
	coinsB    map[int]int // hits left in multi-coin bricks
	nextID    int
	rng       uint32
	cut       int     // cutscene clock
	fireworks int     // left to go off
	missed    bool    // a wrong turn earlier in the same maze
	camX      float64 // camera one frame ago
	blend     float64 // how far the picture is between the last two frames
}

// NewWorld starts a level, optionally from a checkpoint.
func NewWorld(l *level.Level, s Session, from *Spot) *World {
	w := &World{blend: 1, Cam: engine.Camera{View: engine.ScreenW}, Session: s, Level: l, Time: l.Time, rng: 0x9E3779B9, coinsB: map[int]int{}}
	for _, a := range l.Areas() {
		w.zones = append(w.zones, &zone{area: a, width: a.Width})
	}
	spot := Spot{Area: l.Start}
	spot.X, spot.Y = w.zones[l.Start].area.StartX, w.zones[l.Start].area.StartY
	if from != nil {
		spot = *from
		w.Mid = from
	}
	w.Tally = 0
	w.Mario = newMario(w)
	w.enter(spot.Area, spot.X, spot.Y)
	return w
}

// Clone makes an independent copy, which lets tools look into the future.
func (w *World) Clone() *World {
	n := *w
	n.zones = make([]*zone, len(w.zones))
	for i, z := range w.zones {
		c := *z
		if i == w.cur {
			c.tiles = append([]level.Tile(nil), z.tiles...)
			c.ents = make([]Entity, len(z.ents))
			for j, e := range z.ents {
				c.ents[j] = e.Clone()
				c.ents[j].base().w = &n
			}
		}
		n.zones[i] = &c
	}
	n.coinsB = make(map[int]int, len(w.coinsB))
	for k, v := range w.coinsB {
		n.coinsB[k] = v
	}
	n.bumps = append([]bump(nil), w.bumps...)
	n.fx = append([]particle(nil), w.fx...)
	n.Sounds = nil
	n.Mario.w = &n
	return &n
}

func (w *World) zone() *zone { return w.zones[w.cur] }

// Area is the area Mario is in.
func (w *World) Area() *level.Area { return w.zone().area }

// AreaIndex is the number of that area.
func (w *World) AreaIndex() int { return w.cur }

// Width of the current area in tiles.
func (w *World) Width() int { return w.zone().width }

// Entities returns the live entities of the current area.
func (w *World) Entities() []Entity { return w.zone().ents }

// Segment returns the scenery at a tile column.
func (w *World) Segment(tx int) Segment {
	if len(w.Segments) == 0 {
		a := w.Area()
		return Segment{Biome: a.Biome, Tileset: a.Tileset, Music: a.Music}
	}
	s := w.Segments[0]
	for _, n := range w.Segments {
		if n.X <= tx {
			s = n
		}
	}
	return s
}

// Extend glues more columns to the right edge of the area.
func (w *World) Extend(cols []level.Tile, spawns []level.Entity) {
	z := w.zone()
	z.tiles = append(z.tiles, cols...)
	z.width += len(cols) / level.Height
	z.spawns = append(z.spawns[:len(z.spawns):len(z.spawns)], spawns...)
	w.Cam.Resize(float64(z.width * tile))
}

// SetView changes how many pixels of the world are visible across.
func (w *World) SetView(view float64) {
	if view != w.Cam.View {
		w.Cam.Zoom(view)
		w.camX = w.Cam.X
	}
}

// right is the right edge of the screen.
func (w *World) right() float64 { return w.Cam.Right() }

// Secrets lists the secrets of the current area.
func (w *World) Secrets() []level.Secret { return w.zone().secs }

// Detour is how many extra tiles a maze has put in front of Mario.
func (w *World) Detour() int { return w.zone().shift }

// enter moves Mario to an area and wakes it up.
func (w *World) enter(i, tx, ty int) {
	old := w.zone()
	old.camX = w.Cam.X
	w.cur = i
	z := w.zone()
	if z == old && z.ready {
		// A pipe back to the same place: everything there starts afresh.
		*z = zone{area: z.area, width: z.area.Width}
	}
	if !z.ready {
		z.tiles = z.area.Flat()
		z.spawns = z.area.Entities
		z.secs = z.area.Secrets
		z.next, z.ents = 0, nil
		z.ready = true
		if w.NoExtra {
			for i, t := range z.tiles {
				if t == level.Hidden1Up {
					z.tiles[i] = level.Empty
				}
			}
		}
	} else {
		// Clones of the world may share a sleeping zone, so take a private copy.
		z.tiles = append([]level.Tile(nil), z.tiles...)
		ents := make([]Entity, len(z.ents))
		for j, e := range z.ents {
			ents[j] = e.Clone()
			ents[j].base().w = w
		}
		z.ents = ents
	}
	m := &w.Mario
	m.X, m.Y = float64(tx*tile)+2, float64((ty+1)*tile)-m.H
	m.VX, m.VY, m.ride = 0, 0, 0
	m.state = stNormal
	w.missed = false
	w.Cam = engine.NewCamera(w.Cam.View, float64(z.width*tile))
	w.Cam.X = math.Max(w.Cam.X, z.camX)
	if m.X < z.camX || m.X > w.right()-32 || z.camX <= 0 {
		w.Cam.Jump(m.X)
	}
	for z.next < len(z.spawns) && z.spawns[z.next].X*tile < w.Cam.X-2*tile {
		z.next++
	}
	switch w.At(tx, ty) {
	case level.PipeTL:
		m.X = float64((tx+1)*tile) - m.W/2
		m.Y = float64(ty * tile)
		m.state, m.clock = stPipeUp, 0
		m.rim = m.Y + tile/2
		w.Play("pipe")
	}
	if z.area.Autowalk {
		m.state = stAutowalk
	}
	w.spawnAhead()
	w.Settle()
}

// At returns the tile at a position, Empty outside the map.
func (w *World) At(tx, ty int) level.Tile {
	z := w.zone()
	if tx < 0 || ty < 0 || tx >= z.width || ty >= level.Height {
		return level.Empty
	}
	return z.tiles[tx*level.Height+ty]
}

// Set changes a tile.
func (w *World) Set(tx, ty int, t level.Tile) {
	z := w.zone()
	if tx >= 0 && ty >= 0 && tx < z.width && ty < level.Height {
		z.tiles[tx*level.Height+ty] = t
	}
}

// Solid implements engine.Grid. The sides of the map are walls, pits are not.
func (w *World) Solid(tx, ty int) bool {
	if tx < 0 || tx >= w.zone().width {
		return true
	}
	return level.IsSolid(w.At(tx, ty))
}

// Play queues a sound effect.
func (w *World) Play(name string) {
	if !w.Quiet {
		w.Sounds = append(w.Sounds, name)
	}
}

func (w *World) rand() float64 {
	w.rng ^= w.rng << 13
	w.rng ^= w.rng >> 17
	w.rng ^= w.rng << 5
	return float64(w.rng%10000) / 10000
}

func (w *World) add(e Entity) {
	b := e.base()
	w.nextID++
	b.ID, b.w = w.nextID, w
	b.px, b.py = b.X, b.Y
	z := w.zone()
	z.ents = append(z.ents, e)
}

func (w *World) spawnAhead() {
	z := w.zone()
	edge := w.right() + 2*tile
	for z.next < len(z.spawns) && z.spawns[z.next].X*tile < edge {
		e := z.spawns[z.next]
		z.next++
		if f := spawners[e.Type]; f != nil {
			if n := f(w, e); n != nil {
				w.add(n)
			}
		}
	}
}

// Award gives points and shows them.
func (w *World) Award(points int, x, y float64) {
	w.Score += points
	w.popup(points, x, y)
}

// OneUp gives an extra life.
func (w *World) OneUp(x, y float64) {
	w.Lives = min(w.Lives+1, 99)
	w.Play("1up")
	w.popup(-1, x, y)
}

// AddCoin counts a coin; every hundredth is a life.
func (w *World) AddCoin() {
	w.Coins++
	w.Tally++
	w.Score += 200
	w.Play("coin")
	if w.Coins >= 100 {
		w.Coins -= 100
		w.OneUp(w.Mario.X, w.Mario.Y)
	}
}

// Music is the track that fits the moment, or "" for silence.
func (w *World) Music() string {
	m := &w.Mario
	switch m.state {
	case stDying, stFlag, stCastle, stAxe, stDone:
		return ""
	}
	if m.Star > 0 {
		return "star"
	}
	for _, e := range w.zone().ents {
		if b, ok := e.(*Bowser); ok && !b.Dead && b.X < w.right() {
			return "boss"
		}
	}
	return w.Segment(engine.TileAt(m.X)).Music
}

// Leaving is true once the level is won and Mario has walked out of sight.
func (w *World) Leaving() bool { return w.Mario.state == stDone && w.Time == 0 }

// Underwater reports whether Mario swims here.
func (w *World) Underwater() bool { return w.Area().Water }

// Locked counts the doors that are still closed.
func (w *World) Locked() (n int) {
	for _, z := range w.zones {
		if !z.ready {
			continue
		}
		for _, t := range z.tiles {
			if t == level.DoorLock {
				n++
			}
		}
	}
	return n
}

// Busy is true while a cutscene is playing and pausing makes no sense.
func (w *World) Busy() bool { return w.Mario.state != stNormal || w.Result != Running }

// Settle makes the current positions the starting point for smooth drawing.
func (w *World) Settle() {
	w.camX = w.Cam.X
	w.Mario.px, w.Mario.py = w.Mario.X, w.Mario.Y
	for _, e := range w.zone().ents {
		b := e.base()
		b.px, b.py = b.X, b.Y
	}
}

// Update advances the world by one frame.
func (w *World) Update(in engine.Buttons, dt float64) {
	w.Frame++
	w.Settle()
	if w.Result != Running {
		return
	}
	w.updateFX(dt)
	w.Hint = ""
	m := &w.Mario
	m.input(in)
	if m.morph > 0 {
		m.morph--
	}
	if w.freeze > 0 {
		w.freeze--
		return
	}
	if m.state == stDying {
		m.updateDying(dt)
		return
	}
	w.tick()
	z := w.zone()
	// Platforms go first so that Mario rides them without lagging behind.
	for _, e := range z.ents {
		if _, ok := e.(Platform); ok {
			e.base().Age++
			e.Update(dt)
		}
	}
	area := w.cur
	m.Update(dt)
	if w.cur != area || w.Result != Running {
		return
	}
	for i := 0; i < len(z.ents); i++ {
		e := z.ents[i]
		if _, ok := e.(Platform); ok || e.base().Dead {
			continue
		}
		e.base().Age++
		e.Update(dt)
	}
	w.interact()
	w.pullCoins()
	w.secrets()
	if w.cur != area {
		return
	}
	w.Cam.Follow(math.Min(m.X, w.keyHold()))
	w.spawnAhead()
	w.sweep()
}

// keyHold keeps an uncollected key on the screen: the camera never goes back,
// so running past it would leave Mario locked in front of a door.
func (w *World) keyHold() float64 {
	hold := math.Inf(1)
	for _, e := range w.zone().ents {
		switch k := e.(type) {
		case *Item:
			if k.kind == "key" && !k.Dead {
				hold = math.Min(hold, k.X+4*tile)
			}
		case *MiniBoss:
			if k.key && !k.Dead {
				hold = math.Min(hold, k.home+2*tile)
			}
		}
	}
	return hold
}

// Guard finds a boss that holds a key: where it is and how much health it has
// left, or zeros if there is none.
func (w *World) Guard() (x float64, hp int) {
	for _, e := range w.zone().ents {
		if b, ok := e.(*MiniBoss); ok && b.key && !b.Dead {
			return b.CX(), b.hp
		}
	}
	return 0, 0
}

// tick runs the level clock: one unit is 24 frames, as on the NES.
func (w *World) tick() {
	if w.Time <= 0 || w.Mario.state != stNormal || w.Frame%24 != 0 || w.Endless {
		return
	}
	w.Time--
	switch w.Time {
	case 100:
		w.Play("hurry")
	case 0:
		w.Mario.Die()
	}
}

// interact resolves contacts between Mario, enemies and pickups.
func (w *World) interact() {
	m := &w.Mario
	z := w.zone()
	ents := z.ents
	for i := 0; i < len(ents); i++ {
		e := ents[i]
		b := e.base()
		if b.Dead {
			continue
		}
		if en, ok := e.(Enemy); ok {
			for j := i + 1; j < len(ents); j++ {
				o, ok := ents[j].(Enemy)
				if ok && !o.base().Dead && b.Overlaps(o.base().Rect) {
					bounceOff(b, o.base())
				}
			}
			if m.solid() && b.Overlaps(m.hurtbox()) {
				w.meet(m, en)
			}
			continue
		}
		if p, ok := e.(Pickup); ok && m.solid() && b.Overlaps(m.Rect) {
			p.Collect(m)
		}
	}
}

func (w *World) meet(m *Mario, en Enemy) {
	b := en.base()
	switch {
	case m.Star > 0:
		if en.Knock(sign(b.CX()-m.CX()), ByStar) {
			w.Play("kick")
			w.Award(200, b.X, b.Y)
		}
	case m.VY > 0 && m.prevBottom <= b.Y+math.Max(6, b.H/2) || m.VY > 1 && m.Bottom() < b.CY():
		en.Stomp(m)
	default:
		en.Touch(m)
	}
}

// bounceOff makes two walkers turn away from each other.
func bounceOff(a, b *Base) {
	if !a.Ground || !b.Ground || a.VX == 0 && b.VX == 0 {
		return
	}
	if a.X > b.X {
		a, b = b, a
	}
	if a.VX > 0 && a.VX < 2 {
		a.VX, a.Dir = -a.VX, -1
	}
	if b.VX < 0 && b.VX > -2 {
		b.VX, b.Dir = -b.VX, 1
	}
}

// secrets handles maze loops, checkpoints and falling out of bonus rooms.
func (w *World) secrets() {
	m := &w.Mario
	a, z := w.Area(), w.zone()
	if mid := a.Mid; mid > 0 && w.Mid == nil && m.X > float64(mid*tile) {
		y := level.Height - 1
		for y > 2 && w.Solid(mid, y-1) {
			y--
		}
		w.Mid = &Spot{w.cur, mid, y - 1}
	}
	for i := range z.secs {
		s := &z.secs[i]
		switch s.Type {
		case "loop":
			at := float64(s.X * tile)
			if m.state != stNormal || m.X < at || m.X-m.VX-1 >= at {
				continue
			}
			row := engine.TileAt(m.Bottom() - 1)
			w.missed = w.missed || row < s.Y || row > s.TY
			z.forget(s.X)
			if s.Arg == "part" {
				return // the verdict comes at the last fork
			}
			if w.missed {
				w.loopBack(s.TX, s.N)
			}
			w.missed = false
			return
		case "fall":
			if m.Y > engine.ScreenH && m.solid() {
				w.enter(s.Area, s.TX, s.TY)
				return
			}
		}
	}
}

// forget drops the forks up to column x: each of them is judged only once.
func (z *zone) forget(x int) {
	var left []level.Secret
	for _, s := range z.secs {
		if s.Type != "loop" || s.X > x {
			left = append(left, s)
		}
	}
	z.secs = left
}

// loopBack repeats the last n columns in front of column at, so that a wrong
// turn in a maze leads through the same corridors again without a visible jump.
func (w *World) loopBack(at, n int) {
	z := w.zone()
	h := level.Height
	tiles := make([]level.Tile, 0, len(z.tiles)+n*h)
	tiles = append(tiles, z.tiles[:at*h]...)
	tiles = append(tiles, z.area.Flat()[(at-z.shift-n)*h:(at-z.shift)*h]...)
	z.tiles = append(tiles, z.tiles[at*h:]...)
	z.width += n

	// Everything standing in the repeated part comes back as well.
	from, to := at-z.shift, at-z.shift+n // columns of the untouched map, moved by n
	z.shift += n
	inside := func(x float64) bool { return x >= float64(from-n) && x < float64(to-n) }
	var spawns, later []level.Entity
	for _, e := range z.spawns {
		if e.X >= float64(at) {
			e.X += float64(n)
			later = append(later, e)
		} else {
			spawns = append(spawns, e)
		}
	}
	z.next = len(spawns)
	for _, e := range z.area.Entities {
		if inside(e.X) {
			e.X += float64(z.shift)
			spawns = append(spawns, e)
		}
	}
	z.spawns = append(spawns, later...)

	var secs []level.Secret
	for _, s := range z.secs {
		if s.X >= at {
			s.X += n
			if s.Type == "loop" {
				s.TX += n
			}
		}
		secs = append(secs, s)
	}
	for _, s := range z.area.Secrets {
		if inside(float64(s.X)) {
			s.X += z.shift
			if s.Type == "loop" {
				s.TX += z.shift
			}
			secs = append(secs, s)
		}
	}
	z.secs = secs
	for _, e := range z.ents {
		if b := e.base(); b.X >= float64(at*tile) {
			b.Dead = true
		}
	}
	w.Cam.Resize(float64(z.width * tile))
}

func (w *World) sweep() {
	z := w.zone()
	keep := z.ents[:0]
	for _, e := range z.ents {
		b := e.base()
		if !b.Dead && b.Right() > w.Cam.X-4*tile {
			keep = append(keep, e)
		}
	}
	for i := len(keep); i < len(z.ents); i++ {
		z.ents[i] = nil
	}
	z.ents = keep
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}
