# Building

The games come from their own repositories, each through its package `port`; the window, sound, input and import are the shared `trilogy` module of Pinball Fantasies Native.

- `library`: the imported games on disk, and the import.
- `games`: the three games as the library knows them.
- `launcher`: the launcher's screens. It is a `hostabi.Core` like the games, and passes everything on to the game being played. Each game has a band as wide as the screen: its name in muted letters (`tools/export_lettering.py`), and once it is imported the logo from its own title picture, read from the player's files.
- `cmd/pinballtrilogy`: the Windows and Linux app.
- `cmd/ptengine`, `hosts/macos`: the macOS app.

Check out the three games' repositories beside this one, at the commits in `games.lock`:

    python3 tools/checkout.py

Then, on Linux with Go, a C compiler, SDL2's development files and Python 3,

    python3 tools/build.py --version 0.1.0

makes the Windows and Linux packages in `release/`. On a Mac with the Xcode command line tools

    tools/build_macos.sh universal 0.1.0

makes the app in `build/`. For a plain `go build` use the tags `recomp,pdnative`, after `python3 tools/build.py --check` has generated the table bindings of Pinball Dreams once.

## Tests

    go test -tags recomp,pdnative ./...

needs no original files. With `TRILOGY_SOURCE` (a folder with all three games) and `TRILOGY_DOS` (a folder with the DOS editions of Dreams) the tests also import and play the real games.
