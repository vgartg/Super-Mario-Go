package engine

import "syscall/js"

// The on-screen buttons live in web/index.html, which shares two functions.
var (
	readPad  = js.Global().Get("readPad")
	padShown = js.Global().Get("padShown")
)

func pollTouch() Buttons {
	if readPad.Type() != js.TypeFunction {
		return 0
	}
	return Buttons(readPad.Invoke().Int())
}

// Touch reports whether the player uses on-screen buttons.
func Touch() bool {
	return padShown.Type() == js.TypeFunction && padShown.Invoke().Bool()
}
