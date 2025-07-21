package main

import (
	"log"

	"mario/internal/engine"
	"mario/internal/game"
)

func main() {
	play, err := game.NewPlay(1, 1)
	if err != nil {
		log.Fatal(err)
	}
	if err := engine.Run(engine.NewLoop(play), "Super Mario Go"); err != nil {
		log.Fatal(err)
	}
}
