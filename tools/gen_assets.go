// Command gen_assets renders every sprite sheet and sound effect used by the game.
//
//	go run ./tools
//
// Sprites are described as plain text in tools/art, one letter per NES colour.
// Bigger pieces of scenery (hills, clouds, castles, the logo) are drawn by code.
package main

import (
	"bufio"
	"embed"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"mario/internal/audio/synth"
)

//go:embed art/*.txt
var art embed.FS

const outDir = "internal/assets/data"

func hex(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

// nes maps the letters used in the art files to NES colours.
var nes = map[byte]color.RGBA{
	'K': hex(0x000000), 'W': hex(0xFCFCFC), 'L': hex(0xBCBCBC), 'D': hex(0x7C7C7C),
	'U': hex(0x0078F8), 'C': hex(0x3CBCFC), 'V': hex(0xB8B8F8), 'v': hex(0x6888FC),
	'R': hex(0xF83800), 'P': hex(0xF87858), 'S': hex(0xFCA044), 'Y': hex(0xF8D878),
	'G': hex(0x00A800), 'g': hex(0x58D854), 'l': hex(0xB8F818), 'O': hex(0xF8B800),
	'H': hex(0x503000), 'B': hex(0xA04000),
}

// pic is a sprite made of palette letters, '.' being transparent.
type pic struct {
	w, h int
	p    []byte
}

func newPic(w, h int) *pic {
	p := &pic{w, h, make([]byte, w*h)}
	for i := range p.p {
		p.p[i] = '.'
	}
	return p
}

func (p *pic) at(x, y int) byte {
	if x < 0 || y < 0 || x >= p.w || y >= p.h {
		return '.'
	}
	return p.p[y*p.w+x]
}

func (p *pic) set(x, y int, c byte) {
	if x >= 0 && y >= 0 && x < p.w && y < p.h {
		p.p[y*p.w+x] = c
	}
}

func (p *pic) blit(o *pic, dx, dy int) {
	for y := 0; y < o.h; y++ {
		for x := 0; x < o.w; x++ {
			if c := o.at(x, y); c != '.' {
				p.set(dx+x, dy+y, c)
			}
		}
	}
}

func (p *pic) remap(f func(x, y int) byte) *pic {
	n := newPic(p.w, p.h)
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; x++ {
			n.set(x, y, f(x, y))
		}
	}
	return n
}

func (p *pic) recolor(spec string) *pic {
	m := map[byte]byte{}
	for _, s := range strings.Split(spec, ",") {
		if len(s) == 3 {
			m[s[0]] = s[2]
		}
	}
	return p.remap(func(x, y int) byte {
		c := p.at(x, y)
		if n, ok := m[c]; ok {
			return n
		}
		return c
	})
}

type book map[string]*pic

func (b book) must(name string) *pic {
	p, ok := b[name]
	if !ok {
		log.Fatalf("no sprite %q", name)
	}
	return p
}

// parse reads one art file. "@name [mirror] [wN]" starts a sprite, "=op" lines
// derive sprites from the ones already read.
func (b book) parse(file string) {
	f, err := art.Open("art/" + file)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	var name string
	var rows []string
	width, mirror := 16, false
	flush := func() {
		if name == "" {
			return
		}
		w := width
		for _, r := range rows {
			if mirror && len(r) > w/2 || len(r) > w && width == 8 {
				log.Fatalf("%s: row %q too wide", name, r)
			}
			w = max(w, len(r))
		}
		if w > 16 && w <= 24 {
			w = 24
		} else if w > 24 {
			w = 32
		}
		p := newPic(w, len(rows))
		for y, r := range rows {
			for x := range r {
				if r[x] != '.' && nes[r[x]].A == 0 {
					log.Fatalf("%s: bad colour %q", name, r[x])
				}
				p.set(x, y, r[x])
				if mirror {
					p.set(w-1-x, y, r[x])
				}
			}
		}
		b[name] = p
		name, rows = "", nil
	}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		ln := strings.TrimRight(sc.Text(), " ")
		switch {
		case ln == "" || ln[0] == '#':
			flush()
		case ln[0] == '@':
			flush()
			fs := strings.Fields(ln[1:])
			name, width, mirror = fs[0], 16, false
			for _, o := range fs[1:] {
				if o == "mirror" {
					mirror = true
				} else if o == "w8" {
					width = 8
				}
			}
		case ln[0] == '=':
			flush()
			b.derive(strings.Fields(ln[1:]))
		default:
			rows = append(rows, ln)
		}
	}
	flush()
}

