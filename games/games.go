// Package games is the list of the trilogy's games. It needs the build tags of
// Pinball Dreams: recomp,pdnative.
package games

import (
	"image"

	dreams "pinballdreams/port"
	fantasies "pinballfantasies/port"
	illusions "pinballillusions/port"

	"pinballtrilogy/library"
)

// logo has a game's Logo give the library's type.
func logo(read func(data string) (picture *image.RGBA, name, ground image.Rectangle, err error)) func(string) (library.Logo, error) {
	return func(data string) (l library.Logo, err error) {
		l.Picture, l.Name, l.Ground, err = read(data)
		return l, err
	}
}

// All are the games in the order in which they came out.
func All() []*library.Game {
	return []*library.Game{
		{
			ID: "dreams", Name: "Pinball Dreams",
			Editions: []library.Edition{
				{Dir: dreams.Deluxe, Name: "Pinball Dreams Deluxe", Whole: true},
				{Dir: dreams.DOS1, Name: "Pinball Dreams"},
				{Dir: dreams.DOS2, Name: "Pinball Dreams II"},
			},
			Sources: []string{"the GOG installer or an installed GOG copy,", "a CD folder or image of Dreams Deluxe,", "the DOS folder with PD.EXE or PD2.EXE"},
			Found:   dreams.Found, Copy: dreams.Copy, Check: dreams.Check, Ready: dreams.Ready, Explain: dreams.Explain,
			Load: dreams.Load, Shape: dreams.Shape, Logo: logo(dreams.Logo), Tab: true,
			Suspended: dreams.Suspended,
		},
		{
			ID: "fantasies", Name: "Pinball Fantasies",
			Editions: []library.Edition{{Dir: fantasies.Edition, Name: "Pinball Fantasies", Whole: true}},
			Sources:  []string{"the GOG installer or an installed GOG copy,", "a CD folder or image,", "the DOS folder with INTRO.PRG and TABLE1-4"},
			Found:    fantasies.Found, Copy: fantasies.Copy, Check: fantasies.Check, Ready: fantasies.Ready, Explain: fantasies.Explain,
			Load: fantasies.Load, Shape: fantasies.Shape, Logo: logo(fantasies.Logo), Demo: fantasies.Demo,
			Suspended: fantasies.Suspended,
		},
		{
			ID: "illusions", Name: "Pinball Illusions",
			Editions: []library.Edition{{Dir: illusions.Edition, Name: "Pinball Illusions", Whole: true}},
			Sources:  []string{"the GOG installer or an installed GOG copy,", "a CD or CD32 image, the folder with ILLUSION.EXE,", "or the Amiga version's disk images (ADF, IPF)"},
			Found:    illusions.Found, Copy: illusions.Copy, Check: illusions.Check, Ready: illusions.Ready, Explain: illusions.Explain,
			Load: illusions.Load, Shape: illusions.Shape, Logo: logo(illusions.Logo), Tab: true, SideArrows: true, Modifiers: true,
			Suspended: illusions.Suspended,
		},
	}
}
