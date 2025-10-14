// Package bot finds a way through a level by searching over the real
// simulation. The tests use it to prove that every level can be finished.
package bot

import (
	"math"
	"sort"

	"mario/internal/coop"
	"mario/internal/engine"
	"mario/internal/entities"
	"mario/internal/level"
)

// Options limit the search.
type Options struct {
	Beam  int // states kept after every step
	Steps int // macro steps before giving up
	Hold  int // frames one decision lasts
	// Goal overrides the normal "level cleared" condition.
	Goal func(w *entities.World) bool
}

// Run is a sequence of inputs, one entry per frame.
type Run []engine.Buttons

const (
	left  = engine.BtnLeft
	right = engine.BtnRight
	jump  = engine.BtnJump
	run   = engine.BtnRun
)

var actions = []engine.Buttons{
	right | run | jump, right | run, right | jump, right, jump, 0,
	left | run | jump, left, engine.BtnDown, engine.BtnUp, engine.BtnUp | right,
}

type node struct {
	w      *entities.World
	last   engine.Buttons
	parent *node
	inputs Run
	dist   float64
	score  float64
}

type cell struct{ area, x, y int }

// Solve searches for inputs that finish the level. The second result is the
// furthest state reached, which helps to see where a level is broken.
func Solve(start *entities.World, o Options) (Run, *entities.World) {
	if o.Beam == 0 {
		o.Beam = 100
	}
	if o.Steps == 0 {
		o.Steps = 700
	}
	if o.Hold == 0 {
		o.Hold = 8
	}
	if o.Goal == nil {
		o.Goal = func(w *entities.World) bool { return w.Result == entities.Cleared }
	}
	root := start.Clone()
	root.Quiet = true
	field := newField(root)
	visits := map[cell]int{}
	beam := []*node{{w: root, dist: field.at(root)}}
	best := beam[0]
	best.score = math.Inf(1)
	for step := 0; step < o.Steps && len(beam) > 0; step++ {
		seen := map[[7]int]bool{}
		var next []*node
		for _, n := range beam {
			acts := actions
			if n.w.Busy() {
				acts = actions[1:2]
			}
			for _, a := range acts {
				coop.Yield()
				c := advance(n, a, o)
				if c == nil {
					continue
				}
				if o.Goal(c.w) {
					return unwind(c), c.w
				}
				m := &c.w.Mario
				key := [7]int{c.w.AreaIndex(), int(m.X) / 4, int(m.Y) / 6, int(m.VX * 2), int(m.VY), m.Keys, int(c.w.Power)}
				if seen[key] {
					continue
				}
				seen[key] = true
				d := n.dist - 1 // cutscenes only need to be waited out
				if !c.w.Busy() {
					d = field.at(c.w)
				}
				c.dist = d
				at := cell{c.w.AreaIndex(), int(m.X) / 16, int(m.Y) / 16}
				c.score = d + math.Min(float64(visits[at])*0.35, 400) - math.Abs(m.VX)*4 - float64(c.w.Power)*10
				if c.w.Busy() {
					c.score = d - 1000
				}
				if d < best.score {
					best = &node{w: c.w, score: d}
				}
				next = append(next, c)
			}
		}
		sort.SliceStable(next, func(i, j int) bool { return next[i].score < next[j].score })
		next = trim(next, o.Beam)
		for _, n := range next {
			visits[cell{n.w.AreaIndex(), int(n.w.Mario.X) / 16, int(n.w.Mario.Y) / 16}]++
		}
		beam = next
	}
	return nil, best.w
}

// trim keeps the best states. Half of the places are for states standing on
// something: jumping into a pit looks like progress right until the end.
func trim(ns []*node, limit int) []*node {
	if len(ns) <= limit {
		return ns
	}
	var ground, air []*node
	for _, n := range ns {
		if n.w.Mario.Ground {
			ground = append(ground, n)
		} else {
			air = append(air, n)
		}
	}
	g := min(len(ground), limit/2)
	a := min(len(air), limit-g)
	g = min(len(ground), limit-a)
	return append(ground[:g:g], air[:a]...)
}

// advance plays one macro step on a copy of the world.
func advance(n *node, a engine.Buttons, o Options) *node {
	w := n.w.Clone()
	c := &node{w: w, last: a, parent: n, inputs: make(Run, 0, o.Hold)}
	for i := range o.Hold {
		in := a
		if i == 0 && a.Has(jump) && n.last.Has(jump) && (w.Mario.Ground || w.Underwater()) {
			in &^= jump // let go first, or the press will not register
		}
		w.Update(in, 1)
		c.inputs = append(c.inputs, in)
		if w.Result != entities.Running {
			break
		}
	}
	if w.Result == entities.Died || w.Mario.Dying() {
		return nil
	}
	return c
}

func unwind(n *node) Run {
	var parts []Run
	for ; n != nil; n = n.parent {
		parts = append(parts, n.inputs)
	}
	var out Run
	for i := len(parts) - 1; i >= 0; i-- {
		out = append(out, parts[i]...)
	}
	return out
}

