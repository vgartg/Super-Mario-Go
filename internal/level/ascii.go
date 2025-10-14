package level

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// The ASCII format is a list of "key: value" headers followed by blocks:
//
//	name: 1-1
//	time: 400
//	area: main
//	biome: overworld
//	map:
//	<15 rows, one character per tile>
//	entities:
//	goomba 22 12
//	secrets:
//	pipe 57 9 down -> 1 2 2
//
// Every "area:" line starts a new area, the first one is the main area.

// ParseASCII reads a level in the text format.
func ParseASCII(r io.Reader) (*Level, error) {
	l := &Level{Time: 400}
	var cur *Area
	var areas []*Area
	mode := ""
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	for n := 1; sc.Scan(); n++ {
		ln := strings.TrimRight(sc.Text(), " \r")
		if ln == "" {
			continue
		}
		fail := func(f string, a ...any) error {
			return fmt.Errorf("line %d: %s", n, fmt.Sprintf(f, a...))
		}
		if mode == "map" && len(cur.Tiles) < Height {
			row := make([]int, len(ln))
			for i := range ln {
				if row[i] = byChar[ln[i]]; row[i] < 0 {
					return nil, fail("unknown tile %q", ln[i])
				}
			}
			cur.Tiles = append(cur.Tiles, row)
			cur.Width = max(cur.Width, len(row))
			continue
		}
		if strings.HasPrefix(ln, "//") {
			continue
		}
		key, val, isKey := strings.Cut(ln, ":")
		val = strings.TrimSpace(val)
		if !isKey || strings.Contains(key, " ") {
			var err error
			switch mode {
			case "entities":
				err = cur.addEntity(ln)
			case "secrets":
				err = cur.addSecret(ln)
			default:
				err = fmt.Errorf("unexpected text %q", ln)
			}
			if err != nil {
				return nil, fail("%v", err)
			}
			continue
		}
		num, _ := strconv.Atoi(val)
		if cur == nil && key != "name" && key != "time" && key != "start" && key != "area" {
			return nil, fail("%q before the first area", key)
		}
		switch key {
		case "name":
			l.Name = val
			if _, err := fmt.Sscanf(val, "%d-%d", &l.World, &l.Stage); err != nil {
				return nil, fail("name must look like 1-1")
			}
		case "time":
			l.Time = num
		case "start":
			l.Start = num
		case "area":
			cur = &Area{Height: Height, StartX: 2, StartY: 12, Entities: []Entity{}, Secrets: []Secret{}}
			areas = append(areas, cur)
		case "biome":
			cur.Biome = val
			if cur.Tileset == "" {
				cur.Tileset = val
			}
		case "decor":
			cur.Decor = val
		case "tileset":
			cur.Tileset = val
		case "music":
			cur.Music = val
		case "water":
			cur.Water = val == "yes"
		case "autowalk":
			cur.Autowalk = val == "yes"
		case "mid":
			cur.Mid = num
		case "wind":
			cur.Wind, _ = strconv.ParseFloat(val, 64)
		case "at":
			if _, err := fmt.Sscan(val, &cur.StartX, &cur.StartY); err != nil {
				return nil, fail("at wants two numbers")
			}
		case "map", "entities", "secrets":
			mode = key
		default:
			return nil, fail("unknown key %q", key)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(areas) == 0 {
		return nil, fmt.Errorf("no areas")
	}
	for i, a := range areas {
		for y, row := range a.Tiles {
			for len(row) < a.Width {
				row = append(row, int(Empty))
			}
			a.Tiles[y] = row
		}
		if i == 0 {
			l.Area = *a
		} else {
			l.Subareas = append(l.Subareas, *a)
		}
	}
	return l, l.Validate()
}

func (a *Area) addEntity(ln string) error {
	f := strings.Fields(ln)
	if len(f) < 3 {
		return fmt.Errorf("entity wants: type x y [arg] [n]")
	}
	e := Entity{Type: f[0]}
	var err error
	if e.X, err = strconv.ParseFloat(f[1], 64); err != nil {
		return err
	}
	if e.Y, err = strconv.ParseFloat(f[2], 64); err != nil {
		return err
	}
	for _, s := range f[3:] {
		if n, err := strconv.Atoi(s); err == nil {
			e.N = n
		} else {
			e.Arg = s
		}
	}
	a.Entities = append(a.Entities, e)
	return nil
}

func (a *Area) addSecret(ln string) error {
	left, right, _ := strings.Cut(ln, "->")
	f := strings.Fields(left)
	if len(f) < 3 {
		return fmt.Errorf("secret wants: type x y [arg] [n] -> area x y")
	}
	s := Secret{Type: f[0]}
	if _, err := fmt.Sscan(f[1]+" "+f[2], &s.X, &s.Y); err != nil {
		return err
	}
	for _, v := range f[3:] {
		if n, err := strconv.Atoi(v); err == nil {
			s.N = n
		} else {
			s.Arg = v
		}
	}
	if strings.TrimSpace(right) != "" {
		if _, err := fmt.Sscan(right, &s.Area, &s.TX, &s.TY); err != nil {
			return err
		}
	}
	a.Secrets = append(a.Secrets, s)
	return nil
}

// WriteASCII is the reverse of ParseASCII.
func (l *Level) WriteASCII(w io.Writer) error {
	b := bufio.NewWriter(w)
	fmt.Fprintf(b, "name: %s\ntime: %d\n", l.Name, l.Time)
	if l.Start != 0 {
		fmt.Fprintf(b, "start: %d\n", l.Start)
	}
	for i, a := range l.Areas() {
		fmt.Fprintf(b, "\narea: %d\nbiome: %s\n", i, a.Biome)
		if a.Tileset != a.Biome {
			fmt.Fprintf(b, "tileset: %s\n", a.Tileset)
		}
		if a.Decor != "" {
			fmt.Fprintf(b, "decor: %s\n", a.Decor)
		}
		fmt.Fprintf(b, "music: %s\nat: %d %d\n", a.Music, a.StartX, a.StartY)
		if a.Water {
			fmt.Fprintln(b, "water: yes")
		}
		if a.Autowalk {
			fmt.Fprintln(b, "autowalk: yes")
		}
		if a.Mid != 0 {
			fmt.Fprintf(b, "mid: %d\n", a.Mid)
		}
		if a.Wind != 0 {
			fmt.Fprintf(b, "wind: %g\n", a.Wind)
		}
		fmt.Fprintln(b, "map:")
		for _, row := range a.Tiles {
			for _, t := range row {
				b.WriteByte(Defs[t].Char)
			}
			b.WriteByte('\n')
		}
		if len(a.Entities) > 0 {
			fmt.Fprintln(b, "entities:")
		}
		for _, e := range a.Entities {
			fmt.Fprintf(b, "%s %g %g", e.Type, e.X, e.Y)
			if e.Arg != "" {
				fmt.Fprintf(b, " %s", e.Arg)
			}
			if e.N != 0 {
				fmt.Fprintf(b, " %d", e.N)
			}
			b.WriteByte('\n')
		}
		if len(a.Secrets) > 0 {
			fmt.Fprintln(b, "secrets:")
		}
		for _, s := range a.Secrets {
			fmt.Fprintf(b, "%s %d %d", s.Type, s.X, s.Y)
			if s.Arg != "" {
				fmt.Fprintf(b, " %s", s.Arg)
			}
			if s.N != 0 {
				fmt.Fprintf(b, " %d", s.N)
			}
			fmt.Fprintf(b, " -> %d %d %d\n", s.Area, s.TX, s.TY)
		}
	}
	return b.Flush()
}
