package launcher

import (
	"context"
	"errors"
	"path/filepath"
	"sync"

	"pinballtrilogy/library"
)

// ErrNoChooser is what Options.Pick returns on a desktop without a chooser.
var ErrNoChooser = errors.New("no folder chooser was found")

// job is an import in the background: the system's chooser, then the search and
// the copying.
type job struct {
	want    []*library.Game
	cancel  context.CancelFunc
	picked  chan struct{} // closed when the chooser is through
	outcome chan outcome

	mu   sync.Mutex
	text string
}

type outcome struct {
	results []library.Result
	err     error
	nothing bool // the player chose nothing
}

func (j *job) progress(text string) {
	j.mu.Lock()
	j.text = text
	j.mu.Unlock()
}

func (j *job) status() string {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.text
}

// importFrom asks for a folder and imports the games in want from it. replace
// is for the game that the player wants anew.
func (l *Launcher) importFrom(title string, want []*library.Game, replace bool) {
	if l.job != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	j := &job{want: want, cancel: cancel, picked: make(chan struct{}), outcome: make(chan outcome, 1)}
	l.job = j
	pick, lib := l.o.Pick, l.o.Library
	go func() {
		chosen, err := pick(title)
		close(j.picked)
		if err != nil || chosen == "" {
			j.outcome <- outcome{err: err, nothing: err == nil}
			return
		}
		results, err := lib.Import(ctx, chosen, want, replace, j.progress)
		j.outcome <- outcome{results: results, err: err}
	}()
}

// picking tells whether the system's chooser is open.
func (l *Launcher) picking() bool {
	if l.job == nil {
		return false
	}
	select {
	case <-l.job.picked:
		return false
	default:
		return true
	}
}

// collect takes the outcome of an import that is through.
func (l *Launcher) collect() {
	if l.job == nil {
		return
	}
	var out outcome
	select {
	case out = <-l.job.outcome:
	default:
		return
	}
	want := l.job.want
	l.job.cancel()
	l.job = nil
	l.refresh()
	switch {
	case out.nothing:
	case errors.Is(out.err, context.Canceled):
		l.screen.popups = nil
	case out.err != nil:
		l.fail("Nothing was imported", out.err)
	default:
		l.showResults(want, out.results)
	}
}

func (l *Launcher) showResults(want []*library.Game, results []library.Result) {
	p := &popup{title: "Import"}
	good := map[*library.Game]bool{}
	for _, r := range results {
		name := r.Edition.Name
		if name == "" {
			name = r.Game.Name
		}
		switch {
		case r.Err == nil && r.Kept:
			p.add(white, name+": already imported, kept as it is")
			good[r.Game] = true
		case r.Err == nil:
			p.add(white, name+": imported")
			good[r.Game] = true
		case errors.Is(r.Err, library.ErrNotFound):
			p.add(dim, name+": "+r.Err.Error())
		default:
			p.add(red, name+": "+r.Err.Error())
		}
	}
	l.screen.popups = nil
	var only *library.Game // or the first of more
	for i, g := range l.games() {
		if good[g] && only == nil {
			only = g
			l.screen.row, l.screen.card = 0, i
		}
	}
	if len(good) != 0 {
		p.add(dim, "")
		p.add(dim, "The original files were copied and stay unchanged.")
	}
	if len(good) == 1 {
		p.item("Play "+only.Name, func() { l.enterCard() })
	}
	if len(good) < len(want) {
		p.item("Choose another folder", func() {
			var rest []*library.Game
			for _, g := range want {
				if !good[g] {
					rest = append(rest, g)
				}
			}
			l.importFrom("Choose where to look for the games", rest, len(want) == 1)
		})
	}
	p.item("Back", nil)
	l.open(p)
}

// describe is a result as a line of text, for the command line.
func describe(r library.Result) string {
	name := r.Edition.Name
	if name == "" {
		name = r.Game.Name
	}
	switch {
	case r.Err != nil:
		return name + ": " + r.Err.Error()
	case r.Kept:
		return name + ": already imported"
	}
	return name + ": imported"
}

// Import is an import without the screen, for the command line. It reports
// what it does line by line and whether any game was found.
func Import(lib *library.Library, chosen string, say func(string)) (found bool, err error) {
	if err := lib.Tidy(); err != nil {
		return false, err
	}
	results, err := lib.Import(context.Background(), filepath.Clean(chosen), lib.Games, false, say)
	for _, r := range results {
		say(describe(r))
		found = found || r.Err == nil
	}
	return found, err
}
