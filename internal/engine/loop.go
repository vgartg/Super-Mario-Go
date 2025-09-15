package engine

import "github.com/hajimehoshi/ebiten/v2"

// Scene is one state of the game: title, playing, game over and so on.
type Scene interface {
	Update(dt float64)
	Draw(screen *ebiten.Image)
}

// Loop adapts a scene stack to ebiten's game interface.
type Loop struct {
	scene Scene
	quit  bool
}

func NewLoop(first Scene) *Loop { return &Loop{scene: first} }

// Switch replaces the current scene.
func (l *Loop) Switch(s Scene) { l.scene = s }

// Scene returns the current scene.
func (l *Loop) Scene() Scene { return l.scene }

// Quit closes the window at the end of the current frame.
func (l *Loop) Quit() { l.quit = true }

func (l *Loop) Update() error {
	if l.quit {
		return ebiten.Termination
	}
	if l.scene != nil {
		l.scene.Update(1)
	}
	return nil
}

func (l *Loop) Draw(screen *ebiten.Image) {
	if l.scene != nil {
		l.scene.Draw(screen)
	}
}

func (l *Loop) Layout(_, _ int) (int, int) { return ScreenW, ScreenH }

// Run opens the window and blocks until the player leaves.
func Run(l *Loop, title string) error {
	ebiten.SetWindowSize(ScreenW*Scale, ScreenH*Scale)
	ebiten.SetWindowTitle(title)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(TPS)
	return ebiten.RunGame(l)
}