func (b book) derive(f []string) {
	src := b.must(f[2])
	switch f[0] {
	case "stack":
		h, w := 0, 0
		for _, n := range f[2:] {
			h += b.must(n).h
			w = max(w, b.must(n).w)
		}
		p := newPic(w, h)
		y := 0
		for _, n := range f[2:] {
			p.blit(b[n], 0, y)
			y += b[n].h
		}
		b[f[1]] = p
	case "flip":
		b[f[1]] = src.remap(func(x, y int) byte { return src.at(src.w-1-x, y) })
	case "rot":
		b[f[1]] = src.remap(func(x, y int) byte { return src.at(y, src.w-1-x) })
	case "recolor":
		b[f[1]] = src.recolor(f[3])
	default:
		log.Fatalf("unknown op %q", f[0])
	}
}

// variants adds the palette swaps that share their shapes with another sprite.
func (b book) variants() {
	swap := func(prefix, to, spec string) {
		for n, p := range b {
			if strings.HasPrefix(n, prefix) {
				b[to+strings.TrimPrefix(n, prefix)] = p.recolor(spec)
			}
		}
	}
	const (
		starA = "R>G,U>W,H>B"
		starB = "R>K,U>R,H>K"
		starC = "R>S,U>v,H>R"
	)
	swap("mario/small/", "mario/fsmall/", "R>W,U>R")
	swap("mario/big/", "mario/fire/", "R>W,U>R")
	for _, s := range []string{"small", "big"} {
		swap("mario/"+s+"/", "mario/"+s+"_star1/", starA)
		swap("mario/"+s+"/", "mario/"+s+"_star2/", starB)
		swap("mario/"+s+"/", "mario/"+s+"_star3/", starC)
	}
	swap("koopa/", "koopa_red/", "G>R,g>P")
	swap("koopa/", "koopa_blue/", "G>U,g>C")
	swap("koopa/", "koopa_ice/", "G>U,g>W")
	swap("goomba/", "goomba_blue/", "B>U,Y>C")
	swap("goomba/", "goomba_gray/", "B>D,Y>L")
	swap("goomba/", "goomba_fire/", "B>R,Y>O,K>H")
	swap("hammerbro/", "hammerbro_blue/", "G>U,g>C")
	swap("buzzy/", "buzzy_gray/", "v>D,V>L")
	swap("buzzy/", "buzzy_dark/", "v>K,V>D") // the blue one is lost against the sky
	swap("piranha/", "piranha_blue/", "G>U,g>C")
	swap("cheep/", "cheep_gray/", "R>D")
	swap("bowser/", "bowser_dark/", "G>D,g>L,S>P")
	swap("bowser/", "bowser_ice/", "G>U,g>C,S>V")
	b["bullet_dark"] = b.must("bullet").recolor("K>D")
	for i := 1; i <= 4; i++ {
		if i == 1 {
			b["hammer1"] = b.must("hammer").recolor("K>D")
			continue
		}
		b.derive([]string{"rot", fmt.Sprintf("hammer%d", i), fmt.Sprintf("hammer%d", i-1)})
	}
	delete(b, "hammer")
}

// ---- tiles ----

type tileset struct {
	name string
	base string            // recolour for the whole base set
	per  map[string]string // overrides for single tiles
}

