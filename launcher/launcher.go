// Package launcher is the trilogy's own program around the three games: a
// screen to choose, import and start them, shown in the same window. It is a
// hostabi.Core, so that every host of the trilogy runs it as it runs a game;
// while a game plays, the launcher only passes calls on.
package launcher

import (
	"errors"
	"fmt"
	"image"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/gamepad"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

	"pinballtrilogy/library"
)

// Options of New.
type Options struct {
	Library *library.Library
	// Pick asks for a folder or a file with the system's chooser and returns ""
	// when the player cancels. It is called on a goroutine of its own.
	Pick func(title string) (string, error)
	// Version is shown on the About screen.
	Version string
	// Game, an ID, starts at once, and the program ends with it.
	Game string
}

// Launcher is a hostabi.Core.
type Launcher struct {
	o   Options
	now int64
	due int64 // of the launcher's next frame

	// The ticks that hosts see go on when a game starts or ends.
	tick, base uint64

	game       *running
	job        *job
	crt        bool
	full       bool
	turn       turning
	suspended  bool
	done       bool
	pad        padState
	screen     screen
	frame      canvas
	background *image.RGBA
	logos      map[string]*image.RGBA // the bands of imported games, by folder
}

var _ hostabi.Core = (*Launcher)(nil)

// running is the game that plays.
type running struct {
	*library.Game
	core    hostabi.Core
	edition string // its Dir, or demoEdition
	cleanup func() // of the demo's files
}

// frameTime is the launcher's own rate, 60 Hz.
const frameTime = int64(1e9) / 60

// modeSelector is what hosts are told while no game plays (PF_MODE_SELECTOR).
const modeSelector = 1

// New shows the launcher, or starts the game that o names, on host clock ns.
func New(o Options, ns int64) (*Launcher, error) {
	if err := o.Library.Tidy(); err != nil {
		return nil, err
	}
	l := &Launcher{o: o, now: ns, due: ns, background: backdrop(), logos: map[string]*image.RGBA{}}
	l.frame = canvas{image.NewRGBA(image.Rect(0, 0, width, height))}
	l.screen.pointer = image.Pt(width/2, height-60)
	l.loadTurn()
	l.refresh()
	if l.goOn(); l.game != nil {
		l.draw()
		return l, nil
	}
	if o.Game != "" {
		at := l.indexOf(o.Game)
		if at < 0 {
			return nil, fmt.Errorf("unknown game %q", o.Game)
		}
		l.screen.band = at
		if have := l.screen.bands[at].have; len(have) != 0 {
			l.play(l.games()[at], have[0])
		} else {
			l.o.Game = "" // it has to be imported first
			l.enterGame()
		}
	}
	l.draw()
	return l, nil
}

func (l *Launcher) games() []*library.Game { return l.o.Library.Games }

func (l *Launcher) indexOf(id string) int {
	for i, g := range l.games() {
		if g.ID == id {
			return i
		}
	}
	return -1
}

// play starts an imported edition.
func (l *Launcher) play(g *library.Game, e library.Edition) {
	l.start(g, e.Dir, l.o.Library.Data(g, e), nil)
}

func (l *Launcher) playDemo(g *library.Game) {
	dir, cleanup, err := g.Demo()
	if err != nil {
		l.fail(g.Name+" did not start", err)
		return
	}
	l.start(g, demoEdition, dir, cleanup)
}

func (l *Launcher) start(g *library.Game, edition, data string, cleanup func()) {
	core, err := g.Load(data, l.o.Library.State(g), l.now)
	if err != nil {
		if cleanup != nil {
			cleanup()
		}
		l.fail(g.Name+" did not start", err)
		return
	}
	l.screen.popups = nil
	l.game = &running{Game: g, core: core, edition: edition, cleanup: cleanup}
	core.SetCRTSupport(l.crt)
	core.SetPresentation(l.full)
	l.turnGame()
	l.base = l.tick + 1
	l.check(l.pad.replay(core))
	if l.suspended && l.game != nil {
		l.check(core.Suspend())
	}
}

