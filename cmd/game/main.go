// Command game runs Super Mario Go.
package main

import (
	"flag"
	"log"

	"mario/internal/engine"
	"mario/internal/game"
)

func main() {
	var o game.Options
	flag.StringVar(&o.Levels, "levels", "", "read levels from this directory instead of the built-in ones")
	flag.StringVar(&o.Start, "start", "", "start at a stage, for example 9-1")
	flag.BoolVar(&o.Mute, "mute", false, "run without sound")
	flag.Parse()

	app, err := game.New(o)
	if err != nil {
		log.Fatal(err)
	}
	if err := engine.Run(app.Loop, "Super Mario Go"); err != nil {
		log.Fatal(err)
	}
}