var tilesets = []tileset{
	{"overworld", "", nil},
	{"night", "", map[string]string{"cannon_top": "K>D,L>W", "cannon_base": "K>D,L>W"}},
	{"underground", "B>U,P>C,H>U", map[string]string{"used": "B>U", "q1": "", "q2": "", "q3": "", "coral": "", "castlebridge": ""}},
	{"castle", "B>D,P>L", map[string]string{"q1": "", "q2": "", "q3": "", "used": "B>D", "castlebridge": "", "ground": "B>D,P>W"}},
	{"underwater", "", map[string]string{"ground": "B>G,P>l", "brick1": "B>G,P>l", "brick2": "B>G,P>l", "hard": "B>G,P>l"}},
	{"snow", "", map[string]string{"brick1": "B>v,P>W", "brick2": "B>v,P>W", "hard": "B>v,P>W", "treetop_l": "g>W,G>V,K>v", "treetop_m": "g>W,G>V,K>v", "treetop_r": "g>W,G>V,K>v", "pipe": "G>v,g>W"}},
	{"gray", "B>D,P>L,H>D", map[string]string{"q1": "", "q2": "", "q3": "", "used": "B>D", "treetop_l": "g>L,G>D", "treetop_m": "g>L,G>D", "treetop_r": "g>L,G>D", "coral": "", "castlebridge": ""}},
	{"mushroom", "", map[string]string{"treetop_l": "g>O,G>R", "treetop_m": "g>O,G>R", "treetop_r": "g>O,G>R"}},
	{"desert", "", map[string]string{"brick1": "B>S,P>Y,K>B", "brick2": "B>S,P>Y,K>B", "hard": "B>S,P>Y,K>B", "treetop_l": "g>Y,G>S,K>B", "treetop_m": "g>Y,G>S,K>B", "treetop_r": "g>Y,G>S,K>B"}},
	{"forest", "", map[string]string{"brick1": "B>H,P>g,K>K", "brick2": "B>H,P>g", "hard": "B>H,P>B"}},
	{"cave", "", map[string]string{"brick1": "B>D,P>V,K>K", "brick2": "B>D,P>V", "hard": "B>D,P>V", "treetop_l": "g>V,G>D", "treetop_m": "g>V,G>D", "treetop_r": "g>V,G>D"}},
	{"sky", "", map[string]string{"brick1": "B>v,P>W,K>U", "brick2": "B>v,P>W,K>U", "hard": "B>V,P>W,K>v", "pipe": "G>O,g>Y"}},
}

func (b book) tiles() {
	base := map[string]*pic{}
	for n, p := range b {
		if strings.HasPrefix(n, "base/") {
			base[strings.TrimPrefix(n, "base/")] = p
		}
	}
	for _, n := range []string{"pipe_bl", "pipe_br"} {
		src := base[n]
		full := newPic(16, 16)
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				full.set(x, y, src.at(x, y%src.h))
			}
		}
		base[n] = full
	}
	// Sideways pipes are the upright ones turned over.
	turn := func(to, from string) {
		s := base[from]
		base[to] = s.remap(func(x, y int) byte { return s.at(y, x) })
	}
	turn("hpipe_tl", "pipe_tl")
	turn("hpipe_bl", "pipe_tr")
	turn("hpipe_tr", "pipe_bl")
	turn("hpipe_br", "pipe_br")
	for i := range 2 {
		fill := newPic(16, 16)
		for j := range fill.p {
			fill.p[j] = []byte("CR")[i]
		}
		base[[]string{"water", "lava"}[i]] = fill
	}
	for i := 1; i <= 2; i++ {
		s := base[fmt.Sprintf("lavatop%d", i)]
		full := newPic(16, 16)
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				c := s.at(x, y)
				if y >= s.h {
					c = 'R'
					if (x*7+y*3)%23 == 0 {
						c = 'S'
					}
				}
				full.set(x, y, c)
			}
		}
		base[fmt.Sprintf("lavatop%d", i)] = full
		base[fmt.Sprintf("watertop%d", i)] = full.recolor("R>C,S>W")
	}
	for _, ts := range tilesets {
		for n, p := range base {
			spec := ts.base
			key := n
			if strings.Contains(n, "pipe") {
				key = "pipe"
				spec = ""
			}
			if s, ok := ts.per[key]; ok {
				spec = s
			}
			if strings.HasPrefix(n, "lava") || strings.HasPrefix(n, "water") || n == "ice" || n == "spike" {
				spec = ""
			}
			b["tile/"+ts.name+"/"+n] = p.recolor(spec)
		}
		top, fill := groundPair(ts.name, b)
		b["tile/"+ts.name+"/ground_top"] = top
		b["tile/"+ts.name+"/ground"] = fill
	}
	for n := range b {
		if strings.HasPrefix(n, "base/") || strings.HasPrefix(n, "part/") {
			delete(b, n)
		}
	}
}

