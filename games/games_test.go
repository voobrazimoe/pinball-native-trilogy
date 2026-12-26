package games

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

	"pinballtrilogy/launcher"
	"pinballtrilogy/library"
)

// shot saves the picture in TRILOGY_SHOTS, if that is set.
func shot(t *testing.T, l *launcher.Launcher, name string) {
	t.Helper()
	dir := os.Getenv("TRILOGY_SHOTS")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	l.Advance(l.Next(), nil) // what the last key changed
	if err := png.Encode(f, l.Frame()); err != nil {
		t.Fatal(err)
	}
}

// player runs a launcher on a clock of its own.
type player struct {
	*launcher.Launcher
	t   *testing.T
	now int64
	pcm int // bytes of sound that is not silence
}

func (p *player) run(d time.Duration) {
	p.t.Helper()
	for end := p.now + int64(d); p.now < end; {
		p.now += int64(time.Second / 60)
		if err := p.Advance(p.now, func(b []byte) error {
			for _, v := range b {
				if v != 0 {
					p.pcm++
				}
			}
			return nil
		}); err != nil {
			p.t.Fatal(err)
		}
	}
}

// until runs until the launcher shows or a game plays, as ok tells.
func (p *player) until(what string, ok func() bool) {
	p.t.Helper()
	for range 2000 {
		if ok() {
			return
		}
		p.run(time.Second / 60)
		time.Sleep(20 * time.Millisecond) // for work in the background
	}
	p.t.Fatalf("no %s; playing %q", what, p.Playing())
}

func start(t *testing.T, root, source string) *player {
	t.Helper()
	l, err := launcher.New(launcher.Options{Library: &library.Library{Root: root, Games: All()}, Version: "test",
		Pick: func(string) (string, error) { return source, nil }}, 0)
	if err != nil {
		t.Fatal(err)
	}
	l.SetCRTSupport(true)
	return &player{Launcher: l, t: t}
}

const (
	esc, enter, space, f1, y = 0x01, 0x1C, 0x39, 0x3B, 0x15
	keyV                     = 0x2F
	right, down              = 0x4D, 0x50
)

// The demo needs no files of the player's: the launcher plays it, and is back
// when it ends.
func TestDemo(t *testing.T) {
	p := start(t, t.TempDir(), "")
	defer p.Close()
	shot(t, p.Launcher, "empty")
	p.Key(f1 + 1) // Fantasies
	shot(t, p.Launcher, "import-fantasies")
	p.Key(down)
	p.Key(enter)
	if p.Playing() != "fantasies" {
		t.Fatalf("playing %q", p.Playing())
	}
	ticks := p.State().Tick
	p.run(5 * time.Second)
	if p.State().Tick <= ticks || p.pcm == 0 {
		t.Errorf("ticks %d to %d, %d bytes of sound", ticks, p.State().Tick, p.pcm)
	}
	leave(p)
}

// A program that the system ends in the background comes back to its game.
func TestGoesOn(t *testing.T) {
	root := t.TempDir()
	p := start(t, root, "")
	p.Key(f1 + 1)
	p.Key(down)
	p.Key(enter) // the demo
	p.run(time.Second)
	p.Key(space)
	p.run(time.Second)
	p.Key(f1)
	p.run(5 * time.Second)
	p.Key(f1) // one player
	p.run(3 * time.Second)
	was := p.State()
	p.Suspend()
	// no Close: the process is gone
	next := start(t, root, "")
	if next.Playing() != "fantasies" {
		t.Fatalf("playing %q; was %+v", next.Playing(), was)
	}
	if now := next.State(); now.Table != was.Table || now.Mode == 0 {
		t.Errorf("came back to %+v from %+v", now, was)
	}
	shot(t, next.Launcher, "goes-on")
	if err := next.Close(); err != nil {
		t.Error(err)
	}
	last := start(t, root, "")
	defer last.Close()
	if last.Playing() != "" {
		t.Error("a game that was closed comes back")
	}
}

