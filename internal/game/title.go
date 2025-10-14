package game

import (
	_ "embed"
	"fmt"
	"image/color"
	"log"
	"math"
	"runtime"

	"mario/internal/bot"
	"mario/internal/engine"
	"mario/internal/entities"
	"mario/internal/level"
	"mario/internal/save"
	"mario/internal/ui"
	"mario/internal/version"
)

func parseStage(s string) ([2]int, error) {
	var l [2]int
	if _, err := fmt.Sscanf(s, "%d-%d", &l[0], &l[1]); err != nil {
		return l, fmt.Errorf("stage %q should look like 1-1", s)
	}
	return l, nil
}

// title is the first screen. Left alone, it plays a demo.
type title struct {
	*App
	menu  ui.Menu
	open  bool // the menu replaced "press enter"
	frame int
	idle  int
	stage *level.Level
	world *entities.World
	demo  bot.Run
	pos   int
}

// demoRun is recorded with "go run ./tools/demo".
//
//go:embed demo.txt
var demoRun string

const demoDelay = 12 * engine.TPS

func newTitle(a *App) *title {
	t := &title{App: a}
	t.menu = ui.Menu{Beep: a.sound.Play, Items: []ui.Item{
		{Label: "NEW GAME", Pick: func() { a.startStage(1, 1, newSession(), nil) }},
		{Label: "CONTINUE", Off: a.save.Current == nil, Pick: t.resume},
		{Label: "WORLD SELECT", Pick: func() { a.Switch(newWorldSelect(a)) }},
		{Label: "ENDLESS RUN", Pick: func() { a.Switch(newEndless(a)) }},
		{Label: "SETTINGS", Pick: func() { a.Switch(newSettings(a)) }},
	}}
	if a.save.Current != nil {
		t.menu.Cursor = 1
	}
	if l, err := level.Load(a.levels, 1, 1); err == nil {
		t.stage = l
		t.rewind()
		if t.demo, err = bot.Parse(demoRun); err != nil {
			log.Printf("demo: %v", err)
		}
	}
	return t
}

func (t *title) resume() {
	g := t.save.Current
	if g == nil {
		return
	}
	t.startStage(g.World, g.Stage, entities.Session{
		Score: g.Score, Coins: g.Coins, Lives: max(g.Lives, 1),
		Power: entities.Power(g.Power), Feather: g.Feather, Shield: g.Shield,
	}, nil)
}

func (t *title) Update(dt float64) {
	t.input.Poll()
	t.frame++
	t.idle++
	if t.input.Held != 0 {
		if t.idle > demoDelay {
			t.stopDemo()
			t.idle = 0
			return
		}
		t.idle = 0
	}
	if t.idle > demoDelay {
		t.playDemo(dt)
		return
	}
	t.sound.Music("title", false)
	switch {
	case !t.open:
		if t.input.Pressed(engine.BtnStart | engine.BtnJump) {
			t.open = true
			t.sound.Play("coin")
		} else if t.input.Pressed(engine.BtnBack) && runtime.GOOS != "js" {
			t.Quit()
		}
	case t.input.Pressed(engine.BtnBack):
		t.open = false
	default:
		t.menu.Update(t.input)
	}
}

func (t *title) playDemo(dt float64) {
	if t.pos >= len(t.demo) || t.world.Leaving() {
		t.stopDemo()
		t.idle = 0
		return
	}
	t.world.Update(t.demo[t.pos], dt)
	t.world.Sounds = t.world.Sounds[:0]
	t.pos++
}

func (t *title) stopDemo() {
	t.pos = 0
	t.rewind()
}

// rewind puts the demo back to its beginning. It always runs as if on a wide
// screen, or the enemies would not be where they were when it was recorded.
func (t *title) rewind() {
	t.world = entities.NewWorld(t.stage, newSession(), nil)
	t.world.SetView(bot.WideView)
}