// noise is a tiny deterministic hash, so sheets are identical on every run.
func noise(x, y, seed int) int {
	h := uint32(x*374761393 + y*668265263 + seed*982451653)
	h = (h ^ h>>13) * 1274126177
	return int((h ^ h>>16) & 0xffff)
}

func groundPair(set string, b book) (top, fill *pic) {
	make2 := func(body, dark, light byte, density int, cap func(p *pic)) (*pic, *pic) {
		f := newPic(16, 16)
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				c := body
				if n := noise(x/2, y/2, len(set)); n%density == 0 {
					c = dark
				} else if n%density == 1 {
					c = light
				}
				f.set(x, y, c)
			}
		}
		t := newPic(16, 16)
		t.blit(f, 0, 0)
		cap(t)
		return t, f
	}
	edge := []int{4, 5, 5, 4, 3, 3, 4, 6, 6, 5, 4, 4, 3, 4, 5, 5}
	capped := func(main, shade, line byte) func(p *pic) {
		return func(p *pic) {
			for x := 0; x < 16; x++ {
				for y := 0; y <= edge[x]; y++ {
					c := main
					if y >= edge[x]-1 {
						c = shade
					}
					if y == 0 {
						c = line
					}
					p.set(x, y, c)
				}
				p.set(x, edge[x]+1, 'K')
			}
		}
	}
	switch set {
	case "desert":
		return make2('Y', 'S', 'W', 11, func(p *pic) {
			for x := 0; x < 16; x++ {
				p.set(x, 0, 'B')
				p.set(x, 1, 'W')
				p.set(x, 4+edge[(x*2)%16]/3, 'S')
				p.set(x, 9+edge[(x+5)%16]/3, 'S')
			}
		})
	case "snow":
		return make2('v', 'U', 'V', 9, capped('W', 'V', 'W'))
	case "forest":
		return make2('B', 'H', 'S', 9, capped('g', 'G', 'l'))
	case "cave":
		return make2('D', 'K', 'L', 9, func(p *pic) {
			for x := 0; x < 16; x++ {
				p.set(x, 0, 'V')
				if x%5 != 3 {
					p.set(x, 1, 'L')
				}
			}
		})
	case "sky":
		return b["tile/sky/cloud"], b["tile/sky/cloud"].remap(func(x, y int) byte {
			if noise(x/3, y/2, 4)%9 == 0 {
				return 'V'
			}
			return 'W'
		})
	}
	g := b["tile/"+set+"/ground"]
	return g, g
}

// ---- scenery ----

type circle struct{ x, y, r float64 }

// blob fills a union of circles, outlines it and shades the lower rim.
func blob(w, h int, cs []circle, fill, shade, line byte) *pic {
	in := func(x, y int, grow float64) bool {
		if y >= h {
			return true
		}
		for _, c := range cs {
			if math.Hypot(float64(x)+.5-c.x, float64(y)+.5-c.y) <= c.r+grow {
				return true
			}
		}
		return false
	}
	p := newPic(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			switch {
			case in(x, y, -1):
				p.set(x, y, fill)
				lit := false
				for _, c := range cs {
					if math.Hypot(float64(x)+.5-c.x+1.5, float64(y)+.5-c.y+2.5) <= c.r-2 {
						lit = true
					}
				}
				if !lit {
					p.set(x, y, shade)
				}
			case in(x, y, 0):
				p.set(x, y, line)
			}
		}
	}
	return p
}

