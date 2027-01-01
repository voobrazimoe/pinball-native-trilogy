# Pinball Trilogy Native

**English** | [Русский](README.ru.md)

**Pinball Dreams**, **Pinball Fantasies** and **Pinball Illusions** in one native program for Windows, Linux and macOS. It has one launcher and one import for all three, and works with any one, two or all of them.

<p align="center"><img src="docs/screenshots/launcher.png" alt="The launcher with all three games imported" width="640"></p>

| Pinball Dreams | Pinball Fantasies | Pinball Illusions |
|:---:|:---:|:---:|
| <img src="docs/screenshots/dreams.png" alt="Pinball Dreams: Ignition" width="260"> | <img src="docs/screenshots/fantasies.png" alt="Pinball Fantasies: Party Land" width="260"> | <img src="docs/screenshots/illusions.png" alt="Pinball Illusions: Law 'n Justice" width="260"> |

The games are the native reimplementations [Pinball Dreams Native](https://github.com/voobrazimoe/pinball-dreams-native), [Pinball Fantasies Native](https://github.com/voobrazimoe/pinball-fantasies-native) and [Pinball Illusions Native](https://github.com/voobrazimoe/pinball-illusions-native). Their pages describe the controls and options of each game.

> **Important:** no game files are included, except the official 10-minute demo of Pinball Fantasies. You need your own legally obtained copies; the GOG releases work.

## Quick start

1. Download the build for your system from the [releases page](https://github.com/voobrazimoe/pinball-native-trilogy/releases). On Windows `pinballtrilogy.exe` alone is enough.
2. Start it and choose **Import from a folder**. One folder with the GOG installers `setup_….exe` is enough: there is no need to run them. Installed copies, CD images and DOS folders work too, also mixed.
3. The launcher takes every game it finds. The files are copied once, and your originals are never changed.

To import a single game, choose its band. A game that is not imported shows its name in muted letters; an imported one shows its own logo.

| Game | What can be imported |
|---|---|
| Pinball Dreams | GOG installer or installation, a CD of Dreams Deluxe, the DOS folder with `PD.EXE` (Dreams) or `PD2.EXE` (Dreams II) |
| Pinball Fantasies | GOG installer or installation, a CD, the DOS folder |
| Pinball Illusions | GOG installer or installation, the DOS version on CD or floppy disks (a CD image or the folder with `ILLUSION.EXE`), the Amiga CD32 disc (`.cue` with its `.bin` files), the images of the four Amiga floppy disks (ADF or IPF). [The versions compared](https://github.com/voobrazimoe/pinball-illusions-native#supported-versions) |

## Controls of the launcher

| Key | Action |
|---|---|
| Arrows, `Enter` | Choose and open |
| `F1`–`F3` | Start Dreams, Fantasies or Illusions |
| `I` | Import the chosen game again |
| `A` | About |
| `Esc` | Quit |
| `Alt+Enter`, on macOS `Command+F` | Fullscreen |

The mouse and gamepads work too. Leaving a game returns to the launcher. On a table, `V` switches between the whole table and the scrolling view in all three games, and `H` switches the softer stereo for headphones.

**Rotate** turns the picture by 90 degrees for a monitor on its side while the desktop stays wide. It holds for the launcher and all three games, and a game's own `ROTATE` option changes the same setting. If the system itself shows the desktop upright, leave it off.

If the system closes the program in the background during a game, the next start goes on with that game, once: it is not a way to save games.

## Where files go

- **Windows and Linux:** imported games, settings and high scores go to `userdata/` beside the program, or to your user configuration folder if that place is not writable.
- **macOS:** `~/Library/Application Support/Pinball Trilogy/`.

Each game keeps its own settings and high scores; only **Rotate** is shared.

```text
pinballtrilogy -game dreams      start a game at once (or fantasies, illusions)
pinballtrilogy -import FOLDER    import without opening the window
```

macOS 13 or later is required. The Mac app is ad-hoc signed and not notarized. The Linux package brings its own SDL2: make the AppImage executable and run it, or unpack the `tar.xz` and run `./AppRun`.

This is a beta. The macOS build has had little testing on real machines so far.

## Build

See [docs/building.md](docs/building.md).

## License and game data

Native code and project-authored material are released under the [MIT License](LICENSE), copyright (c) 2026 voobrazimoe.

The original games are not relicensed. Their data, artwork, music and trademarks are not covered by the MIT license, and this project claims no ownership of them.