// leave presses what quits each game until the launcher is back.
func leave(p *player) {
	p.t.Helper()
	ticks := p.State().Tick
	for range 30 {
		if p.Playing() == "" {
			if p.State().Done || p.State().Tick <= ticks || p.Frame().Rect != image.Rect(0, 0, 640, 480) {
				p.t.Errorf("back with %+v, frame %v", p.State(), p.Frame().Rect)
			}
			return
		}
		p.Key(space)
		p.run(time.Second)
		if p.Playing() == "" {
			continue
		}
		p.Key(esc)
		p.run(time.Second)
	}
	p.t.Fatalf("%s does not end", p.Playing())
}

// TRILOGY_SOURCE is a folder with the originals of all three games, in any
// form; TRILOGY_DOS one with the DOS folders of both parts of Dreams and of
// Fantasies.
func TestAll(t *testing.T) {
	source := os.Getenv("TRILOGY_SOURCE")
	if source == "" {
		t.Skip("TRILOGY_SOURCE not set")
	}
	root := t.TempDir()
	p := start(t, root, source)
	for range All() { // to the buttons below the games
		p.Key(down)
	}
	p.Key(enter)
	shot(t, p.Launcher, "import-folder")
	p.Key(enter)
	p.until("import", func() bool {
		p.Key(esc + 100)
		return len(entries(filepath.Join(root, "illusions", "Data"))) != 0 && !busy(root)
	})
	p.run(time.Second)
	shot(t, p.Launcher, "imported")
	p.Key(esc)
	p.run(time.Second)
	shot(t, p.Launcher, "ready")
	haveLogos(t, root)
	p.MouseDelta(-100, -200)
	p.run(time.Second)
	p.Key(0x1E)
	p.run(time.Second)
	shot(t, p.Launcher, "about")
	p.Key(esc)
	for round := range 2 { // each can start again after the others
		for i, g := range All() {
			p.pcm = 0
			p.Key(uint8(f1 + i))
			if p.Playing() != g.ID {
				t.Fatalf("playing %q, not %s", p.Playing(), g.ID)
			}
			p.run(20 * time.Second)
			if round == 0 {
				shot(t, p.Launcher, g.ID)
			}
			if p.pcm == 0 {
				t.Errorf("%s is silent", g.ID)
			}
			t.Log(g.ID, p.Frame().Rect, p.Shape(p.Frame().Rect.Size()))
			leave(p)
		}
	}
	if err := p.Close(); err != nil {
		t.Error(err)
	}
	for i, g := range All() {
		if g.Suspended != nil {
			goesOn(t, root, g.ID, uint8(f1+i))
		}
	}
}

// goesOn plays a game that keys start in the launcher, ends the program as the
// system does, and wants the next one to come back to it.
func goesOn(t *testing.T, root, id string, keys ...uint8) {
	t.Helper()
	p := start(t, root, "")
	for _, k := range keys {
		p.Key(k)
	}
	if p.Playing() != id {
		t.Fatalf("playing %q, not %s", p.Playing(), id)
	}
	inGame := func() bool {
		p.Suspend()
		_, err := os.Stat(filepath.Join(root, "suspended-game.txt"))
		if err != nil {
			p.now += int64(time.Second)
			p.Resume(p.now)
		}
		return err == nil
	}
	for n := 0; !inGame(); n++ {
		if n == 60 {
			t.Fatalf("%s: no game begins; %+v", id, p.State())
		}
		p.Key([]uint8{space, f1}[n%2])
		p.run(2 * time.Second)
	}
	was := p.State()
	// no Close: the process is gone
	next := start(t, root, "")
	defer next.Close()
	defer turns(next, id)
	defer wholeTable(next, id)
	if next.Playing() != id {
		t.Errorf("%s does not come back, but %q", id, next.Playing())
		return
	}
	next.run(time.Second)
	if now := next.State(); now.Table != was.Table || now.Mode != was.Mode {
		t.Errorf("%s came back to %+v from %+v", id, now, was)
	}
	shot(t, next.Launcher, "goes-on-"+id)
}

