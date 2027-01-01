package launcher

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"runtime"

	"pinballtrilogy/library"
)

// DOS make codes, as the hosts send them.
const (
	keyEsc = 0x01
	keyTab = 0x0F

	keyCtrl, keyLeftShift, keyRightShift, keyCapsLock = 0x1D, 0x2A, 0x36, 0x3A

	keyI     = 0x17
	keyEnter = 0x1C
	keyA     = 0x1E
	keySpace = 0x39
	keyF1    = 0x3B
	keyUp    = 0x48
	keyLeft  = 0x4B
	keyRight = 0x4D
	keyDown  = 0x50
)

type command int

const (
	goLeft command = iota
	goRight
	goUp
	goDown
	accept
	leave
	importGame
)

// screen is what the launcher shows: a band for each game, as the games' own
// menus have one for each table, a row of buttons, and popups on top of each
// other.
type screen struct {
	bands   []band
	band    int // the chosen one
	row     int // 0: the bands, 1: the buttons
	button  int
	popups  []*popup
	pointer image.Point
	rest    image.Point // of the mouse's counts, two for a pixel
	moved   bool        // the pointer shows once the mouse is used
}

type band struct {
	have    []library.Edition
	picture *image.RGBA
}

// popup is a box with text and things to choose from.
type popup struct {
	title string
	lines []styled
	items []item
	at    int
	rects []image.Rectangle
}

type styled struct {
	color color.RGBA
	text  string
}

type item struct {
	label string
	do    func() // nil: only close
}

const popupLetters = 66

func (p *popup) add(c color.RGBA, text string) {
	for _, s := range wrap(text, popupLetters) {
		p.lines = append(p.lines, styled{c, s})
	}
}

func (p *popup) item(label string, do func()) { p.items = append(p.items, item{label, do}) }

func (l *Launcher) open(p *popup) { l.screen.popups = append(l.screen.popups, p) }

func (l *Launcher) popup() *popup {
	if n := len(l.screen.popups); n != 0 {
		return l.screen.popups[n-1]
	}
	return nil
}

func (l *Launcher) closePopup() {
	if n := len(l.screen.popups); n != 0 {
		l.screen.popups = l.screen.popups[:n-1]
	}
}

// fail shows an error.
func (l *Launcher) fail(title string, err error) {
	p := &popup{title: title}
	if errors.Is(err, ErrNoChooser) {
		p.add(white, "This desktop has no folder chooser: install zenity or kdialog, or import from a terminal:")
		p.add(yellow, "pinballtrilogy -import <folder>")
	} else {
		p.add(white, err.Error())
	}
	p.item("Back", nil)
	l.open(p)
}

// refresh looks which games are there.
func (l *Launcher) refresh() {
	l.screen.bands = l.screen.bands[:0]
	for _, g := range l.games() {
		have := l.o.Library.Installed(g)
		l.screen.bands = append(l.screen.bands, band{have, l.bandPicture(g, have)})
	}
}

func (l *Launcher) key(code uint8) {
	keys := map[uint8]command{keyEsc: leave, keyEnter: accept, keySpace: accept,
		keyUp: goUp, keyDown: goDown, keyLeft: goLeft, keyRight: goRight, keyI: importGame}
	if c, ok := keys[code]; ok {
		l.command(c)
		return
	}
	if l.job != nil || l.popup() != nil {
		return
	}
	if at := int(code) - keyF1; at >= 0 && at < len(l.games()) {
		l.screen.row, l.screen.band = 0, at
		l.enterGame()
	}
	if code == keyA {
		l.about()
	}
}

func (l *Launcher) command(c command) {
	s := &l.screen
	if l.job != nil {
		if c == leave && !l.picking() {
			l.job.cancel()
		}
		return
	}
	if p := l.popup(); p != nil {
		n := len(p.items)
		switch c {
		case goUp, goLeft:
			p.at = (p.at + n - 1) % n
		case goDown, goRight:
			p.at = (p.at + 1) % n
		case accept:
			l.choose(p, p.at)
		case leave:
			l.closePopup()
		}
		return
	}
	switch c {
	case goLeft, goRight:
		step := 1
		if c == goLeft {
			step = -1
		}
		if s.row == 0 {
			s.band = (s.band + step + len(s.bands)) % len(s.bands)
		} else {
			s.button = (s.button + step + len(l.buttons())) % len(l.buttons())
		}
	case goUp:
		switch {
		case s.row == 1:
			s.row, s.band = 0, len(s.bands)-1
		case s.band == 0:
			s.row = 1
		default:
			s.band--
		}
	case goDown:
		switch {
		case s.row == 1:
			s.row, s.band = 0, 0
		case s.band == len(s.bands)-1:
			s.row = 1
		default:
			s.band++
		}
	case importGame:
		s.row = 0
		l.importMenu()
	case accept:
		if s.row == 0 {
			l.enterGame()
		} else {
			l.press(s.button)
		}
	case leave:
		p := &popup{title: "Quit Pinball Trilogy?"}
		p.item("Quit", func() { l.done = true })
		p.item("Stay", nil)
		l.open(p)
	}
}