func puffs(n int, flat bool) []circle {
	w := float64(16 + 16*n)
	cs := []circle{{9, 17, 7.5}, {w - 9, 17, 7.5}}
	for i := 0; i < n; i++ {
		cs = append(cs, circle{16 + float64(i)*16, 11, 9}, circle{23 + float64(i)*16, 15, 8})
	}
	if flat {
		for i := range cs {
			cs[i].y -= 2
		}
	}
	return cs
}

func hill(w, h int, fill, spot, line byte) *pic {
	p := newPic(w, h)
	for y := 0; y < h; y++ {
		half := float64(y) + 1
		if y < 6 {
			half = math.Sqrt(float64(36-(6-y)*(6-y))) + 1
		}
		half = math.Min(half+2, float64(w)/2)
		for x := 0; x < w; x++ {
			d := math.Abs(float64(x) + .5 - float64(w)/2)
			if d < half-1 {
				p.set(x, y, fill)
			} else if d < half {
				p.set(x, y, line)
			}
		}
	}
	for i := 0; i < w/16; i++ {
		cx := w/2 - 8 + (i*37)%(w/3+1) - w/8
		cy := 8 + i*h/(w/16+1)
		for y := 0; y < 7; y++ {
			for x := 0; x < 3; x++ {
				if p.at(cx+x, cy+y) == fill && !(x != 1 && (y == 0 || y == 6)) {
					p.set(cx+x, cy+y, spot)
				}
			}
		}
	}
	return p
}

func pine(h int, leaf, light, line byte) *pic {
	p := newPic(32, h)
	for y := 0; y < h-10; y++ {
		half := float64(y%14)*0.75 + float64(y)*0.12 + 1
		for x := 0; x < 32; x++ {
			d := math.Abs(float64(x) + .5 - 16)
			if d < half-1 {
				c := leaf
				if x < 15 && (y%14) < 6 {
					c = light
				}
				p.set(x, y, c)
			} else if d < half || y%14 == 13 && d < half {
				p.set(x, y, line)
			}
		}
	}
	for y := h - 10; y < h; y++ {
		for x := 13; x < 19; x++ {
			c := byte('B')
			if x == 13 || x == 18 {
				c = 'H'
			}
			p.set(x, y, c)
		}
	}
	return p
}

func roundTree(h int, leaf, light, line byte) *pic {
	p := newPic(48, h)
	for y := h / 2; y < h; y++ {
		for x := 20; x < 28; x++ {
			c := byte('B')
			if x < 22 {
				c = 'S'
			} else if x > 25 {
				c = 'H'
			}
			p.set(x, y, c)
		}
	}
	p.blit(blob(48, h, []circle{{24, 14, 13}, {12, 24, 11}, {36, 24, 11}, {24, 27, 12}}, leaf, light, line).
		crop(h*2/3), 0, 0)
	return p
}

// crop drops everything below the given row.
func (p *pic) crop(h int) *pic {
	return p.remap(func(x, y int) byte {
		if y >= h {
			return '.'
		}
		return p.at(x, y)
	})
}

func castle(brick *pic, big bool) *pic {
	w, h := 80, 80
	if big {
		w, h = 144, 176
	}
	p := newPic(w, h)
	fill := func(x0, y0, x1, y1 int) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				p.set(x, y, brick.at(x%16, y%16))
			}
		}
	}
	crown := func(x0, x1, y int) {
		for x := x0; x < x1; x++ {
			if (x-x0)%16 < 10 {
				for k := 0; k < 8; k++ {
					p.set(x, y+k, brick.at(x%16, k))
				}
			}
			p.set(x, y+8, 'K')
			for k := 9; k < 16; k++ {
				p.set(x, y+k, 'P')
			}
			p.set(x, y+15, 'K')
		}
	}
	hole := func(x0, y0, x1, y1 int) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if y == y0 && (x < x0+4 || x >= x1-4) || y < y0+3 && (x < x0+2 || x >= x1-2) {
					continue
				}
				p.set(x, y, 'K')
			}
		}
	}
	ox := 0
	if big {
		fill(0, 104, w, h)
		crown(0, w, 88)
		for i := 0; i < 4; i++ {
			hole(14+i*32, 116, 24+i*32, 134)
		}
		hole(60, 138, 84, 176)
		fill(24, 48, 120, 90)
		crown(24, 120, 40)
		hole(44, 60, 54, 80)
		hole(90, 60, 100, 80)
		fill(48, 16, 96, 44)
		crown(48, 96, 0)
		hole(67, 22, 77, 40)
		return p
	}
	fill(ox, 40, ox+80, 80)
	crown(ox, ox+80, 32)
	fill(ox+16, 10, ox+64, 34)
	crown(ox+16, ox+64, 0)
	hole(ox+30, 50, ox+50, 80)
	hole(ox+22, 18, ox+30, 32)
	hole(ox+50, 18, ox+58, 32)
	return p
}

