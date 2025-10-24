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
	"math"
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

// Canvas draws atlas sprites on a frame, shifted by an offset. All coordinates
// are game pixels.
type Canvas struct {
	Atlas  *Atlas
	Frame  engine.Frame
	OX, OY float64
	W      float64 // width of the page that text is centred on
	op     ebiten.DrawImageOptions
}

var _ engine.Canvas = (*Canvas)(nil)

// NewCanvas covers a whole frame.
func NewCanvas(a *Atlas, f engine.Frame) *Canvas { return &Canvas{Atlas: a, Frame: f, W: f.View} }

// Page is a canvas the size of the original screen in the middle of this one.
// Menus are laid out on it.
func (c *Canvas) Page() *Canvas {
	return &Canvas{Atlas: c.Atlas, Frame: c.Frame, OX: -math.Floor((c.Frame.View - engine.ScreenW) / 2), W: engine.ScreenW}
}

// snap rounds a position to real pixels, so that art stays sharp while it
// moves by less than a game pixel.
func (c *Canvas) snap(v float64) float64 { return math.Floor(v*c.Frame.Zoom + 0.5) }

func (c *Canvas) Sprite(name string, x, y float64, o engine.DrawOpts) {
	img := c.Atlas.img[name]
	if img == nil {
		return
	}
	size := img.Bounds().Size()
	w, h := float64(size.X), float64(size.Y)
	x, y = x-c.OX, y-c.OY
	if x+w < 0 || y+h < 0 || x > c.Frame.View || y > engine.ScreenH {
		return
	}
	op := &c.op
	op.GeoM.Reset()
	op.ColorScale.Reset()
	if o.FlipX {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(w, 0)
	}
	if o.FlipY {
		op.GeoM.Scale(1, -1)
		op.GeoM.Translate(0, h)
	}
	op.GeoM.Scale(c.Frame.Zoom, c.Frame.Zoom)
	op.GeoM.Translate(c.snap(x), c.snap(y))
	if o.White {
		op.ColorScale.Scale(4, 4, 4, 1)
	}
	if o.Alpha > 0 {
		op.ColorScale.ScaleAlpha(float32(o.Alpha))
	}
	dst := c.Frame.Image
	if r := o.Clip; r.W > 0 {
		dst = dst.SubImage(image.Rect(
			int(c.snap(r.X-c.OX)), int(c.snap(r.Y-c.OY)),
			int(c.snap(r.Right()-c.OX)), int(c.snap(r.Bottom()-c.OY)))).(*ebiten.Image)
	}
	dst.DrawImage(img, op)
}

func (c *Canvas) Rect(x, y, w, h float64, col color.RGBA) {
	z := c.Frame.Zoom
	vector.FillRect(c.Frame.Image, float32(c.snap(x-c.OX)), float32(c.snap(y-c.OY)), float32(w*z), float32(h*z), col, false)
}

// Text draws upper-cased text with the 8x8 font.
func (c *Canvas) Text(s string, x, y float64) {
	c.TextTint(s, x, y, color.RGBA{255, 255, 255, 255})
}

// TextTint is Text in another colour.
func (c *Canvas) TextTint(s string, x, y float64, col color.RGBA) {
	op := &c.op
	for i, r := range strings.ToUpper(s) {
		img := c.Atlas.img["font/"+string(r)]
		if img == nil {
			continue
		}
		op.GeoM.Reset()
		op.ColorScale.Reset()
		op.GeoM.Scale(c.Frame.Zoom, c.Frame.Zoom)
		op.GeoM.Translate(c.snap(x-c.OX+float64(i*8)), c.snap(y-c.OY))
		op.ColorScale.ScaleWithColor(col)
		c.Frame.DrawImage(img, op)
	}
}
