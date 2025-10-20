// Package entities is the simulation: the world, Mario and everything that
// moves. It draws only through engine.Canvas, so it can run without a window.
package entities

import (
	"math"

	"mario/internal/engine"
	"mario/internal/level"
)

const tile = engine.Tile

// Drawing layers. Things that come out of pipes and blocks go behind tiles.
const (
	layerBack = iota
	layerFront
)

// Entity is anything living in the world apart from Mario and particles.
type Entity interface {
	engine.Updatable
	engine.Drawable
	engine.Collidable
	Clone() Entity
	Layer() int
	base() *Base
}

// Cause tells an enemy what hit it.
type Cause int

const (
	ByFire Cause = iota
	ByShell
	ByStar
	ByBump
)

// Enemy is an entity Mario should worry about.
type Enemy interface {
	Entity
	// Stomp is called when Mario lands on top.
	Stomp(m *Mario)
	// Touch is called on any other contact.
	Touch(m *Mario)
	// Knock tries to defeat the enemy from a distance and reports success.
	Knock(dir float64, by Cause) bool
}

// Pickup is an entity Mario collects by touching.
type Pickup interface {
	Entity
	Collect(m *Mario)
}

// Platform is something Mario can stand on besides tiles.
type Platform interface {
	Entity
	// Land is called every frame Mario stands on the platform.
	Land(m *Mario)
}

// Base carries the state every entity has.
type Base struct {
	engine.Rect
	VX, VY float64
	Dir    float64 // -1 faces left, 1 faces right
	Ground bool
	Dead   bool // removed at the end of the frame
	Age    int
	ID     int
	w      *World
	px, py float64 // position one frame ago
}

func (b *Base) base() *Base         { return b }
func (b *Base) Bounds() engine.Rect { return b.Rect }
func (b *Base) Layer() int          { return layerFront }

// legs is the height of the part that bumps into tiles. Tall enemies duck under
// anything a goomba fits under: the original checks only the row at their feet.
const legs = 14

// fall applies gravity and moves with tile collisions. It reports a wall hit.
func (b *Base) fall(dt, gravity, limit float64) (wall bool) {
	b.VY = math.Min(b.VY+gravity*dt, limit)
	head := 0.0
	if b.W < tile {
		head = math.Max(0, b.H-legs)
	}
	body := engine.Rect{X: b.X, Y: b.Y + head, W: b.W, H: b.H - head}
	wall = engine.MoveX(b.w, &body, b.VX*dt)
	down := b.VY > 0
	hit := engine.MoveY(b.w, &body, b.VY*dt)
	b.X, b.Y = body.X, body.Y-head
	b.Ground = hit && down
	if hit {
		b.VY = 0
	}
	if b.Y > engine.ScreenH+32 {
		b.Dead = true
	}
	return wall
}

// drift moves without looking at tiles.
func (b *Base) drift(dt float64) {
	b.X += b.VX * dt
	b.Y += b.VY * dt
}

// ledge reports whether the ground ends right in front of the entity.
func (b *Base) ledge() bool {
	x := b.X
	if b.Dir > 0 {
		x = b.Right()
	}
	return !b.w.Solid(engine.TileAt(x), engine.TileAt(b.Bottom()+2))
}

// anim picks 1..n, switching every speed frames.
func (b *Base) anim(n, speed int) int { return b.Age/speed%n + 1 }

func (b *Base) flip() engine.DrawOpts { return engine.DrawOpts{FlipX: b.Dir > 0} }

// at places a w x h box standing in the middle of a tile.
func at(e level.Entity, w, h float64) Base {
	return Base{Rect: engine.Rect{
		X: e.X*tile + (tile-w)/2,
		Y: (e.Y+1)*tile - h,
		W: w, H: h,
	}, Dir: -1}
}

type spawnFunc func(w *World, e level.Entity) Entity

var spawners = map[string]spawnFunc{}

func register(name string, f spawnFunc) { spawners[name] = f }

// Known reports whether levels may use an entity type.
func Known(name string) bool { return spawners[name] != nil }
