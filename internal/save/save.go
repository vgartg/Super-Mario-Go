// Package save keeps progress, records and settings in a JSON file.
package save

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Worlds and Stages describe the whole campaign.
const (
	Worlds = 11
	Stages = 4
)

// Record is one endless run.
type Record struct {
	Distance int    `json:"distance"`
	Score    int    `json:"score"`
	Date     string `json:"date"`
}

// Game is a campaign in progress, used by "Continue".
type Game struct {
	World   int  `json:"world"`
	Stage   int  `json:"stage"`
	Score   int  `json:"score"`
	Coins   int  `json:"coins"`
	Lives   int  `json:"lives"`
	Power   int  `json:"power"`
	Feather bool `json:"feather,omitempty"`
	Shield  bool `json:"shield,omitempty"`
}

// Settings are the player's preferences.
type Settings struct {
	Sound      int            `json:"sound"` // 0..10
	Music      int            `json:"music"` // 0..10
	Hints      bool           `json:"hints"`
	Fullscreen bool           `json:"fullscreen"`
	Keys       map[string]int `json:"keys,omitempty"` // action name to key code
}

// Data is everything that survives between launches.
type Data struct {
	Unlocked int      `json:"unlocked"` // number of open stages, counting from 1-1
	Best     int      `json:"best_score"`
	Finished bool     `json:"finished"`
	Current  *Game    `json:"current,omitempty"`
	Endless  []Record `json:"endless"`
	Settings Settings `json:"settings"`

	path string
}

// Path is where the data is stored.
func (d *Data) Path() string { return d.path }

const maxRecords = 10

// New returns the state of a fresh install.
func New() *Data {
	return &Data{Unlocked: 1, Endless: []Record{}, Settings: Settings{Sound: 7, Music: 5, Hints: true}}
}

// DefaultPath is save/save.json next to the working directory, or the user's
// config directory when that place is read-only.
func DefaultPath() string {
	if err := os.MkdirAll("save", 0o755); err == nil {
		if f, err := os.CreateTemp("save", ".probe"); err == nil {
			f.Close()
			os.Remove(f.Name())
			return filepath.Join("save", "save.json")
		}
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "super-mario-go", "save.json")
}

// Load reads a save. A missing file is not an error, a broken one is put aside
// so that it is never overwritten.
func Load(path string) (*Data, error) {
	d := New()
	d.path = path
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return d, nil
	}
	if err != nil {
		return d, err
	}
	if err := json.Unmarshal(b, d); err != nil {
		fresh := New()
		fresh.path = path
		return fresh, errors.Join(err, os.Rename(path, path+".broken"))
	}
	d.Unlocked = max(1, min(d.Unlocked, Worlds*Stages))
	return d, nil
}

// Write stores the data, replacing the old file in one move.
func (d *Data) Write() error {
	if d.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(d.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	tmp := d.path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, d.path)
}

// Index numbers stages from 1 (1-1) to 44 (11-4).
func Index(world, stage int) int { return (world-1)*Stages + stage }

// Open reports whether a stage may be picked in the world select.
func (d *Data) Open(world, stage int) bool { return Index(world, stage) <= d.Unlocked }

// Unlock opens a stage and everything before it.
func (d *Data) Unlock(world, stage int) { d.Unlocked = max(d.Unlocked, Index(world, stage)) }

// AddRecord puts an endless run on the board and returns its place counted
// from 1, or 0 if it did not make it.
func (d *Data) AddRecord(distance, score int, when time.Time) int {
	r := Record{distance, score, when.Format("2006-01-02")}
	d.Endless = append(d.Endless, r)
	place := len(d.Endless)
	sort.SliceStable(d.Endless, func(i, j int) bool { return d.Endless[i].Score > d.Endless[j].Score })
	for i := len(d.Endless) - 1; i >= 0; i-- {
		if d.Endless[i] == r {
			place = i + 1
			break
		}
	}
	if len(d.Endless) > maxRecords {
		d.Endless = d.Endless[:maxRecords]
	}
	if place > maxRecords {
		return 0
	}
	return place
}
