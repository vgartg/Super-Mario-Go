package engine

import "testing"

func TestFitFillsTheScreen(t *testing.T) {
	for _, c := range []struct{ w, h, view int }{
		{1920, 1080, 427}, {1366, 768, 427}, {1280, 1024, 300}, {1024, 768, 320},
		{3440, 1440, 573}, {2340, 1080, 520}, {1170, 2532, 256}, {768, 720, 256}, {1, 1, 256},
	} {
		view, zoom := Fit(c.w, c.h)
		if int(view) != c.view || zoom < 1 {
			t.Errorf("%dx%d: view %.0f zoom %d, want view %d", c.w, c.h, view, zoom, c.view)
		}
	}
}

func TestCameraKeepsNarrowRoomsInTheMiddle(t *testing.T) {
	c := NewCamera(427, 17*Tile)
	c.Jump(20)
	if c.X != (17*Tile-427)/2.0 {
		t.Errorf("camera at %.1f", c.X)
	}
	c.Follow(200)
	if c.X != (17*Tile-427)/2.0 {
		t.Errorf("camera moved to %.1f", c.X)
	}
}

func TestLoopKeepsPace(t *testing.T) {
	for _, hz := range []float64{30, 60, 75, 144} {
		l := NewLoop(nil)
		steps := 0
		for range int(hz * 10) {
			for l.debt += l.pass(1/hz) * TPS; l.debt >= 1; l.debt-- {
				steps++
			}
		}
		if steps < 598 || steps > 602 {
			t.Errorf("%.0f Hz: %d steps in 10 seconds, want 600", hz, steps)
		}
	}
}
