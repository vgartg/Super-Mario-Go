package main

import (
	"log"

	"mario/internal/engine"
)

func main() {
	if err := engine.Run(engine.NewLoop(nil), "Super Mario Go"); err != nil {
		log.Fatal(err)
	}
}