func (l *Launcher) choose(p *popup, at int) {
	do := p.items[at].do
	if do == nil {
		l.closePopup()
		return
	}
	do()
}

// buttons are the row below the bands. Where the host can turn the picture,
// one is for that.
func (l *Launcher) buttons() []string {
	if l.turn.supported {
		return []string{"Import from a folder", l.turnLabel(), "About", "Quit"}
	}
	return []string{"Import from a folder", "About", "Quit"}
}

func (l *Launcher) press(button int) {
	if l.turn.supported && button > 0 {
		if button--; button == 0 {
			l.SetTurn(l.turn.now.Next())
			return
		}
	}
	switch button {
	case 0:
		l.importAll()
	case 1:
		l.about()
	default:
		l.command(leave)
	}
}

// enterGame plays the chosen game. With more than one edition it asks which,
// and without any it offers the import.
func (l *Launcher) enterGame() {
	g, have := l.games()[l.screen.band], l.screen.bands[l.screen.band].have
	switch len(have) {
	case 0:
		l.importMenu()
	case 1:
		l.play(g, have[0])
	default:
		p := &popup{title: "Which edition?"}
		for _, e := range have {
			p.item(e.Name, func() { l.play(g, e) })
		}
		p.item("Back", nil)
		l.open(p)
	}
}

// importMenu is for the chosen game alone.
func (l *Launcher) importMenu() {
	g, have := l.games()[l.screen.band], l.screen.bands[l.screen.band].have
	p := &popup{title: "Import " + g.Name}
	p.add(white, "The game needs its original files. Choose:")
	for _, s := range g.Sources {
		p.lines = append(p.lines, styled{silver, "  " + s})
	}
	p.add(white, "A folder above works too. The originals stay unchanged.")
	if len(have) != 0 {
		p.add(dim, "")
		p.add(dim, "It is imported already. A new import replaces the files of the same edition; settings and high scores stay.")
	}
	p.item("Choose...", func() {
		l.importFrom("Choose the "+g.Name+" folder or the GOG installer", []*library.Game{g}, true)
	})
	if g.Demo != nil && len(have) == 0 {
		p.item("Play the 10-minute demo", func() { l.playDemo(g) })
	}
	p.item("Back", nil)
	l.open(p)
}

// importAll looks for all three games in one folder.
func (l *Launcher) importAll() {
	p := &popup{title: "Import from a folder"}
	p.add(white, "Choose one folder, and the launcher takes every game of the trilogy that it finds there: one, two or all three.")
	p.add(dim, "")
	p.add(silver, "It can hold the GOG installers just as they were downloaded, installed copies, CD images or DOS folders.")
	p.add(dim, "")
	p.add(white, "Games that are imported already are kept as they are.")
	p.item("Choose...", func() {
		l.importFrom("Choose the folder with the games or GOG installers", l.games(), false)
	})
	p.item("Back", nil)
	l.open(p)
}

// about tells of the program and of the games.
func (l *Launcher) about() {
	p := &popup{title: "Pinball Trilogy " + l.o.Version}
	for _, s := range aboutText {
		p.add(s.color, s.text)
	}
	p.item("Back", nil)
	l.open(p)
}

// The mouse.

func (l *Launcher) motion(dx, dy int) {
	s := &l.screen
	s.moved = true
	s.rest = s.rest.Add(image.Pt(dx, dy))
	step := s.rest.Div(2)
	s.rest = s.rest.Sub(step.Mul(2))
	s.pointer.X = max(0, min(width-1, s.pointer.X+step.X))
	s.pointer.Y = max(0, min(height-1, s.pointer.Y+step.Y))
	if step == (image.Point{}) || l.job != nil {
		return
	}
	if p := l.popup(); p != nil {
		if at := hit(p.rects, s.pointer); at >= 0 {
			p.at = at
		}
		return
	}
	if at := hit(bandRects(len(s.bands)), s.pointer); at >= 0 {
		s.row, s.band = 0, at
	}
	if at := hit(l.buttonRects(), s.pointer); at >= 0 {
		s.row, s.button = 1, at
	}
}

