// Package game glues the simulation, the screens and the devices together.
//
// The states are Title, WorldSelect, Settings, Card (the black "WORLD 1-1"
// screen), Play with its pause menu, GameOver, Scores and Win.
package game

import (
	"io/fs"
	"log"
	"os"
	"runtime"

	"github.com/hajimehoshi/ebiten/v2"

	"mario/internal/assets"
	"mario/internal/audio"
	"mario/internal/engine"
	"mario/internal/entities"
	"mario/internal/level"
	"mario/internal/save"
	"mario/levels"
)

// App is what every scene shares.
type App struct {
	*engine.Loop
	atlas  *assets.Atlas
	input  *engine.Input
	sound  *audio.Player
	save   *save.Data
	levels fs.FS
}

// Options come from the command line.
type Options struct {
	Levels string // directory to use instead of the embedded levels
	Start  string // stage to jump to, like "9-1"
	Mute   bool
	Save   string                // save file, empty for the default place
	Input  func() engine.Buttons // scripted input instead of real devices
}

// New loads everything and opens the title screen.
func New(o Options) (*App, error) {
	atlas, err := assets.Load()
	if err != nil {
		return nil, err
	}
	a := &App{Loop: engine.NewLoop(nil), atlas: atlas, input: engine.NewInput(), levels: levels.FS}
	if o.Levels != "" {
		a.levels = os.DirFS(o.Levels)
	}
	a.input.Source = o.Input
	if o.Save == "" {
		o.Save = save.DefaultPath()
	}
	if a.save, err = save.Load(o.Save); err != nil {
		log.Printf("save: %v", err)
	}
	if !o.Mute {
		files, err := assets.Sounds()
		if err != nil {
			return nil, err
		}
		if a.sound, err = audio.New(files); err != nil {
			log.Printf("sound is off: %v", err)
		}
	}
	if runtime.GOOS == "js" {
		a.save.Settings.Fullscreen = ebiten.IsFullscreen() // the page decides
	}
	a.applySettings()
	a.Switch(newTitle(a))
	if o.Start != "" {
		l, err := parseStage(o.Start)
		if err != nil {
			return nil, err
		}
		a.startStage(l[0], l[1], newSession(), nil)
	}
	return a, nil
}

func newSession() entities.Session { return entities.Session{Lives: 3} }

func (a *App) applySettings() {
	s := &a.save.Settings
	a.sound.SetVolume(float64(s.Sound)/10, float64(s.Music)/10)
	if ebiten.IsFullscreen() != s.Fullscreen {
		ebiten.SetFullscreen(s.Fullscreen)
	}
	a.input.AutoRun = s.AutoRun
	clear(a.input.Custom)
	for _, act := range engine.Actions {
		if k, ok := s.Keys[act.Name]; ok {
			a.input.Custom[act.Btn] = ebiten.Key(k)
		}
	}
}

func (a *App) store() {
	if err := a.save.Write(); err != nil {
		log.Printf("save: %v", err)
	}
}

func (a *App) canvas(f engine.Frame) *assets.Canvas { return assets.NewCanvas(a.atlas, f) }

// startStage shows the card and then the level.
func (a *App) startStage(world, stage int, s entities.Session, from *entities.Spot) {
	l, err := level.Load(a.levels, world, stage)
	if err != nil {
		log.Printf("level %d-%d: %v", world, stage, err)
		a.Switch(newTitle(a))
		return
	}
	a.save.Unlock(world, stage)
	a.save.Current = &save.Game{
		World: world, Stage: stage, Score: s.Score, Coins: s.Coins, Lives: s.Lives,
		Power: int(s.Power), Feather: s.Feather, Shield: s.Shield,
	}
	a.store()
	a.Switch(newCard(a, l, s, from))
}

// extraCoins is how many coins the third stage of a world wants before the next
// world hides a 1-up at its beginning. Warping there needs none.
var extraCoins = [...]int{21, 35, 22, 27, 23, 24, 35, 99}

// next moves on after a cleared stage.
func (a *App) next(world, stage int, s entities.Session) {
	a.save.Best = max(a.save.Best, s.Score)
	if stage == 3 && world <= len(extraCoins) {
		s.NoExtra = s.Tally < extraCoins[world-1]
	}
	switch {
	case world == save.Worlds && stage == save.Stages:
		a.save.Finished = true
		a.save.Current = nil
		a.store()
		a.Switch(newWin(a, s))
	case stage == save.Stages:
		a.startStage(world+1, 1, s, nil)
	default:
		a.startStage(world, stage+1, s, nil)
	}
}
