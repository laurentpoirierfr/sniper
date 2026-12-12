"""Le poste de tir : la table en planches, les sacs de sable qui portent
l'arme, la caisse de munitions, le carnet, et un muret de sacs de chaque
côté. L'origine est au sol, à l'aplomb de l'œil du tireur."""

import os
import random
import sys

sys.path.insert(0, os.path.dirname(__file__))
import commun as c  # noqa: E402

BOIS = (0.48, 0.36, 0.23)
BOIS_SOMBRE = (0.36, 0.26, 0.16)
JUTE = (0.62, 0.53, 0.36)
KAKI = (0.36, 0.38, 0.24)
METAL = (0.28, 0.28, 0.27)
CUIR = (0.30, 0.17, 0.10)
LAITON = (0.78, 0.62, 0.30)

c.scene_vide(graine=7)

# La table : plateau à 0,85 m, 0,9 m de profondeur sur 1,4 m de large,
# centré 0,55 m devant l'œil, comme la table du jeu.
X, H, PROF, LARG = 0.55, 0.85, 0.9, 1.4
n = 6
for i in range(n):
    y = -LARG / 2 + (i + 0.5) * LARG / n
    t = c.pave(f"planche{i}", (X, y, H - 0.03), (PROF + 0.04, LARG / n - 0.012, 0.045),
               c.teinte(BOIS, random.uniform(0.88, 1.1)), biseau=0.004)
    t["veine"] = 0.06
for dx in (-0.38, 0.38):
    for dy in (-0.62, 0.62):
        c.pave("pied", (X + dx, dy, (H - 0.06) / 2), (0.07, 0.07, H - 0.06), BOIS_SOMBRE, biseau=0.005)
    c.pave("traverse", (X + dx, 0, 0.18), (0.04, 1.24, 0.06), BOIS_SOMBRE)
for dy in (-0.62, 0.62):
    c.pave("ceinture", (X, dy, H - 0.11), (0.72, 0.03, 0.08), BOIS_SOMBRE)
    c.pave("longeron", (X, dy, 0.18), (0.72, 0.04, 0.05), BOIS_SOMBRE)
# Les clous des planches, deux à chaque bout, sur les traverses du dessous.
c.paves("clous", [((X + dx, -LARG / 2 + (i + 0.5) * LARG / n + dy, H - 0.0075), (0.007, 0.007, 0.002), None)
                  for i in range(n) for dx in (-0.38, 0.38) for dy in (-0.05, 0.05)], METAL)

# L'appui avant : deux sacs croisés, l'arme repose sur celui du dessus.
c.sac("appui1", (X + 0.3, 0, H - 0.01), 0.52, 0.3, 0.14, 90, JUTE, 1)
c.sac("appui2", (X + 0.3, 0, H + 0.115), 0.46, 0.26, 0.13, 3, JUTE, 2)
# L'appui arrière, sous la crosse : un petit sac.
c.sac("arriere", (0.12, -0.02, H - 0.01), 0.24, 0.16, 0.1, 8, KAKI, 3)

# La caisse de munitions en tôle, à gauche : le couvercle déborde, la
# charnière est à l'avant, le loquet sur le bout, la poignée sur ses
# pattes, et le marquage au pochoir jaune sur le flanc vers le tireur.
cx, cy = X - 0.08, 0.46
c.pave("caisse", (cx, cy, H + 0.07), (0.38, 0.24, 0.15), KAKI, biseau=0.006)
for z in (H + 0.035, H + 0.1):  # nervures de la tôle
    c.pave("nervure", (cx, cy, z), (0.386, 0.246, 0.008), KAKI, biseau=0.002)
c.pave("couvercle", (cx, cy, H + 0.153), (0.40, 0.26, 0.022), tuple(v * 0.85 for v in KAKI), biseau=0.005)
c.cylindre("charniere", (cx - 0.17, cy - 0.13, H + 0.143), (cx + 0.17, cy - 0.13, H + 0.143), 0.006, METAL, cotes=8)
c.pave("loquet", (cx + 0.205, cy, H + 0.12), (0.012, 0.06, 0.07), METAL, biseau=0.002)
c.cylindre("loquet-axe", (cx + 0.208, cy - 0.035, H + 0.1), (cx + 0.208, cy + 0.035, H + 0.1), 0.005, METAL, cotes=8)
for s in (-1, 1):
    c.pave("patte", (cx + s * 0.07, cy, H + 0.17), (0.012, 0.03, 0.014), METAL, biseau=0.002)
