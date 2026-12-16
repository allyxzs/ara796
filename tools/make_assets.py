#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 796 com PIL.

Cena: mapa de cidade sobre a mesa (ruas, quadras, parque, rio), lupa
grande de detetive deslizando sobre o mapa e alfinetes vermelhos
surgindo nas quadras conforme a busca "validar token" encontra arquivos.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(__file__), "..")
ASSETS = os.path.join(ROOT, "assets")
W, H = 1200, 760

MESA = (91, 74, 53)
PAPEL = (239, 230, 207)
QUADRA = (227, 211, 168)
TELHADO = (216, 191, 142)
RUA = (255, 250, 240)
PARQUE = (183, 201, 143)
ARVORE = (125, 155, 87)
RIO = (159, 195, 201)
TINTA = (51, 48, 42)
VERMELHO = (192, 57, 43)
VERDE = (46, 111, 106)
LATAO = (138, 109, 59)
CABO = (109, 76, 47)


def fonte(tam, negrito=False):
    nomes = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
    ]
    for nome in nomes:
        if os.path.exists(nome):
            return ImageFont.truetype(nome, tam)
    return ImageFont.load_default()


def mono(tam):
    nome = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
    if os.path.exists(nome):
        return ImageFont.truetype(nome, tam)
    return ImageFont.load_default()


QUADRAS = [
    (50, 110, 250, 240), (290, 110, 530, 240), (570, 110, 750, 240),
    (790, 110, 1150, 240), (50, 280, 250, 430), (290, 280, 530, 430),
    (790, 280, 940, 430), (980, 280, 1150, 430), (50, 470, 290, 600),
    (330, 470, 530, 600), (790, 470, 1150, 600),
]
TELHADOS = [
    (72, 132, 132, 172), (150, 166, 224, 214), (320, 134, 408, 186),
    (440, 172, 500, 214), (600, 136, 664, 180), (830, 132, 926, 186),
    (970, 168, 1050, 214), (78, 308, 148, 360), (330, 312, 414, 368),
    (820, 310, 890, 360), (84, 500, 176, 554), (368, 504, 444, 554),
    (840, 500, 944, 556),
]
# alfinetes: (x, y, rotulo) na ordem do ranking da demo
ALFINETES = [
    (410, 175, "1 src/auth/token.go"),
    (880, 175, "2 web/login.ts"),
    (1045, 355, "3 tests/token_test.go"),
    (150, 355, "4 api/autenticacao.py"),
    (150, 165, "5 src/auth/sessao.go"),
    (660, 535, "6 web/sessao.ts"),
    (960, 535, "7 docs/guia.md"),
]


def desenhar_mapa(d):
    d.rectangle([0, 0, W, H], fill=MESA)
    d.rectangle([24, 24, W - 24, H - 24], fill=PAPEL, outline=(226, 213, 181), width=6)
    for q in QUADRAS:
        d.rectangle(q, fill=QUADRA, outline=(205, 189, 148), width=2)
    for t in TELHADOS:
        d.rectangle(t, fill=TELHADO)
    # parque
    d.rectangle([570, 280, 750, 430], fill=PARQUE, outline=(147, 168, 109), width=2)
    for cx, cy, r in [(620, 330, 24), (685, 380, 28), (640, 402, 18), (710, 318, 16)]:
        d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=ARVORE)
    # rio
    rio = [(24, 690), (300, 655), (560, 700), (820, 660), (1176, 685),
           (1176, 736), (24, 736)]
    d.polygon(rio, fill=RIO)
    # ruas
    for x in (258, 538, 758):
        d.rectangle([x, 24, x + 26, 736], fill=RUA)
    for y in (248, 438):
        d.rectangle([24, y, 1176, y + 26], fill=RUA)
    for x in (271, 551, 771):
        for y in range(36, 720, 34):
            d.line([x, y, x, y + 16], fill=(201, 181, 134), width=3)
    for y in (261, 451):
        for x in range(40, 1160, 34):
            d.line([x, y, x + 16, y], fill=(201, 181, 134), width=3)
    f = fonte(17)
    d.text((292, 216), "Rua da Autenticação", font=f, fill=(138, 122, 85))
    d.text((800, 216), "Av. do Cache", font=f, fill=(138, 122, 85))
    d.text((578, 292), "Parque da Sessão", font=f, fill=(90, 110, 60))
    d.text((56, 406), "Rua dos Pagamentos", font=f, fill=(138, 122, 85))
    # titulo e caixa de busca
    d.text((48, 40), "ARA 796 — Busca de Código", font=fonte(34, True), fill=TINTA)
    d.text((50, 82), "lupa sobre o mapa da cidade · índice invertido local",
           font=fonte(18), fill=(109, 99, 80))
    d.rounded_rectangle([700, 38, 1152, 92], radius=8, fill=(255, 253, 244),
                        outline=(179, 163, 126), width=3)
    d.text((722, 52), '"validar token"', font=mono(24), fill=TINTA)
    d.rounded_rectangle([1010, 46, 1140, 84], radius=6, fill=VERDE)
    d.text((1032, 54), "buscar", font=fonte(20, True), fill=(247, 239, 218))


