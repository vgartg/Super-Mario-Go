package game

import (
	"fmt"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"mario/internal/engine"
	"mario/internal/entities"
	"mario/internal/level"
	"mario/internal/ui"
)

// gameOver offers another three lives on the same stage.
type gameOver struct {
	*App
	menu  ui.Menu
	score int
	clock int
}

func newGameOver(a *App, l *level.Level, s entities.Session) *gameOver {
	g := &gameOver{App: a, score: s.Score}
	g.menu = ui.Menu{Beep: a.sound.Play, Items: []ui.Item{
		{Label: "CONTINUE", Pick: func() { a.startStage(l.World, l.Stage, newSession(), nil) }},
		{Label: "QUIT", Pick: func() { a.store(); a.Switch(newTitle(a)) }},
	}}
	if a.save.Current != nil {
		a.save.Current.Lives = 3
		a.save.Current.Score = 0
	}
	a.store()
	return g
}

func (g *gameOver) Update(float64) {
	g.input.Poll()
	g.sound.Music("", false)
	if g.clock == 0 {
		g.sound.Play("gameover")
	}
	if g.clock++; g.clock > 40 {
		g.menu.Update(g.input)
	}
}

func (g *gameOver) Draw(screen *ebiten.Image) {
	c := g.canvas(screen)
	screen.Fill(ui.Black)
	ui.Center(c, "GAME OVER", 80, ui.White)
	ui.Center(c, fmt.Sprintf("SCORE %06d", g.score), 100, ui.Gray)
	if g.clock > 40 {
		g.menu.Draw(c, 100, 136, 18)
	}
}

// scores is the endless leaderboard, shown after every run.
type scores struct {
	*App
	menu            ui.Menu
	distance, total int
	place           int
	clock           int
}

// distancePoints is what every tile of an endless run is worth.
const distancePoints = 10

func newScores(a *App, distance, score int) *scores {
	s := &scores{App: a, distance: distance, total: score + distance*distancePoints}
	s.place = a.save.AddRecord(distance, s.total, time.Now())
	a.store()
	s.menu = ui.Menu{Beep: a.sound.Play, Items: []ui.Item{
		{Label: "RUN AGAIN", Pick: func() { a.Switch(newEndless(a)) }},
		{Label: "MENU", Pick: func() { a.Switch(newTitle(a)) }},
	}}
	return s
}

func (s *scores) Update(float64) {
	s.input.Poll()
	s.sound.Music("", false)
	if s.clock++; s.clock == 20 && s.place == 1 {
		s.sound.Play("1up")
	}
	if s.input.Pressed(engine.BtnBack) {
		s.Switch(newTitle(s.App))
		return
	}
	if s.clock > 30 {
		s.menu.Update(s.input)
	}
}

func (s *scores) Draw(screen *ebiten.Image) {
	c := s.canvas(screen)
	screen.Fill(ui.Black)
	head := "RUN OVER"
	if s.place == 1 && s.clock/12%2 == 0 {
		head = "NEW RECORD!"
	}
	ui.Center(c, head, 16, ui.Yellow)
	ui.Center(c, fmt.Sprintf("%d TILES  %06d", s.distance, s.total), 32, ui.White)
	for i, r := range s.save.Endless {
		col := ui.Gray
		if i+1 == s.place {
			col = ui.White
		}
		c.TextTint(fmt.Sprintf("%2d %06d %5d %s", i+1, r.Score, r.Distance, r.Date), 20, 56+float64(i)*12, col)
	}
	s.menu.Draw(c, 88, 192, 16)
}

// win is the ending of the whole game.
type win struct {
	*App
	session entities.Session
	clock   int
}

func newWin(a *App, s entities.Session) *win { return &win{App: a, session: s} }

func (w *win) Update(float64) {
	w.input.Poll()
	w.clock++
	w.sound.Music("title", false)
	if w.clock%70 == 1 && w.clock < 500 {
		w.sound.Play("cannon")
	}
	if w.clock > 120 && w.input.Pressed(engine.BtnStart|engine.BtnJump|engine.BtnBack) {
		w.Switch(newTitle(w.App))
	}
}

func (w *win) Draw(screen *ebiten.Image) {
	c := w.canvas(screen)
	screen.Fill(ui.Black)
	for i := range 5 {
		// Fireworks: rings of sparks that grow and fade.
		t := (w.clock + i*29) % 145
		if t > 70 {
			continue
		}
		seed := (w.clock+i*29)/145*7 + i*13
		x, y := float64(30+seed*53%200), float64(24+seed*31%70)
		for k := range 12 {
			a := float64(k) * math.Pi / 6
			r := float64(t) * 0.5
			c.Sprite("fx/spark", x+math.Cos(a)*r, y+math.Sin(a)*r+float64(t*t)/400, engine.DrawOpts{Alpha: 1 - float64(t)/75})
		}
	}
	for x := 0.0; x < engine.ScreenW; x += 16 {
		c.Sprite("tile/overworld/ground", x, 208, engine.DrawOpts{})
		c.Sprite("tile/overworld/ground", x, 224, engine.DrawOpts{})
	}
	hop := math.Abs(math.Sin(float64(w.clock)/14)) * 12
	c.Sprite("mario/big/idle", 104, 176-hop, engine.DrawOpts{})
	c.Sprite("npc/princess", 132, 184, engine.DrawOpts{FlipX: true})
	c.Sprite("npc/toad", 64, 184-math.Abs(math.Cos(float64(w.clock)/11))*8, engine.DrawOpts{})
	c.Sprite("npc/toad", 172, 184-math.Abs(math.Sin(float64(w.clock)/11))*8, engine.DrawOpts{})
	ui.Center(c, "CONGRATULATIONS!", 108, ui.Yellow)
	ui.Center(c, "ALL ELEVEN WORLDS ARE SAFE", 124, ui.White)
	ui.Center(c, fmt.Sprintf("FINAL SCORE %06d", w.session.Score), 144, ui.White)
	if w.clock > 120 && w.clock/30%2 == 0 {
		ui.Center(c, engine.Prompt("PRESS ENTER", "PRESS A"), 160, ui.Gray)
	}
}
