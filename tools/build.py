#!/usr/bin/env python3
"""Build the Windows and Linux packages in trilogy/release/.

usage: build.py [--version VERSION]
       build.py --check

Pinball Dreams and Pinball Fantasies are taken from their repositories beside
this one (../pinball-dreams-native, ../pinball-fantasies-native). games.lock
names their commits; the build stops if something else is checked out.
--check does only that and makes Dreams' table bindings, for a build by hand.
Needs what tools/build_linux.py of this repository needs.
"""
import argparse
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tarfile
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT.parent/'tools'))
import build_linux as linux  # noqa: E402

NAME = 'pinballtrilogy'
TITLE = 'Pinball Trilogy'
FILE = 'PinballTrilogy'
APPRUN = linux.APPRUN.replace(linux.NAME, NAME)
DESKTOP = linux.DESKTOP.replace(linux.NAME, NAME).replace('Pinball Illusions', TITLE)


def games():
    """Check the other games' checkouts and return their folders."""
    found = {}
    for line in (ROOT/'games.lock').read_text().split('\n'):
        if not line or line.startswith('#'):
            continue
        name, commit = line.split()
        found[name] = ROOT.parent.parent/name
        head = linux.output('git', '-C', str(found[name]), 'rev-parse', 'HEAD').strip()
        if head != commit:
            raise SystemExit(f'{found[name]} is at {head}, games.lock says {commit}')
        if linux.output('git', '-C', str(found[name]), 'status', '--porcelain'):
            raise SystemExit(f'{found[name]} has changes that are not committed')
    return found


def bindings(dreams):
    """Dreams' table bindings are generated, not kept in its repository."""
    ports = linux.output('go', '-C', str(dreams), 'run', 'tools/listports.go').strip()
    for package in ('pd', 'pd2'):
        subprocess.run([sys.executable, 'tools/x86go.py', '--bindings', package, f'build/gen/{package}', ports],
                       cwd=dreams, check=True)


def build(target, system, version):
    env = dict(os.environ, GOOS=system, GOARCH='amd64')
    flags = f'-X main.version={version}'
    if system == 'windows':
        env['CGO_ENABLED'] = '0'
        flags += ' -H=windowsgui'
    else:
        env.update(CGO_ENABLED='1', CGO_LDFLAGS_ALLOW='-l:.*')
        env.setdefault('CGO_CFLAGS', linux.output('pkg-config', '--cflags', 'sdl2').strip())
    subprocess.run(['go', 'build', '-tags', 'recomp,pdnative', '-buildvcs=false', '-trimpath', '-ldflags', flags,
                    '-o', str(target), './cmd/pinballtrilogy'], cwd=ROOT, env=env, check=True)


def notices():
    text = (ROOT.parent/'packaging/notices/Go-modules.txt').read_text()
    return text.replace('Pinball Illusions.', TITLE+'.', 1)


def windows(release, version):
    exe = release/f'{NAME}.exe'
    build(exe, 'windows', version)
    goroot = Path(linux.output('go', 'env', 'GOROOT').strip())
    target = release/f'{FILE}-Windows-x64.zip'
    with zipfile.ZipFile(target, 'w', zipfile.ZIP_DEFLATED) as archive:
        for name, data in ((exe.name, exe.read_bytes()), ('README.txt', (ROOT/'packaging/README.txt').read_bytes()),
                           ('LICENSE.txt', (ROOT.parent/'LICENSE').read_bytes()), ('Go-modules.txt', notices()),
                           ('Go-LICENSE.txt', (goroot/'LICENSE').read_bytes())):
            info = zipfile.ZipInfo(name, (1980, 1, 1, 0, 0, 0))
            info.compress_type = zipfile.ZIP_DEFLATED
            info.external_attr = (0o100755 if name == exe.name else 0o100644) << 16
            archive.writestr(info, data)
    return exe, target


def icons(appdir):
    art = ROOT/'art/app-icon/png'
    shutil.copy2(art/f'256/{NAME}.png', appdir)
    (appdir/'.DirIcon').symlink_to(f'{NAME}.png')
    for size in art.iterdir():
        target = appdir/f'usr/share/icons/hicolor/{size.name}x{size.name}/apps'
        target.mkdir(parents=True)
        shutil.copy2(size/f'{NAME}.png', target)
    (appdir/f'{NAME}.desktop').write_text(DESKTOP)
    applications = appdir/'usr/share/applications'
    applications.mkdir(parents=True)
    (applications/f'{NAME}.desktop').write_text(DESKTOP)


def plain(info):
    info.uid = info.gid = info.mtime = 0
    info.uname = info.gname = ''
    info.mode = 0o755 if info.isdir() or info.mode & 0o111 else 0o644
    return info


def linux_packages(release, version):
    with tempfile.TemporaryDirectory() as scratch:
        appdir = Path(scratch)
        appdir.chmod(0o755)  # mkdtemp made it private
        binary = appdir/'usr/bin'/NAME
        build(binary, 'linux', version)
        bundle = linux.Bundle(appdir)
        bundle.closure(binary)
        if linux.LOADER not in bundle.sources:
            raise SystemExit('the system loader is missing')
        bundle.alsa(appdir)
        linux.licences(appdir/'usr/share/licenses', bundle.packages())
        (appdir/'usr/share/licenses/Go-modules.txt').write_text(notices())
        shutil.copy2(ROOT/'packaging/README.txt', appdir)
        icons(appdir)
        (appdir/'AppRun').write_text(APPRUN)
        (appdir/'AppRun').chmod(0o755)
        target = release/f'{FILE}-Linux-x64.tar.xz'
        with tarfile.open(target, 'w:xz') as archive:
            for path in sorted(appdir.iterdir()):
                archive.add(path, arcname=path.name, filter=plain)
        image = release/f'{FILE}-x86_64.AppImage'
        subprocess.run([linux.tool('appimagetool'), '--appimage-extract-and-run', '--no-appstream',
                        '--runtime-file', linux.tool('type2-runtime'), str(appdir), str(image)],
                       env=dict(os.environ, ARCH='x86_64'), check=True)
        image.chmod(0o755)
    return target, image


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument('--version', default='dev', help='shown in About')
    parser.add_argument('--check', action='store_true', help='build nothing')
    options = parser.parse_args()
    version = options.version
    bindings(games()['pinball-dreams-native'])
    if options.check:
        return
    release = ROOT/'release'
    release.mkdir(exist_ok=True)
    for made in (*windows(release, version), *linux_packages(release, version)):
        print(made, made.stat().st_size, 'bytes')


if __name__ == '__main__':
    main()
