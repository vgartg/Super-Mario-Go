package entities

import (
	"fmt"
	"io/fs"
	"math"
	"testing"

	"mario/internal/engine"
	"mario/internal/level"
	"mario/levels"
)

func stages(t *testing.T, check func(t *testing.T, l *level.Level)) {
	files, err := fs.Glob(levels.FS, "world_*.json")
	if err != nil || len(files) != 44 {
		t.Fatalf("%d levels (%v)", len(files), err)
	}
	for world := 1; world <= 11; world++ {
		for stage := 1; stage <= 4; stage++ {
			l, err := level.Load(levels.FS, world, stage)
			if err != nil {
				t.Fatal(err)
			}
			t.Run(l.Name, func(t *testing.T) { check(t, l) })
		}
	}
}

// TestEverySecretLeadsSomewhere goes through every pipe, vine, warp and hole
// in the game and checks that Mario comes out alive at the right place.
func TestEverySecretLeadsSomewhere(t *testing.T) {
	total := 0
	stages(t, func(t *testing.T, l *level.Level) {
		for i, a := range l.Areas() {
			for _, s := range a.Secrets {
				if s.Type == "loop" {
					continue
				}
				total++
				t.Run(fmt.Sprintf("%s_%d_%d_%d", s.Type, i, s.X, s.Y), func(t *testing.T) {
					useSecret(t, l, i, s)
				})
			}
		}
	})
	t.Logf("%d secrets", total)
}

func useSecret(t *testing.T, l *level.Level, area int, s level.Secret) {
	x, y, in := s.X, s.Y-1, engine.BtnDown
	switch {
	case s.Arg == "right":
		x, y, in = s.X-1, s.Y+1, engine.BtnRight
	case s.Type == "vine":
		in = engine.BtnUp
	case s.Type == "fall":
		in = 0
	}
	w := NewWorld(l, Session{Lives: 3}, &Spot{Area: area, X: x, Y: y})
	w.Mario.Star = 1 << 20
	w.Mario.state = stNormal
	if s.Type == "vine" {
		w.hitBlock(s.X, s.Y, &w.Mario)
		w.Mario.X, w.Mario.Y = float64(s.X*tile), float64(s.Y*tile)-smallH
	}
	if s.Type == "fall" {
		w.Mario.X, w.Mario.Y = float64(s.X*tile), engine.ScreenH-20
	}
	left := w.AreaIndex()
	from := w.Mario.X
	gone := func() bool { return w.AreaIndex() != left || math.Abs(w.Mario.X-from) > 40 }
	for n := 0; n < 700 && !gone() && w.Result == Running; n++ {
		w.Update(in, 1)
	}
	if s.Type == "warp" {
		if w.Result != Warped || w.WarpTo != s.N {
			t.Fatalf("result %d, world %d, want world %d", w.Result, w.WarpTo, s.N)
		}
		return
	}
	if !gone() {
		t.Fatalf("still at %.0f,%.0f", w.Mario.X/tile, w.Mario.Y/tile)
	}
	if w.AreaIndex() != s.Area {
		t.Fatalf("came to area %d, want %d", w.AreaIndex(), s.Area)
	}
	for n := 0; n < 300 && (w.Mario.state != stNormal || !w.Mario.Ground); n++ {
		if w.Underwater() && n > 60 {
			break
		}
		w.Update(0, 1)
	}
	m := &w.Mario
	if m.state == stDying || w.Result == Died {
		t.Fatal("Mario did not survive the trip")
	}
	if engine.Blocked(w, m.Rect) {
		t.Fatalf("stuck in a wall at %.1f,%.1f", m.X/tile, m.Y/tile)
	}
	if s.Type != "vine" && math.Abs(m.CX()-float64(s.TX*tile)) > 2*tile {
		t.Fatalf("came out at column %.0f, want %d", m.CX()/tile, s.TX)
	}
}

