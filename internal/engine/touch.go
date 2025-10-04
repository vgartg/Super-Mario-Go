//go:build !js

package engine

func pollTouch() Buttons { return 0 }

// Touch reports whether the player uses on-screen buttons.
func Touch() bool { return false }