func (b book) scenery() {
	for n := 1; n <= 3; n++ {
		w := 16 + 16*n
		c := newPic(w, 26)
		c.blit(blob(w, 26, puffs(n, false), 'W', 'C', 'K').closeRim(), 0, 0)
		b[fmt.Sprintf("bg/cloud%d", n)] = c
		bush := blob(w, 16, puffs(n, true), 'l', 'G', 'K')
		b[fmt.Sprintf("bg/bush%d", n)] = bush
		b[fmt.Sprintf("bg/bush_white%d", n)] = bush.recolor("l>W,G>V")
		b[fmt.Sprintf("bg/bush_dark%d", n)] = bush.recolor("l>G,G>H")
	}
	big, small := hill(80, 35, 'G', 'H', 'K'), hill(48, 19, 'G', 'H', 'K')
	for suffix, spec := range map[string]string{"": "", "_white": "G>W,H>V", "_sand": "G>S,H>B", "_gray": "G>D,H>K", "_dark": "G>H,H>K"} {
		b["bg/hill_big"+suffix] = big.recolor(spec)
		b["bg/hill_small"+suffix] = small.recolor(spec)
	}
	b["bg/pine_big"] = pine(48, 'G', 'g', 'K')
	b["bg/pine_small"] = pine(32, 'G', 'g', 'K')
	b["bg/pine_big_white"] = pine(48, 'V', 'W', 'v')
	b["bg/pine_small_white"] = pine(32, 'V', 'W', 'v')
	b["bg/tree"] = roundTree(56, 'g', 'G', 'K')
	cactus := newPic(16, 40)
	top := b["tile/desert/cactus_top"]
	cactus.blit(top, 0, 0)
	for y := 16; y < 40; y++ {
		for x := 0; x < 16; x++ {
			cactus.set(x, y, top.at(x, 13+y%3))
		}
	}
	b["bg/cactus"] = cactus
	pyr := newPic(96, 48)
	for y := 0; y < 48; y++ {
		for x := 48 - y; x < 48+y; x++ {
			c := byte('S')
			if x > 48+y/3 {
				c = 'B'
			}
			if y%8 == 0 || (x+(y/8%2)*8)%16 == 0 {
				c = 'B'
				if x > 48+y/3 {
					c = 'H'
				}
			}
			pyr.set(x, y, c)
		}
	}
	b["bg/pyramid"] = pyr
	stal := newPic(16, 40)
	for y := 0; y < 40; y++ {
		half := (40 - y) / 5
		for x := 8 - half; x < 8+half; x++ {
			c := byte('D')
			if x < 7 {
				c = 'L'
			}
			if x == 7+half {
				c = 'K'
			}
			stal.set(x, y, c)
		}
	}
	b["bg/stalactite"] = stal
	fence := newPic(16, 16)
	for y := 2; y < 16; y++ {
		for _, x0 := range []int{1, 9} {
			for x := x0; x < x0+5; x++ {
				if y > 3 || x > x0 && x < x0+4 {
					fence.set(x, y, 'S')
				}
			}
			fence.set(x0+5, y, 'B')
		}
	}
	for x := 0; x < 16; x++ {
		for _, y := range []int{6, 11} {
			fence.set(x, y, 'S')
			fence.set(x, y+1, 'B')
		}
	}
	b["bg/fence"] = fence
	b["bg/fence_white"] = fence.recolor("S>W,B>V")
	for _, ts := range []string{"overworld", "night", "snow", "desert", "forest", "cave", "sky", "castle", "gray", "mushroom"} {
		br := b["tile/"+ts+"/brick2"]
		c, d := castle(br, false), castle(br, true)
		if ts != "overworld" && ts != "night" {
			c, d = c.recolor("P>W"), d.recolor("P>W")
		}
		b["bg/castle_"+ts] = c
		b["bg/bigcastle_"+ts] = d
	}
	b["ui/logo"] = logo()
}

