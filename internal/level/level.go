package level

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

// Height of every area in tiles. The top two rows sit under the HUD.
const Height = 15

// Entity is something placed in an area. X and Y are in tiles; Y is the row
// the entity stands in. What Arg and N mean depends on the type.
type Entity struct {
	Type string  `json:"type"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Arg  string  `json:"arg,omitempty"`
	N    int     `json:"n,omitempty"`
}

// Secret is a pipe entrance, a vine exit, a warp pipe or a maze loop.
type Secret struct {
	Type string `json:"type"` // pipe, vine, warp, loop
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Area int    `json:"area"` // where it leads, 0 is the main area
	TX   int    `json:"tx"`
	TY   int    `json:"ty"`
	Arg  string `json:"arg,omitempty"`
	N    int    `json:"n,omitempty"`
}

// Area is one continuous screenful-or-more of level.
type Area struct {
	Biome    string   `json:"biome"`
	Tileset  string   `json:"tileset"`
	Decor    string   `json:"decor,omitempty"` // background, when it differs from the biome's own
	Music    string   `json:"music"`
	Width    int      `json:"width"`
	Height   int      `json:"height"`
	StartX   int      `json:"start_x"`
	StartY   int      `json:"start_y"`
	Water    bool     `json:"water,omitempty"`
	Autowalk bool     `json:"autowalk,omitempty"`
	Wind     float64  `json:"wind,omitempty"`
	Mid      int      `json:"mid,omitempty"` // invisible checkpoint column
	Tiles    [][]int  `json:"tiles"`
	Entities []Entity `json:"entities"`
	Secrets  []Secret `json:"secrets"`
}

// Level is a whole stage: the main area plus bonus rooms.
type Level struct {
	Name  string `json:"name"`
	World int    `json:"world"`
	Stage int    `json:"stage"`
	Time  int    `json:"time"`
	Start int    `json:"start_area,omitempty"`
	Area
	Subareas []Area `json:"subareas,omitempty"`
}

// Areas returns the main area followed by the subareas.
func (l *Level) Areas() []*Area {
	out := []*Area{&l.Area}
	for i := range l.Subareas {
		out = append(out, &l.Subareas[i])
	}
	return out
}

// Flat returns the tiles column by column, which makes areas easy to extend
// to the right.
func (a *Area) Flat() []Tile {
	t := make([]Tile, a.Width*Height)
	for y, row := range a.Tiles {
		for x, v := range row {
			t[x*Height+y] = Tile(v)
		}
	}
	return t
}

// Validate catches the mistakes that are easy to make by hand.
func (l *Level) Validate() error {
	areas := l.Areas()
	if l.Start < 0 || l.Start >= len(areas) {
		return fmt.Errorf("level %s: bad start area %d", l.Name, l.Start)
	}
	for i, a := range areas {
		if a.Height != Height || len(a.Tiles) != Height {
			return fmt.Errorf("level %s area %d: want %d rows, got %d", l.Name, i, Height, len(a.Tiles))
		}
		if a.Width < 16 {
			return fmt.Errorf("level %s area %d: too narrow", l.Name, i)
		}
		for y, row := range a.Tiles {
			if len(row) != a.Width {
				return fmt.Errorf("level %s area %d row %d: width %d, want %d", l.Name, i, y, len(row), a.Width)
			}
			for x, t := range row {
				if t < 0 || t >= int(tileCount) {
					return fmt.Errorf("level %s area %d: unknown tile %d at %d,%d", l.Name, i, t, x, y)
				}
			}
		}
		for _, s := range a.Secrets {
			if s.Area < 0 || s.Area >= len(areas) {
				return fmt.Errorf("level %s area %d: secret at %d,%d leads nowhere", l.Name, i, s.X, s.Y)
			}
		}
	}
	return nil
}

// Decode reads a level from JSON.
func Decode(b []byte) (*Level, error) {
	l := &Level{}
	if err := json.Unmarshal(b, l); err != nil {
		return nil, err
	}
	for _, a := range l.Areas() {
		sort.SliceStable(a.Entities, func(i, j int) bool { return a.Entities[i].X < a.Entities[j].X })
	}
	return l, l.Validate()
}

// FileName is where a stage is kept inside the levels directory.
func FileName(world, stage int) string { return fmt.Sprintf("world_%d_%d.json", world, stage) }

// Load reads one stage from a file system.
func Load(fsys fs.FS, world, stage int) (*Level, error) {
	b, err := fs.ReadFile(fsys, FileName(world, stage))
	if err != nil {
		return nil, err
	}
	l, err := Decode(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", FileName(world, stage), err)
	}
	return l, nil
}

// Encode writes JSON with one line per tile row, so diffs stay readable.
func (l *Level) Encode() ([]byte, error) {
	b, err := json.MarshalIndent(l, "", " ")
	if err != nil {
		return nil, err
	}
	var out strings.Builder
	depth, tiles := 0, false
	for _, ln := range strings.Split(string(b), "\n") {
		t := strings.TrimSpace(ln)
		switch {
		case strings.HasPrefix(t, `"tiles": [`):
			tiles, depth = true, 1
			out.WriteString(ln + "\n")
			continue
		case !tiles:
			out.WriteString(ln + "\n")
			continue
		}
		switch {
		case t == "[":
			depth++
			out.WriteString("  [")
		case strings.HasPrefix(t, "]"):
			depth--
			if depth == 0 {
				tiles = false
				out.WriteString(ln + "\n")
			} else {
				out.WriteString(t + "\n")
			}
		default:
			out.WriteString(t)
		}
	}
	return []byte(strings.TrimSpace(out.String()) + "\n"), nil
}
