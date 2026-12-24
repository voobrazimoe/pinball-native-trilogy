// Package games is the list of the trilogy's games. It needs the build tags of
// Pinball Dreams: recomp,pdnative.
package games

import (
	dreams "pinballdreams/port"
	fantasies "pinballfantasies/port"
	illusions "pinballillusions/port"

	"pinballtrilogy/library"
)

// All are the games in the order in which they came out.
func All() []*library.Game {
	return []*library.Game{
		{
			ID: "dreams", Name: "Pinball Dreams",
			Editions: []library.Edition{
				{Dir: dreams.Deluxe, Name: "Pinball Dreams Deluxe", Whole: true,
					Tables: []string{"Ignition, Steel Wheel", "Beat Box, Nightmare", "Neptune, Safari", "Revenge, Stall Turn"}},
				{Dir: dreams.DOS1, Name: "Pinball Dreams", Tables: []string{"Ignition", "Steel Wheel", "Beat Box", "Nightmare"}},
				{Dir: dreams.DOS2, Name: "Pinball Dreams II", Tables: []string{"Neptune", "Safari", "Revenge", "Stall Turn"}},
			},
			Sources: []string{"the GOG installer or an installed GOG copy,", "a CD folder or image of Dreams Deluxe,", "the DOS folder with PD.EXE or PD2.EXE"},
			Found:   dreams.Found, Copy: dreams.Copy, Check: dreams.Check, Ready: dreams.Ready, Explain: dreams.Explain,
			Load: dreams.Load, Shape: dreams.Shape, Tab: true,
		},
		{
			ID: "fantasies", Name: "Pinball Fantasies",
			Editions: []library.Edition{{Dir: fantasies.Edition, Name: "Pinball Fantasies", Whole: true,
				Tables: []string{"Party Land", "Speed Devils", "Billion Dollar Gameshow", "Stones 'N Bones"}}},
			Sources: []string{"the GOG installer or an installed GOG copy,", "a CD folder or image,", "the DOS folder with INTRO.PRG and TABLE1-4"},
			Found:   fantasies.Found, Copy: fantasies.Copy, Check: fantasies.Check, Ready: fantasies.Ready, Explain: fantasies.Explain,
			Load: fantasies.Load, Shape: fantasies.Shape, Demo: fantasies.Demo,
		},
		{
			ID: "illusions", Name: "Pinball Illusions",
			Editions: []library.Edition{{Dir: illusions.Edition, Name: "Pinball Illusions", Whole: true,
				Tables: []string{"Law 'n Justice", "Babewatch", "Extreme Sports", "The Vikings"}}},
			Sources: []string{"the GOG installer or an installed GOG copy,", "a CD image, or the folder with ILLUSION.EXE", "(the DOS CD version, not the floppy one)"},
			Found:   illusions.Found, Copy: illusions.Copy, Check: illusions.Check, Ready: illusions.Ready, Explain: illusions.Explain,
			Load: illusions.Load, Shape: illusions.Shape, Tab: true, SideArrows: true,
		},
	}
}