// TestMazes walks through the wrong corridors and checks that the castle
// repeats, then through the right ones.
func TestMazes(t *testing.T) {
	stages(t, func(t *testing.T, l *level.Level) {
		for i, s := range l.Secrets {
			if s.Type != "loop" || s.Arg == "part" {
				continue
			}
			for _, right := range []bool{false, true} {
				w := NewWorld(l, Session{Lives: 3}, &Spot{X: s.X - 2, Y: 5})
				w.missed = false
				parts := []level.Secret{s}
				for j := i - 1; j >= 0 && l.Secrets[j].Arg == "part"; j-- {
					parts = append([]level.Secret{l.Secrets[j]}, parts...)
				}
				if right && s.TY < s.Y {
					continue // there is no right corridor, only a pipe
				}
				width := w.Width()
				for _, p := range parts {
					w.Mario.X, w.Mario.VX = float64(p.X*tile)+0.5, 1
					w.Mario.Y = float64((p.TY+1)*tile) - smallH
					if !right {
						w.Mario.Y = -40
					}
					w.secrets()
				}
				if looped := w.Width() != width; looped == right {
					t.Errorf("fork at %d: right way %v, looped %v", s.X, right, looped)
				}
				if right {
					continue
				}
				// The copy has the same forks, further away.
				last := parts[len(parts)-1]
				found := false
				for _, c := range w.Secrets() {
					found = found || c.Type == "loop" && c.X == last.X+last.N && c.TX == last.TX+last.N
				}
				if !found {
					t.Errorf("fork at %d is missing after the loop", s.X)
				}
				for y := range level.Height {
					for x := range last.N {
						if w.At(last.TX+x, y) != level.Tile(l.Tiles[y][last.TX-last.N+x]) {
							t.Fatalf("tile %d,%d differs in the copy", last.TX+x, y)
						}
					}
				}
			}
		}
	})
}

// TestHiddenThings keeps count of everything hidden in worlds 1-8, so an edited
// map cannot lose something unnoticed.
func TestHiddenThings(t *testing.T) {
	tiles := map[level.Tile]int{}
	kinds := map[string]int{}
	stages(t, func(_ *testing.T, l *level.Level) {
		if l.World > 8 {
			return
		}
		for _, a := range l.Areas() {
			for _, v := range a.Flat() {
				tiles[v]++
			}
			for _, s := range a.Secrets {
				kinds[s.Type]++
			}
		}
	})
	for v, want := range map[level.Tile]int{
		level.Hidden1Up: 8, level.HiddenCoin: 25, level.Brick1Up: 2, level.BrickStar: 10,
		level.BrickCoins: 23, level.BrickVine: 5,
	} {
		if tiles[v] != want {
			t.Errorf("tile %q: %d in the maps, want %d", level.Defs[v].Char, tiles[v], want)
		}
	}
	for kind, want := range map[string]int{"pipe": 44, "warp": 7, "vine": 5, "fall": 4, "loop": 11} {
		if kinds[kind] != want {
			t.Errorf("%s: %d in the maps, want %d", kind, kinds[kind], want)
		}
	}
}

// TestWarpZonesStayOnScreen runs to the far wall of every warp zone: the
// camera never goes back, so all the pipes have to be in reach from there.
func TestWarpZonesStayOnScreen(t *testing.T) {
	stages(t, func(t *testing.T, l *level.Level) {
		for i, a := range l.Areas() {
			first := math.Inf(1)
			for _, s := range a.Secrets {
				if s.Type == "warp" {
					first = math.Min(first, float64(s.X*tile))
				}
			}
			if math.IsInf(first, 1) {
				continue
			}
			for _, view := range []float64{256, 427, 620} {
				w := NewWorld(l, Session{Lives: 3}, &Spot{Area: i, X: a.Width - 3, Y: 12})
				w.SetView(view)
				for range 600 {
					w.Mario.X = float64((a.Width - 3) * tile)
					w.Cam.Follow(w.Mario.X)
				}
				if w.Cam.X > first {
					t.Errorf("area %d, view %.0f: the first pipe is %.0f pixels off the screen", i, view, w.Cam.X-first)
				}
			}
		}
	})
}
