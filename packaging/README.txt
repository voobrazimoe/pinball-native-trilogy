Pinball Trilogy

Pinball Dreams, Pinball Fantasies and Pinball Illusions in one program. It
plays any one, two or all three of them.

No game files are included, except the official 10-minute demo of Pinball
Fantasies. You need your own copies of the games.

Import from a folder takes every game it finds in the folder you choose, so
one folder with the three GOG installers (setup_....exe, no need to run them)
is enough. Import under a game takes just that game:
- Pinball Dreams: a GOG installer or installation, a CD of Dreams Deluxe, or
  the DOS folder with PD.EXE (Dreams) or PD2.EXE (Dreams II);
- Pinball Fantasies: a GOG installer or installation, a CD or the DOS folder;
- Pinball Illusions: a GOG installer or installation, or the DOS CD version
  (a CD image or the folder with ILLUSION.EXE).
The files are copied once. Your own files are never changed.

Windows: run pinballtrilogy.exe. No installation is needed.
Linux: run ./AppRun, or make the AppImage executable and run it. A desktop
with X11 or Wayland and sound is required.
macOS 13 or later: open Pinball Trilogy.app. It is ad-hoc signed and not
notarized, so allow the first start in System Settings, Privacy & Security.

On Windows and Linux, settings, high scores and the imported games go to
userdata beside the program, or to your user configuration folder if that
place is not writable. On macOS they are in
~/Library/Application Support/Pinball Trilogy.
Each game keeps its own. Leaving a game returns to the launcher.

pinballtrilogy -game dreams     start this game at once (or fantasies, illusions)
pinballtrilogy -import FOLDER   import without opening the window
