package endless

import (
	"fmt"
	"testing"

	"mario/internal/bot"
	"mario/internal/entities"
	"mario/internal/level"
)

// road builds a finite level out of the generator, with a flag at the end.
func road(seed uint64, width int) *level.Level {
	g := New(seed)
	l := g.Start()
	for l.Width < width {
		cols, spawns := g.Next()
		n := len(cols) / level.Height
		for y := range level.Height {
			for x := range n {
				l.Tiles[y] = append(l.Tiles[y], int(cols[x*level.Height+y]))
			}
		}
		l.Width += n
		l.Entities = append(l.Entities, spawns...)
	}
	l.Entities = append(l.Entities, level.Entity{Type: "flag", X: float64(l.Width - 4), Y: groundRow - 1})
	return l
}

func TestRoadCanBeCrossed(t *testing.T) {
	for seed := range uint64(12) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			l := road(seed, 700)
			if err := l.Validate(); err != nil {
				t.Fatal(err)
			}
			w := entities.NewWorld(l, entities.Session{Lives: 1}, nil)
			w.Endless = true
			o := bot.Options{Beam: 80, Steps: 1500, Goal: func(w *entities.World) bool {
				return w.Mario.X > float64((l.Width-12)*16)
			}}
			run, end := bot.Solve(w, o)
			if run == nil {
				o.Beam = 300
				run, end = bot.Solve(w, o)
			}
			if run == nil {
				t.Fatalf("stuck near column %d", int(end.Mario.X)/16)
			}
		})
	}
}

func TestFeedKeepsAhead(t *testing.T) {
	g := New(1)
	w := entities.NewWorld(g.Start(), entities.Session{Lives: 1}, nil)
	for x := 0.0; x < 20000; x += 500 {
		w.Cam.X = x
		g.Feed(w)
		if float64(w.Width()*16) < x+256 {
			t.Fatalf("road ends at %d, camera is at %.0f", w.Width(), x)
		}
	}
	if len(w.Segments) < 5 {
		t.Fatalf("only %d biomes after 1250 tiles", len(w.Segments))
	}
	for _, e := range g.spawns {
		if !entities.Known(e.Type) {
			t.Errorf("unknown entity %q", e.Type)
		}
	}
}

func TestSameSeedSameRoad(t *testing.T) {
	a, b := road(7, 300), road(7, 300)
	if fmt.Sprint(a.Tiles, a.Entities) != fmt.Sprint(b.Tiles, b.Entities) {
		t.Fatal("generator is not deterministic")
	}
}