def desenhar_alfinete(d, x, y, rotulo=None):
    d.ellipse([x - 13, y - 34, x + 13, y - 8], fill=VERMELHO, outline=(126, 36, 26), width=2)
    d.polygon([(x - 7, y - 14), (x + 7, y - 14), (x, y)], fill=VERMELHO)
    d.ellipse([x - 4, y - 25, x + 4, y - 17], fill=(255, 250, 240))
    if rotulo:
        f = mono(15)
        largura = d.textlength(rotulo, font=f)
        x0 = min(max(30, x - largura / 2 - 6), W - largura - 42)
        d.rounded_rectangle([x0, y + 6, x0 + largura + 12, y + 32], radius=5,
                            fill=(255, 253, 244), outline=(179, 163, 126), width=1)
        d.text((x0 + 6, y + 10), rotulo, font=f, fill=TINTA)


def desenhar_lupa(img, cx, cy, raio=118):
    camada = Image.new("RGBA", (W, H), (0, 0, 0, 0))
    d = ImageDraw.Draw(camada)
    # cabo
    ang = math.radians(45)
    x1, y1 = cx + raio * 0.72 * math.cos(ang), cy + raio * 0.72 * math.sin(ang)
    x2, y2 = cx + (raio + 105) * math.cos(ang), cy + (raio + 105) * math.sin(ang)
    d.line([x1, y1, x2, y2], fill=CABO + (255,), width=30)
    d.ellipse([x2 - 15, y2 - 15, x2 + 15, y2 + 15], fill=CABO + (255,))
    # vidro
    d.ellipse([cx - raio, cy - raio, cx + raio, cy + raio],
              fill=(190, 220, 225, 70), outline=LATAO + (255,), width=17)
    d.ellipse([cx - raio + 9, cy - raio + 9, cx + raio - 9, cy + raio - 9],
              outline=(109, 85, 39, 255), width=4)
    # brilho
    d.ellipse([cx - 72, cy - 88, cx - 8, cy - 52], fill=(255, 255, 255, 110))
    img.alpha_composite(camada)


def cena(n_alfinetes, lupa_xy, rotulos=True):
    img = Image.new("RGBA", (W, H), MESA + (255,))
    d = ImageDraw.Draw(img)
    desenhar_mapa(d)
    for x, y, rotulo in ALFINETES[:n_alfinetes]:
        desenhar_alfinete(d, x, y, rotulo if rotulos else None)
    desenhar_lupa(img, *lupa_xy)
    return img.convert("RGB")


def main():
    os.makedirs(ASSETS, exist_ok=True)
    # print: lupa sobre a quadra do topo do ranking, todos os alfinetes
    print_img = cena(len(ALFINETES), (450, 530))
    print_img.save(os.path.join(ASSETS, "print.png"))
    # gif: a lupa desliza pela cidade e os alfinetes surgem um a um
    caminho_lupa = [(240, 210), (330, 250), (420, 285), (520, 300),
                    (640, 320), (760, 340), (860, 360), (880, 300),
                    (800, 260), (680, 240), (560, 230), (450, 530)]
    frames = []
    for i, xy in enumerate(caminho_lupa):
        n = min(len(ALFINETES), i * len(ALFINETES) // (len(caminho_lupa) - 2) + (1 if i else 0))
        frames.append(cena(n, xy))
    frames += [frames[-1]] * 3
    frames[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=420, loop=0)
    print("print.png e demo.gif gerados em", ASSETS)


if __name__ == "__main__":
    main()
