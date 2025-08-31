package synth

import (
	"math"
	"strings"
)

// Hz returns the frequency of a note such as "c4", "f#5" or "bb3".
func Hz(note string) float64 {
	if note == "" || note[0] == 'r' {
		return 0
	}
	n := strings.IndexByte("c d ef g a b", note[0])
	i := 1
	switch note[i] {
	case '#':
		n, i = n+1, i+1
	case 'b':
		n, i = n-1, i+1
	}
	octave := int(note[i] - '0')
	return 440 * math.Pow(2, float64(n-9+12*(octave-4))/12)
}

// run turns note names into equally long tones.
func run(w Wave, dur, vol float64, notes string) []float64 {
	var ts []Tone
	for _, n := range strings.Fields(notes) {
		f := Hz(n)
		t := Tone{Wave: w, From: f, To: f, Dur: dur, Vol: vol, Hold: 0.5}
		if f == 0 {
			t.Vol = 0
		}
		ts = append(ts, t)
	}
	return Seq(ts...)
}

func slide(w Wave, from, to, dur, vol float64) Tone {
	return Tone{Wave: w, From: from, To: to, Dur: dur, Vol: vol, Hold: 0.3}
}

// SFX renders every sound effect by name.
func SFX() map[string][]float64 {
	hiss := func(from, to, dur, vol float64) []float64 {
		return Seq(slide(Noise, from, to, dur, vol))
	}
	return map[string][]float64{
		"jump":     Seq(slide(Pulse50, 300, 420, 0.05, 0.22), slide(Pulse50, 420, 880, 0.2, 0.22)),
		"bigjump":  Seq(slide(Pulse50, 220, 320, 0.05, 0.22), slide(Pulse50, 320, 660, 0.24, 0.22)),
		"coin":     Seq(slide(Pulse50, 988, 988, 0.07, 0.2), Tone{Pulse50, 1319, 1319, 0.42, 0.2, 0.1}),
		"stomp":    Layer(Seq(slide(Pulse25, 500, 120, 0.13, 0.3)), hiss(3000, 900, 0.1, 0.12)),
		"kick":     Seq(slide(Pulse25, 700, 300, 0.05, 0.25), slide(Pulse25, 900, 500, 0.06, 0.25)),
		"bump":     Seq(slide(Triangle, 180, 70, 0.12, 0.6)),
		"break":    Layer(hiss(6000, 900, 0.3, 0.3), Seq(slide(Triangle, 220, 60, 0.2, 0.4))),
		"appear":   run(Pulse50, 0.035, 0.17, "g4 b4 d5 g5 b5 ab4 c5 eb5 ab5 c6 bb4 d5 f5 bb5 d6"),
		"powerup":  run(Pulse50, 0.045, 0.2, "g4 c5 e5 g5 c6 e6 ab4 c5 eb5 ab5 c6 eb6 bb4 d5 f5 bb5 d6 f6"),
		"fireball": Seq(slide(Pulse25, 1200, 320, 0.09, 0.25)),
		"1up":      run(Pulse50, 0.11, 0.2, "e5 g5 e6 c6 d6 g6"),
		"death":    Layer(run(Pulse50, 0.13, 0.22, "b4 f5 r f5 f5 e5 d5 c5 g4 r e4 c4"), run(Triangle, 0.13, 0.4, "g3 g3 r g3 g3 a3 b3 c4 c3 r c3 c3")),
		"flag":     Seq(slide(Pulse25, 1500, 260, 0.95, 0.18)),
		"clear":    Layer(run(Pulse50, 0.12, 0.2, "g4 c5 e5 g5 c6 e6 g6 r e6 ab4 c5 eb5 ab5 c6 eb6 ab6 r eb6 bb4 d5 f5 bb5 d6 f6 bb6 bb6 bb6 c7"), run(Triangle, 0.36, 0.4, "c3 g3 c4 ab2 eb3 ab3 bb2 bb3 c4")),
		"castleclear": Layer(run(Pulse50, 0.1, 0.18, "c5 g4 e4 c5 g4 e4 c#5 g#4 f4 c#5 g#4 f4 d#5 a#4 g4 d#5 a#4 g4 f5 f5 f5 g5 g5 g5"),
			run(Triangle, 0.3, 0.4, "c3 c3 c#3 c#3 d#3 d#3 f3 g3")),
		"pipe":       Seq(slide(Pulse50, 420, 160, 0.09, 0.25), slide(Pulse50, 380, 140, 0.09, 0.25), slide(Pulse50, 340, 110, 0.12, 0.25)),
		"bowserfire": Layer(hiss(1400, 300, 0.6, 0.3), Seq(slide(Triangle, 90, 50, 0.6, 0.4))),
		"pause":      run(Pulse50, 0.06, 0.2, "e6 c6 e6 c6"),
		"hurry":      run(Pulse25, 0.08, 0.2, "e5 f5 f#5 r e5 f5 f#5 r e5 f5 f#5"),
		"tick":       Seq(slide(Pulse50, 1800, 1800, 0.025, 0.12)),
		"swim":       Seq(slide(Triangle, 260, 520, 0.09, 0.5)),
		"spring":     Seq(slide(Pulse25, 180, 900, 0.22, 0.24), slide(Pulse25, 900, 700, 0.1, 0.2)),
		"door":       Layer(hiss(900, 300, 0.25, 0.2), run(Pulse25, 0.08, 0.2, "c4 g4 c5")),
		"key":        run(Pulse25, 0.06, 0.2, "e6 a6 c#7 e7"),
		"shield":     Seq(slide(Pulse12, 1600, 500, 0.12, 0.3), slide(Pulse12, 900, 250, 0.16, 0.3)),
		"checkpoint": run(Pulse50, 0.08, 0.2, "c5 e5 g5 c6"),
		"bridge":     hiss(2400, 600, 0.12, 0.25),
		"bosshit":    Layer(Seq(slide(Pulse50, 200, 60, 0.25, 0.35)), hiss(2000, 400, 0.2, 0.2)),
		"cannon":     Layer(hiss(1800, 200, 0.25, 0.35), Seq(slide(Triangle, 140, 40, 0.2, 0.6))),
		"select":     Seq(slide(Pulse50, 880, 880, 0.05, 0.15)),
		"gameover":   Layer(run(Pulse50, 0.2, 0.2, "c5 r g4 r e4 a4 b4 a4 g#4 a#4 g#4 g4 f4 g4"), run(Triangle, 0.4, 0.4, "c3 g3 c3 f3 c#3 c#3 c3")),
	}
}
