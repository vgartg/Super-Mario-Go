package synth

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Song is a loop described compactly: a melody, one chord per bar and a drum
// pattern. Bass and accompaniment are worked out from the chords.
type Song struct {
	BPM    float64
	Bar    int    // sixteenths in a bar
	Lead   string // notes as "name/length", length in sixteenths
	Wave   Wave
	Chords string // chord names, "Am" or "C", one per bar
	Bass   string // one character per sixteenth: r root, f fifth, o octave, . rest
	Comp   string // 1 3 5 pick a chord tone, . rest
	Drums  string // k kick, s snare, h hat, . rest
	Low    bool   // accompaniment an octave lower
}

// Songs are the background tracks by name.
var Songs = map[string]Song{
	"overworld": {
		BPM: 152, Bar: 16, Wave: Pulse50,
		Lead: `c5/2 e5/2 g5/3 e5/1 a5/2 g5/2 e5/4   d5/2 f5/2 a5/3 f5/1 g5/2 f5/2 d5/4
		       c5/2 e5/2 g5/2 c6/4 b5/2 a5/2 g5/2   f5/2 e5/2 d5/2 g5/4 r/2 g4/2 b4/2
		       c5/2 e5/2 g5/3 e5/1 a5/2 g5/2 e5/4   d5/2 f5/2 a5/2 c6/4 a5/2 f5/2 a5/2
		       g5/3 e5/1 c5/2 e5/2 d5/3 f5/1 e5/2 d5/2   c5/4 r/2 g4/1 g4/1 c5/4 r/4
		       a5/2 r/1 a5/1 a5/2 g5/2 f5/2 g5/2 a5/4   g5/2 r/1 g5/1 g5/2 e5/2 c5/2 e5/2 g5/4
		       f5/2 r/1 f5/1 f5/2 e5/2 d5/2 e5/2 f5/4   e5/2 g5/2 c6/4 b5/2 g5/2 r/4
		       a5/2 r/1 a5/1 a5/2 g5/2 f5/2 g5/2 a5/4   g5/2 r/1 g5/1 g5/2 e5/2 c5/2 e5/2 g5/4
		       f5/2 a5/2 d6/4 c6/2 b5/2 a5/2 b5/2   c6/4 g5/2 e5/2 c5/4 r/4`,
		Chords: "C Dm C G C F G C F C Dm C F C G C",
		Bass:   "r..rf...r..rf.o.", Comp: "..5...3...5...3.", Drums: "k.h.s.hhk.h.s.h.",
	},
	"underground": {
		BPM: 108, Bar: 16, Wave: Pulse25,
		Lead: `a3/1 a4/1 r/1 e4/1 g4/2 e4/2 r/8   a3/1 a4/1 r/1 e4/1 c5/2 b4/2 r/8
		       d4/1 d5/1 r/1 a4/1 c5/2 a4/2 r/8   e4/1 e5/1 r/1 b4/1 g#4/2 b4/2 e4/4 r/4
		       a3/1 a4/1 r/1 e4/1 g4/2 e4/2 r/4 c5/2 b4/2   a4/2 g4/2 e4/2 d4/2 e4/4 r/4
		       f4/2 r/2 a4/2 r/2 c5/2 r/2 b4/2 a4/2   g#4/4 e4/4 r/8`,
		Chords: "Am Am Dm E Am Am F E",
		Bass:   "r...r...f.r.....", Comp: "................", Drums: "k.......h...k.h.",
	},
	"castle": {
		BPM: 138, Bar: 16, Wave: Pulse12,
		Lead: `d5/1 c#5/1 d5/1 eb5/1 d5/1 c#5/1 d5/1 r/1 a4/2 bb4/2 a4/4   d5/1 c#5/1 d5/1 eb5/1 f5/2 eb5/2 d5/4 r/4
		       g5/1 f#5/1 g5/1 ab5/1 g5/1 f#5/1 g5/1 r/1 d5/2 eb5/2 d5/4   c#5/2 e5/2 g5/2 bb5/2 a5/4 r/4
		       d5/1 c#5/1 d5/1 eb5/1 d5/1 c#5/1 d5/1 r/1 a4/2 bb4/2 a4/4   bb4/2 d5/2 f5/2 a5/2 g5/4 f5/4
		       eb5/2 d5/2 eb5/2 g5/2 f5/2 eb5/2 d5/2 c#5/2   d5/4 a4/4 d4/4 r/4`,
		Chords: "Dm Dm Gm A Dm Bb Eb Dm",
		Bass:   "r.r.r.r.f.f.r.r.", Comp: "1.3.5.3.1.3.5.3.", Drums: "k...s...k.k.s..h", Low: true,
	},
	"water": {
		BPM: 132, Bar: 12, Wave: Pulse25,
		Lead: `g5/6 e5/2 f5/2 g5/2   a5/8 g5/4   f5/6 d5/2 e5/2 f5/2   g5/8 r/4
		       e5/6 c5/2 d5/2 e5/2   f5/4 a5/4 c6/4   b5/4 g5/4 a5/2 b5/2   c6/8 r/4
		       a5/6 g5/2 f5/4   g5/6 f5/2 e5/4   f5/6 e5/2 d5/4   e5/8 r/4
		       a5/4 c6/4 a5/4   g5/4 e5/4 c5/4   d5/4 f5/4 b4/4   c5/8 r/4`,
		Chords: "C F G C C F G C F C G C F C G C",
		Bass:   "r...........", Comp: "....3...5...", Drums: "....h...h...",
	},
	"star": {
		BPM: 176, Bar: 16, Wave: Pulse50,
		Lead: `c5/1 r/1 c5/1 c5/1 r/1 d5/1 r/1 e5/1 g5/2 e5/2 c5/2 e5/2   d5/1 r/1 d5/1 d5/1 r/1 e5/1 r/1 f5/1 a5/2 f5/2 d5/2 f5/2
		       e5/1 r/1 e5/1 e5/1 r/1 f5/1 r/1 g5/1 c6/2 g5/2 e5/2 g5/2   f5/2 a5/2 g5/2 f5/2 e5/2 d5/2 g4/2 b4/2`,
		Chords: "C Dm C G",
		Bass:   "r.or.or.r.or.or.", Comp: "1351351313513513", Drums: "k.hhs.hhk.hhs.hh",
	},
	"wild": { // desert and forest
		BPM: 140, Bar: 16, Wave: Pulse25,
		Lead: `e5/3 f5/1 g#5/2 f5/2 e5/4 r/4   e5/2 d5/2 c5/2 b4/2 c5/2 d5/2 b4/4
		       a4/3 b4/1 c5/2 d5/2 e5/2 f5/2 e5/4   g#5/2 a5/2 b5/2 a5/2 g#5/4 r/4
		       a5/3 g#5/1 a5/2 b5/2 c6/4 a5/4   g5/3 f5/1 g5/2 a5/2 f5/4 d5/4
		       f5/2 e5/2 d5/2 c5/2 b4/2 c5/2 d5/2 g#4/2   a4/4 e5/2 e5/2 a4/4 r/4`,
		Chords: "E E Am E Am Dm E Am",
		Bass:   "r..r..f.r..r..o.", Comp: "..3.5.3...3.5.3.", Drums: "k..hs.h.kk.hs.h.",
	},
	"frost": { // snow and sky
		BPM: 126, Bar: 16, Wave: Pulse12,
		Lead: `b5/2 g5/2 d5/2 g5/2 b5/4 a5/2 g5/2   a5/2 f#5/2 d5/2 f#5/2 a5/6 r/2
		       g5/2 e5/2 b4/2 e5/2 g5/4 f#5/2 e5/2   f#5/2 d5/2 e5/2 f#5/2 g5/4 r/4
		       c6/2 b5/2 a5/2 g5/2 a5/4 e5/4   b5/2 a5/2 g5/2 d5/2 g5/4 d5/4
		       e5/2 g5/2 a5/2 c6/2 b5/2 a5/2 f#5/2 a5/2   g5/6 d5/2 g5/4 r/4`,
		Chords: "G D Em D C G D G",
		Bass:   "r.....f.o.....f.", Comp: "1.5.3.5.1.5.3.5.", Drums: "k...h...s...h.h.",
	},
	"boss": {
		BPM: 168, Bar: 16, Wave: Pulse25,
		Lead: `e4/1 e5/1 e4/1 e5/1 f5/2 e5/2 bb4/4 b4/4   e4/1 e5/1 e4/1 e5/1 g5/2 f#5/2 f5/2 e5/2 d#5/4
		       a4/1 a5/1 a4/1 a5/1 bb5/2 a5/2 e5/4 f5/4   b5/2 bb5/2 a5/2 g#5/2 g5/2 f#5/2 f5/2 d#5/2`,
		Chords: "Em Em Am B",
		Bass:   "rrorrrorrrorrror", Comp: "..3...5...3...5.", Drums: "k.ksk.ksk.kskkss", Low: true,
	},
	"title": {
		BPM: 120, Bar: 16, Wave: Pulse50,
		Lead: `g4/2 c5/2 e5/4 d5/2 c5/2 e5/4   f5/2 e5/2 d5/4 c5/2 d5/2 g4/4
		       a4/2 c5/2 f5/4 e5/2 d5/2 c5/4   b4/2 d5/2 g5/4 f5/2 e5/2 d5/4
		       g4/2 c5/2 e5/4 d5/2 c5/2 g5/4   a5/2 g5/2 f5/4 e5/2 d5/2 f5/4
		       e5/2 g5/2 e5/2 c5/2 d5/2 f5/2 d5/2 b4/2   c5/8 r/8`,
		Chords: "C G F G C F G C",
		Bass:   "r...f...o...f...", Comp: "..3.5.3...3.5.3.", Drums: "k...h...s...h...",
	},
}

