package launcher

import (
	"fmt"
	"os"
	"strings"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/settings"
)

// The picture can be turned for a monitor on its side while the desktop stays
// wide. The launcher and the games share one setting: a game that starts is
// told of it, and a change in a game's own options holds for all of them.

const turnKey = "rotate" // in settings.ini, as the games have it

type turning struct {
	supported bool
	now       hostabi.Turn
	game      hostabi.Turn // what the game said last
}

var _ hostabi.Turner = (*Launcher)(nil)

func (l *Launcher) loadTurn() {
	text, err := settings.ReadText(l.o.Library.Root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not read the settings:", err)
	}
	l.turn.now = hostabi.ParseTurn(text[turnKey])
}

func (l *Launcher) Turn() hostabi.Turn {
	if !l.turn.supported {
		return hostabi.TurnNone
	}
	return l.turn.now
}

func (l *Launcher) SetTurnSupport(supported bool) {
	l.turn.supported = supported
	l.turnGame()
}

func (l *Launcher) SetTurn(turn hostabi.Turn) {
	l.keepTurn(turn)
	l.turnGame()
}

func (l *Launcher) keepTurn(turn hostabi.Turn) {
	if turn == l.turn.now {
		return
	}
	l.turn.now = turn
	if err := settings.SetText(l.o.Library.Root, [2]string{turnKey, turn.String()}); err != nil {
		fmt.Fprintln(os.Stderr, "could not save the settings:", err)
	}
}

// turnGame tells the game. It may follow a little later.
func (l *Launcher) turnGame() {
	if l.game == nil {
		return
	}
	hostabi.SetTurnSupport(l.game.core, l.turn.supported)
	if l.turn.supported {
		hostabi.SetTurn(l.game.core, l.turn.now)
		l.turn.game = hostabi.TurnOf(l.game.core)
	}
}

// watchTurn takes over what the player chose in the game's options.
func (l *Launcher) watchTurn() {
	if !l.turn.supported {
		return
	}
	if turn := hostabi.TurnOf(l.game.core); turn != l.turn.game {
		l.turn.game = turn
		l.keepTurn(turn)
	}
}

func (l *Launcher) turnLabel() string { return "Rotate: " + strings.ToLower(l.turn.now.Label()) }
