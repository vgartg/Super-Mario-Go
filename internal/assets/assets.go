// Package assets embeds the generated sprite sheets and draws from them.
package assets

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"mario/internal/engine"
)

//go:embed data
var data embed.FS

type frame struct {
	Sheet string `json:"s"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	W     int    `json:"w"`
	H     int    `json:"h"`
}

// Atlas holds every sprite by name.
type Atlas struct {
	img map[string]*ebiten.Image
}

// Load decodes the embedded sheets. It fails only on a broken build.
func Load() (*Atlas, error) {
	raw, err := data.ReadFile("data/atlas.json")
	if err != nil {
		return nil, err
	}
	frames := map[string]frame{}
	if err := json.Unmarshal(raw, &frames); err != nil {
		return nil, fmt.Errorf("atlas: %w", err)
	}
	a := &Atlas{img: make(map[string]*ebiten.Image, len(frames))}
	sheets := map[string]*ebiten.Image{}
	for name, f := range frames {
		sheet, ok := sheets[f.Sheet]
		if !ok {
			b, err := data.ReadFile("data/" + f.Sheet + ".png")
			if err != nil {
				return nil, err
			}
			img, err := png.Decode(bytes.NewReader(b))
			if err != nil {
				return nil, fmt.Errorf("sheet %s: %w", f.Sheet, err)
			}
			sheet = ebiten.NewImageFromImage(img)
			sheets[f.Sheet] = sheet
		}
		a.img[name] = sheet.SubImage(image.Rect(f.X, f.Y, f.X+f.W, f.Y+f.H)).(*ebiten.Image)
	}
	return a, nil
}

// Sounds returns the embedded WAV files by name.
func Sounds() (map[string][]byte, error) {
	files, err := data.ReadDir("data/sfx")
	if err != nil {
		return nil, err
	}
	out := make(map[string][]byte, len(files))
	for _, f := range files {
		b, err := data.ReadFile("data/sfx/" + f.Name())
		if err != nil {
			return nil, err
		}
		out[strings.TrimSuffix(f.Name(), ".wav")] = b
	}
	return out, nil
}

// Size returns the dimensions of a sprite, or zeros if there is none.
func (a *Atlas) Size(name string) (w, h int) {
	if img := a.img[name]; img != nil {
		return img.Bounds().Dx(), img.Bounds().Dy()
	}
	return 0, 0
}

// Canvas draws atlas sprites on a target image, shifted by an offset.
type Canvas struct {
	Atlas  *Atlas
	Target *ebiten.Image
	OX, OY float64
}

var _ engine.Canvas = (*Canvas)(nil)

func (c *Canvas) Sprite(name string, x, y float64, o engine.DrawOpts) {
	img := c.Atlas.img[name]
	if img == nil {
		return
	}
	w, h := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	x, y = floor(x-c.OX), floor(y-c.OY)
	if x+w < 0 || y+h < 0 || x > engine.ScreenW || y > engine.ScreenH {
		return
	}
	op := &ebiten.DrawImageOptions{}
	if o.FlipX {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(w, 0)
	}
	if o.FlipY {
		op.GeoM.Scale(1, -1)
		op.GeoM.Translate(0, h)
	}
	op.GeoM.Translate(x, y)
	if o.White {
		op.ColorScale.Scale(4, 4, 4, 1)
	}
	if o.Alpha > 0 {
		op.ColorScale.ScaleAlpha(float32(o.Alpha))
	}
	c.Target.DrawImage(img, op)
}

func (c *Canvas) Rect(x, y, w, h float64, col color.RGBA) {
	vector.FillRect(c.Target, float32(floor(x-c.OX)), float32(floor(y-c.OY)), float32(w), float32(h), col, false)
}

// Text draws upper-cased text with the 8x8 font.
func (c *Canvas) Text(s string, x, y float64) {
	for i, r := range strings.ToUpper(s) {
		c.Sprite("font/"+string(r), x+float64(i*8), y, engine.DrawOpts{})
	}
}

// TextTint is Text in another colour.
func (c *Canvas) TextTint(s string, x, y float64, col color.RGBA) {
	for i, r := range strings.ToUpper(s) {
		img := c.Atlas.img["font/"+string(r)]
		if img == nil {
			continue
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(floor(x-c.OX)+float64(i*8), floor(y-c.OY))
		op.ColorScale.ScaleWithColor(col)
		c.Target.DrawImage(img, op)
	}
}

func floor(v float64) float64 {
	i := float64(int(v))
	if v < i {
		i--
	}
	return i
}
