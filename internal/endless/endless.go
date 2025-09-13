// Package endless builds a level that never ends. The road is glued together
// from short pieces, each of which starts and ends on flat ground, so that any
// order of them can be crossed.
package endless

import (
	"math/rand/v2"
	"strings"

	"mario/internal/entities"
	"mario/internal/level"
)

const (
	groundRow   = 13
	biomeLength = 130 // tiles before the scenery changes
	startLength = 24
)

type biome struct {
	name, tileset, music string
	pieces               []string // allowed pieces besides the common ones
	walkers              []string // from easy to nasty
}

var biomes = []biome{
	{"overworld", "overworld", "overworld", []string{"pipes", "bricks", "stairs", "cannons", "hammer"}, []string{"goomba", "goomba", "koopa", "koopa fly", "buzzy"}},
	{"desert", "desert", "wild", []string{"bricks", "spikes", "dunes", "fish", "stairs"}, []string{"goomba", "koopa red", "firegoomba", "firegoomba"}},
	{"forest", "forest", "wild", []string{"pipes", "hammer", "bricks", "dunes"}, []string{"goomba", "koopa", "koopa fly", "firegoomba", "spiny"}},
	{"snow", "snow", "frost", []string{"ice", "spikes", "fish", "pipes", "vanish"}, []string{"goomba", "icekoopa", "icekoopa", "koopa red"}},
	{"cave", "cave", "underground", []string{"firebars", "lava", "boo", "spikes"}, []string{"buzzy", "koopa red", "goomba", "spiny"}},
	{"sky", "sky", "frost", []string{"islands", "fish", "vanish", "springs"}, []string{"koopa fly", "koopa red", "goomba", "firegoomba"}},
	{"night", "night", "overworld", []string{"cannons", "hammer", "pipes", "bills"}, []string{"koopa fly", "buzzy", "spiny", "firegoomba"}},
}

var common = []string{"flat", "gap", "gap", "bonus"}

// Gen produces the road.
type Gen struct {
	rng    *rand.Rand
	x      int // columns made so far
	since  int // columns since the last power-up
	biome  int
	last   string
	hard   float64 // 0 at the start, about 1 after a thousand tiles
	cols   []level.Tile
	spawns []level.Entity
}

// New makes a generator; the same seed gives the same road.
func New(seed uint64) *Gen {
	return &Gen{rng: rand.New(rand.NewPCG(seed, 0x4D41)), since: 30}
}

// Start returns the level the run begins with.
func (g *Gen) Start() *level.Level {
	g.widen(startLength)
	b := biomes[0]
	a := level.Area{
		Biome: b.name, Tileset: b.tileset, Music: b.music,
		Width: startLength, Height: level.Height, StartX: 3, StartY: groundRow - 1,
	}
	for y := range level.Height {
		row := make([]int, startLength)
		for x := range row {
			row[x] = int(g.cols[x*level.Height+y])
		}
		a.Tiles = append(a.Tiles, row)
	}
	g.cols = g.cols[:0]
	return &level.Level{Name: "RUN", Time: 999, Area: a}
}

// Feed extends the world until it reaches far enough beyond the camera.
func (g *Gen) Feed(w *entities.World) {
	const ahead = 40 * 16
	if len(w.Segments) == 0 {
		w.Segments = append(w.Segments, g.segment())
	}
	for float64(w.Width()*16) < w.Cam.X+256+ahead {
		before := g.biome
		cols, spawns := g.Next()
		w.Extend(cols, spawns)
		if g.biome != before {
			w.Segments = append(w.Segments[:len(w.Segments):len(w.Segments)], g.segment())
		}
	}
}

func (g *Gen) segment() entities.Segment {
	b := biomes[g.biome%len(biomes)]
	return entities.Segment{X: g.biome * biomeLength, Biome: b.name, Tileset: b.tileset, Music: b.music}
}

// Next makes one more piece of the road.
func (g *Gen) Next() ([]level.Tile, []level.Entity) {
	g.cols, g.spawns = nil, nil
	g.biome = g.x / biomeLength
	g.hard = min(1.3, float64(g.x)/1000)
	from := g.x
	b := biomes[g.biome%len(biomes)]
	name := ""
	for name == "" || name == g.last && name != "gap" {
		pool := common
		if g.rng.Float64() < 0.65 {
			pool = b.pieces
		}
		name = pool[g.rng.IntN(len(pool))]
	}
	if g.since > 70 {
		name = "bonus"
	}
	g.last = name
	g.piece(name, b)
	g.widen(2 + g.rng.IntN(3)) // room to breathe
	g.since += g.x - from
	return g.cols, g.spawns
}