// turns gives the game the launcher's turn of the picture, which shows the
// whole table, and takes it back.
func turns(p *player, id string) {
	p.t.Helper()
	height := func() int {
		p.run(time.Second / 2)
		return p.Shape(p.Frame().Rect.Size()).Y
	}
	before := height()
	p.SetTurnSupport(true)
	p.SetTurn(hostabi.TurnLeft)
	if turned := height(); turned <= before || p.Turn() != hostabi.TurnLeft {
		p.t.Errorf("%s: turned, the height is %d after %d, and the turn %v", id, turned, before, p.Turn())
	}
	p.SetTurn(hostabi.TurnNone)
	if again := height(); again != before || p.Turn() != hostabi.TurnNone {
		p.t.Errorf("%s: turned back, the height is %d, not %d, and the turn %v", id, again, before, p.Turn())
	}
}

// wholeTable switches a table to the whole view and back with V.
func wholeTable(p *player, id string) {
	p.t.Helper()
	height := func() int {
		p.run(time.Second / 2)
		return p.Shape(p.Frame().Rect.Size()).Y
	}
	before := height()
	p.Key(keyV)
	other := height()
	shot(p.t, p.Launcher, "view-"+id)
	p.Key(keyV)
	if again := height(); other == before || again != before {
		p.t.Errorf("%s: V changes the height from %d to %d and then to %d", id, before, other, again)
	}
}

func TestEditions(t *testing.T) {
	source := os.Getenv("TRILOGY_DOS")
	if source == "" {
		t.Skip("TRILOGY_DOS not set")
	}
	root := t.TempDir()
	lib := &library.Library{Root: root, Games: All()}
	if _, err := launcher.Import(lib, source, func(s string) { t.Log(s) }); err != nil {
		t.Fatal(err)
	}
	p := start(t, root, "")
	defer p.Close()
	shot(t, p.Launcher, "two-games")
	haveLogos(t, root)
	for i := range 2 {
		p.Key(f1)
		if i == 0 {
			shot(t, p.Launcher, "editions")
		} else {
			p.Key(down)
		}
		p.Key(enter)
		if p.Playing() != "dreams" {
			t.Fatal("Dreams does not play")
		}
		p.run(5 * time.Second)
		leave(p)
	}
	goesOn(t, root, "dreams", f1, enter)
	goesOn(t, root, "dreams", f1, down, enter)
	// the third one is not there
	p.Key(f1 + 2)
	if p.Playing() != "" {
		t.Error("Illusions plays without its files")
	}
	shot(t, p.Launcher, "import-illusions")
}

// haveLogos checks that every imported edition gives its logo.
func haveLogos(t *testing.T, root string) {
	t.Helper()
	lib := &library.Library{Root: root, Games: All()}
	for _, g := range lib.Games {
		for _, e := range lib.Installed(g) {
			logo, err := g.Logo(lib.Data(g, e))
			if err != nil {
				t.Errorf("%s: %v", e.Name, err)
				continue
			}
			if all := logo.Picture.Rect; !logo.Name.In(all) || !logo.Ground.In(all) || logo.Name.Empty() || logo.Ground.Empty() {
				t.Errorf("%s: %v and %v in %v", e.Name, logo.Name, logo.Ground, all)
			}
		}
	}
}

func entries(dir string) []os.DirEntry { e, _ := os.ReadDir(dir); return e }

func busy(root string) bool {
	for _, dir := range []string{root, filepath.Join(root, "illusions")} {
		for _, e := range entries(dir) {
			if e.Name()[0] == '.' {
				return true
			}
		}
	}
	return false
}
