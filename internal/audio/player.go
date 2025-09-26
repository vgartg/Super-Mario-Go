// Package audio plays sound effects and looping music.
package audio

import (
	"bytes"
	"io"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"

	"mario/internal/audio/synth"
)

type trackKey struct {
	name string
	fast bool
}

// Player owns the audio device. A nil *Player is silent, so the game keeps
// working on machines without sound.
type Player struct {
	ctx      *audio.Context
	sfx      map[string][]byte
	SFXVol   float64
	MusicVol float64

	current trackKey
	music   *audio.Player
	paused  bool

	mu     sync.Mutex
	tracks map[trackKey][]byte
}

// New decodes the effects and starts rendering music in the background.
func New(files map[string][]byte) (*Player, error) {
	p := &Player{
		ctx:    audio.NewContext(synth.Rate),
		sfx:    make(map[string][]byte, len(files)),
		SFXVol: 0.7, MusicVol: 0.5,
		tracks: map[trackKey][]byte{},
	}
	for name, b := range files {
		s, err := wav.DecodeWithSampleRate(synth.Rate, bytes.NewReader(b))
		if err != nil {
			return nil, err
		}
		if p.sfx[name], err = io.ReadAll(s); err != nil {
			return nil, err
		}
	}
	for name := range synth.Songs {
		p.track(trackKey{name, false})
	}
	return p, nil
}

// track returns a rendered song. A missing one is ordered in the background
// and comes back as nil until it is done.
func (p *Player) track(k trackKey) []byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	b, known := p.tracks[k]
	if !known {
		p.tracks[k] = nil
		go p.render(k)
	}
	return b
}

func (p *Player) render(k trackKey) {
	song, ok := synth.Songs[k.name]
	if !ok {
		return
	}
	speed := 1.0
	if k.fast {
		speed = 1.35
	}
	b := synth.PCM(song.Render(speed))
	p.mu.Lock()
	p.tracks[k] = b
	p.mu.Unlock()
}

// Play fires a sound effect.
func (p *Player) Play(name string) {
	if p == nil || p.SFXVol <= 0 {
		return
	}
	b, ok := p.sfx[name]
	if !ok {
		return
	}
	pl := p.ctx.NewPlayerFromBytes(b)
	pl.SetVolume(p.SFXVol)
	pl.Play()
}

// Music switches the background track, an empty name stops the music. It is
// called every frame: a song that is still being rendered starts when ready.
func (p *Player) Music(name string, fast bool) {
	k := trackKey{name, fast}
	if p == nil || p.current == k && p.music != nil {
		return
	}
	if p.current != k && p.music != nil {
		_ = p.music.Close()
		p.music = nil
	}
	p.current = k
	if name == "" {
		return
	}
	b := p.track(k)
	if len(b) == 0 {
		return
	}
	pl, err := p.ctx.NewPlayer(audio.NewInfiniteLoop(bytes.NewReader(b), int64(len(b))))
	if err != nil {
		return
	}
	pl.SetVolume(p.MusicVol)
	p.music = pl
	if !p.paused {
		pl.Play()
	}
}

// Pause holds or resumes the music.
func (p *Player) Pause(on bool) {
	if p == nil || p.paused == on {
		return
	}
	p.paused = on
	if p.music == nil {
		return
	}
	if on {
		p.music.Pause()
	} else {
		p.music.Play()
	}
}

// SetVolume changes both volumes, from 0 to 1.
func (p *Player) SetVolume(sfx, music float64) {
	if p == nil {
		return
	}
	p.SFXVol, p.MusicVol = sfx, music
	if p.music != nil {
		p.music.SetVolume(music)
	}
}