// field holds walking distances, ignoring gravity. A level with keys is a chain
// of goals: first key, second key, ..., exit. There is one map per goal, and
// every map includes the way that is left after it.
type field struct {
	maps  [][][]int32 // goal, area, tile
	extra []int       // distance from each goal to the exit
	doors int
}

const far = 1 << 20

func newField(w *entities.World) *field {
	areas := w.Level.Areas()
	var keys, exits []cell
	f := &field{}
	for i, a := range areas {
		for _, e := range a.Entities {
			c := cell{i, int(e.X), int(e.Y)}
			switch e.Type {
			case "key":
				keys = append(keys, c)
			case "miniboss":
				if e.Arg == "key" {
					keys = append(keys, c)
				}
			case "flag", "axe":
				exits = append(exits, c)
				for y := range int(e.Y) {
					if e.Type == "flag" {
						exits = append(exits, cell{i, int(e.X), y})
					}
				}
			}
		}
		for _, t := range a.Flat() {
			if t == level.DoorLock {
				f.doors++
			}
		}
	}
	f.maps = make([][][]int32, len(keys)+1)
	f.extra = make([]int, len(keys)+1)
	f.maps[len(keys)] = flood(areas, exits, 1<<30)
	for i := len(keys) - 1; i >= 0; i-- {
		k := keys[i]
		rest := f.maps[i+1][k.area][k.x*level.Height+k.y]
		f.extra[i] = int(rest)
		f.maps[i] = flood(areas, []cell{k}, k.x)
		for _, z := range f.maps[i] {
			for j := range z {
				z[j] += rest
			}
		}
	}
	return f
}

// goal picks the map for the current state of keys and doors.
func (f *field) goal(w *entities.World) int {
	last := len(f.maps) - 1
	closed := w.Locked()
	if closed == 0 {
		return last
	}
	return min(last, f.doors-closed+w.Mario.Keys)
}

// flood measures the way to the nearest goal. Doors left of openTo are passable.
func flood(areas []*level.Area, goals []cell, openTo int) [][]int32 {
	dist := make([][]int32, len(areas))
	pass := make([][]bool, len(areas))
	for i, a := range areas {
		dist[i] = make([]int32, a.Width*level.Height)
		pass[i] = make([]bool, a.Width*level.Height)
		for j, t := range a.Flat() {
			dist[i][j] = far
			door := t == level.DoorTop || t == level.DoorLock
			pass[i][j] = !level.IsSolid(t) || door && j/level.Height < openTo || t == level.Brick
		}
		for _, s := range a.Secrets {
			if s.Type == "loop" {
				for y := range level.Height {
					if y < s.Y || y > s.TY {
						pass[i][s.X*level.Height+y] = false
					}
				}
			}
		}
	}
	queue := append([]cell(nil), goals...)
	for _, c := range goals {
		dist[c.area][c.x*level.Height+c.y] = 0
	}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		d := dist[c.area][c.x*level.Height+c.y]
		push := func(n cell, cost int32) {
			if n.x < 0 || n.y < 0 || n.x >= areas[n.area].Width || n.y >= level.Height {
				return
			}
			i := n.x*level.Height + n.y
			if d+cost < dist[n.area][i] && (pass[n.area][i] || cost > 1) {
				dist[n.area][i] = d + cost
				queue = append(queue, n)
			}
		}
		for _, o := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			push(cell{c.area, c.x + o[0], c.y + o[1]}, 1)
		}
		for i, a := range areas {
			for _, s := range a.Secrets {
				if s.Area != c.area || abs(s.TX-c.x) > 1 || abs(s.TY-c.y) > 2 {
					continue
				}
				switch s.Type {
				case "pipe":
					from := cell{i, s.X, s.Y - 1}
					if s.Arg == "right" {
						from = cell{i, s.X - 1, s.Y + 1}
					}
					push(from, 2)
				case "vine":
					push(cell{i, s.X, 0}, 2)
				}
			}
		}
	}
	return dist
}

func (f *field) at(w *entities.World) float64 {
	m := &w.Mario
	goal := f.goal(w)
	if x, hp := w.Guard(); hp > 0 && goal < len(f.maps)-1 && m.Keys == 0 {
		// Hang around the boss, every stomp counts as progress.
		return float64(f.extra[goal]*engine.Tile+hp*80) + math.Abs(m.CX()-x)/4
	}
	g := f.maps[goal][w.AreaIndex()]
	cx := m.CX() - float64(w.Detour()*engine.Tile)
	tx, ty := engine.TileAt(cx), engine.TileAt(m.Bottom()-1)
	ty = max(0, min(ty, level.Height-1))
	tx = max(0, min(tx, len(g)/level.Height-1))
	d := float64(g[tx*level.Height+ty])
	frac := (cx - float64(tx*engine.Tile)) / engine.Tile
	if tx+1 < len(g)/level.Height && g[(tx+1)*level.Height+ty] < g[tx*level.Height+ty] {
		d -= frac
	} else {
		d += frac
	}
	return d * engine.Tile
}

func abs(v int) int { return max(v, -v) }
