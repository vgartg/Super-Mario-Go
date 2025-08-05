package entities

// platformUnder finds a platform whose top Mario crossed this frame.
func (w *World) platformUnder(m *Mario, prevBottom float64) Platform {
	for _, e := range w.zone().ents {
		p, ok := e.(Platform)
		if !ok {
			continue
		}
		b := p.base()
		if l, ok := e.(*Lift); ok && l.Gone() {
			continue
		}
		if b.Dead || m.Right() <= b.X || m.X >= b.Right() {
			continue
		}
		// VY moved the platform before Mario, so compare with where it was.
		if prevBottom <= b.Y-b.VY+3 && m.Bottom() >= b.Y-1 {
			return p
		}
	}
	return nil
}
