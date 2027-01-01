package launcher

import (
	"errors"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

	"pinballtrilogy/library"
)

// stub is a game that only notes what it is told.
type stub struct {
	hostabi.Core
	keys    []uint8
	pad     []int
	crt     bool
	done    bool
	closed  bool
	fails   error
	frame   *image.RGBA
	suspend bool
	turns   bool
	turn    hostabi.Turn
}

func (s *stub) Close() error                            { s.closed = true; return nil }
func (s *stub) Suspend() error                          { s.suspend = true; return nil }
func (s *stub) Resume(int64) error                      { s.suspend = false; return nil }
func (s *stub) SetAction(uint32, bool) error            { return nil }
func (s *stub) Key(k uint8)                             { s.keys = append(s.keys, k) }
func (s *stub) Gamepad(kind, a, b int) error            { s.pad = append(s.pad, kind, a, b); return nil }
func (s *stub) PlungerDelta(int32)                      {}
func (s *stub) PlungerFire()                            {}
func (s *stub) Advance(int64, func([]byte) error) error { return s.fails }
func (s *stub) Frame() *image.RGBA                      { return s.frame }
func (s *stub) SetCRTSupport(on bool)                   { s.crt = on }
func (s *stub) SetTurnSupport(on bool)                  { s.turns = on }
func (s *stub) Turn() hostabi.Turn                      { return s.turn }
func (s *stub) SetTurn(t hostabi.Turn)                  { s.turn = t }
func (s *stub) SetPresentation(bool)                    {}
func (s *stub) State() hostabi.State                    { return hostabi.State{Tick: 3, Mode: 5, Done: s.done} }

type fixture struct {
	*Launcher
	stubs map[string]*stub
	fail  error // of the next start
	now   int64

	noLogo bool
}

var logoColor = color.RGBA{0xFF, 0, 0xFF, 0xFF}

func (f *fixture) step() {
	f.now += frameTime
	f.Advance(f.now, nil)
}

