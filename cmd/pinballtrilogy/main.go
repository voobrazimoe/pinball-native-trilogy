//go:build linux || windows

// Command pinballtrilogy is the Windows and Linux app: Pinball Dreams, Pinball
// Fantasies and Pinball Illusions behind one launcher, in one window. Build
// with the tags recomp,pdnative.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/desktop"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/launch"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/settings"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/storage"

	"pinballtrilogy/games"
	"pinballtrilogy/launcher"
	"pinballtrilogy/library"
)

// version is set by the release build.
var version = "dev"

const name = "Pinball Trilogy"

var app = storage.App{Folder: "pinballtrilogy", WindowsFolder: "PinballTrilogy"}

func pick(title string) (string, error) {
	path, err := launch.Pick(title)
	if errors.Is(err, launch.ErrNoChooser) {
		err = launcher.ErrNoChooser
	}
	return path, err
}

func run() error {
	game := flag.String("game", "", "start this game at once: dreams, fantasies or illusions")
	from := flag.String("import", "", "import the games in this folder, CD image or GOG installer, and exit")
	configDir := flag.String("config-dir", "", "folder for the imported games, settings and high scores (default: userdata beside the program)")
	duration := flag.Duration("duration", 0, "close after this long (smoke tests)")
	flag.Parse()
	root, err := app.StateDirectory(*configDir)
	if err != nil {
		return err
	}
	lib := &library.Library{Root: root, Games: games.All()}
	if *from != "" {
		found, err := launcher.Import(lib, *from, func(s string) { fmt.Println(s) })
		if err == nil && !found {
			err = errors.New("no game was found there")
		}
		return err
	}
	start := time.Now()
	clock := func() int64 { return int64(time.Since(start)) }
	core, err := launcher.New(launcher.Options{Library: lib, Pick: pick, Version: version, Game: *game}, clock())
	if err != nil {
		return err
	}
	desktop.Title = name
	desktop.TabKey = 0x0F
	desktop.SideArrows = true
	desktop.ModifierKeys = true
	desktop.LogicalSize = core.Shape
	o := desktop.Options{Clock: clock, Duration: *duration}
	load, save := settings.LoadFullscreen, settings.SaveFullscreen
	if storage.Launched() {
		load, save = settings.LoadLauncherFullscreen, settings.SaveLauncherFullscreen
	}
	o.LoadFullscreen = func() (bool, error) { return load(root) }
	o.SaveFullscreen = func(on bool) error { return save(root, on) }
	if a, err := desktop.OpenAudio(); err != nil {
		fmt.Fprintln(os.Stderr, "Audio output unavailable:", err)
	} else {
		defer a.Close()
		o.Audio = a
	}
	return desktop.Run(core, core.Frame(), o)
}

func main() {
	if err := run(); err != nil {
		report(err)
		os.Exit(1)
	}
}