// end closes the game and shows the launcher again. why is what ended it, nil
// when the player left.
func (l *Launcher) end(why error) {
	g := l.game
	l.game = nil
	if err := g.close(); why == nil {
		why = err
	}
	l.tick++
	l.due = l.now
	l.refresh()
	l.draw()
	if why != nil {
		l.o.Game = "" // stay, to show it
		l.fail(g.Name+" stopped", why)
	}
	if l.o.Game != "" {
		l.done = true
	}
}

func (r *running) close() error {
	var why error
	if ended, ok := r.core.(interface{ Err() error }); ok {
		why = ended.Err()
	}
	err := r.core.Close()
	if r.cleanup != nil {
		r.cleanup()
	}
	return errors.Join(why, err)
}

// check ends a game that reports an error, with a message instead of taking
// the launcher with it.
func (l *Launcher) check(err error) {
	if err != nil && l.game != nil {
		l.end(err)
	}
}

// Shape is the size a frame is shown in (desktop.LogicalSize).
func (l *Launcher) Shape(frame image.Point) image.Point {
	if l.game != nil {
		return l.game.Shape(frame)
	}
	return frame
}

func (l *Launcher) Close() error {
	if l.job != nil {
		l.job.cancel()
		// Files are left in a half-way state only in folders that Tidy removes.
		l.job = nil
	}
	if !l.suspended {
		l.forget() // the player quits; otherwise the system may have ended it
	}
	if l.game == nil {
		return nil
	}
	g := l.game
	l.game = nil
	return g.close()
}

func (l *Launcher) Suspend() error {
	l.suspended = true
	l.pad.release()
	if l.game != nil {
		l.check(l.game.core.Suspend())
	}
	l.note()
	return nil
}

func (l *Launcher) Resume(ns int64) error {
	l.suspended, l.now, l.due = false, ns, ns
	l.forget()
	if l.game != nil {
		l.check(l.game.core.Resume(ns))
	}
	return nil
}

func (l *Launcher) SetAction(action uint32, down bool) error {
	if l.game != nil {
		l.check(l.game.core.SetAction(action, down))
		return nil
	}
	// The flippers' keys choose too: on a Mac the side arrows are among them.
	switch {
	case down && action == hostabi.Left:
		l.command(goLeft)
	case down && action == hostabi.Right:
		l.command(goRight)
	}
	return nil
}

// anyKey is the make code of all keys that have none of their own.
const anyKey = 127

func (l *Launcher) Key(code uint8) {
	if l.game == nil {
		l.key(code)
		return
	}
	switch {
	case code == keyTab && !l.game.Tab,
		(code == keyLeft || code == keyRight) && !l.game.SideArrows,
		(code == keyCapsLock || code == keyLeftShift || code == keyRightShift || code == keyCtrl) && !l.game.Modifiers:
		code = anyKey
	}
	l.game.core.Key(code)
}

func (l *Launcher) Release() {
	if l.game != nil {
		l.game.core.Release()
	}
}

func (l *Launcher) Gamepad(kind, a, b int) error {
	pressed := l.pad.take(kind, a, b)
	if l.game != nil {
		l.check(l.game.core.Gamepad(kind, a, b))
		return nil
	}
	if pressed < 0 || l.suspended {
		return nil
	}
	if c, ok := map[int]command{
		gamepad.A: accept, gamepad.Start: accept, gamepad.B: leave, gamepad.Back: leave,
		gamepad.Up: goUp, gamepad.Down: goDown, gamepad.Left: goLeft, gamepad.Right: goRight,
		gamepad.LeftShoulder: goLeft, gamepad.RightShoulder: goRight, gamepad.Y: importGame,
	}[pressed]; ok {
		l.command(c)
	}
	return nil
}

func (l *Launcher) MouseDelta(dx, dy int32) {
	if l.game != nil {
		hostabi.MouseDelta(l.game.core, dx, dy)
		return
	}
	l.motion(int(dx), int(dy))
}

func (l *Launcher) PlungerDelta(delta int32) { l.MouseDelta(0, delta) }

func (l *Launcher) PlungerTarget(target int32) {
	if l.game != nil {
		l.game.core.PlungerTarget(target)
	}
}

func (l *Launcher) PlungerFire() {
	if l.game != nil {
		l.game.core.PlungerFire()
		return
	}
	l.click()
}

