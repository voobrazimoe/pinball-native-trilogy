#!/usr/bin/env python3
"""Make launcher/art/*.png: the games' names as posters would have them, shown
until a game is imported. The pictures are masks, 640x132.

Needs Pillow and a folder with four fonts under the SIL Open Font License, as
Google Fonts has them: Gloock, Nothing You Could Do, Big Shoulders, Erica One.
"""
from pathlib import Path
import sys

from PIL import Image, ImageChops, ImageDraw, ImageFont

ART = Path(__file__).resolve().parent.parent/'launcher/art'
WIDTH, HEIGHT, SCALE = 640, 132, 4
LONG = 560  # each name

GLOOCK, SCRIPT = 'Gloock-Regular.ttf', 'NothingYouCouldDo-Regular.ttf'
SHOULDERS, ERICA = 'BigShoulders-Bold.ttf', 'EricaOne-Regular.ttf'
# For each game two words: text, font, height, stretch, slant, stroke, and the
# places: the top of both, and the gap between them, which may be negative.
NAMES = {
    'dreams': (('PINBALL', GLOOCK, 72, .84, 0, 0), ('Dreams', SCRIPT, 92, .8, 0, 14), 30, 20, -14),
    'fantasies': (('PINBALL', GLOOCK, 84, .56, 0, 4), ('Fantasies', SCRIPT, 92, .78, .1, 16), 24, 20, -12),
    'illusions': (('PINBALL', SHOULDERS, 84, .74, 0, 6), ('ILLUSIONS', ERICA, 70, .74, .25, 0), 24, 31, 2),
}


def word(fonts, text, name, height, stretch, slant, stroke):
    font = ImageFont.truetype(str(fonts/name), 400)
    drawn = Image.new('L', (8000, 1000))
    ImageDraw.Draw(drawn).text((200, 300), text, 255, font=font, stroke_width=stroke)
    drawn = drawn.crop(drawn.getbbox())
    size = round(drawn.width*height*SCALE/drawn.height*stretch), height*SCALE
    drawn = drawn.resize(size, Image.LANCZOS)
    more = round(slant*drawn.height)
    wide = Image.new('L', (drawn.width + more, drawn.height))
    wide.paste(drawn)
    return wide.transform(wide.size, Image.AFFINE, (1, slant, -more, 0, 1, 0), Image.BICUBIC)


def main(fonts):
    for game, (first, second, y1, y2, gap) in NAMES.items():
        a, b = word(fonts, *first), word(fonts, *second)
        left = 100
        layers = [Image.new('L', (WIDTH*SCALE + 400, HEIGHT*SCALE)) for _ in range(2)]
        layers[0].paste(a, (left, y1*SCALE))
        layers[1].paste(b, (left + a.width + gap*SCALE, y2*SCALE))
        name = ImageChops.lighter(*layers)
        name = name.crop(name.getbbox())
        name = name.resize((LONG, round(name.height*LONG/name.width)), Image.LANCZOS)
        mask = Image.new('L', (WIDTH, HEIGHT))
        mask.paste(name, ((WIDTH - LONG)//2, (HEIGHT - name.height)//2))
        mask.save(ART/f'{game}.png', optimize=True)
        print(game, mask.getbbox())


if __name__ == '__main__':
    if len(sys.argv) != 2:
        sys.exit('usage: export_lettering.py <folder with the fonts>')
    main(Path(sys.argv[1]))
