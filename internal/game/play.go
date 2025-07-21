// Package game glues the simulation, the screens and the devices together.
package game

import (
	"github.com/hajimehoshi/ebiten/v2"

	"mario/internal/assets"
	"mario/internal/engine"
	"mario/internal/entities"
	"mario/internal/level"
	"mario/levels"
)

// Play is the scene that runs a level.
type Play struct {
	atlas *assets.Atlas
	input *engine.Input
	world *entities.World
}

// NewPlay loads a stage and starts it.
func NewPlay(world, stage int) (*Play, error) {
	atlas, err := assets.Load()
	if err != nil {
		return nil, err
	}
	l, err := level.Load(levels.FS, world, stage)
	if err != nil {
		return nil, err
	}
	return &Play{
		atlas: atlas,
		input: engine.NewInput(),
		world: entities.NewWorld(l, entities.Session{Lives: 3}, nil),
	}, nil
}

func (p *Play) Update(dt float64) {
	p.input.Poll()
	p.world.Update(p.input.Held, dt)
	if p.world.Result != entities.Running {
		p.world = entities.NewWorld(p.world.Level, entities.Session{Lives: 3}, nil)
	}
}

func (p *Play) Draw(screen *ebiten.Image) {
	screen.Fill(p.world.Sky())
	ox, oy := p.world.Cam.Offset(p.world.Frame)
	p.world.Draw(&assets.Canvas{Atlas: p.atlas, Target: screen, OX: ox, OY: oy})
}
