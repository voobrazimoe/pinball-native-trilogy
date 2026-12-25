# Pinball Trilogy

One program for Pinball Dreams, Pinball Fantasies and Pinball Illusions: a launcher that imports the original games and plays them in its own window. It works with any one, two or all three of them.

It is a Go module of its own, nested here until it gets its own repository. The games come from their repositories, each through its package `port`; the window, sound, input and import are the shared `trilogy` module of Pinball Fantasies Native.

- `library`: the imported games on disk, and the import.
- `games`: the three games as the library knows them.
- `launcher`: the launcher's screens. It is a `hostabi.Core` like the games, and passes everything on to the game being played. Each game has a band as wide as the screen: its name in muted letters (`tools/export_lettering.py`), and once it is imported the logo from its own title picture, read from the player's files.
- `cmd/pinballtrilogy`: the Windows and Linux app.
- `cmd/ptengine`, `hosts/macos`: the macOS app.

## Build

Check the three repositories out side by side, the other two at the commits in `games.lock`, then

    python3 trilogy/tools/build.py --version 0.1.0

makes the Windows and Linux packages in `trilogy/release/`. On a Mac `trilogy/tools/build_macos.sh universal 0.1.0` makes the app in `trilogy/build/`. For a plain `go build` in this folder use the tags `recomp,pdnative`; the table bindings of Pinball Dreams must have been generated once (its `docs/recomp.md`).

## Tests

    go test -tags recomp,pdnative ./...

needs no original files. With `TRILOGY_SOURCE` (a folder with all three games) and `TRILOGY_DOS` (a folder with the DOS editions of Dreams) the tests also import and play the real games.