func chord(name string) (root string, tones [3]float64) {
	minor := strings.HasSuffix(name, "m")
	root = strings.ToLower(strings.TrimSuffix(name, "m"))
	third := 4.0
	if minor {
		third = 3
	}
	base := Hz(root + "4")
	for i, semis := range []float64{0, third, 7} {
		tones[i] = base * math.Pow(2, semis/12)
	}
	return root, tones
}

// Check reports a melody that does not fit its chords.
func (s Song) Check() error {
	total := 0
	for _, n := range strings.Fields(s.Lead) {
		_, l, ok := strings.Cut(n, "/")
		v, err := strconv.Atoi(l)
		if !ok || err != nil {
			return fmt.Errorf("bad note %q", n)
		}
		total += v
	}
	if want := len(strings.Fields(s.Chords)) * s.Bar; total != want {
		return fmt.Errorf("melody lasts %d sixteenths, chords %d", total, want)
	}
	for _, p := range []string{s.Bass, s.Comp, s.Drums} {
		if len(p) != s.Bar {
			return fmt.Errorf("pattern %q is not one bar long", p)
		}
	}
	return nil
}

// Render plays the song once. Speed above 1 is faster.
func (s Song) Render(speed float64) []float64 {
	step := 60 / (s.BPM * speed) / 4
	chords := strings.Fields(s.Chords)
	buf := make([]float64, int(float64(len(chords)*s.Bar)*step*Rate))
	at := func(i int) int { return int(float64(i) * step * Rate) }
	pos := 0
	for _, n := range strings.Fields(s.Lead) {
		name, l, _ := strings.Cut(n, "/")
		length, _ := strconv.Atoi(l)
		if f := Hz(name); f > 0 {
			Mix(buf, at(pos), Tone{s.Wave, f, f, float64(length) * step * 0.92, 0.16, 0.35})
		}
		pos += length
	}
	for bar, name := range chords {
		root, tones := chord(name)
		for i := range s.Bar {
			p := bar*s.Bar + i
			low := Hz(root + "2")
			switch s.Bass[i] {
			case 'r':
				Mix(buf, at(p), Tone{Triangle, low, low, step * 1.8, 0.34, 0.6})
			case 'f':
				Mix(buf, at(p), Tone{Triangle, low * 1.4983, low * 1.4983, step * 1.8, 0.34, 0.6})
			case 'o':
				Mix(buf, at(p), Tone{Triangle, low * 2, low * 2, step * 1.8, 0.34, 0.6})
			}
			if t := strings.IndexByte("135", s.Comp[i]); t >= 0 {
				f := tones[t]
				if s.Low {
					f /= 2
				}
				Mix(buf, at(p), Tone{Pulse25, f, f, step * 1.3, 0.07, 0.2})
			}
			switch s.Drums[i] {
			case 'k':
				Mix(buf, at(p), Tone{Triangle, 160, 45, 0.09, 0.45, 0.2})
			case 's':
				Mix(buf, at(p), Tone{Noise, 7000, 3000, 0.09, 0.13, 0.1})
			case 'h':
				Mix(buf, at(p), Tone{Noise, 16000, 14000, 0.03, 0.07, 0.1})
			}
		}
	}
	for i := range buf {
		buf[i] *= 0.8 // headroom for effects on top
	}
	return buf
}
