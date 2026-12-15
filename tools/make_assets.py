#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): placa de madeira de
fazenda com letreiro entalhado, mapa de trilha pintado e plaquinhas de
roteiro, com os dados reais da demo. O GIF desenha a trilha tracejada e
acende as paradas uma a uma."""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
W, H = 820, 460
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"


def fonte(tam, bold=False):
    try:
        return ImageFont.truetype(SERIF_B if bold else SERIF, tam)
    except OSError:
        return ImageFont.load_default()


PARADAS = [
    ((120, 300), "Cafezal", "9/12"),
    ((310, 252), "Ordenha", "LOTADO"),
    ((500, 286), "Horta", "11/20"),
    ((636, 222), "Cavalo", "4/6"),
]
# pontos da trilha (curva suave amostrada)
TRILHA = []
for i in range(61):
    x = 90 + i * 10.5
    y = 312 - 90 * (i / 60) + 46 * ((i % 20) / 20 - 0.5) ** 2 * 4 - 23
    TRILHA.append((x, y))


def cena(t):
    """t em 0..1: trilha se desenha e paradas acendem."""
    img = Image.new("RGB", (W, H), (168, 198, 216))
    d = ImageDraw.Draw(img)
    d.rectangle([0, 330, W, H], fill=(125, 155, 87))
    d.ellipse([716, 26, 784, 94], fill=(232, 185, 62), outline=(201, 151, 31), width=3)
    # postes
    for x in (92, 702):
        d.rectangle([x, 90, x + 26, 452], fill=(110, 79, 42), outline=(79, 58, 28), width=2)
    # placa de tábuas
    d.rounded_rectangle([60, 66, 760, 398], 8, fill=(156, 116, 67),
                        outline=(79, 58, 28), width=4)
    for y in range(120, 398, 54):
        d.line([64, y, 756, y], fill=(138, 101, 54), width=4)
    for (x, y) in [(78, 84), (742, 84), (78, 380), (742, 380)]:
        d.ellipse([x - 6, y - 6, x + 6, y + 6], fill=(216, 216, 216),
                  outline=(110, 110, 110), width=2)
    # letreiro entalhado
    d.rounded_rectangle([150, 84, 670, 158], 8, fill=(110, 79, 42),
                        outline=(79, 58, 28), width=3)
    d.text((410, 112), "FAZENDA BOA VISTA", font=fonte(30, True),
           fill=(243, 234, 210), anchor="mm")
    d.text((410, 142), "ARA 585 · Turismo Rural · roteiros 69,6% ocupados",
           font=fonte(14), fill=(226, 211, 172), anchor="mm")
    # mapa pintado
    d.rounded_rectangle([96, 174, 724, 348], 6, fill=(239, 227, 194),
                        outline=(79, 58, 28), width=3)
    d.text((116, 190), "Mapa da trilha", font=fonte(16, True), fill=(74, 52, 25))
    for (x, y) in [(150, 248), (182, 254), (620, 318), (652, 324)]:
        d.polygon([(x, y - 30), (x - 14, y), (x + 14, y)], fill=(91, 125, 42))
    n = max(2, int(len(TRILHA) * t))
    for i in range(0, n - 1, 2):
        d.line([TRILHA[i], TRILHA[i + 1]], fill=(138, 101, 54), width=5)
    for i, ((x, y), nome, vagas) in enumerate(PARADAS):
        acesa = t * 4 > i
        cor = (46, 111, 94) if acesa else (179, 64, 46)
        d.ellipse([x - 12, y - 12, x + 12, y + 12], fill=cor,
                  outline=(243, 234, 210), width=3)
        d.text((x + 18, y - 8), nome, font=fonte(15, True), fill=(74, 52, 25))
        d.text((x + 18, y + 12), vagas, font=fonte(13, vagas == "LOTADO"),
               fill=(179, 64, 46) if vagas == "LOTADO" else (74, 52, 25))
    d.text((410, 372), "hospedagem 53,3% · próxima reserva em 3 dias · 127.0.0.1:5850",
           font=fonte(14, True), fill=(243, 234, 210), anchor="mm")
    d.text((410, 442), "placa local, sem plataforma de reservas",
           font=fonte(13), fill=(243, 234, 210), anchor="mm")
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    cena(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    quadros = [cena(i / 11) for i in range(12)]
    quadros[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets gerados: print.png, demo.gif (12 quadros)")


if __name__ == "__main__":
    main()
