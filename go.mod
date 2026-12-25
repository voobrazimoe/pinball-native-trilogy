module pinballtrilogy

go 1.27.1

require (
	github.com/voobrazimoe/pinball-fantasies-native/trilogy v0.0.0
	golang.org/x/image v0.25.0
	pinballdreams v0.0.0
	pinballfantasies v0.0.0
	pinballillusions v0.0.0
)

require (
	github.com/jfreymuth/oggvorbis v1.0.6 // indirect
	github.com/ulikunitz/xz v0.5.15 // indirect
)

// The three games beside this repository, each checked out at the commit in
// games.lock.
replace (
	github.com/voobrazimoe/pinball-fantasies-native/trilogy => ../pinball-fantasies-native/trilogy
	pinballdreams => ../pinball-dreams-native
	pinballfantasies => ../pinball-fantasies-native
	pinballillusions => ../pinball-illusions-native
)
