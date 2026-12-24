package launcher

import (
	"embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/inconsolata"
	"golang.org/x/image/math/fixed"
)

// The launcher's screen: 640x480, as the text and the high resolution screens
// of the games.
const (
	width, height = 640, 480
	cell          = 8 // the width of a letter
	line          = 16
)

var (
	white  = color.RGBA{0xF2, 0xF5, 0xFA, 0xFF}
	silver = color.RGBA{0xA3, 0xBF, 0xCE, 0xFF} // the P of the games' icons
	dim    = color.RGBA{0x7C, 0x8C, 0xA6, 0xFF}
	yellow = color.RGBA{0xFF, 0xCC, 0x33, 0xFF}
	red    = color.RGBA{0xFF, 0x7A, 0x7A, 0xFF}
	panel  = color.RGBA{0x14, 0x22, 0x3B, 0xFF}
	raised = color.RGBA{0x1E, 0x32, 0x54, 0xFF}
	edge   = color.RGBA{0x2C, 0x41, 0x64, 0xFF}
)

// accents are the games' own colors, from their icons.
var accents = map[string]color.RGBA{
	"dreams":    {0xE8, 0x4C, 0x9A, 0xFF},
	"fantasies": {0xFF, 0x9A, 0x3C, 0xFF},
	"illusions": {0x2E, 0xC4, 0xC6, 0xFF},
}

//go:embed art/*.png
var artFiles embed.FS

func icon(id string) image.Image {
	f, err := artFiles.Open("art/" + id + ".png")
	if err != nil {
		return nil
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil
	}
	return img
}

// canvas is what the launcher draws on.
type canvas struct{ *image.RGBA }

func (c canvas) fill(r image.Rectangle, to color.RGBA) {
	draw.Draw(c, r, image.NewUniform(to), image.Point{}, draw.Src)
}

// box is a filled panel with a border of n pixels.
func (c canvas) box(r image.Rectangle, inside, border color.RGBA, n int) {
	c.fill(r, border)
	c.fill(r.Inset(n), inside)
}

func face(bold bool) *basicfont.Face {
	if bold {
		return inconsolata.Bold8x16
	}
	return inconsolata.Regular8x16
}

// text writes s with its top left corner at x, y.
func (c canvas) text(x, y int, s string, to color.RGBA, bold bool) {
	f := face(bold)
	d := font.Drawer{Dst: c, Src: image.NewUniform(to), Face: f}
	for _, r := range s {
		if _, _, _, _, ok := f.Glyph(d.Dot, r); !ok {
			r = '?' // a folder's name in letters that the font has not
		}
		d.Dot.X, d.Dot.Y = fixed.I(x), fixed.I(y+f.Ascent)
		d.DrawString(string(r))
		x += cell
	}
}

func (c canvas) centered(r image.Rectangle, y int, s string, to color.RGBA, bold bool) {
	c.text(r.Min.X+(r.Dx()-cell*len([]rune(s)))/2, y, s, to, bold)
}

// title writes s twice or more as large, shaded from top to bottom.
func (c canvas) title(x, y, scale int, s string, top, bottom color.RGBA) {
	small := canvas{image.NewRGBA(image.Rect(0, 0, cell*len(s), line))}
	small.text(0, 0, s, white, true)
	for py := range line * scale {
		mix := blend(top, bottom, py, line*scale)
		for px := range cell * len(s) * scale {
			a := uint32(small.RGBAAt(px/scale, py/scale).A)
			if a == 0 {
				continue
			}
			c.SetRGBA(x+px+scale, y+py+scale, color.RGBA{0, 0, 0, 0xFF})
		}
		for px := range cell * len(s) * scale {
			if small.RGBAAt(px/scale, py/scale).A > 0x60 {
				c.SetRGBA(x+px, y+py, mix)
			}
		}
	}
}

func blend(a, b color.RGBA, n, of int) color.RGBA {
	mix := func(x, y uint8) uint8 { return uint8((int(x)*(of-n) + int(y)*n) / of) }
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 0xFF}
}

// backdrop is the night sky of the games' icons.
func backdrop() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		c := blend(color.RGBA{0x1A, 0x2E, 0x46, 0xFF}, color.RGBA{0x0B, 0x0E, 0x1C, 0xFF}, y, height)
		for x := range width {
			img.SetRGBA(x, y, c)
		}
	}
	seed := uint32(1993)
	for range 90 {
		seed = seed*1664525 + 1013904223
		x, y, light := int(seed>>8)%width, int(seed>>17)%height, uint8(0x50+seed>>25)
		img.SetRGBA(x, y, color.RGBA{light, light, light + 0x18, 0xFF})
	}
	return img
}

// faded is img darkened and without most of its color, for a game that is not
// there.
func faded(img image.Image) *image.RGBA {
	out := image.NewRGBA(img.Bounds())
	draw.Draw(out, out.Rect, img, img.Bounds().Min, draw.Src)
	for i := 0; i < len(out.Pix); i += 4 {
		p := out.Pix[i : i+4]
		gray := (int(p[0]) + int(p[1]) + int(p[2])) / 3
		for n := range 3 {
			p[n] = uint8((int(p[n]) + 3*gray) / 7)
		}
	}
	return out
}

// wrap breaks text into lines of at most n letters.
func wrap(text string, n int) (lines []string) {
	for _, paragraph := range strings.Split(text, "\n") {
		current := ""
		for _, word := range strings.Fields(paragraph) {
			for len([]rune(word)) > n { // a long path
				if current != "" {
					lines, current = append(lines, current), ""
				}
				r := []rune(word)
				lines, word = append(lines, string(r[:n])), string(r[n:])
			}
			switch {
			case current == "":
				current = word
			case len([]rune(current))+1+len([]rune(word)) > n:
				lines, current = append(lines, current), word
			default:
				current += " " + word
			}
		}
		lines = append(lines, current)
	}
	return lines
}
