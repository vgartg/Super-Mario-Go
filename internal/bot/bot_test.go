package bot

import (
	"io/fs"
	"strings"
	"testing"

	"mario/internal/entities"
	"mario/internal/level"
	"mario/levels"
)

// TestEveryLevelCanBeFinished plays all stages as small Mario.
func TestEveryLevelCanBeFinished(t *testing.T) {
	files, err := fs.Glob(levels.FS, "world_*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no levels: %v", err)
	}
	for _, f := range files {
		t.Run(strings.TrimSuffix(f, ".json"), func(t *testing.T) {
			t.Parallel()
			b, err := fs.ReadFile(levels.FS, f)
			if err != nil {
				t.Fatal(err)
			}
			l, err := level.Decode(b)
			if err != nil {
				t.Fatal(err)
			}
			for _, a := range l.Areas() {
				for _, e := range a.Entities {
					if !entities.Known(e.Type) {
						t.Errorf("unknown entity %q", e.Type)
					}
				}
			}
			start := entities.NewWorld(l, entities.Session{Lives: 3}, nil)
			run, end := Solve(start, Options{})
			if run == nil {
				run, end = Solve(start, Options{Beam: 400}) // think harder
			}
			if run == nil {
				t.Fatalf("stuck in area %d near tile %.0f,%.0f", end.AreaIndex(), end.Mario.X/16, end.Mario.Y/16)
			}
			t.Logf("%d frames", len(run))
		})
	}
}
