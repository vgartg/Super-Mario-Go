// Command demo records the run through 1-1 that the title screen shows.
// Run it again after changing 1-1 or anything about how Mario moves.
package main

import (
	"log"
	"os"

	"mario/internal/bot"
	"mario/internal/entities"
	"mario/internal/level"
	"mario/levels"
)

func main() {
	log.SetFlags(0)
	l, err := level.Load(levels.FS, 1, 1)
	if err != nil {
		log.Fatal(err)
	}
	w := entities.NewWorld(l, entities.Session{Lives: 3}, nil)
	w.SetView(bot.WideView)
	run, _ := bot.Solve(w, bot.Options{Beam: 200})
	if run == nil {
		log.Fatal("the bot is stuck in 1-1")
	}
	if err := os.WriteFile("internal/game/demo.txt", []byte(run.String()+"\n"), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("%d frames", len(run))
}
