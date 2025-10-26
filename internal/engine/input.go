package engine

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Buttons is the state of the virtual controller as a bit set.
type Buttons uint16

const (
	BtnLeft Buttons = 1 << iota
	BtnRight
	BtnUp
	BtnDown
	BtnJump
	BtnRun
	BtnStart
	BtnBack
	BtnDash // running without the fire button, set by auto run
	BtnHop  // the up key of a keyboard: a jump, unless there is a vine to climb
)

// Has reports whether every bit of b is set.
func (s Buttons) Has(b Buttons) bool { return s&b == b }

// Actions lists the rebindable buttons in menu order.
var Actions = []struct {
	Name string
	Btn  Buttons
}{
	{"LEFT", BtnLeft}, {"RIGHT", BtnRight}, {"UP", BtnUp}, {"DOWN", BtnDown},
	{"JUMP", BtnJump}, {"RUN/FIRE", BtnRun},
}

// Input polls keyboard and gamepads into Buttons.
type Input struct {
	Keys       map[Buttons][]ebiten.Key
	Custom     map[Buttons]ebiten.Key // replaces the defaults when set
	Source     func() Buttons         // replaces the devices, for tests and demos
	AutoRun    bool                   // arrows alone are enough to run
	Held, prev Buttons
	pads       []ebiten.GamepadID
}

func NewInput() *Input {
	return &Input{
		Keys: map[Buttons][]ebiten.Key{
			BtnLeft:  {ebiten.KeyArrowLeft, ebiten.KeyA},
			BtnRight: {ebiten.KeyArrowRight, ebiten.KeyD},
			BtnUp:    {ebiten.KeyArrowUp, ebiten.KeyW},
			BtnDown:  {ebiten.KeyArrowDown, ebiten.KeyS},
			BtnJump:  {ebiten.KeySpace, ebiten.KeyZ, ebiten.KeyK},
			BtnRun:   {ebiten.KeyShiftLeft, ebiten.KeyShiftRight, ebiten.KeyX, ebiten.KeyJ},
			BtnStart: {ebiten.KeyEnter, ebiten.KeyNumpadEnter},
			BtnBack:  {ebiten.KeyEscape},
		},
		Custom: map[Buttons]ebiten.Key{},
	}
}

// Prompt picks a text that matches what the player holds in their hands.
func Prompt(keyboard, touch string) string {
	if Touch() {
		return touch
	}
	return keyboard
}

// Poll reads the devices. Call it once per frame.
func (in *Input) Poll() {
	in.prev, in.Held = in.Held, 0
	if in.Source != nil {
		in.Held = in.Source()
		return
	}
	for btn, keys := range in.Keys {
		if k, ok := in.Custom[btn]; ok {
			if ebiten.IsKeyPressed(k) {
				in.Held |= btn
			}
			continue
		}
		for _, k := range keys {
			if ebiten.IsKeyPressed(k) {
				in.Held |= btn
			}
		}
	}
	if in.Held.Has(BtnUp) {
		in.Held |= BtnHop
	}
	in.Held |= pollTouch()
	in.pads = ebiten.AppendGamepadIDs(in.pads[:0])
	for _, id := range in.pads {
		in.Held |= pollPad(id)
	}
	if in.AutoRun && in.Held&(BtnLeft|BtnRight) != 0 {
		in.Held |= BtnDash
	}
}

func pollPad(id ebiten.GamepadID) (b Buttons) {
	const dead = 0.4
	if !ebiten.IsStandardGamepadLayoutAvailable(id) {
		x, y := ebiten.GamepadAxisValue(id, 0), ebiten.GamepadAxisValue(id, 1)
		b |= axis(x, y, dead)
		for i, btn := range []Buttons{BtnJump, BtnRun, BtnRun, BtnJump} {
			if ebiten.IsGamepadButtonPressed(id, ebiten.GamepadButton(i)) {
				b |= btn
			}
		}
		if ebiten.IsGamepadButtonPressed(id, ebiten.GamepadButton7) {
			b |= BtnStart
		}
		return b
	}
	for sb, btn := range map[ebiten.StandardGamepadButton]Buttons{
		ebiten.StandardGamepadButtonLeftLeft:    BtnLeft,
		ebiten.StandardGamepadButtonLeftRight:   BtnRight,
		ebiten.StandardGamepadButtonLeftTop:     BtnUp,
		ebiten.StandardGamepadButtonLeftBottom:  BtnDown,
		ebiten.StandardGamepadButtonRightBottom: BtnJump,
		ebiten.StandardGamepadButtonRightRight:  BtnRun,
		ebiten.StandardGamepadButtonRightLeft:   BtnRun,
		ebiten.StandardGamepadButtonCenterRight: BtnStart,
		ebiten.StandardGamepadButtonCenterLeft:  BtnBack,
	} {
		if ebiten.IsStandardGamepadButtonPressed(id, sb) {
			b |= btn
		}
	}
	x := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
	y := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
	return b | axis(x, y, dead)
}

func axis(x, y, dead float64) (b Buttons) {
	if math.Abs(x) > dead {
		b = BtnRight
		if x < 0 {
			b = BtnLeft
		}
	}
	if math.Abs(y) > dead+0.15 {
		if y < 0 {
			b |= BtnUp
		} else {
			b |= BtnDown
		}
	}
	return b
}

// Pressed reports buttons that went down this frame.
func (in *Input) Pressed(b Buttons) bool { return in.Held&^in.prev&b != 0 }
