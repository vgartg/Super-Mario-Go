package game

import (
	"fmt"
	"math"
	"time"

	"mario/internal/endless"
	"mario/internal/engine"
	"mario/internal/entities"
	"mario/internal/level"
	"mario/internal/ui"
)

// card is the black screen before a level.
type card struct {
	*App
	stage   *level.Level
	session entities.Session
	from    *entities.Spot
	clock   int
}

func newCard(a *App, l *level.Level, s entities.Session, from *entities.Spot) *card {
	return &card{App: a, stage: l, session: s, from: from}
}

func (k *card) Update(float64) {
	k.input.Poll()
	k.sound.Music("", false)
	k.clock++
	wait := 110
	if k.stage.Stage == 1 {
		wait = 160
	}
	if k.clock > wait || k.clock > 20 && k.input.Pressed(engine.BtnStart|engine.BtnJump) {
		k.Switch(newPlay(k.App, k.stage, k.session, k.from))
	}
}

func (k *card) Draw(screen engine.Frame) {
	c := k.canvas(screen).Page()
	screen.Fill(ui.Black)
	ui.Center(c, fmt.Sprintf("WORLD %s", k.stage.Name), 88, ui.White)
	if k.stage.Stage == 1 && k.stage.World < len(worldNames) {
		ui.Center(c, worldNames[k.stage.World], 64, ui.Yellow)
	}
	name := "mario/small/idle"
	y := 112.0
	switch k.session.Power {
	case entities.Big:
		name, y = "mario/big/idle", 104
	case entities.Fire:
		name, y = "mario/fire/idle", 104
	}
	c.Sprite(name, 98, y, engine.DrawOpts{})
	c.Text(fmt.Sprintf("x %2d", k.session.Lives), 124, 120)
	if k.from != nil {
		ui.Center(c, "CHECKPOINT", 148, ui.Gray)
	}
}

// play runs a level.
type play struct {
	*App
	world  *entities.World
	paused bool
	menu   ui.Menu
	open   int // frames since the start, for the opening iris
	close  int // frames since the result, for the closing one
	frame  int
	road   *endless.Gen // set in the endless mode
}

// newEndless starts a run on a fresh random road.
func newEndless(a *App) *play {
	g := endless.New(uint64(time.Now().UnixNano()))
	p := newPlay(a, g.Start(), entities.Session{Lives: 1}, nil)
	p.world.Endless = true
	p.road = g
	g.Feed(p.world)
	return p
}

func newPlay(a *App, l *level.Level, s entities.Session, from *entities.Spot) *play {
	p := &play{App: a, world: entities.NewWorld(l, s, from)}
	p.world.SetView(a.View())
	p.world.Hints = a.save.Settings.Hints
	p.menu = ui.Menu{Beep: a.sound.Play, Items: []ui.Item{
		{Label: "RESUME", Pick: p.resume},
		{Label: "QUIT TO MENU", Pick: p.quit},
	}}
	return p
}

func (p *play) resume() {
	p.paused = false
	p.sound.Pause(false)
}

func (p *play) quit() {
	p.sound.Pause(false)
	p.sound.Music("", false)
	p.store()
	p.Switch(newTitle(p.App))
}

const irisTime = 32

func (p *play) Update(dt float64) {
	p.input.Poll()
	p.frame++
	p.world.SetView(p.View())
	if p.paused {
		switch {
		case p.input.Pressed(engine.BtnBack):
			p.quit()
		case p.input.Pressed(engine.BtnStart) && p.menu.Cursor == 0:
			p.resume()
			p.sound.Play("pause")
		default:
			p.menu.Update(p.input)
		}
		return
	}
	if p.input.Pressed(engine.BtnStart) || p.input.Pressed(engine.BtnBack) {
		p.paused, p.menu.Cursor = true, 0
		p.world.Settle()
		p.sound.Pause(true)
		p.sound.Play("pause")
		return
	}
	p.open++
	w := p.world
	w.Update(p.input.Held, dt)
	if p.road != nil {
		p.road.Feed(w)
	}
	for _, s := range w.Sounds {
		p.sound.Play(s)
	}
	w.Sounds = w.Sounds[:0]
	p.sound.Music(w.Music(), w.Time <= 100 && !w.Endless)
	if w.Result != entities.Running {
		if p.close++; p.close > irisTime {
			p.finish()
		}
	}
}

// finish decides where to go once the level is over.
func (p *play) finish() {
	w := p.world
	s := w.Session
	if p.road != nil {
		p.Switch(newScores(p.App, int(w.Mario.X)/engine.Tile, s.Score))
		return
	}
	switch w.Result {
	case entities.Cleared:
		p.next(w.Level.World, w.Level.Stage, s)
	case entities.Warped:
		s.NoExtra = false
		p.startStage(w.WarpTo, 1, s, nil)
	case entities.Died:
		s.Lives--
		p.save.Best = max(p.save.Best, s.Score)
		if s.Lives > 0 {
			p.startStage(w.Level.World, w.Level.Stage, s, w.Mid)
			return
		}
		p.Switch(newGameOver(p.App, w.Level, s))
	}
}

func (p *play) Draw(screen engine.Frame) {
	w := p.world
	screen.Fill(w.Sky())
	c := p.canvas(screen)
	w.Show(c.W, screen.Blend, func(x, y float64) {
		c.OX, c.OY = x, y
		w.Draw(c)
		c.OX, c.OY = 0, 0
		mx, my := w.Mario.CX()-w.Cam.X, w.Mario.CY()
		full := c.W + 40
		switch {
		case p.close > 0:
			ui.Iris(c, mx, my, full*(1-(float64(p.close)+screen.Blend-1)/irisTime))
		case p.open < irisTime:
			ui.Iris(c, mx, my, full*math.Pow(math.Max(0, float64(p.open)+screen.Blend-1)/irisTime, 1.5))
		}
	})
	ui.HUD(c, w, w.Level.Name, p.frame)
	if w.Hint != "" {
		width := float64(len(w.Hint)*8 + 12)
		ui.Box(c, math.Floor((c.W-width)/2), 40, width, 18)
		ui.Center(c, w.Hint, 45, ui.White)
	}
	for i, ln := range w.Message {
		ui.Center(c, ln, 92+float64(i)*13, ui.White)
	}
	if p.paused {
		ui.Shade(c, 110)
		c = c.Page()
		ui.Box(c, 60, 84, 136, 72)
		ui.Center(c, "PAUSE", 94, ui.Yellow)
		p.menu.Draw(c, 84, 116, 16)
	}
}
