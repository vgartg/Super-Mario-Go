package game

import (
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"mario/internal/engine"
	"mario/internal/ui"
)

// settings edits volumes, switches and key bindings.
type settings struct {
	*App
	main, keys ui.Menu
	inKeys     bool
	waiting    int          // action being rebound, -1 when idle
	down       []ebiten.Key // keys held one tick ago
}

func newSettings(a *App) *settings {
	s := &settings{App: a, waiting: -1}
	set := &a.save.Settings
	set.Fullscreen = ebiten.IsFullscreen() // may have changed behind our back
	volume := func(v *int) ui.Item {
		return ui.Item{
			Value:  func() string { return ui.Bar(*v) },
			Adjust: func(d int) { *v = max(0, min(10, *v+d)); a.applySettings() },
		}
	}
	toggle := func(v *bool) ui.Item {
		flip := func() { *v = !*v; a.applySettings() }
		return ui.Item{
			Value: func() string {
				if *v {
					return "ON"
				}
				return "OFF"
			},
			Pick: flip, Adjust: func(int) { flip() },
		}
	}
	named := func(label string, it ui.Item) ui.Item { it.Label = label; return it }
	s.main = ui.Menu{Beep: a.sound.Play, Items: []ui.Item{
		named("SOUND  ", volume(&set.Sound)),
		named("MUSIC  ", volume(&set.Music)),
		named("AUTO RUN  ", toggle(&set.AutoRun)),
		named("HINTS  ", toggle(&set.Hints)),
		named("FULLSCREEN  ", toggle(&set.Fullscreen)),
		{Label: "CONTROLS", Pick: func() { s.inKeys = true }},
		{Label: "BACK", Pick: s.leave},
	}}
	s.keys.Beep = a.sound.Play
	for i, act := range engine.Actions {
		s.keys.Items = append(s.keys.Items, ui.Item{
			Label: act.Name + strings.Repeat(" ", 10-len(act.Name)),
			Value: func() string {
				if s.waiting == i {
					return "PRESS A KEY"
				}
				return s.keyName(act.Btn)
			},
			Pick: func() { s.waiting, s.down = i, inpututil.AppendPressedKeys(nil) },
		})
	}
	s.keys.Items = append(s.keys.Items,
		ui.Item{Label: "RESET", Pick: func() { set.Keys = nil; a.applySettings() }},
		ui.Item{Label: "BACK", Pick: func() { s.inKeys = false }})
	return s
}

func (s *settings) keyName(b engine.Buttons) string {
	if k, ok := s.input.Custom[b]; ok {
		return short(k)
	}
	var names []string
	for _, k := range s.input.Keys[b] {
		if k != ebiten.KeyShiftRight {
			names = append(names, short(k))
		}
	}
	return strings.Join(names, "/")
}

func short(k ebiten.Key) string {
	n := strings.ToUpper(k.String())
	if arrow, ok := strings.CutPrefix(n, "ARROW"); ok {
		return arrow
	}
	return strings.TrimSuffix(n, "LEFT")
}

func (s *settings) leave() {
	s.store()
	s.Switch(newTitle(s.App))
}

func (s *settings) Update(float64) {
	s.input.Poll()
	if s.waiting >= 0 {
		s.capture()
		return
	}
	back := s.input.Pressed(engine.BtnBack)
	switch {
	case back && s.inKeys:
		s.inKeys = false
	case back:
		s.leave()
	case s.inKeys:
		s.keys.Update(s.input)
	default:
		s.main.Update(s.input)
	}
}

func (s *settings) capture() {
	was := s.down
	s.down = inpututil.AppendPressedKeys(nil)
	for _, k := range s.down {
		if slices.Contains(was, k) {
			continue
		}
		if k == ebiten.KeyEscape {
			s.waiting = -1
			return
		}
		if k == ebiten.KeyEnter {
			continue // still held from picking the item
		}
		set := &s.save.Settings
		if set.Keys == nil {
			set.Keys = map[string]int{}
		}
		set.Keys[engine.Actions[s.waiting].Name] = int(k)
		s.waiting = -1
		s.applySettings()
		s.sound.Play("coin")
		return
	}
	if s.input.Pressed(^engine.Buttons(0)) {
		s.waiting = -1 // a gamepad or a touch screen, there is no key to bind
	}
}

func (s *settings) Draw(screen engine.Frame) {
	c := s.canvas(screen).Page()
	screen.Fill(ui.Black)
	if s.inKeys {
		ui.Center(c, "CONTROLS", 24, ui.White)
		s.keys.Draw(c, 40, 56, 16)
		ui.Center(c, "GAMEPAD: A JUMP, B RUN", 204, ui.Gray)
		ui.Center(c, "START PAUSE", 216, ui.Gray)
		return
	}
	ui.Center(c, "SETTINGS", 24, ui.White)
	s.main.Draw(c, 56, 64, 20)
	ui.Center(c, "ARROWS CHANGE VALUES", 216, ui.Gray)
}