// Advance runs the game, or draws the launcher when a frame is due.
func (l *Launcher) Advance(ns int64, pcm func([]byte) error) error {
	l.now = ns
	l.collect()
	if l.game != nil {
		if err := l.game.core.Advance(ns, pcm); err != nil {
			l.end(err)
			return nil
		}
		l.watchTurn()
		state := l.game.core.State()
		l.tick = l.base + state.Tick
		if state.Done {
			l.end(nil)
		}
		return nil
	}
	if ns < l.due {
		return nil
	}
	l.due += frameTime
	if l.due < ns {
		l.due = ns + frameTime // after a stall
	}
	l.tick++
	l.draw()
	return nil
}

// Next is the host clock of the next frame, for hosts that sleep until it.
func (l *Launcher) Next() int64 {
	if l.game == nil {
		return l.due
	}
	if pace, ok := l.game.core.(interface{ Next() int64 }); ok {
		return pace.Next()
	}
	return l.now + frameTime/2
}

// AudioSource changes with the game and with its music.
func (l *Launcher) AudioSource() any {
	if l.game == nil {
		return nil
	}
	if source, ok := l.game.core.(interface{ AudioSource() any }); ok {
		return source.AudioSource()
	}
	return l.game
}

func (l *Launcher) Frame() *image.RGBA {
	if l.game != nil {
		return l.game.core.Frame()
	}
	return l.frame.RGBA
}

func (l *Launcher) SetCRTSupport(supported bool) {
	l.crt = supported
	if l.game != nil {
		l.game.core.SetCRTSupport(supported)
	}
}

func (l *Launcher) SetPresentation(full bool) {
	l.full = full
	if l.game != nil {
		l.game.core.SetPresentation(full)
	}
}

func (l *Launcher) State() hostabi.State {
	if l.game != nil {
		s := l.game.core.State()
		s.Tick, s.Done, s.Suspended = l.tick, false, l.suspended
		return s
	}
	return hostabi.State{Tick: l.tick, Mode: modeSelector, Table: uint32(l.screen.band), Suspended: l.suspended, Done: l.done,
		// the system's chooser needs the system's pointer
		MouseActive: !l.suspended && !l.picking(), Gamepad: l.pad.connected}
}

// Playing is the ID of the game that plays, or "".
func (l *Launcher) Playing() string {
	if l.game == nil {
		return ""
	}
	return l.game.ID
}

// padState is what a game that starts must be told about the gamepad.
type padState struct {
	connected bool
	down      int // a bit for each button
	family    int
	glyphs    map[int][2]int
}

// Kinds of the hosts' gamepad events (pf_engine_gamepad).
const (
	padButton = iota
	padAxis
	padConnect
	padDisconnect
	padFamily
	padGlyph
)

// take notes an event and returns the button that went down, or -1.
func (p *padState) take(kind, a, b int) int {
	switch kind {
	case padButton:
		p.connected = true
		if a < 0 || a > 16 {
			return -1
		}
		was := p.down&(1<<a) != 0
		if b == 0 {
			p.down &^= 1 << a
			return -1
		}
		p.down |= 1 << a
		if !was {
			return a
		}
	case padAxis:
		p.connected = true
		if a == 4 || a == 5 {
			if button := 15 + a - 4; b > 8000 {
				p.down |= 1 << button
			} else {
				p.down &^= 1 << button
			}
		}
	case padConnect:
		*p = padState{connected: true, down: a}
	case padDisconnect:
		*p = padState{}
	case padFamily:
		p.family = a
	case padGlyph:
		if p.glyphs == nil {
			p.glyphs = map[int][2]int{}
		}
		p.glyphs[a] = [2]int{a, b}
	}
	return -1
}

func (p *padState) release() { p.down = 0 }

// replay tells a game that starts of the gamepad. Buttons that are still down,
// from starting it, are none that it has seen pressed.
func (p *padState) replay(core hostabi.Core) error {
	if !p.connected {
		return nil
	}
	err := core.Gamepad(padConnect, p.down, 0)
	if p.family != 0 {
		err = errors.Join(err, core.Gamepad(padFamily, p.family, 0))
	}
	for _, g := range p.glyphs {
		err = errors.Join(err, core.Gamepad(padGlyph, g[0], g[1]))
	}
	return err
}
