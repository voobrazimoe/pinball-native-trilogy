#!/usr/bin/env python3
"""Make the icon files from art/app-icon/pt-icon-master.svg.

Needs rsvg-convert (librsvg2-bin), Pillow and Go.
"""
import io
from pathlib import Path
import subprocess

from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
ART = ROOT/'art/app-icon'


def drawn(size):
    data = subprocess.check_output(['rsvg-convert', '-w', str(size), '-h', str(size), str(ART/'pt-icon-master.svg')])
    return Image.open(io.BytesIO(data)).convert('RGBA')


sizes = {size: drawn(size) for size in (16, 24, 32, 48, 64, 128, 256, 512)}
for size, image in sizes.items():
    folder = ART/f'png/{size}'
    folder.mkdir(parents=True, exist_ok=True)
    image.save(folder/'pinballtrilogy.png')
small = [sizes[size] for size in (16, 24, 32, 48, 64, 128)]
sizes[256].save(ART/'pt-icon.ico', append_images=small, sizes=[(i.width, i.width) for i in [*small, sizes[256]]])
# macOS icons keep a margin around the tile: 824 of 1024.
mac = Image.new('RGBA', (1024, 1024))
mac.alpha_composite(drawn(824), (100, 100))
mac.save(ART/'pt-icon.icns', append_images=[mac.resize((size, size), Image.LANCZOS) for size in (16, 32, 64, 128, 256, 512)])
subprocess.run(['go', 'run', 'github.com/akavel/rsrc@v0.10.2', '-arch', 'amd64', '-ico', str(ART/'pt-icon.ico'),
                '-o', str(ROOT/'cmd/pinballtrilogy/icon_windows_amd64.syso')], cwd=ROOT, check=True)