c.cylindre("poignee", (cx - 0.075, cy, H + 0.18), (cx + 0.075, cy, H + 0.18), 0.008, METAL, cotes=8)
JAUNE = (0.75, 0.62, 0.18)
# Le calibre et le nombre de cartouches, en chiffres au pochoir : chaque
# chiffre est fait de segments, comme sur les caisses.
SEGMENTS = {"a": (0.5, 1, 1), "b": (1, 0.75, 0), "c": (1, 0.25, 0), "d": (0.5, 0, 1),
            "e": (0, 0.25, 0), "f": (0, 0.75, 0), "g": (0.5, 0.5, 1)}
CHIFFRES = {"0": "abcdef", "2": "abged", "4": "fgbc", "6": "afgedc", "7": "abc"}


def pochoir(texte, y0, z0, w=0.011, h=0.02, trait=0.0024):
    """Les pavés du texte, écrit sur le flanc x = cx − 0,19, de y0 vers −y."""
    res, y = [], y0
    for ch in texte:
        if ch == ",":
            res.append(((cx - 0.1905, y - 0.001, z0 + 0.002), (0.002, trait, trait * 1.5), None))
            y -= 0.006
            continue
        for seg in CHIFFRES[ch]:
            u, v, horiz = SEGMENTS[seg]
            taille = (0.002, w - trait, trait) if horiz else (0.002, trait, h / 2 - trait)
            res.append(((cx - 0.1905, y - u * w, z0 + v * h), taille, None))
        y -= w + 0.007
    return res


marquage = pochoir("7,62", cy + 0.08, H + 0.075) + pochoir("440", cy + 0.08, H + 0.035)
c.paves("pochoir", marquage, JAUNE)

# Le carnet, à portée de main gauche, un peu de travers.
from mathutils import Matrix, Vector  # noqa: E402
PAGES = (0.80, 0.76, 0.66)
pieces = [
    c.pave("carnet", (0, 0, 0.004), (0.15, 0.21, 0.004), CUIR, biseau=0.0015),
    c.pave("carnet-dos", (0, 0, 0.0155), (0.15, 0.21, 0.004), CUIR, biseau=0.0015),
    c.pave("pages", (0.002, 0, 0.0098), (0.144, 0.204, 0.0095), PAGES),
    c.pave("dos", (-0.074, 0, 0.0098), (0.006, 0.21, 0.0155), CUIR, biseau=0.002),
    c.pave("elastique", (0.055, 0, 0.0098), (0.008, 0.213, 0.0185), (0.05, 0.05, 0.05)),
]
for p in pieces:
    p.data.transform(Matrix.Rotation(0.35, 4, "Z"))
    p.data.transform(Matrix.Translation(Vector((0.3, 0.36, H))))

# Quelques douilles éjectées, à droite.
for i, (dx, dy, a) in enumerate([(0.25, -0.34, 0.3), (0.31, -0.41, 1.4), (0.2, -0.46, 2.2)]):
    d = Vector((0.051, 0, 0))
    d.rotate(Matrix.Rotation(a, 3, "Z"))
    p = Vector((dx, dy, H + 0.006))
    # Le culot et sa gorge, le corps légèrement conique, l'épaulement, le collet.
    dl = c.tour(f"douille{i}", p - d / 2, p + d / 2, [
        (0, 0.0059), (0.0012, 0.0059), (0.0015, 0.005), (0.0028, 0.005), (0.003, 0.006),
        (0.039, 0.0057), (0.0435, 0.0043), (0.051, 0.0043), (0.051, 0.0036)], LAITON, 12)
    dl["brillant"] = 0.4

# Un muret de sacs de chaque côté du poste, sur deux rangs.
k = 10
for cote in (-1, 1):
    for rang in range(2):
        for i in range(4):
            x = -0.55 + i * 0.5 + (0.25 if rang else 0) + random.uniform(-0.03, 0.03)
            y = cote * (1.15 + random.uniform(-0.03, 0.03))
            col = c.teinte(JUTE if (i + rang) % 3 else KAKI, random.uniform(0.85, 1.08))
            c.sac(f"muret{k}", (x, y, rang * 0.13 - 0.01), 0.52, 0.32, 0.15, random.uniform(-6, 6), col, k)
            k += 1

c.exporter(c.sortie(), ombre_sol=0.25, vue=c.vue_demandee())
