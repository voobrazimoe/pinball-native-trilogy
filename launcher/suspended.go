package launcher

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The system may end the program while it is in the background. The games keep
// a game in progress for that; the launcher notes which of them it was, and
// the next start goes on with it instead of showing the bands.

const (
	noteName    = "suspended-game.txt"
	demoEdition = "demo"
)

func (l *Launcher) notePath() string { return filepath.Join(l.o.Library.Root, noteName) }

func (l *Launcher) note() {
	g := l.game
	if g == nil || g.Suspended == nil || !g.Suspended(l.o.Library.State(g.Game), g.edition) {
		l.forget()
		return
	}
	if err := os.WriteFile(l.notePath(), []byte(g.ID+"\n"+g.edition+"\n"), 0o600); err != nil {
		fmt.Fprintln(os.Stderr, "could not note the suspended game:", err)
	}
}

func (l *Launcher) forget() { os.Remove(l.notePath()) }

// goOn starts the game that was noted, once. It is up to the game to restore
// what it kept.
func (l *Launcher) goOn() {
	text, err := os.ReadFile(l.notePath())
	if err != nil {
		return
	}
	l.forget()
	id, edition, _ := strings.Cut(strings.TrimSpace(string(text)), "\n")
	at := l.indexOf(id)
	if at < 0 || l.o.Game != "" && l.o.Game != id {
		return
	}
	g := l.games()[at]
	if g.Suspended == nil || !g.Suspended(l.o.Library.State(g), edition) {
		return
	}
	l.screen.band = at
	if edition == demoEdition && g.Demo != nil {
		l.playDemo(g)
		return
	}
	for _, e := range l.screen.bands[at].have {
		if e.Dir == edition {
			l.play(g, e)
		}
	}
}
