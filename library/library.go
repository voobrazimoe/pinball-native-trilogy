// Package library keeps the imported games of the trilogy: which there are,
// where each keeps its files, and the import of one, two or all three from
// whatever the player has.
package library

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/original"
)

// Game is one of the trilogy.
type Game struct {
	ID   string // its folder below the library's
	Name string
	// Editions, the best first. If one is Whole, it has the tables of the rest.
	Editions []Edition
	Sources  []string // what to choose for an import, in short lines

	// Found names the edition (its Dir) whose original files lie in the last
	// folder of trail, or "". Copy imports it into an empty folder.
	Found func(trail []string) string
	Copy  func(trail []string, stage string) error
	// Check says what keeps an imported folder from being played; Ready is
	// quick, for each start. Explain says what a chosen folder lacks.
	Check   func(dir string) error
	Ready   func(dir string) bool
	Explain func(dir string) error

	// Load starts the game in data on host clock ns, keeping what it writes in
	// state. Shape is the size a frame is shown in.
	Load  func(data, state string, ns int64) (hostabi.Core, error)
	Shape func(frame image.Point) image.Point
	// Logo reads the game's own logo from an imported folder.
	Logo func(data string) (Logo, error)
	// Demo, when set, unpacks a demo that can be played without an import.
	Demo func() (dir string, cleanup func(), err error)

	// Suspended, when set, tells whether state holds a game of the edition (its
	// Dir) that the system ended in the background. The next Load restores it.
	Suspended func(state, edition string) bool

	// Tab, SideArrows and Modifiers (Caps Lock, Shift and Ctrl) tell that the
	// game has a use for these keys.
	Tab, SideArrows, Modifiers bool
}

// Edition is a release of a game that is imported on its own.
type Edition struct {
	Dir   string // its folder below the game's
	Name  string
	Whole bool // no other edition adds a table to it
}

// Logo is a picture of the game that fills a 4:3 screen, with the place of the
// game's name in it and a place with nothing but the ground around the name.
type Logo struct {
	Picture      *image.RGBA
	Name, Ground image.Rectangle
}

// Library is the folder with the imported games. Each game has a folder there
// with its settings and high scores, and in it one for each edition, laid out
// as the single game's app does it.
type Library struct {
	Root  string
	Games []*Game
}

// State is the folder in which the game keeps what it writes.
func (l *Library) State(g *Game) string { return filepath.Join(l.Root, g.ID) }

// Data is the folder of an imported edition.
func (l *Library) Data(g *Game, e Edition) string { return filepath.Join(l.State(g), e.Dir) }

// Installed are the game's editions that can be played.
func (l *Library) Installed(g *Game) []Edition {
	var have []Edition
	for _, e := range g.Editions {
		if g.Ready(l.Data(g, e)) {
			have = append(have, e)
		}
	}
	return have
}

const (
	stagePrefix    = ".import-"
	unpackPrefix   = ".original-" // of original.Scanner
	previousSuffix = ".previous"
)

// Tidy makes the game folders and clears up after a program that was ended in
// the middle of an import.
func (l *Library) Tidy() error {
	for _, g := range l.Games {
		if err := os.MkdirAll(l.State(g), 0o700); err != nil {
			return err
		}
		for _, e := range g.Editions {
			data := l.Data(g, e)
			if _, err := os.Stat(data); errors.Is(err, os.ErrNotExist) {
				os.Rename(data+previousSuffix, data)
			}
			os.RemoveAll(data + previousSuffix)
		}
	}
	for _, dir := range append([]string{l.Root}, l.states()...) {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if e.IsDir() && (strings.HasPrefix(e.Name(), stagePrefix) || strings.HasPrefix(e.Name(), unpackPrefix)) {
				os.RemoveAll(filepath.Join(dir, e.Name()))
			}
		}
	}
	return nil
}

func (l *Library) states() (dirs []string) {
	for _, g := range l.Games {
		dirs = append(dirs, l.State(g))
	}
	return dirs
}

// Result is what an import did about one edition, or, with an empty Edition,
// about a game that was not found.
type Result struct {
	Game    *Game
	Edition Edition
	Kept    bool // it was there before, and stays
	Err     error
}

// ErrNotFound is the Err of a game that is not in what was chosen.
var ErrNotFound = errors.New("not found there")

// Import looks through chosen, a folder or a file, for the games in want and
// imports what it finds. An edition that is there already is only replaced with
// replace. Results come in the order of want; err is only for an import that
// could not go on. progress gets short lines on what is happening.
func (l *Library) Import(ctx context.Context, chosen string, want []*Game, replace bool, progress func(string)) (results []Result, err error) {
	chosen, err = filepath.Abs(chosen)
	if err != nil {
		return nil, err
	}
	if l.inside(chosen) {
		return nil, errors.New("this folder is the launcher's own; choose the original game")
	}
	run := &importer{l: l, ctx: ctx, want: want, replace: replace, progress: progress,
		found: map[*Game][]Result{}, at: map[*Game][]string{}}
	scan := &original.Scanner{Temp: l.Root, Visit: run.visit, Unpack: func(name string) error {
		progress("Unpacking " + filepath.Base(name))
		return ctx.Err()
	}}
	progress("Looking through " + filepath.Base(chosen))
	if err := scan.Scan(chosen); err != nil {
		return nil, err
	}
	for _, g := range want {
		if found := run.found[g]; len(found) != 0 {
			results = append(results, found...)
			continue
		}
		results = append(results, Result{Game: g, Err: l.missing(g, chosen, len(want) == 1, scan.Problem())})
	}
	return results, nil
}