// widen adds flat ground and returns the first new column.
func (g *Gen) widen(n int) int {
	x := g.x
	roof := biomes[g.biome%len(biomes)].name == "cave"
	for range n {
		col := make([]level.Tile, level.Height)
		col[groundRow], col[groundRow+1] = level.Ground, level.Ground
		if roof {
			col[2], col[3] = level.Ground, level.Ground
		}
		g.cols = append(g.cols, col...)
		g.x++
	}
	return x
}

func (g *Gen) set(x, y int, t level.Tile) {
	i := (x-g.x)*level.Height + len(g.cols) + y
	if y >= 0 && y < level.Height && i >= 0 && i < len(g.cols) {
		g.cols[i] = t
	}
}

func (g *Gen) fill(x0, y0, x1, y1 int, t level.Tile) {
	for x := x0; x <= x1; x++ {
		for y := y0; y <= y1; y++ {
			g.set(x, y, t)
		}
	}
}

func (g *Gen) pit(x0, x1 int) { g.fill(x0, groundRow, x1, groundRow+1, level.Empty) }

func (g *Gen) put(kind string, x float64, y, n int) {
	kind, arg, _ := strings.Cut(kind, " ")
	g.spawns = append(g.spawns, level.Entity{Type: kind, X: x, Y: float64(y), Arg: arg, N: n})
}

// roll is a random int in [a, b].
func (g *Gen) roll(a, b int) int { return a + g.rng.IntN(b-a+1) }

// walker picks an enemy; tougher ones appear later in the run.
func (g *Gen) walker(b biome) string {
	top := min(len(b.walkers), 2+int(g.hard*4))
	return b.walkers[g.rng.IntN(top)]
}

func (g *Gen) herd(b biome, x, width, y int) {
	n := 1 + int(g.hard*2.5*g.rng.Float64()+0.4)
	kind := g.walker(b)
	for i := range min(n, width/3) {
		g.put(kind, float64(x)+float64(i)*1.6+1, y, 0)
	}
}

func (g *Gen) prize() level.Tile {
	switch r := g.rng.Float64(); {
	case r < 0.6:
		return level.QPower
	case r < 0.72:
		return level.QShield
	case r < 0.84:
		return level.QMagnet
	case r < 0.92:
		return level.BrickStar
	case r < 0.97:
		return level.QFeather
	}
	return level.Brick1Up
}

func (g *Gen) coins(x0, x1, y int) { g.fill(x0, y, x1, y, level.Coin) }