// closeRim turns the lower edge of a cloud into an outline.
func (p *pic) closeRim() *pic {
	return p.remap(func(x, y int) byte {
		c := p.at(x, y)
		if y == p.h-1 && c != '.' && c != 'K' {
			return 'K'
		}
		return c
	})
}

// ---- font ----

const glyphs = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-!?.,:'x*()/+<>%=_#"

// Classic 5x7 columns, lowest bit on top.
var glyphCols = strings.Fields(`
7C1211127C 7F49494936 3E41414122 7F4141413E 7F49494941 7F09090901 3E41415173 7F0808087F
00417F4100 204041403F 7F08142241 7F40404040 7F020C027F 7F0408107F 3E4141413E 7F09090906
3E4151215E 7F09192946 2649494932 01017F0101 3F4040403F 1F2040201F 3F4038403F 6314081463
0304780403 6151494543
3E4141413E 00427F4000 4261514946 2141454B31 1814127F10 2745454539 3C4A494930 0171090503
3649494936 064949291E
0808080808 00005F0000 0201590906 0060600000 0050300000 0036360000 0004030000 0028102800
2A1C7F1C2A 001C224100 0041221C00 2010080402 08083E0808 0814224100 0041221408 2313086462
1414141414 4040404040 147F147F14`)

// Letters that turn to mush when the narrow columns are doubled.
var wideGlyphs = map[byte][]string{
	'M': {"WW...WW", "WWW.WWW", "WWWWWWW", "WWWWWWW", "WW.W.WW", "WW...WW", "WW...WW"},
	'N': {"WW...WW", "WWW..WW", "WWWW.WW", "WWWWWWW", "WW.WWWW", "WW..WWW", "WW...WW"},
	'W': {"WW...WW", "WW...WW", "WW.W.WW", "WWWWWWW", "WWWWWWW", "WWW.WWW", "WW...WW"},
}

func glyph(i int) *pic {
	p := newPic(8, 8)
	if rows, ok := wideGlyphs[glyphs[i]]; ok {
		for y, r := range rows {
			for x := range r {
				p.set(x, y, r[x])
			}
		}
		return p
	}
	for x := 0; x < 5; x++ {
		var v int
		fmt.Sscanf(glyphCols[i][x*2:x*2+2], "%x", &v)
		for y := 0; y < 7; y++ {
			if v>>y&1 == 1 {
				p.set(x+1, y, 'W')
				p.set(x+2, y, 'W')
			}
		}
	}
	return p
}

func (b book) font() {
	for i := range glyphs {
		b["font/"+string(glyphs[i])] = glyph(i)
	}
	// Tiny digits for score popups.
	for _, c := range "0123456789UP" {
		g := glyph(strings.IndexRune(glyphs, c))
		b["font/small"+string(c)] = g.remap(func(x, y int) byte {
			if x < 1 || x > 5 {
				return '.'
			}
			return g.at(x, y)
		})
	}
}