// missing says why a game was not found. With a single game it can be told
// what the chosen folder lacks.
func (l *Library) missing(g *Game, chosen string, single bool, problem error) error {
	if problem != nil {
		return problem
	}
	if info, err := os.Stat(chosen); single && err == nil && info.IsDir() {
		if err := g.Explain(chosen); err != nil {
			return err
		}
	}
	return ErrNotFound
}

// inside tells whether dir is the library or in it.
func (l *Library) inside(dir string) bool { return contains(l.Root, dir) }

// contains tells whether dir is root or in it.
func contains(root, dir string) bool {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	if dir, err = filepath.EvalSymlinks(dir); err != nil {
		return false
	}
	rel, err := filepath.Rel(root, dir)
	return err == nil && filepath.IsLocal(rel)
}

type importer struct {
	l        *Library
	ctx      context.Context
	want     []*Game
	replace  bool
	progress func(string)
	found    map[*Game][]Result
	at       map[*Game][]string // the folders in which it was found
}

func (r *importer) visit(p original.Place) (enter bool, err error) {
	if err := r.ctx.Err(); err != nil {
		return false, err
	}
	if r.l.inside(p.Dir()) && !p.Packed {
		return false, nil // the library in a folder that holds it, as a portable one
	}
	done := true
	for _, g := range r.want {
		if r.complete(g) {
			continue
		}
		// An edition may hold what looks like another one: the folders of
		// Dreams Deluxe have both programs of the first two.
		if !r.below(g, p.Trail) {
			if dir := g.Found(p.Trail); dir != "" {
				r.at[g] = append(r.at[g], p.Dir())
				r.take(g, dir, p.Trail)
				if err := r.ctx.Err(); err != nil {
					return false, err
				}
				if p.Packed {
					return false, nil // an image or an installer has one game
				}
			}
		}
		done = done && r.complete(g)
	}
	if done {
		return false, fs.SkipAll
	}
	return true, nil
}

func (r *importer) below(g *Game, trail []string) bool {
	for _, at := range r.at[g] {
		for _, dir := range trail {
			if dir == at {
				return true
			}
		}
	}
	return false
}

// complete tells whether nothing more of the game needs to be looked for.
func (r *importer) complete(g *Game) bool {
	good := 0
	for _, f := range r.found[g] {
		if f.Err != nil {
			continue
		}
		if f.Edition.Whole {
			return true
		}
		good++
	}
	parts := 0
	for _, e := range g.Editions {
		if !e.Whole {
			parts++
		}
	}
	return parts > 0 && good == parts
}

// take imports an edition that was found, unless an earlier folder gave it. A
// folder that failed gives way to a later one.
func (r *importer) take(g *Game, dir string, trail []string) {
	at := 0
	for at < len(r.found[g]) && r.found[g][at].Edition.Dir != dir {
		at++
	}
	if at < len(r.found[g]) && r.found[g][at].Err == nil {
		return
	}
	result := Result{Game: g}
	for _, e := range g.Editions {
		if e.Dir == dir {
			result.Edition = e
		}
	}
	if !r.replace && g.Ready(r.l.Data(g, result.Edition)) {
		result.Kept = true
	} else {
		r.progress("Importing " + result.Edition.Name)
		result.Err = r.l.install(g, trail, r.l.Data(g, result.Edition))
	}
	if at == len(r.found[g]) {
		r.found[g] = append(r.found[g], result)
	} else {
		r.found[g][at] = result
	}
}

// install copies the game to a new folder and checks it there. Only then does
// it take the place of an earlier import.
func (l *Library) install(g *Game, trail []string, to string) error {
	parent := filepath.Dir(to)
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, stagePrefix+"*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := l.copyTo(stage, g, trail); err != nil {
		return err
	}
	if err := g.Check(stage); err != nil {
		return err
	}
	if !g.Ready(stage) {
		return fmt.Errorf("%s was not copied completely", g.Name)
	}
	previous := to + previousSuffix
	os.RemoveAll(previous)
	if err := os.Rename(to, previous); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Rename(stage, to); err != nil {
		os.Rename(previous, to)
		return err
	}
	return os.RemoveAll(previous)
}

// copyTo copies the game to stage. A portable library may lie in the folder of
// the game itself, whose copy must not run into its own.
func (l *Library) copyTo(stage string, g *Game, trail []string) error {
	if !contains(trail[len(trail)-1], l.Root) {
		return g.Copy(trail, stage)
	}
	apart, err := os.MkdirTemp("", "pinballtrilogy-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(apart)
	if err := g.Copy(trail, apart); err != nil {
		return err
	}
	return os.CopyFS(stage, os.DirFS(apart))
}
