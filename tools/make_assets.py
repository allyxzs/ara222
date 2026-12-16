#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (960x540) do ARA 222.

Reflete a UI real: azul profundo, vidro fosco, neon azul, pílulas,
números grandes e um relógio analógico por amigo/cidade da demo.
O GIF avança os relógios de meia em meia hora e pulsa o anel de quem
está atrasado.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
LARG, ALT = 960, 540
FUNDO = (3, 11, 36)
CARTAO = (10, 32, 78)
BORDA = (56, 120, 210)
NEON = (56, 189, 248)
CLARO = (234, 242, 255)
MUTED = (157, 185, 232)
VERDE = (52, 211, 153)
ROXO = (167, 139, 250)
AMBAR = (245, 158, 11)
ROSA = (251, 113, 133)

# (nome, cidade, hora base em minutos, dia, dias, cadencia, status, cor)
AMIGOS = [
    ("Priya", "Mumbai", 2 * 60 + 30, "amanhã lá", 106, 45, "muito atrasado", ROSA),
    ("Lucas", "Toronto", 16 * 60, "hoje lá", 47, 30, "atrasado", AMBAR),
    ("Marina", "Lisboa", 21 * 60, "hoje lá", 18, 14, "atrasado", AMBAR),
    ("Tomás", "Cid. do México", 15 * 60, "hoje lá", 14, 14, "vence hoje", ROXO),
    ("Kenji", "Tóquio", 6 * 60, "amanhã lá", 6, 21, "em dia", VERDE),
    ("Sofia", "Buenos Aires", 18 * 60, "hoje lá", 1, 7, "em dia", VERDE),
]


def fonte(tamanho, negrito=False):
    nome = "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"
    caminho = "/usr/share/fonts/truetype/dejavu/" + nome
    if os.path.exists(caminho):
        return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def relogio(d, cx, cy, r, minutos, cor, pulso):
    if pulso:
        d.ellipse([cx - r - 5, cy - r - 5, cx + r + 5, cy + r + 5], outline=cor, width=2)
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(3, 14, 44), outline=NEON, width=2)
    for i in range(12):
        a = math.radians(i * 30)
        d.line([cx + (r - 7) * math.sin(a), cy - (r - 7) * math.cos(a),
                cx + (r - 2) * math.sin(a), cy - (r - 2) * math.cos(a)], fill=NEON, width=2)
    h, m = (minutos // 60) % 24, minutos % 60
    ah = math.radians(((h % 12) + m / 60) * 30)
    am = math.radians(m * 6)
    d.line([cx, cy, cx + r * 0.52 * math.sin(ah), cy - r * 0.52 * math.cos(ah)], fill=CLARO, width=4)
    d.line([cx, cy, cx + r * 0.78 * math.sin(am), cy - r * 0.78 * math.cos(am)], fill=NEON, width=3)
    d.ellipse([cx - 4, cy - 4, cx + 4, cy + 4], fill=NEON)


def desenhar(avanco_min=0, quadro=0):
    img = Image.new("RGB", (LARG, ALT), FUNDO)
    d = ImageDraw.Draw(img, "RGBA")
    for raio, alfa in [(340, 26), (250, 30), (170, 34)]:
        d.ellipse([LARG - raio, -raio // 2, LARG + raio // 2, raio], fill=(37, 99, 235, alfa))
        d.ellipse([-raio // 2, ALT - raio // 2, raio, ALT + raio // 2], fill=(14, 80, 190, alfa))
    d.text((36, 26), "ARA 222 — Amizades à Distância", font=fonte(30, True), fill=CLARO)
    d.text((36, 64), "Um relógio para cada amigo longe · São Paulo 18:00 (UTC-03:00) na referência",
           font=fonte(15), fill=MUTED)
    x = 36
    for pilula in ["Relógios", "Rituais", "Janela de ligação", "Placar"]:
        larg = d.textlength(pilula, font=fonte(14, True)) + 30
        d.rounded_rectangle([x, 94, x + larg, 126], 16, fill=(56, 189, 248, 36), outline=BORDA, width=1)
        d.text((x + 15, 102), pilula, font=fonte(14, True), fill=(207, 228, 255))
        x += larg + 10
    stats = [("81/100", "PONTUAÇÃO MÉDIA"), ("6", "VÍNCULOS"), ("2", "EM DIA"),
             ("1", "VENCENDO HOJE"), ("3", "ATRASADOS"), ("32 dias", "MÉDIA SEM CONTATO")]
    for i, (num, rotulo) in enumerate(stats):
        x = 36 + i * 150
        d.rounded_rectangle([x, 142, x + 138, 218], 18, fill=CARTAO + (215,), outline=BORDA, width=1)
        d.text((x + 14, 152), num, font=fonte(30, True), fill=(125, 211, 252))
        d.text((x + 14, 192), rotulo, font=fonte(10, True), fill=MUTED)
    for i, (nome, cidade, base, dia, dias, cad, status, cor) in enumerate(AMIGOS):
        x = 36 + i * 150
        d.rounded_rectangle([x, 236, x + 138, 452], 18, fill=CARTAO + (215,), outline=BORDA, width=1)
        minutos = (base + avanco_min) % 1440
        pulso = status in ("atrasado", "muito atrasado") and quadro % 2 == 0
        relogio(d, x + 69, 302, 42, minutos, cor, pulso)
        d.text((x + 69, 356), nome, font=fonte(17, True), fill=CLARO, anchor="ma")
        d.text((x + 69, 378), cidade, font=fonte(11), fill=MUTED, anchor="ma")
        d.text((x + 69, 394), f"{minutos // 60:02d}:{minutos % 60:02d}", font=fonte(20, True),
               fill=(125, 211, 252), anchor="ma")
        d.ellipse([x + 18, 426, x + 28, 436], fill=cor)
        d.text((x + 34, 424), f"{dias}d / {cad}d", font=fonte(12, True), fill=CLARO)
    d.rounded_rectangle([36, 468, 924, 512], 16, fill=CARTAO + (215,), outline=BORDA, width=1)
    d.text((54, 480), "Mais urgente: Priya (Mumbai) — carta digital hoje · janela 09:00–12:30 aqui",
           font=fonte(16, True), fill=CLARO)
    return img.convert("RGB")


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    desenhar().save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [desenhar(avanco_min=i * 30, quadro=i) for i in range(24)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets/print.png e assets/demo.gif gerados (960x540)")


if __name__ == "__main__":
    main()