func (l *Launcher) click() {
	s := &l.screen
	s.moved = true
	switch p := l.popup(); {
	case l.job != nil:
		if s.pointer.In(cancelRect()) {
			l.command(leave)
		}
	case p != nil:
		if at := hit(p.rects, s.pointer); at >= 0 {
			l.choose(p, at)
		}
	default:
		if at := hit(bandRects(len(s.bands)), s.pointer); at >= 0 {
			s.row, s.band = 0, at
			if len(s.bands[at].have) != 0 && s.pointer.In(importRect(bandRects(len(s.bands))[at])) {
				l.command(importGame)
			} else {
				l.command(accept)
			}
		}
		if at := hit(l.buttonRects(), s.pointer); at >= 0 {
			s.row, s.button = 1, at
			l.command(accept)
		}
	}
}

func hit(rects []image.Rectangle, p image.Point) int {
	for i, r := range rects {
		if p.In(r) {
			return i
		}
	}
	return -1
}

// The places.

const (
	bandHeight = 132
	bandGap    = 4
)

func bandRects(n int) (rects []image.Rectangle) {
	for i := range n {
		y := i * (bandHeight + bandGap)
		rects = append(rects, image.Rect(0, y, width, y+bandHeight))
	}
	return rects
}

// importRect is the corner of an imported game's band where it can be imported
// anew.
func importRect(band image.Rectangle) image.Rectangle {
	const w, h = 136, 24
	return image.Rect(band.Max.X-w-8, band.Max.Y-h-8, band.Max.X-8, band.Max.Y-8)
}

func (l *Launcher) buttonRects() (rects []image.Rectangle) {
	const gap, y, h = 14, 416, 28
	widths := []int{196, 196, 196}
	if l.turn.supported {
		widths = []int{184, 164, 110, 110}
	}
	x := (width - (len(widths)-1)*gap) / 2
	for _, w := range widths {
		x -= w / 2
	}
	for _, w := range widths {
		rects = append(rects, image.Rect(x, y, x+w, y+h))
		x += w + gap
	}
	return rects
}

func cancelRect() image.Rectangle { return image.Rect(width/2-60, 282, width/2+60, 310) }

// Drawing.

func (l *Launcher) draw() {
	c, s := l.frame, &l.screen
	copy(c.Pix, l.background.Pix)
	for i, r := range bandRects(len(s.bands)) {
		l.drawBand(i, r, s.row == 0 && s.band == i)
	}
	for i, r := range l.buttonRects() {
		c.button(r, l.buttons()[i], s.row == 1 && s.button == i)
	}
	c.centered(c.Rect, 454, l.hint(), dim, false)
	switch p := l.popup(); {
	case l.job != nil:
		l.shade()
		l.drawJob()
	case p != nil:
		l.shade()
		l.drawPopup(p)
	}
	if s.moved && !l.picking() {
		c.pointer(s.pointer)
	}
}

func (l *Launcher) hint() string {
	fullscreen := "ALT+ENTER fullscreen"
	if runtime.GOOS == "darwin" {
		fullscreen = "CMD+F fullscreen"
	}
	switch {
	case l.screen.row != 0:
		return "ARROWS choose   ENTER open   ESC quit   " + fullscreen
	case len(l.screen.bands[l.screen.band].have) != 0:
		return "ENTER play   I import again   F1-F3 start   ESC quit   " + fullscreen
	}
	return "ENTER import   F1-F3 start   A about   ESC quit   " + fullscreen
}

// drawBand shows a game, and what can be done with the chosen one.
func (l *Launcher) drawBand(i int, r image.Rectangle, chosen bool) {
	c, g, b := l.frame, l.games()[i], l.screen.bands[i]
	draw.Draw(c, r, b.picture, image.Point{}, draw.Src)
	c.label(r.Min.Add(image.Pt(8, 8)), fmt.Sprintf("F%d", i+1), yellow)
	if !chosen {
		return
	}
	c.frame(r, accents[g.ID], 3)
	if len(b.have) == 0 {
		return // to choose it is to import it
	}
	status := b.have[0].Name
	if len(b.have) > 1 {
		status = fmt.Sprintf("%d editions", len(b.have))
	}
	at := importRect(r)
	c.label(image.Pt(r.Min.X+8, at.Min.Y), status, white)
	c.box(at, panel, silver, 1)
	c.centered(at, at.Min.Y+(at.Dy()-line)/2, "Import again...", white, false)
}

// label is a line of text in a box of its own, readable on any picture.
func (c canvas) label(at image.Point, s string, to color.RGBA) {
	r := image.Rect(0, 0, cell*len([]rune(s))+12, 24).Add(at)
	c.box(r, panel, edge, 1)
	c.centered(r, r.Min.Y+(r.Dy()-line)/2, s, to, true)
}

