package bot

import (
	"fmt"
	"io/fs"
	"strings"
	"testing"

	"mario/internal/engine"
	"mario/internal/entities"
	"mario/internal/level"
	"mario/levels"
)

// TestEveryLevelCanBeFinished plays all stages as small Mario.
func TestEveryLevelCanBeFinished(t *testing.T) {
	files, err := fs.Glob(levels.FS, "world_*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no levels: %v", err)
	}
	// Enemies wake up when they come near the screen, so its width matters.
	for i := range 2 * len(files) {
		f, view := files[i/2], [2]float64{engine.ScreenW, WideView}[i%2]
		t.Run(fmt.Sprintf("%s_%.0f", strings.TrimSuffix(f, ".json"), view), func(t *testing.T) {
			t.Parallel()
			b, err := fs.ReadFile(levels.FS, f)
			if err != nil {
				t.Fatal(err)
			}
			l, err := level.Decode(b)
			if err != nil {
				t.Fatal(err)
			}
			for _, a := range l.Areas() {
				for _, e := range a.Entities {
					if !entities.Known(e.Type) {
						t.Errorf("unknown entity %q", e.Type)
					}
				}
			}
			start := entities.NewWorld(l, entities.Session{Lives: 3}, nil)
			start.SetView(view)
			run, end := Solve(start, Options{})
			if run == nil {
				run, end = Solve(start, Options{Beam: 400}) // think harder
			}
			if run == nil {
				t.Fatalf("stuck in area %d near tile %.0f,%.0f", end.AreaIndex(), end.Mario.X/16, end.Mario.Y/16)
			}
			t.Logf("%d frames", len(run))
		})
	}
}

// TestBonusRoomsHaveAWayOut starts in every side room and leaves it.
func TestBonusRoomsHaveAWayOut(t *testing.T) {
	files, _ := fs.Glob(levels.FS, "world_*.json")
	for _, f := range files {
		b, err := fs.ReadFile(levels.FS, f)
		if err != nil {
			t.Fatal(err)
		}
		l, err := level.Decode(b)
		if err != nil {
			t.Fatal(err)
		}
		for i, a := range l.Areas() {
			if i == 0 || len(a.Secrets) == 0 || a.Autowalk {
				continue
			}
			t.Run(fmt.Sprintf("%s_%d", l.Name, i), func(t *testing.T) {
				t.Parallel()
				w := entities.NewWorld(l, entities.Session{Lives: 3}, &entities.Spot{Area: i, X: a.StartX, Y: a.StartY})
				w.SetView(WideView)
				done := func(w *entities.World) bool { return w.AreaIndex() != i || w.Result == entities.Warped }
				if a.Secrets[0].Type == "fall" {
					for n := 0; n < 1500 && !done(w); n++ {
						in := right
						if n%50 < 20 {
							in |= jump
						}
						w.Update(in, 1)
					}
					if !done(w) {
						t.Fatalf("still in the clouds at tile %.0f", w.Mario.X/16)
					}
					return
				}
				if a.Secrets[0].Type == "warp" {
					return // the exits are checked by the secrets test
				}
				if run, end := Solve(w, Options{Goal: done}); run == nil {
					t.Fatalf("stuck near tile %.0f,%.0f", end.Mario.X/16, end.Mario.Y/16)
				}
			})
		}
	}
}
