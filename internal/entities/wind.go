package entities

import "math"

// Wind is the current push in pixels per frame. It comes in gusts.
func (w *World) Wind() float64 {
	force := w.Area().Wind
	if force == 0 {
		return 0
	}
	return force * math.Max(0, math.Sin(float64(w.Frame)/70))
}
