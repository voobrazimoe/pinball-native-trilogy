#!/usr/bin/env python3
"""Make every icon file from art/app-icon/pt-icon-master.png (needs Pillow and Go)."""
from pathlib import Path
import subprocess

from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
ART = ROOT/'art/app-icon'
# The word TRILOGY under the letters, in the master's pixels.
WORD = (300, 922, 728, 988)


def scaled(image, size):
    # premultiplied, so transparent pixels do not tint the edge
    return image.convert('RGBa').resize((size, size), Image.LANCZOS).convert('RGBA')


def without_word(image):
    """The tile's own shading in place of the word, which is only a smudge at small sizes."""
    left, top, right, bottom = WORD
    ends = Image.new('RGB', (2, bottom-top))
    for x, column in enumerate((left-12, right)):
        strip = image.crop((column, top, column+12, bottom)).convert('RGB')
        ends.paste(strip.resize((1, bottom-top), Image.BOX), (x, 0))
    image = image.copy()
    # from the centre of one end's pixel to the centre of the other's
    image.paste(ends.resize((right-left, bottom-top), Image.BILINEAR, (0.5, 0, 1.5, bottom-top)), (left, top))
    return image


master = Image.open(ART/'pt-icon-master.png').convert('RGBA')
plain = without_word(master)
sizes = {size: scaled(plain if size <= 48 else master, size) for size in (16, 24, 32, 48, 64, 128, 256, 512)}
for size, image in sizes.items():
    folder = ART/f'png/{size}'
    folder.mkdir(parents=True, exist_ok=True)
    image.save(folder/'pinballtrilogy.png')
small = [sizes[size] for size in (16, 24, 32, 48, 64, 128)]
sizes[256].save(ART/'pt-icon.ico', append_images=small, sizes=[(i.width, i.width) for i in [*small, sizes[256]]])
# macOS icons keep a margin around the tile: 824 of 1024.
mac = Image.new('RGBA', (1024, 1024))
mac.alpha_composite(scaled(master, 824), (100, 100))
plain_mac = Image.new('RGBA', (1024, 1024))
plain_mac.alpha_composite(scaled(plain, 824), (100, 100))
mac.save(ART/'pt-icon.icns', append_images=[scaled(plain_mac if size <= 32 else mac, size) for size in (16, 32, 64, 128, 256, 512)])
subprocess.run(['go', 'run', 'github.com/akavel/rsrc@v0.10.2', '-arch', 'amd64', '-ico', str(ART/'pt-icon.ico'),
                '-o', str(ROOT/'cmd/pinballtrilogy/icon_windows_amd64.syso')], cwd=ROOT, check=True)