// frame is a border of n pixels.
func (c canvas) frame(r image.Rectangle, to color.RGBA, n int) {
	in := r.Inset(n)
	c.fill(image.Rect(r.Min.X, r.Min.Y, r.Max.X, in.Min.Y), to)
	c.fill(image.Rect(r.Min.X, in.Max.Y, r.Max.X, r.Max.Y), to)
	c.fill(image.Rect(r.Min.X, in.Min.Y, in.Min.X, in.Max.Y), to)
	c.fill(image.Rect(in.Max.X, in.Min.Y, r.Max.X, in.Max.Y), to)
}

func (c canvas) button(r image.Rectangle, label string, chosen bool) {
	if chosen {
		c.box(r, raised, yellow, 2)
		c.centered(r, r.Min.Y+(r.Dy()-line)/2, label, white, true)
		return
	}
	c.box(r, panel, edge, 1)
	c.centered(r, r.Min.Y+(r.Dy()-line)/2, label, silver, false)
}

// shade darkens what a popup covers.
func (l *Launcher) shade() {
	p := l.frame.Pix
	for i := 0; i < len(p); i += 4 {
		p[i], p[i+1], p[i+2] = p[i]/3, p[i+1]/3, p[i+2]/3
	}
}

const (
	popupMargin = 20
	itemHeight  = 28
)

func (l *Launcher) drawPopup(p *popup) {
	c := l.frame
	most := (height - 24 - 2*popupMargin - 34 - len(p.items)*itemHeight - 10) / line
	lines := p.lines[:min(len(p.lines), most)]
	w := popupLetters*cell + 2*popupMargin
	h := 2*popupMargin + 34 + len(p.items)*itemHeight
	if len(lines) != 0 {
		h += len(lines)*line + 10
	}
	r := image.Rect(0, 0, w, h).Add(image.Pt((width-w)/2, (height-h)/2))
	c.box(r, panel, silver, 2)
	x, y := r.Min.X+popupMargin, r.Min.Y+popupMargin
	c.text(x, y, p.title, yellow, true)
	c.fill(image.Rect(x, y+22, r.Max.X-popupMargin, y+23), edge)
	y += 34
	for _, s := range lines {
		c.text(x, y, s.text, s.color, false)
		y += line
	}
	if len(lines) != 0 {
		y += 10
	}
	p.rects = p.rects[:0]
	for i, it := range p.items {
		at := image.Rect(x, y, r.Max.X-popupMargin, y+itemHeight-4)
		p.rects = append(p.rects, at)
		c.button(at, it.label, i == p.at)
		y += itemHeight
	}
}

// drawJob shows an import that is under way.
func (l *Launcher) drawJob() {
	c := l.frame
	r := image.Rect(width/2-284, 160, width/2+284, 326)
	c.box(r, panel, silver, 2)
	if l.picking() {
		c.centered(r, r.Min.Y+50, "Choose the folder in the window of your system", white, true)
		c.centered(r, r.Min.Y+80, "It may have opened behind this one.", dim, false)
		return
	}
	c.centered(r, r.Min.Y+24, "Importing", yellow, true)
	text := []rune(l.job.status())
	if len(text) > popupLetters {
		text = append(text[:popupLetters-3], '.', '.', '.')
	}
	c.centered(r, r.Min.Y+54, string(text), white, false)
	// a ball that runs to and fro: how long it takes is not known
	track := image.Rect(r.Min.X+80, r.Min.Y+88, r.Max.X-80, r.Min.Y+92)
	c.fill(track, edge)
	const lap = 120
	at := int(l.tick % (2 * lap))
	if at > lap {
		at = 2*lap - at
	}
	c.ball(track.Min.X+track.Dx()*at/lap, track.Min.Y+2, 7)
	c.button(cancelRect(), "Cancel", true)
}

func (c canvas) ball(x, y, radius int) {
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			if d := dx*dx + dy*dy; d <= radius*radius {
				light := (dx+radius/3)*(dx+radius/3) + (dy+radius/3)*(dy+radius/3)
				c.SetRGBA(x+dx, y+dy, blend(white, dim, min(light, 2*radius*radius), 2*radius*radius))
			}
		}
	}
}

// arrow is the mouse pointer: '#' its edge, '.' inside.
var arrow = []string{
	"#", "##", "#.#", "#..#", "#...#", "#....#", "#.....#", "#......#", "#.......#", "#........#",
	"#.....#####", "#..#..#", "#.# #..#", "##  #..#", "#    #..#", "     #..#", "      ##",
}

func (c canvas) pointer(at image.Point) {
	for y, row := range arrow {
		for x, r := range row {
			switch p := at.Add(image.Pt(x, y)); {
			case !p.In(c.Rect):
			case r == '#':
				c.SetRGBA(p.X, p.Y, color.RGBA{0, 0, 0, 0xFF})
			case r == '.':
				c.SetRGBA(p.X, p.Y, white)
			}
		}
	}
}
