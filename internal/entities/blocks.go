package entities

import (
	"mario/internal/engine"
	"mario/internal/level"
)

// hitBlock is a head (or a shell) hitting the block at tx,ty.
func (w *World) hitBlock(tx, ty int, m *Mario) {
	t := w.At(tx, ty)
	w.Play("bump")
	switch {
	case t == level.Brick:
		if m == nil || w.Power != Small {
			w.breakBrick(tx, ty)
			return
		}
	case t == level.QCoin || t == level.HiddenCoin:
		w.giveCoin(tx, ty, level.Used)
	case t == level.BrickCoins:
		left, ok := w.coinsB[tx*level.Height+ty]
		if !ok {
			left = 10
		}
		left--
		w.coinsB[tx*level.Height+ty] = left
		after := level.BrickCoins
		if left <= 0 {
			after = level.Used
		}
		w.giveCoin(tx, ty, after)
	case t == level.QPower || t == level.BrickPower:
		if w.Power == Small {
			w.release("mushroom", tx, ty)
		} else {
			w.release("flower", tx, ty)
		}
	case t == level.BrickStar:
		w.release("star", tx, ty)
	case t == level.Brick1Up || t == level.Hidden1Up:
		w.release("oneup", tx, ty)
	case t == level.QFeather:
		w.release("feather", tx, ty)
	case t == level.QShield:
		w.release("shield", tx, ty)
	case t == level.QMagnet:
		w.release("magnet", tx, ty)
	case t == level.BrickVine:
		w.release("vine", tx, ty)
	default:
		return
	}
	w.bumps = append(w.bumps, bump{tx, ty, 0})
	w.shakeTop(tx, ty)
}

func (w *World) breakBrick(tx, ty int) {
	w.Set(tx, ty, level.Empty)
	w.Score += 50
	w.Play("break")
	w.debris(tx, ty)
	w.shakeTop(tx, ty)
}

func (w *World) giveCoin(tx, ty int, after level.Tile) {
	w.Set(tx, ty, after)
	w.AddCoin()
	w.popCoin(tx, ty)
}

// release turns a block into a used one and lets something out of its top.
func (w *World) release(what string, tx, ty int) {
	w.Set(tx, ty, level.Used)
	if f := spawners[what]; f != nil {
		if e := f(w, level.Entity{Type: what, X: float64(tx), Y: float64(ty), Arg: "block"}); e != nil {
			w.add(e)
		}
		w.Play("appear")
	}
}

// shakeTop affects whatever stood on a block when it was hit.
func (w *World) shakeTop(tx, ty int) {
	if w.At(tx, ty-1) == level.Coin {
		w.giveCoin(tx, ty-1, level.Empty)
	}
	top := engine.Rect{X: float64(tx * tile), Y: float64(ty*tile) - 6, W: tile, H: 8}
	for _, e := range w.zone().ents {
		b := e.base()
		if b.Dead || !b.Overlaps(top) {
			continue
		}
		if en, ok := e.(Enemy); ok {
			if en.Knock(sign(b.CX()-top.CX()), ByBump) {
				w.Award(100, b.X, b.Y)
			}
		} else if h, ok := e.(interface{ hop() }); ok {
			h.hop()
		}
	}
}