func (g *Gen) piece(name string, b biome) {
	switch name {
	case "flat":
		w := g.roll(8, 14)
		x := g.widen(w)
		g.herd(b, x+w/2, w/2, groundRow-1)
		if g.rng.IntN(2) == 0 {
			g.coins(x+2, x+2+g.roll(2, 5), groundRow-3)
		}
	case "gap":
		n := g.roll(2, 3+int(g.hard*3))
		x := g.widen(n + 6)
		g.pit(x+3, x+2+n)
		g.coins(x+3, x+2+n, groundRow-5)
		if g.hard > 0.5 && g.rng.IntN(2) == 0 {
			g.put("fish", float64(x+6), 7, 4)
		}
	case "bonus":
		x := g.widen(11)
		g.fill(x+3, 9, x+7, 9, level.Brick)
		g.set(x+4, 9, level.QCoin)
		g.set(x+6, 9, level.QCoin)
		g.set(x+5, 9, g.prize())
		if g.rng.IntN(3) == 0 {
			g.fill(x+4, 5, x+6, 5, level.QCoin)
		}
		g.herd(b, x+8, 4, groundRow-1)
		g.since = 0
	case "bricks":
		w := g.roll(5, 9)
		x := g.widen(w + 5)
		g.fill(x+2, 9, x+1+w, 9, level.Brick)
		g.set(x+2+g.rng.IntN(w), 9, level.BrickCoins)
		g.coins(x+3, x+w, 8)
		g.herd(b, x+4, w, groundRow-1)
		if g.hard > 0.3 {
			g.put(g.walker(b), float64(x+w), 8, 0)
		}
	case "pipes":
		x := g.widen(15)
		for i := range 2 {
			h := g.roll(2, 3+int(min(g.hard, 1)))
			px := x + 3 + i*6
			g.set(px, groundRow-h, level.PipeTL)
			g.set(px+1, groundRow-h, level.PipeTR)
			g.fill(px, groundRow-h+1, px, groundRow-1, level.PipeBL)
			g.fill(px+1, groundRow-h+1, px+1, groundRow-1, level.PipeBR)
			if g.rng.Float64() < 0.4+g.hard/2 {
				g.put("piranha", float64(px), groundRow-h, 0)
			}
		}
		g.herd(b, x+6, 3, groundRow-1)
	case "stairs":
		h := g.roll(2, 4)
		n := g.roll(2, 3+int(g.hard*2))
		x := g.widen(2*h + n + 4)
		for i := range h {
			g.fill(x+2+i, groundRow-1-i, x+2+i, groundRow-1, level.Hard)
			g.fill(x+1+h+n+h-i, groundRow-1-i, x+1+h+n+h-i, groundRow-1, level.Hard)
		}
		g.pit(x+2+h, x+1+h+n)
	case "cannons":
		x := g.widen(14)
		for i := range 1 + int(g.hard*1.6) {
			h := g.roll(1, 3)
			cx := x + 4 + i*4
			g.set(cx, groundRow-h, level.CannonTop)
			g.fill(cx, groundRow-h+1, cx, groundRow-1, level.CannonBase)
			g.put("cannon", float64(cx), groundRow-h, 0)
		}
	case "bills":
		x := g.widen(18)
		g.put("bills", float64(x), 6, x+30)
		g.coins(x+4, x+12, groundRow-4)
		g.herd(b, x+8, 6, groundRow-1)
	case "hammer":
		x := g.widen(16)
		g.fill(x+4, 9, x+11, 9, level.Brick)
		g.set(x+7, 9, g.prize())
		g.put("hammerbro", float64(x+9), groundRow-1, 0)
		if g.hard > 0.7 {
			g.put("hammerbro", float64(x+10), 8, 0)
		}
	case "spikes":
		n := g.roll(2, 3+int(g.hard*2))
		x := g.widen(n + 7)
		g.fill(x+3, groundRow-1, x+2+n, groundRow-1, level.Spike)
		g.coins(x+3, x+2+n, groundRow-5)
	case "dunes":
		x := g.widen(16)
		g.fill(x+3, groundRow-2, x+12, groundRow-1, level.Ground)
		g.fill(x+5, groundRow-4, x+9, groundRow-3, level.Ground)
		g.coins(x+5, x+9, groundRow-6)
		g.put(g.walker(b), float64(x+8), groundRow-5, 0)
		g.herd(b, x+13, 3, groundRow-1)
	case "fish":
		x := g.widen(16)
		for i := range 2 + int(g.hard*2) {
			g.put("fish", float64(x+5+i*4), g.roll(6, 10), g.roll(3, 6))
		}
		g.coins(x+4, x+11, groundRow-4)
	case "ice":
		w := g.roll(12, 18)
		x := g.widen(w)
		g.fill(x, groundRow, x+w-1, groundRow, level.Ice)
		n := g.roll(2, 3+int(g.hard))
		g.pit(x+w/2, x+w/2+n-1)
		g.herd(b, x+w/2+n+1, 4, groundRow-1)
	case "lava":
		x := g.widen(17)
		for _, at := range []int{3, 9} {
			n := g.roll(2, 3+int(g.hard))
			g.fill(x+at, groundRow, x+at+n-1, groundRow, level.LavaTop)
			g.fill(x+at, groundRow+1, x+at+n-1, groundRow+1, level.Lava)
			g.put("podoboo", float64(x+at)+float64(n-1)/2, groundRow+1, 0)
		}
	case "firebars":
		x := g.widen(18)
		dir := []string{"firebar cw", "firebar ccw"}
		for i := range 1 + int(g.hard*1.5) {
			bx := x + 5 + i*7
			g.set(bx, 9, level.Used)
			g.put(dir[g.rng.IntN(2)], float64(bx), 9, 5)
		}
	case "boo":
		x := g.widen(16)
		g.fill(x+4, 9, x+10, 9, level.Ground)
		g.coins(x+4, x+10, 8)
		for range 1 + int(g.hard) {
			g.put("boo", float64(x+g.roll(8, 14)), g.roll(4, 7), 0)
		}
	case "islands":
		n := 2 + int(g.hard*2)
		x := g.widen(6*n + 5)
		g.pit(x+3, x+1+6*n)
		y := groundRow
		for i := range n {
			y = max(8, min(12, y+g.roll(-2, 2)))
			ix := x + 5 + i*6
			g.fill(ix, y, ix+2, y, level.Cloud)
			g.coins(ix, ix+2, y-2)
			if g.rng.Float64() < g.hard/2 {
				g.put("koopa red", float64(ix+1), y-1, 0)
			}
		}
	case "vanish":
		n := 2 + int(g.hard)
		x := g.widen(6*n + 5)
		g.pit(x+3, x+1+6*n)
		for i := range n {
			g.put("lift vanish", float64(x+5+i*6), 10+g.roll(-1, 1), 0)
		}
	case "springs":
		x := g.widen(16)
		g.put("spring", float64(x+4), groundRow-1, 0)
		g.fill(x+6, 5, x+12, 5, level.Cloud)
		g.coins(x+6, x+12, 4)
		if g.rng.IntN(3) == 0 {
			g.set(x+12, 1, g.prize())
		}
		g.herd(b, x+9, 5, groundRow-1)
	}
}