func logo() *pic {
	p := newPic(192, 80)
	for y := 0; y < 80; y++ {
		for x := 0; x < 192; x++ {
			c := byte('B')
			switch {
			case x < 2 || y < 2:
				c = 'P'
			case x > 189 || y > 77:
				c = 'K'
			}
			p.set(x, y, c)
		}
	}
	for _, x := range []int{5, 184} {
		for _, y := range []int{5, 72} {
			for i := 0; i < 9; i++ {
				p.set(x+i%3, y+i/3, 'P')
			}
			p.set(x+2, y+2, 'K')
		}
	}
	word := func(s string, x, y, scale int, c byte) {
		for _, r := range s {
			g := glyph(strings.IndexRune(glyphs, r))
			for pass := 0; pass < 2; pass++ {
				for i := 0; i < 8*scale; i++ {
					for j := 0; j < 8*scale; j++ {
						if g.at(i/scale, j/scale) == '.' {
							continue
						}
						if pass == 0 {
							p.set(x+i+2, y+j+2, 'K')
						} else {
							p.set(x+i, y+j, c)
						}
					}
				}
			}
			x += 7 * scale
		}
	}
	word("SUPER", 12, 7, 4, 'Y')
	word("MARIO", 12, 44, 4, 'Y')
	word("GO", 158, 28, 2, 'O')
	return p
}

// ---- packing ----

// Frame says where a sprite lives.
type frame struct {
	Sheet string `json:"s"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	W     int    `json:"w"`
	H     int    `json:"h"`
}

func sheetOf(name string) string {
	switch p, _, _ := strings.Cut(name, "/"); p {
	case "mario", "bg", "font", "tile":
		return p
	case "item", "coin", "fx", "obj", "npc", "ui", "flame":
		return "items"
	}
	return "enemies"
}

func (b book) write() error {
	names := make([]string, 0, len(b))
	for n := range b {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		if h, k := b[names[i]].h, b[names[j]].h; h != k {
			return h > k
		}
		return names[i] < names[j]
	})
	const width = 512
	type cur struct{ x, y, row int }
	pos := map[string]*cur{}
	atlas := map[string]frame{}
	for _, n := range names {
		p, s := b[n], sheetOf(n)
		c := pos[s]
		if c == nil {
			c = &cur{}
			pos[s] = c
		}
		if c.x+p.w > width {
			c.x, c.y, c.row = 0, c.y+c.row, 0
		}
		atlas[n] = frame{s, c.x, c.y, p.w, p.h}
		c.x += p.w + 1
		c.row = max(c.row, p.h+1)
	}
	for s, c := range pos {
		img := image.NewRGBA(image.Rect(0, 0, width, c.y+c.row))
		for n, f := range atlas {
			if f.Sheet != s {
				continue
			}
			for y := 0; y < f.H; y++ {
				for x := 0; x < f.W; x++ {
					if c := b[n].at(x, y); c != '.' {
						img.SetRGBA(f.X+x, f.Y+y, nes[c])
					}
				}
			}
		}
		if err := writeFile(s+".png", func(f *os.File) error { return png.Encode(f, img) }); err != nil {
			return err
		}
	}
	fmt.Printf("%d sprites in %d sheets\n", len(atlas), len(pos))
	return writeFile("atlas.json", func(f *os.File) error { return json.NewEncoder(f).Encode(atlas) })
}

func writeFile(name string, fn func(*os.File) error) error {
	f, err := os.Create(filepath.Join(outDir, name))
	if err != nil {
		return err
	}
	if err := fn(f); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func main() {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}
	b := book{}
	for _, f := range []string{"mario.txt", "enemies.txt", "items.txt", "tiles.txt"} {
		b.parse(f)
	}
	b.variants()
	b.tiles()
	b.scenery()
	b.font()
	if err := b.write(); err != nil {
		log.Fatal(err)
	}
	if err := sounds(); err != nil {
		log.Fatal(err)
	}
}

// sounds writes the effects as WAV files. Music is rendered at start-up, it
// would take megabytes otherwise.
func sounds() error {
	if err := os.MkdirAll(filepath.Join(outDir, "sfx"), 0o755); err != nil {
		return err
	}
	all := synth.SFX()
	for name, buf := range all {
		err := writeFile("sfx/"+name+".wav", func(f *os.File) error {
			_, err := f.Write(synth.WAV(buf))
			return err
		})
		if err != nil {
			return err
		}
	}
	fmt.Printf("%d sounds\n", len(all))
	return nil
}
