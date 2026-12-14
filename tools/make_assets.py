#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída
real de `bin/ara434 demo --json`, desenhando a carta náutica com PIL:
papel de navegação, grade de coordenadas, rosa dos ventos, ilhas,
rota pontilhada com navio e baixios sinalizados.

Uso: python3 tools/make_assets.py   (precisa de Go no PATH, como o bin/)
"""
import json
import math
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
W, H = 820, 460
PAPEL = (233, 220, 186)
PAPEL_CLARO = (242, 231, 201)
TINTA = (61, 47, 22)
SEPIA = (107, 83, 34)
SEPIA_CLARO = (138, 109, 59)
GRADE = (201, 180, 126)
ILHA = (220, 196, 141)
VERMELHO = (164, 38, 31)
CORES = {
    "FIXME": (164, 38, 31), "HACK": (194, 94, 30), "XXX": (138, 109, 31),
    "TODO": (46, 90, 107), "NOTE": (92, 107, 60),
}
SERIF = "/usr/share/fonts/truetype/liberation/LiberationSerif-Regular.ttf"
SERIF_B = "/usr/share/fonts/truetype/liberation/LiberationSerif-Bold.ttf"
SERIF_I = "/usr/share/fonts/truetype/liberation/LiberationSerif-Italic.ttf"
MONO = "/usr/share/fonts/truetype/liberation/LiberationMono-Regular.ttf"


def fonte(path, size):
    return ImageFont.truetype(path, size)


def hash_nome(s):
    h = 7
    for ch in s:
        h = (h * 31 + ord(ch)) % 9973
    return h


def costa(cx, cy, r, nome):
    h = hash_nome(nome)
    pts = []
    for i in range(12):
        ang = i * math.pi / 6
        wobble = 0.72 + ((h >> (i % 9)) % 40) / 100
        pts.append((cx + r * wobble * 1.35 * math.cos(ang),
                    cy + r * wobble * 0.72 * math.sin(ang)))
    return pts


def rosa(d, cx, cy, r, giro=0.0):
    d.ellipse([cx - r, cy - r, cx + r, cy + r], outline=SEPIA, width=2)
    d.ellipse([cx - r * 0.78, cy - r * 0.78, cx + r * 0.78, cy + r * 0.78],
              outline=SEPIA_CLARO, width=1)
    for i in range(16):
        ang = i * math.pi / 8 + giro
        length, fill = r * 0.55, SEPIA_CLARO
        if i % 4 == 0:
            length, fill = r, TINTA
        elif i % 2 == 0:
            length, fill = r * 0.78, VERMELHO
        tip = (cx + length * math.sin(ang), cy - length * math.cos(ang))
        left = (cx + r * 0.15 * math.sin(ang - 0.42), cy - r * 0.15 * math.cos(ang - 0.42))
        right = (cx + r * 0.15 * math.sin(ang + 0.42), cy - r * 0.15 * math.cos(ang + 0.42))
        d.polygon([tip, left, right], fill=fill)
    d.ellipse([cx - 5, cy - 5, cx + 5, cy + 5], fill=PAPEL, outline=TINTA, width=2)
    for letra, dx, dy, bold in [("N", 0, -r - 20, True), ("L", r + 8, -8, False),
                                 ("S", 0, r + 4, False), ("O", -r - 20, -8, False)]:
        d.text((cx + dx, cy + dy), letra, font=fonte(SERIF_B if bold else SERIF, 16), fill=TINTA)


def ponto_na_rota(centros, t):
    trechos = []
    total = 0.0
    for a, b in zip(centros, centros[1:]):
        dist = math.hypot(b[0] - a[0], b[1] - a[1])
        trechos.append((a, b, dist))
        total += dist
    alvo = t * total
    for a, b, dist in trechos:
        if alvo <= dist:
            f = alvo / dist if dist else 0
            return (a[0] + (b[0] - a[0]) * f, a[1] + (b[1] - a[1]) * f)
        alvo -= dist
    return centros[-1]


def desenha(rep, t=1.0):
    """t em [0,1]: progresso da rota, do navio e dos baixios."""
    img = Image.new("RGB", (W, H), PAPEL)
    d = ImageDraw.Draw(img)
    for x in range(82, W, 82):
        d.line([x, 14, x, H - 14], fill=GRADE, width=1)
        d.text((x - 12, 16), f"{58 - x // 82 * 2}°W", font=fonte(SERIF, 11), fill=SEPIA_CLARO)
    for y in range(60, H, 46):
        d.line([14, y, W - 14, y], fill=GRADE, width=1)
        d.text((18, y - 15), f"{8 + y // 46 * 2}°S", font=fonte(SERIF, 11), fill=SEPIA_CLARO)
    d.rectangle([14, 14, W - 14, H - 14], outline=SEPIA, width=3)
    d.rectangle([21, 21, W - 21, H - 21], outline=SEPIA, width=1)

    # Cartucho do título.
    d.rectangle([40, 38, 388, 122], fill=PAPEL_CLARO, outline=SEPIA, width=2)
    d.rectangle([46, 44, 382, 116], outline=SEPIA, width=1)
    d.text((214, 52), "BÚSSOLA · 434", font=fonte(SERIF, 28), fill=TINTA, anchor="ma")
    d.text((214, 86), "A dívida, apontada no mapa", font=fonte(SERIF_I, 15), fill=SEPIA, anchor="ma")
    d.text((214, 104), f"{rep['total']} baixios · {len(rep['modules'])} ilhas · levantada em {rep['ref_date']}",
           font=fonte(SERIF, 12), fill=SEPIA, anchor="ma")
    rosa(d, 698, 104, 56, giro=math.sin(t * math.pi * 2) * 0.05)

    slots = [(168, 252), (408, 208), (628, 282), (268, 318), (540, 150), (120, 160)]
    centros = [slots[i % len(slots)] for i in range(len(rep["modules"]))]

    # Rota pontilhada, desenhada até o progresso t.
    if len(centros) > 1:
        passos = 90
        for i in range(passos):
            f = i / passos
            if f > t:
                break
            x, y = ponto_na_rota(centros, f)
            d.ellipse([x - 2, y - 2, x + 2, y + 2], fill=VERMELHO)

    # Ilhas (módulos).
    for ms, c in zip(rep["modules"], centros):
        r = min(34 + ms["count"] * 5, 64)
        d.polygon(costa(c[0], c[1], r, ms["module"]), fill=ILHA, outline=SEPIA, width=2)
        d.line(costa(c[0], c[1], r * 0.68, ms["module"]) + [costa(c[0], c[1], r * 0.68, ms["module"])[0]],
               fill=SEPIA_CLARO, width=1)
        d.text((c[0], c[1] - 12), ms["module"], font=fonte(SERIF_I, 17), fill=TINTA, anchor="ma")
        pct = f"{ms['share_pct']:.1f}".replace(".", ",")
        d.text((c[0], c[1] + 8), f"{ms['count']} baixios · {pct}%",
               font=fonte(SERIF, 12), fill=SEPIA, anchor="ma")

    # Baixios sinalizados ao largo de cada ilha, surgindo pelo ranking.
    por_modulo = {}
    for debt in rep["debts"]:
        por_modulo[debt["module"]] = por_modulo.get(debt["module"], 0) + 1
    vistos = {}
    centro_de = {ms["module"]: c for ms, c in zip(rep["modules"], centros)}
    raio_de = {ms["module"]: min(34 + ms["count"] * 5, 64) for ms in rep["modules"]}
    for i, debt in enumerate(rep["debts"]):
        if t < (i + 1) / (len(rep["debts"]) + 2):
            continue
        mod = debt["module"]
        n = vistos.get(mod, 0)
        vistos[mod] = n + 1
        ang = (n / max(por_modulo[mod], 1)) * math.pi * 2 - math.pi / 2
        bx = centro_de[mod][0] + math.cos(ang) * raio_de[mod] * 1.55
        by = centro_de[mod][1] + math.sin(ang) * raio_de[mod] * 0.95
        cor = CORES[debt["marker"]]
        d.ellipse([bx - 11, by - 11, bx + 11, by + 11], outline=cor, width=1)
        d.line([bx - 5, by - 5, bx + 5, by + 5], fill=cor, width=2)
        d.line([bx + 5, by - 5, bx - 5, by + 5], fill=cor, width=2)

    # O navio navega por cima da carta, nunca sob as ilhas.
    if len(centros) > 1:
        sx, sy = ponto_na_rota(centros, t)
        sy -= 18
        d.polygon([(sx - 15, sy), (sx + 15, sy), (sx + 8, sy + 9), (sx - 8, sy + 9)], fill=TINTA)
        d.polygon([(sx, sy), (sx, sy - 24), (sx + 15, sy)], fill=PAPEL_CLARO, outline=TINTA)
        d.polygon([(sx - 2, sy), (sx - 2, sy - 19), (sx - 14, sy)], fill=VERMELHO)

    # Derroteiro ao pé da carta.
    d.rectangle([40, 356, 780, 422], fill=PAPEL_CLARO, outline=SEPIA, width=1)
    d.text((56, 364), "DERROTEIRO — IDADE × SEVERIDADE", font=fonte(SERIF, 12), fill=SEPIA)
    x = 56
    for i, debt in enumerate(rep["debts"][:3]):
        d.ellipse([x, 392, x + 12, 404], fill=CORES[debt["marker"]])
        d.text((x + 18, 390),
               f"{i + 1}. {debt['marker']} {debt['file']}:{debt['line']}",
               font=fonte(SERIF, 13), fill=TINTA)
        d.text((x + 18, 406), f"{debt['age_days']} dias × {debt['weight']} = {debt['score']}",
               font=fonte(MONO, 11), fill=SEPIA)
        x += 248
    d.text((W // 2, 426), "carta local · 127.0.0.1:4340 · nenhum código sai desta máquina",
           font=fonte(SERIF_I, 12), fill=SEPIA_CLARO, anchor="ma")
    return img


def main():
    out = subprocess.run([str(ROOT / "bin" / "ara434"), "demo", "--json"],
                         capture_output=True, text=True, cwd=ROOT)
    if out.returncode != 0:
        print(out.stderr, file=sys.stderr)
        return 1
    rep = json.loads(out.stdout)
    assets = ROOT / "assets"
    assets.mkdir(exist_ok=True)
    desenha(rep, 1.0).save(assets / "print.png")
    frames = [desenha(rep, i / 27) for i in range(28)]
    frames += [frames[-1]] * 6  # pausa na carta completa
    frames[0].save(assets / "demo.gif", save_all=True, append_images=frames[1:],
                   duration=90, loop=0)
    print("assets gerados: print.png e demo.gif (820x460)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
