package engine

import "math"

// Grid answers which tiles block movement.
type Grid interface {
	Solid(tx, ty int) bool
}

// maxStep keeps fast bodies from tunnelling: nothing moves more than half a
// tile between two collision checks.
const maxStep = Tile / 2

const skin = 0.001

// TileAt converts a pixel coordinate to a tile index.
func TileAt(v float64) int { return int(math.Floor(v / Tile)) }

// Span returns the tile range covered by [a, a+size).
func Span(a, size float64) (int, int) { return TileAt(a), TileAt(a + size - skin) }

// MoveX shifts r horizontally and stops at the first solid column.
func MoveX(g Grid, r *Rect, dx float64) (hit bool) {
	for dx != 0 {
		step := math.Max(-maxStep, math.Min(maxStep, dx))
		dx -= step
		r.X += step
		y0, y1 := Span(r.Y, r.H)
		x0, x1 := Span(r.X, r.W)
		tx := x1
		if step < 0 {
			tx = x0
		}
		for ty := y0; ty <= y1; ty++ {
			if !g.Solid(tx, ty) {
				continue
			}
			if step > 0 {
				r.X = float64(tx*Tile) - r.W
			} else {
				r.X = float64((tx + 1) * Tile)
			}
			return true
		}
	}
	return false
}

// MoveY shifts r vertically and stops at the first solid row.
func MoveY(g Grid, r *Rect, dy float64) (hit bool) {
	for dy != 0 {
		step := math.Max(-maxStep, math.Min(maxStep, dy))
		dy -= step
		r.Y += step
		x0, x1 := Span(r.X, r.W)
		y0, y1 := Span(r.Y, r.H)
		ty := y1
		if step < 0 {
			ty = y0
		}
		for tx := x0; tx <= x1; tx++ {
			if !g.Solid(tx, ty) {
				continue
			}
			if step > 0 {
				r.Y = float64(ty*Tile) - r.H
			} else {
				r.Y = float64((ty + 1) * Tile)
			}
			return true
		}
	}
	return false
}

// Blocked reports whether r overlaps any solid tile.
func Blocked(g Grid, r Rect) bool {
	x0, x1 := Span(r.X, r.W)
	y0, y1 := Span(r.Y, r.H)
	for ty := y0; ty <= y1; ty++ {
		for tx := x0; tx <= x1; tx++ {
			if g.Solid(tx, ty) {
				return true
			}
		}
	}
	return false
}
