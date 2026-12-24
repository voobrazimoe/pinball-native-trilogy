//go:build darwin

// Command ptengine is the engine library that the macOS app links
// (-buildmode=c-archive). The host is shared with the single games; this
// package plugs the launcher in where they plug in their game.
package main

/*
#include <stdlib.h>
// From hosts/macos/storage.m: NULL when the player cancels, else allocated.
extern char *pt_pick(char *title);
*/
import "C"

import (
	"image"
	"unsafe"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/settings"

	"pinballtrilogy/games"
	"pinballtrilogy/launcher"
	"pinballtrilogy/library"
)

// version is set by the release build.
var version = "dev"

// current is the app's only core. The host makes and calls it on the main
// thread, as it does pt_logical_height.
var current *launcher.Launcher

func init() {
	hostabi.Register(func(_, state string, ns int64) (hostabi.Core, error) {
		l, err := launcher.New(launcher.Options{
			Library: &library.Library{Root: state, Games: games.All()},
			Pick:    pick, Version: version,
		}, ns)
		if err != nil {
			return nil, err
		}
		current = l
		return l, nil
	})
}

// pick runs on a goroutine of its own; pt_pick waits for the main thread.
func pick(title string) (string, error) {
	text := C.CString(title)
	defer C.free(unsafe.Pointer(text))
	chosen := C.pt_pick(text)
	if chosen == nil {
		return "", nil
	}
	defer C.free(unsafe.Pointer(chosen))
	return C.GoString(chosen), nil
}

// pt_logical_height is the height that a frame is shown in. It depends on the
// game that plays.
//
//export pt_logical_height
func pt_logical_height(width, height C.int) C.int {
	if current == nil {
		return height
	}
	return C.int(current.Shape(image.Pt(int(width), int(height))).Y)
}

// pt_launcher_fullscreen is 1 or 0 from settings.ini, or -1 on an error.
//
//export pt_launcher_fullscreen
func pt_launcher_fullscreen(state *C.char) C.int {
	on, err := settings.LoadLauncherFullscreen(C.GoString(state))
	switch {
	case err != nil:
		return -1
	case on:
		return 1
	}
	return 0
}

//export pt_launcher_save_fullscreen
func pt_launcher_save_fullscreen(state *C.char, on C.int) C.int {
	if settings.SaveLauncherFullscreen(C.GoString(state), on != 0) != nil {
		return 0
	}
	return 1
}

func main() {}
