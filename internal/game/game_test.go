package game

import (
	"path/filepath"
	"testing"

	"mario/internal/bot"
	"mario/internal/engine"
	"mario/internal/entities"
	"mario/internal/save"
)

// rig drives the real scenes with scripted buttons.
type rig struct {
	*App
	t    *testing.T
	held engine.Buttons
}

func newRig(t *testing.T, start string) *rig {
	t.Helper()
	r := &rig{t: t}
	app, err := New(Options{
		Mute: true, Start: start,
		Save:  filepath.Join(t.TempDir(), "save.json"),
		Input: func() engine.Buttons { return r.held },
	})
	if err != nil {
		t.Fatal(err)
	}
	r.App = app
	return r
}

func (r *rig) press(bs ...engine.Buttons) {
	for _, b := range bs {
		r.hold(b, 1)
		r.hold(0, 1)
	}
}

func (r *rig) hold(b engine.Buttons, frames int) {
	r.held = b
	for range frames {
		if err := r.Loop.Update(); err != nil {
			r.t.Fatal(err)
		}
	}
}

func wait[T engine.Scene](r *rig, frames int) T {
	r.t.Helper()
	for range frames {
		if s, ok := r.Scene().(T); ok {
			return s
		}
		r.hold(0, 1)
	}
	var none T
	r.t.Fatalf("waited for %T, still in %T", none, r.Scene())
	return none
}

const (
	enter = engine.BtnStart
	down  = engine.BtnDown
)

func TestStagesLeadToTheNextOne(t *testing.T) {
	for stage, next := range map[string]string{"1-1": "1-2", "1-4": "2-1", "8-4": "9-1", "9-1": "9-2", "11-4": ""} {
		t.Run(stage, func(t *testing.T) {
			t.Parallel()
			r := newRig(t, stage)
			p := wait[*play](r, 300)
			run, _ := bot.Solve(p.world, bot.Options{})
			if run == nil {
				run, _ = bot.Solve(p.world, bot.Options{Beam: 400})
			}
			if run == nil {
				t.Fatal("the bot gave up")
			}
			for _, b := range run {
				r.hold(b, 1)
			}
			if next == "" {
				wait[*win](r, 100)
				if !r.save.Finished {
					t.Error("the ending was not saved")
				}
				return
			}
			c := wait[*card](r, 100)
			if c.stage.Name != next {
				t.Fatalf("went to %s, want %s", c.stage.Name, next)
			}
			d, err := save.Load(r.save.Path())
			if err != nil || !d.Open(c.stage.World, c.stage.Stage) {
				t.Errorf("%s is not open in the save file (%v)", next, err)
			}
		})
	}
}

func TestMenusAndPause(t *testing.T) {
	r := newRig(t, "")
	r.press(enter, down) // open the menu, skip the disabled "continue"
	r.press(enter)
	wait[*worldSelect](r, 1)
	r.press(engine.BtnRight) // 1-2 is locked
	r.press(enter)
	if c := wait[*card](r, 1); c.stage.Name != "1-1" {
		t.Fatalf("started %s", c.stage.Name)
	}
	p := wait[*play](r, 300)
	r.press(enter)
	frame := p.world.Frame
	r.hold(engine.BtnRight, 30)
	if !p.paused || p.world.Frame != frame {
		t.Fatal("the pause does not stop the world")
	}
	r.press(enter)
	if p.paused {
		t.Fatal("still paused")
	}
	r.press(engine.BtnBack, down, enter)
	wait[*title](r, 1)
	if r.save.Current == nil {
		t.Error("nothing to continue")
	}
}

func TestGameOverAfterThreeLives(t *testing.T) {
	r := newRig(t, "1-1")
	for lives := 3; lives > 0; lives-- {
		p := wait[*play](r, 300)
		if p.world.Lives != lives {
			t.Fatalf("%d lives, want %d", p.world.Lives, lives)
		}
		p.world.Mario.Die()
		for r.Scene() == engine.Scene(p) {
			r.hold(0, 1)
		}
	}
	wait[*gameOver](r, 1)
	r.hold(0, 60)
	r.press(enter)
	wait[*card](r, 1)
}

func TestCheckpointSurvivesDeath(t *testing.T) {
	r := newRig(t, "9-1")
	p := wait[*play](r, 300)
	p.world.Mid = &entities.Spot{X: 98, Y: 12}
	p.world.Mario.Die()
	wait[*card](r, 400)
	if p = wait[*play](r, 300); p.world.Mario.X < 97*16 {
		t.Errorf("restarted at tile %.0f", p.world.Mario.X/16)
	}
}

func TestEndlessRunIsRecorded(t *testing.T) {
	r := newRig(t, "")
	r.press(enter, down, down, enter)
	p := wait[*play](r, 5)
	r.hold(engine.BtnRight, 60)
	p.world.Mario.Die()
	wait[*scores](r, 400)
	d, err := save.Load(r.save.Path())
	if err != nil || len(d.Endless) != 1 || d.Endless[0].Distance < 3 {
		t.Fatalf("bad record: %+v (%v)", d.Endless, err)
	}
}

func TestDemoFinishesTheStage(t *testing.T) {
	r := newRig(t, "")
	s := r.Scene().(*title)
	r.hold(0, demoDelay+1)
	w := s.world
	for s.pos > 0 && s.pos < len(s.demo) {
		r.hold(0, 1)
	}
	if !w.Leaving() {
		t.Errorf("the demo ends at tile %.0f, record it again with go run ./tools/demo", w.Mario.X/16)
	}
}
