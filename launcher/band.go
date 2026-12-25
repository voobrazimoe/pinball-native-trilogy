package launcher

import (
	"embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"

	xdraw "golang.org/x/image/draw"

	"pinballtrilogy/library"
)

// The names of the games as masks, from tools/export_lettering.py.
//
//go:embed art/*.png
var artFiles embed.FS

// bandPicture is the game's own logo if it is imported, or else its name in
// muted letters.
func (l *Launcher) bandPicture(g *library.Game, have []library.Edition) *image.RGBA {
	if len(have) == 0 {
		return lettering(g, blend(edge, dim, 1, 3))
	}
	data := l.o.Library.Data(g, have[0])
	if img := l.logos[data]; img != nil {
		return img
	}
	if g.Logo != nil {
		if logo, err := g.Logo(data); err == nil {
			l.logos[data] = logoBand(logo)
			return l.logos[data]
		}
	}
	// An older import may lack the picture. The game plays all the same.
	return lettering(g, accents[g.ID])
}

// lettering writes the name of the game on a plain band.
func lettering(g *library.Game, to color.RGBA) *image.RGBA {
	c := canvas{image.NewRGBA(image.Rect(0, 0, width, bandHeight))}
	c.fill(c.Rect, panel)
	f, err := artFiles.Open("art/" + g.ID + ".png")
	if err != nil {
		c.centered(c.Rect, (bandHeight-line)/2, g.Name, to, true)
		return c.RGBA
	}
	defer f.Close()
	if img, err := png.Decode(f); err == nil {
		if gray, ok := img.(*image.Gray); ok {
			mask := &image.Alpha{Pix: gray.Pix, Stride: gray.Stride, Rect: gray.Rect}
			draw.DrawMask(c, c.Rect, image.NewUniform(to), image.Point{}, mask, image.Point{}, draw.Over)
		}
	}
	return c.RGBA
}

// logoBand makes a band of a picture that is less wide: the rows with the name
// in the middle, and its ground on both sides.
func logoBand(logo library.Logo) *image.RGBA {
	size := logo.Picture.Rect.Size()
	tall := float64(size.X) * 3 / 4 / float64(size.Y) // the shape of a dot
	scale := bandHeight / (float64(logo.Name.Dy()) * tall)

	band := image.NewRGBA(image.Rect(0, 0, width, bandHeight))
	ground := groundStrip(logo, scale, tall)
	for x := range width {
		column(band, x, ground, pingPong(x, ground.Rect.Dx()), 0xFF)
	}

	rows := image.Rect(0, logo.Name.Min.Y, size.X, logo.Name.Max.Y)
	middle := image.NewRGBA(image.Rect(0, 0, int(float64(size.X)*scale), bandHeight))
	xdraw.CatmullRom.Scale(middle, middle.Rect, logo.Picture, rows, draw.Src, nil)
	const soft = 44 // columns in which the picture passes into the ground
	w := middle.Rect.Dx()
	left := width/2 - int(float64(logo.Name.Min.X+logo.Name.Max.X)/2*scale)
	for x := range w {
		column(band, left+x, middle, x, min(0xFF, 0xFF*min(x, w-1-x)/soft))
	}
	return band
}

// groundStrip is the logo's ground, at least as high as the band. One that is
// higher than wide is laid on its side, which makes it long.
func groundStrip(logo library.Logo, scale, tall float64) *image.RGBA {
	src, from := logo.Picture, logo.Ground
	if from.Dy() > from.Dx() {
		turned := image.NewRGBA(image.Rect(0, 0, from.Dy(), from.Dx()))
		for y := range from.Dy() {
			for x := range from.Dx() {
				turned.SetRGBA(y, x, src.RGBAAt(from.Min.X+x, from.Min.Y+y))
			}
		}
		src, from = turned, turned.Rect
	}
	scale = max(scale, bandHeight/(float64(from.Dy())*tall))
	strip := image.NewRGBA(image.Rect(0, 0, int(float64(from.Dx())*scale), int(float64(from.Dy())*scale*tall+0.5)))
	xdraw.CatmullRom.Scale(strip, strip.Rect, src, from, draw.Src, nil)
	return strip
}

// pingPong runs to and fro through n columns, so that no seam shows.
func pingPong(x, n int) int {
	if x %= 2 * n; x >= n {
		x = 2*n - 1 - x
	}
	return x
}

// column mixes a column of src into dst.
func column(dst *image.RGBA, x int, src *image.RGBA, from, alpha int) {
	if x < 0 || x >= dst.Rect.Dx() {
		return
	}
	for y := range bandHeight {
		dst.SetRGBA(x, y, blend(dst.RGBAAt(x, y), src.RGBAAt(from, y), alpha, 0xFF))
	}
}