func (t *title) Draw(screen engine.Frame) {
	c := t.canvas(screen)
	if w := t.world; w != nil {
		screen.Fill(w.Sky())
		w.Show(c.W, screen.Blend, func(x, _ float64) {
			c.OX = x
			w.Draw(c)
		})
	}
	c = c.Page()
	if t.pos > 0 {
		if t.frame/30%2 == 0 {
			ui.Center(c, "DEMO - PRESS ANY KEY", 48, ui.White)
		}
		return
	}
	c.Sprite("ui/logo", 32, 24+math.Round(math.Sin(float64(t.frame)/40)*2), engine.DrawOpts{})
	if !t.open {
		if t.frame/32%4 != 3 {
			ui.Center(c, engine.Prompt("PRESS ENTER", "PRESS A"), 122, ui.White)
		}
	} else {
		c.Rect(62, 108, 132, 70, color.RGBA{0, 0, 0, 150})
		t.menu.Draw(c, 84, 114, 13)
	}
	ui.Center(c, fmt.Sprintf("TOP %06d", t.save.Best), 228, ui.White)
	c.TextTint(version.Version, c.OX+4, 228, ui.White)
}

// worldSelect lists every stage, locked ones greyed out.
type worldSelect struct {
	*App
	world, stage int
	frame        int
}

func newWorldSelect(a *App) *worldSelect {
	w := &worldSelect{App: a, world: 1, stage: 1}
	if g := a.save.Current; g != nil && a.save.Open(g.World, g.Stage) {
		w.world, w.stage = g.World, g.Stage
	}
	return w
}

func (w *worldSelect) Update(float64) {
	w.input.Poll()
	w.frame++
	x, y := w.stage, w.world
	switch {
	case w.input.Pressed(engine.BtnBack | engine.BtnRun):
		w.Switch(newTitle(w.App))
		return
	case w.input.Pressed(engine.BtnLeft):
		x--
	case w.input.Pressed(engine.BtnRight):
		x++
	case w.input.Pressed(engine.BtnUp):
		y--
	case w.input.Pressed(engine.BtnDown):
		y++
	case w.input.Pressed(engine.BtnStart | engine.BtnJump):
		w.sound.Play("coin")
		w.startStage(w.world, w.stage, newSession(), nil)
		return
	}
	if (x != w.stage || y != w.world) && x >= 1 && x <= save.Stages && y >= 1 && y <= save.Worlds {
		if w.save.Open(y, x) {
			w.stage, w.world = x, y
			w.sound.Play("select")
		} else {
			w.sound.Play("bump")
		}
	}
}

func (w *worldSelect) Draw(screen engine.Frame) {
	c := w.canvas(screen).Page()
	screen.Fill(ui.Black)
	ui.Center(c, "SELECT A STAGE", 12, ui.White)
	for world := 1; world <= save.Worlds; world++ {
		y := 20 + float64(world)*16
		col := ui.White
		if !w.save.Open(world, 1) {
			col = ui.Gray
		}
		c.TextTint(fmt.Sprintf("WORLD %d", world), 28, y, col)
		for stage := 1; stage <= save.Stages; stage++ {
			x := 104 + float64(stage-1)*32
			col := ui.White
			switch {
			case !w.save.Open(world, stage):
				col = ui.Gray
			case world == w.world && stage == w.stage:
				col = ui.Yellow
				c.Sprite("ui/cursor", x-11, y, engine.DrawOpts{})
			}
			c.TextTint(fmt.Sprint(stage), x, y, col)
		}
	}
	ui.Center(c, w.name(), 214, ui.Yellow)
	ui.Center(c, engine.Prompt("ENTER - PLAY   ESC - BACK", "A - PLAY   B - BACK"), 228, ui.Gray)
}

func (w *worldSelect) name() string { return worldNames[w.world] }

var worldNames = [...]string{
	"", "GREEN HILLS", "OPEN SEA", "NIGHT WALK", "LAKITU VALLEY", "BULLET ROAD", "MOONLIT PIPES",
	"CANNON ALLEY", "BOWSER'S YARD", "BURNING SANDS", "FROZEN PEAKS", "DEEP WOODS AND HIGH SKY",
}