// a launcher whose games are there when their folder has a file "game"
func setup(t *testing.T, there ...string) *fixture {
	t.Helper()
	f := &fixture{stubs: map[string]*stub{}}
	has := func(dir string) bool { _, err := os.Stat(filepath.Join(dir, "game")); return err == nil }
	lib := &library.Library{Root: t.TempDir()}
	for _, id := range []string{"dreams", "fantasies", "illusions"} {
		lib.Games = append(lib.Games, &library.Game{ID: id, Name: "Pinball " + id,
			Editions: []library.Edition{{Dir: "Data", Name: "Pinball " + id, Whole: true}},
			Found: func(trail []string) string {
				if dir := trail[len(trail)-1]; filepath.Base(dir) == id && has(dir) {
					return "Data"
				}
				return ""
			},
			Copy:    func(trail []string, stage string) error { return os.CopyFS(stage, os.DirFS(trail[len(trail)-1])) },
			Check:   func(string) error { return nil },
			Ready:   has,
			Explain: func(string) error { return nil },
			Load: func(string, string, int64) (hostabi.Core, error) {
				if f.fail != nil {
					return nil, f.fail
				}
				f.stubs[id] = &stub{frame: image.NewRGBA(image.Rect(0, 0, 320, 200))}
				return f.stubs[id], nil
			},
			Logo: func(data string) (library.Logo, error) {
				if f.noLogo {
					return library.Logo{}, errors.New("an old import")
				}
				img := image.NewRGBA(image.Rect(0, 0, 320, 200))
				canvas{img}.fill(img.Rect, logoColor)
				return library.Logo{Picture: img, Name: image.Rect(50, 40, 270, 160), Ground: image.Rect(0, 0, 40, 200)}, nil
			},
			Shape:      func(p image.Point) image.Point { return image.Pt(p.X, p.Y*2) },
			Tab:        id != "fantasies",
			SideArrows: id == "illusions",
			Modifiers:  id == "illusions",
		})
	}
	src := t.TempDir()
	for _, id := range there {
		dir := filepath.Join(src, id)
		os.MkdirAll(dir, 0o700)
		os.WriteFile(filepath.Join(dir, "game"), nil, 0o600)
	}
	l, err := New(Options{Library: lib, Pick: func(string) (string, error) { return src, nil }}, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.Launcher = l
	return f
}

func (f *fixture) importAllNow(t *testing.T) {
	t.Helper()
	f.importAll()
	f.Key(keyEnter)
	for range 500 {
		if f.job == nil {
			break
		}
		time.Sleep(2 * time.Millisecond)
		f.step()
	}
	if f.job != nil || f.popup() == nil {
		t.Fatal("the import does not end")
	}
	f.Key(keyEsc)
}

func TestImportsAndPlaysAnySet(t *testing.T) {
	ids := []string{"dreams", "fantasies", "illusions"}
	for set := range 8 {
		var there []string
		for i, id := range ids {
			if set&(1<<i) != 0 {
				there = append(there, id)
			}
		}
		f := setup(t, there...)
		f.importAllNow(t)
		for i, id := range ids {
			f.Key(uint8(keyF1 + i))
			if plays := f.Playing() == id; plays != (set&(1<<i) != 0) {
				t.Errorf("set %d: %s plays: %v", set, id, plays)
			}
			if s := f.stubs[id]; s != nil {
				s.done = true
				f.step()
				if !s.closed || f.Playing() != "" || f.State().Done {
					t.Errorf("%s: closed %v, playing %q, %+v", id, s.closed, f.Playing(), f.State())
				}
			} else {
				f.Key(keyEsc) // the import popup
			}
		}
	}
}

func TestPassesOn(t *testing.T) {
	f := setup(t, "dreams", "fantasies", "illusions")
	f.SetCRTSupport(true)
	f.importAllNow(t)
	f.Gamepad(padConnect, 0, 0)
	f.Gamepad(padFamily, 1, 0)
	f.Gamepad(padButton, 14, 1) // to the right: Fantasies
	f.Gamepad(padButton, 0, 1)
	s := f.stubs["fantasies"]
	if s == nil {
		t.Fatal("the gamepad starts no game")
	}
	// the button that started it is down, and not pressed in the game
	if want := []int{padConnect, 1<<14 | 1, 0, padFamily, 1, 0}; !equal(s.pad, want) {
		t.Errorf("gamepad %v, want %v", s.pad, want)
	}
	for _, k := range []uint8{keyTab, keyLeft, keyCapsLock, keyLeftShift, keyRightShift, keyCtrl, keyUp} {
		f.Key(k)
	}
	if string(s.keys) != string([]byte{anyKey, anyKey, anyKey, anyKey, anyKey, anyKey, keyUp}) || !s.crt {
		t.Errorf("keys %v, CRT %v", s.keys, s.crt)
	}
	if got := f.Shape(image.Pt(320, 200)); got != image.Pt(320, 400) {
		t.Error("shape", got)
	}
	before := f.State().Tick
	f.step()
	if f.State().Tick <= before {
		t.Error("the ticks went back")
	}
	f.Suspend()
	if !s.suspend || !f.State().Suspended {
		t.Error("not suspended")
	}
}

func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// A game that fails does not take the launcher with it.
func TestFailures(t *testing.T) {
	f := setup(t, "dreams")
	f.importAllNow(t)
	f.fail = errors.New("no such table")
	f.Key(keyF1)
	if f.Playing() != "" || f.popup() == nil {
		t.Error("a failed start is not shown")
	}
	f.Key(keyEsc)
	f.fail = nil
	f.Key(keyF1)
	f.stubs["dreams"].fails = errors.New("broken")
	f.step()
	if f.Playing() != "" || f.popup() == nil || !f.stubs["dreams"].closed || f.State().Done {
		t.Error("a game that stopped is not shown")
	}
}

func TestQuit(t *testing.T) {
	f := setup(t)
	f.Key(keyEsc)
	if f.State().Done {
		t.Error("quits without a question")
	}
	f.Key(keyEsc) // stays
	f.Key(keyEsc)
	f.Key(keyEnter)
	if !f.State().Done {
		t.Error("does not quit")
	}
}

// The mouse reaches every band and button, and all text fits.
func TestMouse(t *testing.T) {
	f := setup(t)
	f.MouseDelta(-2000, -2000)
	at := bandRects(3)[1].Min.Add(image.Pt(20, 20))
	f.MouseDelta(int32(2*at.X), int32(2*at.Y))
	f.step()
	if f.screen.band != 1 || f.screen.pointer != at {
		t.Errorf("band %d, pointer %v", f.screen.band, f.screen.pointer)
	}
	f.PlungerFire()
	if p := f.popup(); p == nil || p.title != "Import Pinball fantasies" {
		t.Error("a click opens nothing")
	}
	f.about()
	f.step()
	if p := f.popup(); p.rects[0].Max.Y > height || len(p.lines) > (height-24-2*popupMargin-34-itemHeight-10)/line {
		t.Errorf("the About text is too long: %d lines, %v", len(p.lines), p.rects)
	}
}

// A band shows the logo of an imported game, over its whole width, and the
// muted name of one that is not there.
func TestBands(t *testing.T) {
	f := setup(t, "fantasies")
	muted := f.screen.bands[1].picture
	f.importAllNow(t)
	for i, b := range f.screen.bands {
		if b.picture.Rect != image.Rect(0, 0, width, bandHeight) {
			t.Error("size", b.picture.Rect)
		}
		for _, x := range []int{0, width / 4, width / 2, width - 1} {
			if logo := b.picture.RGBAAt(x, 1) == logoColor; logo != (i == 1) {
				t.Errorf("band %d at %d: logo %v", i, x, logo)
			}
		}
	}
	old := setup(t, "fantasies")
	old.noLogo = true
	old.importAllNow(t)
	if name := old.screen.bands[1].picture; string(name.Pix) == string(muted.Pix) {
		t.Error("an imported game without a logo looks like one that is not there")
	}
}

// A click plays an imported game, but not in the corner for a new import.
func TestImportAgain(t *testing.T) {
	f := setup(t, "illusions")
	f.importAllNow(t)
	r := bandRects(3)[2]
	f.screen.pointer = importRect(r).Min
	f.PlungerFire()
	if p := f.popup(); p == nil || p.title != "Import Pinball illusions" || f.Playing() != "" {
		t.Error("no import; playing", f.Playing())
	}
	f.Key(keyEsc)
	f.screen.pointer = r.Min
	f.PlungerFire()
	if f.Playing() != "illusions" {
		t.Error("a click does not play")
	}
}

// Up and down reach all bands and the buttons, and come round.
func TestChoosing(t *testing.T) {
	f := setup(t)
	at := func() int {
		if f.screen.row == 1 {
			return 3
		}
		return f.screen.band
	}
	for _, want := range []int{1, 2, 3, 0} {
		if f.Key(keyDown); at() != want {
			t.Errorf("down: %d, want %d", at(), want)
		}
	}
	for _, want := range []int{3, 2, 1, 0} {
		if f.Key(keyUp); at() != want {
			t.Errorf("up: %d, want %d", at(), want)
		}
	}
	f.Key(keyLeft)
	if at() != 2 {
		t.Error("left:", at())
	}
}
